// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// CheckInput is the input to Check.
type CheckInput struct {
	Definition Definition
}

// stepFields says which optional fields each step word may carry. A field on
// any other word is refused, naming the field and the word.
const (
	fieldDo     = "do"
	fieldCost   = "cost"
	fieldInto   = "into"
	fieldMoves  = "moves"
	fieldDone   = "done"
	fieldUntil  = "until"
	fieldSteps  = "steps"
	fieldFrom   = "from"
	fieldRaise  = "raise"
	fieldOf     = "of"
	fieldMethod = "method"
	fieldBeats  = "beats"
)

// stepFields says which optional fields each step word may carry. A field on
// any other word is refused, naming the field and the word.
var stepFields = map[StepWord]map[string]bool{
	StepSetup:  {fieldDo: true},
	StepOpen:   {fieldCost: true, fieldInto: true},
	StepTurns:  {fieldMoves: true, fieldDone: true, fieldUntil: true},
	StepRound:  {fieldMoves: true, fieldUntil: true},
	StepRepeat: {fieldSteps: true, fieldUntil: true, fieldRaise: true},
	StepSettle: {fieldFrom: true},
	StepGroup:  {fieldOf: true, fieldMethod: true, fieldBeats: true, fieldInto: true},
}

// Check validates a definition against the closed lists (R20) and against
// itself. It returns ErrNilInput; ErrUnknownWord for a step word, test kind (also
// one in an effect's When),
// winner rule or tie rule outside the lists, the message naming the word and
// listing what may be written; and ErrBadDefinition for: no steps; a move or
// score named twice; a test that reads no count; an effect on a moment off the closed list, to a receiver off it, with no kind or a
// body that is not a JSON object, naming a move the game lacks, one a moment does
// not carry or one with no ask (or, for ask_failed, no out_below: it could never
// fire), or to the_player on a moment that names none; a Uses, Sets, Into, From or
// reaches test that names no score; an OutBelow that names no score or a
// per-player one, or sits on a move with no Ask; a repeat whose Until reads a count handed in
// (only players-left, reaches and below on a shared score are allowed there); an effect's When test
// that is not reaches or below, or reads a score the definition lacks; an Into, From or Until reaches or below that names a
// per-player score; a step field on a word that does not carry it (named with
// the word); an open with no Cost or Into, a setup with no Do, a turns with no
// Done, a repeat with no Steps or Until, a settle with no From; a repeat's Raise that names no score, a per-player
// score or an amount not above zero; a step naming a
// move the definition lacks; a turns or round step that offers no OnTurn move
// (its goes could never end); a move no step offers; and, when the game has a
// settle step, an empty winner or tie rule, naming it and listing what may be
// written. A game with no settle step may leave both empty.
func Check(input *CheckInput) error {
	if input == nil {
		return fmt.Errorf("%w: Check", ErrNilInput)
	}
	d := input.Definition
	c := &checker{shared: map[string]bool{}, moves: map[string]bool{}, onTurn: map[string]bool{}, asks: map[string]bool{}, outBelow: map[string]bool{}, offered: map[string]bool{}}
	for _, s := range d.Scores {
		if s.Name == "" {
			return fmt.Errorf("%w: a score has no name", ErrBadDefinition)
		}
		if _, dup := c.shared[s.Name]; dup {
			return fmt.Errorf("%w: score %q is named twice", ErrBadDefinition, s.Name)
		}
		c.shared[s.Name] = !s.PerPlayer
	}
	for _, m := range d.Moves {
		if m.Name == "" {
			return fmt.Errorf("%w: a move has no name", ErrBadDefinition)
		}
		if c.moves[m.Name] {
			return fmt.Errorf("%w: move %q is named twice", ErrBadDefinition, m.Name)
		}
		c.moves[m.Name] = true
		c.onTurn[m.Name] = m.OnTurn
		c.asks[m.Name], c.outBelow[m.Name] = m.Ask != nil, m.OutBelow != ""
		if m.OutBelow != "" {
			shared, ok := c.shared[m.OutBelow]
			switch {
			case m.Ask == nil:
				return fmt.Errorf("%w: move %q writes out_below %q but asks nothing; an answer is what goes below it", ErrBadDefinition, m.Name, m.OutBelow)
			case !ok:
				return fmt.Errorf("%w: move %q is out below %q, which is no score", ErrBadDefinition, m.Name, m.OutBelow)
			case !shared:
				return fmt.Errorf("%w: move %q is out below %q, which is per player; name a shared score", ErrBadDefinition, m.Name, m.OutBelow)
			}
		}
		if m.Ask != nil {
			if err := checkRequest(fmt.Sprintf("move %q ask", m.Name), *m.Ask); err != nil {
				return err
			}
		}
		for _, ref := range []struct{ what, name string }{{"uses", m.Uses}, {"sets", m.Sets}} {
			if _, ok := c.shared[ref.name]; ref.name != "" && !ok {
				return fmt.Errorf("%w: move %q %s %q, which is no score", ErrBadDefinition, m.Name, ref.what, ref.name)
			}
		}
		if err := c.tests(m.When, false); err != nil {
			return err
		}
	}
	for i, e := range d.On {
		if err := c.effect(i, e); err != nil {
			return err
		}
	}
	if len(d.Steps) == 0 {
		return fmt.Errorf("%w: the game has no steps", ErrBadDefinition)
	}
	if err := c.steps(d.Steps, nil); err != nil {
		return err
	}
	for _, m := range d.Moves {
		if !c.offered[m.Name] {
			return fmt.Errorf("%w: move %q is offered by no step", ErrBadDefinition, m.Name)
		}
	}
	switch d.Winner {
	case "", WinLowest, WinHighest:
	default:
		return fmt.Errorf("%w: winner rule %q: write %s", ErrUnknownWord, d.Winner, join(WinLowest, WinHighest))
	}
	switch d.Tie {
	case "", TieSplit:
	default:
		return fmt.Errorf("%w: tie rule %q: write %s", ErrUnknownWord, d.Tie, join(TieSplit))
	}
	if hasSettle(d.Steps) {
		if d.Winner == "" {
			return fmt.Errorf("%w: the game settles but has no winner rule: write %s", ErrBadDefinition, join(WinLowest, WinHighest))
		}
		if d.Tie == "" {
			return fmt.Errorf("%w: the game settles but has no tie rule: write %s", ErrBadDefinition, join(TieSplit))
		}
	}
	return nil
}

