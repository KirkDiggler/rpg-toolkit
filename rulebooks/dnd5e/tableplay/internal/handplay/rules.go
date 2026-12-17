// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

// Verb is the piece verb a move of the game is.
type Verb string

// The piece verbs a move may be.
const (
	// VerbRoll rolls every piece of the From places into To, with faces handed in.
	VerbRoll Verb = "roll"
	// VerbReveal moves every piece of From into To, no sooner than From's wait.
	VerbReveal Verb = "reveal"
	// VerbMove moves the picked pieces of From into To and the rest into Rest.
	VerbMove Verb = "move"
	// VerbTurn turns one piece of From to a face handed in.
	VerbTurn Verb = "turn"
)

// The picks a turn may make: which piece of the place it turns. A piece is read
// by the value of the face it shows, never by the face's number.
const (
	// PickAny turns the piece at the index the mover gives.
	PickAny = "any"
	// PickHighest turns the piece showing the highest value (ties to the lower index).
	PickHighest = "highest"
	// PickLowest turns the piece showing the lowest value (ties to the lower index).
	PickLowest = "lowest"
)

// MoveVerbs says what a move of the game does to the pieces. A move with no
// MoveVerbs does nothing to them; Check refuses that unless the move is an ask.
// From is one place for reveal, move and turn, and one or more for roll. AtLeast
// is read by move only: the fewest pieces to pick, or all of them when From
// holds fewer. Pick and Faces are read by turn only: Pick says which piece the
// move turns, and Faces (counting from 1, in the author's order) are the faces
// it may turn it to (none listed: any face the piece has). (To is taken: it is the place a roll, reveal or move fills.)
type MoveVerbs struct {
	Move    string
	Verb    Verb
	From    []string
	To      string
	Rest    string
	AtLeast int
	Pick    string `json:"pick,omitempty"`
	Faces   []int  `json:"faces,omitempty"`
}

// Rules is a table's game: the pieces' rules, the game's definition, what
// each move does to the pieces, and the place summed at a settle.
type Rules struct {
	Pieces pieces.Rules    `json:"pieces,omitzero"`
	Play   game.Definition `json:"play"`
	Verbs  []MoveVerbs     `json:"verbs,omitempty"`
	Kept   string          `json:"kept,omitempty"`
}