// checkRequest refuses a request with no kind, or with a body that is not a
// JSON object. An absent body is allowed: a kind may need nothing said.
func checkRequest(what string, r Request) error {
	if r.Kind == "" {
		return fmt.Errorf("%w: %s has no kind", ErrBadDefinition, what)
	}
	if b := bytes.TrimSpace(r.Body); !absent(r.Body) && (b[0] != '{' || !json.Valid(b)) {
		return fmt.Errorf("%w: %s %q has a body that is not a JSON object", ErrBadDefinition, what, r.Kind)
	}
	return nil
}

// effect checks one of the definition's effects: a moment on the closed list, a
// receiver on the closed list, a request, a move the game has and a moment that
// names a player or a move where the effect needs one.
func (c *checker) effect(i int, e Effect) error {
	carries, ok := momentCarries[e.Moment]
	if !ok {
		return fmt.Errorf("%w: effect %d hangs on moment %q: write %s", ErrUnknownWord, i, e.Moment, join(EffectMoments()...))
	}
	if e.To != ThePlayer && e.To != EveryoneIn {
		return fmt.Errorf("%w: effect %d is to %q: write %s", ErrUnknownWord, i, e.To, join(Receivers()...))
	}
	if err := checkRequest(fmt.Sprintf("effect %d request", i), e.Request); err != nil {
		return err
	}
	for _, t := range e.When {
		if !slices.Contains(TestKinds(), t.Kind) {
			return fmt.Errorf("%w: effect %d has a when test %q: write %s", ErrUnknownWord, i, t.Kind, join(TestReaches, TestBelow))
		}
		if t.Kind != TestReaches && t.Kind != TestBelow {
			return fmt.Errorf("%w: effect %d has a when test %q, and an effect reads only scores: write %s", ErrBadDefinition, i, t.Kind, join(TestReaches, TestBelow))
		}
		if _, ok := c.shared[t.Count]; !ok {
			return fmt.Errorf("%w: effect %d has a when test %q that reads %q, which is no score", ErrBadDefinition, i, t.Kind, t.Count)
		}
	}
	switch {
	case e.To == ThePlayer && !carries.player:
		return fmt.Errorf("%w: effect %d is to the_player, and the moment %q names no player; write everyone_in", ErrBadDefinition, i, e.Moment)
	case e.Move != "" && !carries.move:
		return fmt.Errorf("%w: effect %d names move %q, and the moment %q carries no move", ErrBadDefinition, i, e.Move, e.Moment)
	case e.Move != "" && !c.moves[e.Move]:
		return fmt.Errorf("%w: effect %d names move %q, which the game does not define", ErrBadDefinition, i, e.Move)
	case e.Move != "" && !c.asks[e.Move]:
		return fmt.Errorf("%w: effect %d is on %q of move %q, which has no ask, so the moment never comes", ErrBadDefinition, i, e.Moment, e.Move)
	case e.Move != "" && e.Moment == AskFailed && !c.outBelow[e.Move]:
		return fmt.Errorf("%w: effect %d is on ask_failed of move %q, which has no out_below, so its ask never fails", ErrBadDefinition, i, e.Move)
	}
	return nil
}

type checker struct {
	shared   map[string]bool // score name -> shared
	moves    map[string]bool
	onTurn   map[string]bool
	asks     map[string]bool // move name -> has an ask
	outBelow map[string]bool // move name -> has an out_below
	offered  map[string]bool
	at       []int // the position of the step being checked
}

func (c *checker) steps(steps []Step, prefix []int) error {
	for i, s := range steps {
		c.at = append(slices.Clone(prefix), i)
		allowed, known := stepFields[s.Word]
		if !known {
			return fmt.Errorf("%w: step word %q: write %s", ErrUnknownWord, s.Word, join(StepWords()...))
		}
		present := map[string]bool{
			fieldDo: len(s.Do) > 0, fieldCost: s.Cost != "", fieldInto: s.Into != "", fieldMoves: len(s.Moves) > 0,
			fieldDone: len(s.Done) > 0, fieldUntil: len(s.Until) > 0, fieldSteps: len(s.Steps) > 0, fieldFrom: s.From != "", fieldRaise: len(s.Raise) > 0,
			fieldOf: s.Of != "", fieldMethod: s.Method != "", fieldBeats: s.Beats != "",
		}
		for _, field := range []string{fieldCost, fieldInto, fieldDo, fieldMoves, fieldDone, fieldUntil, fieldSteps, fieldFrom, fieldRaise, fieldOf, fieldMethod, fieldBeats} {
			if present[field] && !allowed[field] {
				return fmt.Errorf("%w: field %q is written on a %q step, which does not carry it (step at %v)", ErrBadDefinition, field, s.Word, c.at)
			}
		}
		if err := c.step(s); err != nil {
			return err
		}
	}
	return nil
}

func (c *checker) step(s Step) error {
	need := func(ok bool, what string) error {
		if ok {
			return nil
		}
		return fmt.Errorf("%w: a %q step needs %s", ErrBadDefinition, s.Word, what)
	}
	sharedScore := func(field, name string) error {
		shared, ok := c.shared[name]
		switch {
		case !ok:
			return fmt.Errorf("%w: step %q %s %q, which is no score", ErrBadDefinition, s.Word, field, name)
		case !shared:
			return fmt.Errorf("%w: step %q %s %q, which is per player; name a shared score", ErrBadDefinition, s.Word, field, name)
		}
		return nil
	}
	switch s.Word {
	case StepSetup:
		if err := need(len(s.Do) > 0, "a do key"); err != nil {
			return err
		}
	case StepOpen:
		if err := need(s.Cost != "", "a cost"); err != nil {
			return err
		}
		if err := need(s.Into != "", "an into score"); err != nil {
			return err
		}
		if err := sharedScore("pays into", s.Into); err != nil {
			return err
		}
	case StepTurns:
		if err := need(len(s.Done) > 0, "done tests"); err != nil {
			return err
		}
	case StepRepeat:
		if err := need(len(s.Steps) > 0, "steps"); err != nil {
			return err
		}
		if err := c.raises(s); err != nil {
			return err
		}
		if err := need(len(s.Until) > 0, "until tests"); err != nil {
			return err
		}
	case StepGroup:
		if err := c.group(s); err != nil {
			return err
		}
	case StepSettle:
		if err := need(s.From != "", "a from score"); err != nil {
			return err
		}
		if err := sharedScore("splits", s.From); err != nil {
			return err
		}
	}
	goesEnd := false
	for _, name := range s.Moves {
		goesEnd = goesEnd || c.onTurn[name]
		if !c.moves[name] {
			return fmt.Errorf("%w: step %q offers move %q, which the game does not define", ErrBadDefinition, s.Word, name)
		}
		c.offered[name] = true
	}
	if (s.Word == StepTurns || s.Word == StepRound) && !goesEnd {
		return fmt.Errorf("%w: a %q step offers no OnTurn move, so no go can end", ErrBadDefinition, s.Word)
	}
	if err := c.tests(s.Done, false); err != nil {
		return err
	}
	if err := c.tests(s.Until, true); err != nil {
		return err
	}
	if err := repeatUntil(s); err != nil {
		return err
	}
	return c.steps(s.Steps, c.at)
}