// UnmarshalJSON reads rules, and refuses by name a saved `fail_status`: the side
// list of statuses by move this type carried until the game carried effects. It
// is refused, never dropped, so a game does not quietly stop giving its status.
func (r *Rules) UnmarshalJSON(b []byte) error {
	var probe struct {
		FailStatus json.RawMessage `json:"fail_status"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return err
	}
	if probe.FailStatus != nil {
		return badRules("fail_status is gone: write `on: ask_failed` instead, an effect of the game on the move's ask failing")
	}
	type plain Rules // without this method, so it does not call itself
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*r = Rules(p)
	return nil
}

// Clone is a deep copy of the rules: it shares no slice or map with r, and
// keeps a nil slice nil.
func (r Rules) Clone() Rules {
	out := r
	out.Pieces = pieces.Rules{
		Sources: cloneNil(r.Pieces.Sources),
		Places:  cloneNil(r.Pieces.Places),
		Start:   cloneNil(r.Pieces.Start),
	}
	for i := range out.Pieces.Sources {
		out.Pieces.Sources[i].Faces = cloneNil(out.Pieces.Sources[i].Faces)
		for j := range out.Pieces.Sources[i].Faces {
			out.Pieces.Sources[i].Faces[j].Marks = maps.Clone(out.Pieces.Sources[i].Faces[j].Marks)
		}
	}
	out.Play.Steps = cloneSteps(r.Play.Steps)
	out.Play.Moves = cloneNil(r.Play.Moves)
	for i := range out.Play.Moves {
		out.Play.Moves[i].When = cloneNil(out.Play.Moves[i].When)
		if a := out.Play.Moves[i].Ask; a != nil {
			c := cloneRequest(*a)
			out.Play.Moves[i].Ask = &c
		}
	}
	out.Play.On = cloneNil(r.Play.On)
	for i := range out.Play.On {
		out.Play.On[i].When = cloneNil(out.Play.On[i].When)
		out.Play.On[i].Request = cloneRequest(out.Play.On[i].Request)
	}
	out.Play.Scores = cloneNil(r.Play.Scores)
	out.Verbs = cloneNil(r.Verbs)
	for i := range out.Verbs {
		out.Verbs[i].From = cloneNil(out.Verbs[i].From)
		out.Verbs[i].Faces = cloneNil(out.Verbs[i].Faces)
	}
	return out
}

// cloneRequest is a request with a body of its own: the game hands a body back
// byte for byte, so a copy that shared it would let one table's tampering reach
// another's.
func cloneRequest(r game.Request) game.Request {
	r.Body = cloneNil(r.Body)
	return r
}

func cloneNil[S ~[]E, E any](s S) S {
	if s == nil {
		return nil
	}
	return slices.Clone(s)
}

func cloneSteps(in []game.Step) []game.Step {
	if in == nil {
		return nil
	}
	out := slices.Clone(in)
	for i := range out {
		out[i].Moves = cloneNil(out[i].Moves)
		out[i].Do = cloneNil(out[i].Do)
		out[i].Done = cloneNil(out[i].Done)
		out[i].Until = cloneNil(out[i].Until)
		out[i].Raise = cloneNil(out[i].Raise)
		out[i].Steps = cloneSteps(out[i].Steps)
	}
	return out
}

// Check refuses rules that cannot be played, wrapping ErrBadRules and naming the
// field. The game's own refusal and the pieces' own refusal stay reachable with
// errors.Is. It refuses: a definition game.Check refuses; pieces rules that
// cannot build a board; a MoveVerbs naming no move of Play, a place the pieces
// lack or a verb the table does not know; a move written twice; a move of a
// turns or round step with no MoveVerbs and no Ask, which would do nothing; and
// an empty Kept, or one the pieces lack.
func (r Rules) Check() error {
	if err := game.Check(&game.CheckInput{Definition: r.Play}); err != nil {
		return fmt.Errorf("%w: Play: %w", ErrBadRules, err)
	}
	if r.noPieces() {
		return r.checkNoPieces()
	}
	if _, err := pieces.New(&pieces.NewInput{Rules: r.Pieces, Players: []core.EntityID{"placeholder"}}); err != nil {
		return fmt.Errorf("%w: Pieces: %w", ErrBadRules, err)
	}
	if err := refuseSetup(r.Play.Steps); err != nil {
		return err
	}
	places := map[string]bool{}
	for _, pl := range r.Pieces.Places {
		places[pl.ID] = true
	}
	moves := map[string]game.Move{}
	for _, m := range r.Play.Moves {
		moves[m.Name] = m
	}
	verbs := map[string]bool{}
	for i, v := range r.Verbs {
		if err := r.checkVerbs(i, v, places, moves, verbs); err != nil {
			return err
		}
		verbs[v.Move] = true
	}
	if err := checkSteps(r.Play.Steps, moves, verbs); err != nil {
		return err
	}
	switch {
	case r.Kept == "":
		return badRules("Kept is empty")
	case !places[r.Kept]:
		return badRules("Kept %q is no place of Pieces", r.Kept)
	}
	return nil
}

// noPieces says the game keeps no pieces: the pieces' rules hold no source, no
// place and no start. Such a table has no board; a hand is its game and its
// clock alone.
// stepAt is the step at a position of the game's steps, one index per nesting
// level inside a repeat.
func (r Rules) stepAt(at []int) game.Step {
	steps := r.Play.Steps
	var s game.Step
	for _, i := range at {
		s = steps[i]
		steps = s.Steps
	}
	return s
}

func (r Rules) noPieces() bool {
	return len(r.Pieces.Sources) == 0 && len(r.Pieces.Places) == 0 && len(r.Pieces.Start) == 0
}

// checkNoPieces is Check for a game with no pieces. A Kept place or a piece verb
// has nothing to name or act on, so each is refused; a move of a turns or round
// step then needs an Ask to do anything.
func (r Rules) checkNoPieces() error {
	if err := refuseSetup(r.Play.Steps); err != nil {
		return err
	}
	if r.Kept != "" {
		return badRules("Kept %q names a place, and Pieces has no pieces", r.Kept)
	}
	if len(r.Verbs) > 0 {
		return badRules("Verbs[0].Move %q has piece verbs, and Pieces has no pieces", r.Verbs[0].Move)
	}
	for i, m := range r.Play.Moves {
		if err := noCountTests(fmt.Sprintf("Play.Moves[%d].When", i), m.When); err != nil {
			return err
		}
	}
	if err := noCountsInSteps("Play.Steps", r.Play.Steps); err != nil {
		return err
	}
	moves := map[string]game.Move{}
	for _, m := range r.Play.Moves {
		moves[m.Name] = m
	}
	return checkSteps(r.Play.Steps, moves, map[string]bool{})
}

// noCountsInSteps refuses a Done or Until test that reads a count, at any depth.
// A game with no pieces hands the game no counts, so such a test would leave
// every move refused once the stakes were taken. A test is read in exactly three
// places of a definition: a move's When, a step's Done and a step's Until.
func noCountsInSteps(at string, steps []game.Step) error {
	for i, s := range steps {
		here := fmt.Sprintf("%s[%d]", at, i)
		if err := noCountTests(here+".Done", s.Done); err != nil {
			return err
		}
		if err := noCountTests(here+".Until", s.Until); err != nil {
			return err
		}
		if err := noCountsInSteps(here+".Steps", s.Steps); err != nil {
			return err
		}
	}
	return nil
}

func noCountTests(at string, tests []game.Test) error {
	for i, test := range tests {
		switch test.Kind {
		case game.TestHolds, game.TestEmpty, game.TestNotEmpty:
			return badRules("%s[%d] reads count %q, and Pieces has no pieces to count", at, i, test.Count)
		}
	}
	return nil
}

// checkTurn refuses a turn that cannot work: an unknown or missing pick, or a
// listed face the pieces' sources do not all have. No list is every face.
func (r Rules) checkTurn(at string, v MoveVerbs) error {
	switch v.Pick {
	case PickAny, PickHighest, PickLowest:
	case "":
		return badRules("%s.Pick: a turn needs a pick: %s, %s or %s", at, PickAny, PickHighest, PickLowest)
	default:
		return badRules("%s.Pick %q is not one of %s, %s, %s", at, v.Pick, PickAny, PickHighest, PickLowest)
	}
	fewest := 0
	for i, src := range r.Pieces.Sources {
		if i == 0 || len(src.Faces) < fewest {
			fewest = len(src.Faces)
		}
	}
	for j, f := range v.Faces {
		if f < 1 || f > fewest {
			return badRules("%s.Faces[%d] %d is outside the faces 1..%d of the source", at, j, f, fewest)
		}
	}
	return nil
}

func (r Rules) checkVerbs(i int, v MoveVerbs, places map[string]bool, moves map[string]game.Move, seen map[string]bool) error {
	at := fmt.Sprintf("Verbs[%d]", i)
	if _, ok := moves[v.Move]; !ok {
		return badRules("%s.Move %q is no move of Play", at, v.Move)
	}
	if seen[v.Move] {
		return badRules("%s.Move %q is written twice", at, v.Move)
	}
	switch v.Verb {
	case VerbRoll:
		if len(v.From) == 0 {
			return badRules("%s.From: a roll needs a place to roll from", at)
		}
		if v.To == "" {
			return badRules("%s.To: a roll needs a place to roll into", at)
		}
	case VerbReveal, VerbMove:
		if len(v.From) != 1 {
			return badRules("%s.From: a %s needs one place, and has %d", at, v.Verb, len(v.From))
		}
		if v.To == "" {
			return badRules("%s.To: a %s needs a place to move into", at, v.Verb)
		}
	case VerbTurn:
		if len(v.From) != 1 {
			return badRules("%s.From: a turn needs one place, and has %d", at, len(v.From))
		}
		if v.To != "" {
			return badRules("%s.To: a turn moves nothing and takes no To place", at)
		}
		if err := r.checkTurn(at, v); err != nil {
			return err
		}
	default:
		return badRules("%s.Verb %q is not one of %s, %s, %s, %s", at, v.Verb, VerbRoll, VerbReveal, VerbMove, VerbTurn)
	}
	if v.Verb != VerbTurn && (v.Pick != "" || len(v.Faces) > 0) {
		return badRules("%s: Pick and Faces belong to a turn, and this is a %s", at, v.Verb)
	}
	if v.Verb != VerbMove && (v.Rest != "" || v.AtLeast != 0) {
		return badRules("%s: Rest and AtLeast belong to a move, and this is a %s", at, v.Verb)
	}
	if v.AtLeast < 0 {
		return badRules("%s.AtLeast %d is negative", at, v.AtLeast)
	}
	for j, f := range v.From {
		if !places[f] {
			return badRules("%s.From[%d] %q is no place of Pieces", at, j, f)
		}
	}
	if v.To != "" && !places[v.To] {
		return badRules("%s.To %q is no place of Pieces", at, v.To)
	}
	if v.Rest != "" && !places[v.Rest] {
		return badRules("%s.Rest %q is no place of Pieces", at, v.Rest)
	}
	return nil
}

// refuseSetup refuses a setup step at any depth: it waits on the caller to carry
// out its keys, and this package has no verb that does.
func refuseSetup(steps []game.Step) error {
	for _, s := range steps {
		if s.Word == game.StepSetup {
			return badRules("Play has a setup step %v, and the table has no verb to carry one out, so the game would wait for ever", s.Do)
		}
		if err := refuseSetup(s.Steps); err != nil {
			return err
		}
	}
	return nil
}

// checkSteps refuses a move offered by a turns or round step that does nothing.
func checkSteps(steps []game.Step, moves map[string]game.Move, verbs map[string]bool) error {
	for _, s := range steps {
		if s.Word == game.StepTurns || s.Word == game.StepRound {
			for _, name := range s.Moves {
				if !verbs[name] && moves[name].Ask == nil {
					return badRules("move %q of a %s step has no Verbs entry and no Ask, so it would do nothing", name, s.Word)
				}
			}
		}
		if err := checkSteps(s.Steps, moves, verbs); err != nil {
			return err
		}
	}
	return nil
}

// PotNameOf is the shared score the stakes land in, for rules not yet built into
// a table: the same name [Table.PotName] gives.
func PotNameOf(r Rules) string { return potName(r.Play.Steps) }

// potName is the shared score the stakes land in and the settle splits: the
// first open step's Into, else the first settle step's From.
func potName(steps []game.Step) string {
	var from string
	var walk func([]game.Step) string
	walk = func(ss []game.Step) string {
		for _, s := range ss {
			if s.Word == game.StepOpen && s.Into != "" {
				return s.Into
			}
			if s.Word == game.StepSettle && from == "" {
				from = s.From
			}
			if got := walk(s.Steps); got != "" {
				return got
			}
		}
		return ""
	}
	if got := walk(steps); got != "" {
		return got
	}
	return from
}

// PotName is the shared score the game's stakes land in and its settle splits:
// the first open step's Into, else the first settle step's From; empty when it
// names none.
func (r Rules) PotName() string { return potName(r.Play.Steps) }

// doneTests are the Done tests of the first turns step, which say when a go is over.
func doneTests(steps []game.Step) []game.Test {
	for _, s := range steps {
		if s.Word == game.StepTurns {
			return s.Done
		}
		if got := doneTests(s.Steps); got != nil {
			return got
		}
	}
	return nil
}