// group checks a group step: the per-player score it combines, a method on the
// closed list, and the shared scores it reads against and raises.
func (c *checker) group(s Step) error {
	if shared, ok := c.shared[s.Of]; s.Of == "" || !ok || shared {
		return fmt.Errorf("%w: the group step at %v combines of %q, which is not a per-player score; name one", ErrBadDefinition, c.at, s.Of)
	}
	switch s.Method {
	case "":
		return fmt.Errorf("%w: the group step at %v has no method: write %s", ErrBadDefinition, c.at, join(GroupMethods()...))
	case GroupBest, GroupTotal:
	default:
		return fmt.Errorf("%w: the group step at %v has method %q: write %s", ErrUnknownWord, c.at, s.Method, join(GroupMethods()...))
	}
	for _, f := range []struct{ field, name string }{{"beats", s.Beats}, {"into", s.Into}} {
		if shared, ok := c.shared[f.name]; f.name == "" || !ok || !shared {
			return fmt.Errorf("%w: the group step at %v has %s %q, which is not a shared score; name one", ErrBadDefinition, c.at, f.field, f.name)
		}
	}
	return nil
}

// repeatUntil checks that a repeat's Until reads no count handed in.
func repeatUntil(s Step) error {
	if s.Word != StepRepeat {
		return nil
	}
	for _, t := range s.Until {
		if t.Kind != TestPlayersLeft && t.Kind != TestReaches && t.Kind != TestBelow {
			return fmt.Errorf("%w: a repeat's until reads %q, which needs a count handed in; a repeat is ended by verbs that carry none: write %s (on a shared score)",
				ErrBadDefinition, t.Kind, join(TestPlayersLeft, TestReaches, TestBelow))
		}
	}
	return nil
}

// raises checks a repeat's Raise: each names a shared score and adds an amount
// above zero.
func (c *checker) raises(s Step) error {
	for _, r := range s.Raise {
		shared, ok := c.shared[r.Score]
		switch {
		case !ok:
			return fmt.Errorf("%w: step %q raises %q, which is no score", ErrBadDefinition, s.Word, r.Score)
		case !shared:
			return fmt.Errorf("%w: step %q raises %q, which is per player; name a shared score", ErrBadDefinition, s.Word, r.Score)
		case r.Amount <= 0:
			return fmt.Errorf("%w: step %q raises %q by %d; a raise adds an amount above zero", ErrBadDefinition, s.Word, r.Score, r.Amount)
		}
	}
	return nil
}

// tests checks a list of tests. A step's Until reads the game, not a player, so
// a reaches or below there must name a shared score.
func (c *checker) tests(tests []Test, shared bool) error {
	for _, t := range tests {
		switch t.Kind {
		case TestHolds, TestEmpty, TestNotEmpty:
			if t.Count == "" {
				return fmt.Errorf("%w: test %q names no count", ErrBadDefinition, t.Kind)
			}
		case TestPlayersLeft:
		case TestReaches, TestBelow:
			s, ok := c.shared[t.Count]
			if !ok {
				return fmt.Errorf("%w: test %q reads %q, which is no score", ErrBadDefinition, t.Kind, t.Count)
			}
			if shared && !s {
				return fmt.Errorf("%w: an until test %q reads %q, which is per player; name a shared score", ErrBadDefinition, t.Kind, t.Count)
			}
		default:
			return fmt.Errorf("%w: test kind %q: write %s", ErrUnknownWord, t.Kind, join(TestKinds()...))
		}
	}
	return nil
}

func hasSettle(steps []Step) bool {
	for _, s := range steps {
		if s.Word == StepSettle || hasSettle(s.Steps) {
			return true
		}
	}
	return false
}

func join[T ~string](words ...T) string {
	s := make([]string, len(words))
	for i, w := range words {
		s[i] = string(w)
	}
	return strings.Join(s, ", ")
}
