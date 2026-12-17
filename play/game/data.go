// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// MadeData records a OncePerHand move a player has made.
type MadeData struct {
	Player core.EntityID `json:"player"`
	Move   string        `json:"move"`
}

// AnswerData is how one player's answer to a score a group step reads arrived:
// its place in the hand's order of answers, from 1, and the edge it carried.
type AnswerData struct {
	Order int `json:"order"`
	Edge  int `json:"edge,omitempty"`
}

// GameData is the serializable state of a Game. The definition is
// configuration, re-supplied to Load, and is not part of it.
type GameData struct {
	Players []core.EntityID `json:"players,omitempty"`
	// Seated is everyone who has played any hand of this game, in the order
	// they first sat; per-player scores are held for all of them.
	Seated    []core.EntityID                  `json:"seated,omitempty"`
	Folded    []core.EntityID                  `json:"folded,omitempty"`
	Shared    map[string]int                   `json:"shared"`
	PerPlayer map[string]map[core.EntityID]int `json:"per_player"`
	Made      []MadeData                       `json:"made,omitempty"`
	Ask       *Ask                             `json:"ask,omitempty"`
	// Hand is the number of the hand in progress, from 1; 0 is a table whose
	// first hand has not begun (NewTable), which has no Players and no At.
	Hand int `json:"hand"`
	// At is the step the game is in, one index per nesting level; empty when
	// the hand is over.
	At []int `json:"at,omitempty"`
	// Over lists the players whose go is over in the current turns or round
	// step, or who have paid in the current open step.
	Over []core.EntityID `json:"over,omitempty"`
	// Reporting is the player whose counts the game waits on, and
	// ReportingMove the move they made; both empty unless it waits on counts.
	Reporting     core.EntityID `json:"reporting,omitempty"`
	ReportingMove string        `json:"reporting_move,omitempty"`
	// Answered holds, for each per-player score a group step reads, how each
	// player's answer to it arrived this hand. Absent unless a group step reads
	// the score and a player has answered it.
	Answered map[string]map[core.EntityID]AnswerData `json:"answered,omitempty"`
}

// ToData returns a deep copy of the game's state.
func (g *Game) ToData() GameData {
	d := GameData{
		Players:   slices.Clone(g.players),
		Seated:    slices.Clone(g.seated),
		Folded:    slices.Clone(g.folded),
		Shared:    maps.Clone(g.shared),
		PerPlayer: map[string]map[core.EntityID]int{},
		Hand:      g.hand,
		At:        slices.Clone(g.at),
		Over:      slices.Clone(g.over),
		Reporting: g.reporting, ReportingMove: g.reportMove,
	}
	for name, m := range g.per {
		d.PerPlayer[name] = maps.Clone(m)
	}
	for _, k := range g.made {
		d.Made = append(d.Made, MadeData{Player: k.player, Move: k.move})
	}
	for score, m := range g.answered {
		if d.Answered == nil {
			d.Answered = map[string]map[core.EntityID]AnswerData{}
		}
		d.Answered[score] = map[core.EntityID]AnswerData{}
		for p, a := range m {
			d.Answered[score][p] = AnswerData{Order: a.order, Edge: a.edge}
		}
	}
	if g.ask != nil {
		a := *g.ask
		a.Body = nil // a request is definition, never state
		d.Ask = &a
	}
	return d
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidData, fmt.Sprintf(format, args...))
}

// Load rebuilds a game from data and the definition it plays. It returns
// whatever Check returns for the definition, and otherwise rejects, wrapping
// ErrInvalidData, any state no verb can produce: no players in a begun hand, a zero or
// repeated player, a folded stranger, a score the definition lacks or lacks a
// value for, a per-player score not held for exactly the players, a move made
// that is unknown, not once-per-hand or by a stranger, an ask that names no
// ask move, the wrong key, a stranger, a folded player or a once-per-hand move
// not marked made, a hand below 0, a hand of 0 with players or a step (a table before its first hand has neither), a begun hand with no players, an At that names no step (or a repeat), Over
// naming a stranger or set outside an open, turns or round step, Reporting
// outside a turns or round step, beside an ask, for a player not in or with a
// move the step does not offer, an ask outside a turns or round step, and a step
// that is over by itself with no ask open and no counts due: everyone paid,
// every go over, its Until holding, or nobody in, or a group step (it resolves the moment it is
// entered, so no game stands in one); and answers kept for a score no group step
// reads, for a player not playing, with an order below 1 or an order two answers
// share.
func Load(data GameData, def Definition) (*Game, error) {
	if err := Check(&CheckInput{Definition: def}); err != nil {
		return nil, err
	}
	g := &Game{def: def.clone(), hand: data.Hand, shared: map[string]int{}, per: map[string]map[core.EntityID]int{}}
	switch {
	case data.Hand < 0:
		return nil, invalid("hand %d is below 0", data.Hand)
	case data.Hand == 0 && (len(data.Players) > 0 || len(data.At) > 0):
		return nil, invalid("no hand has begun, and the game has players or stands in a step")
	case data.Hand > 0 && len(data.Players) == 0:
		return nil, invalid("no players")
	}
	for i, p := range data.Players {
		if p == "" {
			return nil, invalid("player %d is the zero ID", i)
		}
		if slices.Contains(data.Players[:i], p) {
			return nil, invalid("player %s is repeated", p)
		}
	}
	g.players = slices.Clone(data.Players)
	for i, p := range data.Seated {
		if p == "" || slices.Contains(data.Seated[:i], p) {
			return nil, invalid("seated %d is the zero ID or repeated", i)
		}
	}
	for _, p := range g.players {
		if !slices.Contains(data.Seated, p) {
			return nil, invalid("player %s is not among those seated", p)
		}
	}
	g.seated = slices.Clone(data.Seated)
	for i, p := range data.Folded {
		if !slices.Contains(g.players, p) {
			return nil, invalid("folded %s is not playing", p)
		}
		if slices.Contains(data.Folded[:i], p) {
			return nil, invalid("%s folded twice", p)
		}
	}
	g.folded = slices.Clone(data.Folded)

	if err := g.loadScores(data); err != nil {
		return nil, err
	}
	if err := g.loadMade(data); err != nil {
		return nil, err
	}
	if err := g.loadAnswered(data); err != nil {
		return nil, err
	}
	if err := g.loadAsk(data); err != nil {
		return nil, err
	}
	if err := g.loadPosition(data); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *Game) loadScores(data GameData) error {
	for _, s := range g.def.Scores {
		if !s.PerPlayer {
			v, ok := data.Shared[s.Name]
			if !ok {
				return invalid("shared score %q is missing", s.Name)
			}
			if _, bad := data.PerPlayer[s.Name]; bad {
				return invalid("score %q is shared, not per player", s.Name)
			}
			g.shared[s.Name] = v
			continue
		}
		m, ok := data.PerPlayer[s.Name]
		if !ok {
			return invalid("per-player score %q is missing", s.Name)
		}
		if _, bad := data.Shared[s.Name]; bad {
			return invalid("score %q is per player, not shared", s.Name)
		}
		if len(m) != len(g.seated) {
			return invalid("score %q is held for %d players of the %d seated", s.Name, len(m), len(g.seated))
		}
		for p := range m {
			if !slices.Contains(g.seated, p) {
				return invalid("score %q is held for %s, who never sat", s.Name, p)
			}
		}
		g.per[s.Name] = maps.Clone(m)
	}
	for name := range data.Shared {
		if _, ok := g.shared[name]; !ok {
			return invalid("shared score %q is not in the definition", name)
		}
	}
	for name := range data.PerPlayer {
		if _, ok := g.per[name]; !ok {
			return invalid("per-player score %q is not in the definition", name)
		}
	}

	return nil
}

func (g *Game) loadMade(data GameData) error {
	for _, k := range data.Made {
		m, ok := g.def.move(k.Move)
		switch {
		case !ok:
			return invalid("made move %q is unknown", k.Move)
		case !m.OncePerHand:
			return invalid("move %q is not once per hand, so it is never marked made", k.Move)
		case !slices.Contains(g.players, k.Player):
			return invalid("%s made %q and is not playing", k.Player, k.Move)
		case slices.Contains(g.made, madeKey{k.Player, k.Move}):
			return invalid("%s made %q twice", k.Player, k.Move)
		}
		g.made = append(g.made, madeKey{k.Player, k.Move})
	}
	return nil
}

// loadAnswered checks the answers kept for group steps: a per-player score a
// group step reads, a player who is playing, and an order from 1 that no other
// answer of the hand shares.
func (g *Game) loadAnswered(data GameData) error {
	seen := map[int]bool{}
	for score, m := range data.Answered {
		if _, ok := g.per[score]; !ok || !groupReads(g.def.Steps, score) {
			return invalid("answers are kept for %q, which no group step reads", score)
		}
		for p, a := range m {
			switch {
			case !slices.Contains(g.players, p):
				return invalid("an answer to %q is kept for %s, who is not playing", score, p)
			case a.Order < 1:
				return invalid("the answer of %s to %q has order %d, below 1", p, score, a.Order)
			case seen[a.Order]:
				return invalid("two answers of the hand share order %d", a.Order)
			}
			seen[a.Order] = true
			if g.answered == nil {
				g.answered = map[string]map[core.EntityID]arrival{}
			}
			if g.answered[score] == nil {
				g.answered[score] = map[core.EntityID]arrival{}
			}
			g.answered[score][p] = arrival{edge: a.Edge, order: a.Order}
		}
	}
	return nil
}

func (g *Game) loadAsk(data GameData) error {
	if a := data.Ask; a != nil {
		m, ok := g.def.move(a.Move)
		switch {
		case !ok || m.Ask == nil:
			return invalid("ask names move %q, which asks nothing", a.Move)
		case m.Ask.Kind != a.Key:
			return invalid("ask key %q is not move %q's key", a.Key, a.Move)
		case !slices.Contains(g.players, a.Player):
			return invalid("ask is for %s, who is not playing", a.Player)
		case slices.Contains(g.folded, a.Player):
			return invalid("ask is for %s, who folded, and folding cancels the ask", a.Player)
		case m.OncePerHand && !slices.Contains(g.made, madeKey{a.Player, m.Name}):
			return invalid("ask for %q is open but the move was never made", m.Name)
		}
		c := *a
		c.Body = m.Ask.Body // the game's own copy; every hand-back clones it
		g.ask = &c
	}
	return nil
}

// loadPosition checks where the game is: the step named, who is over, whose
// counts are due. The ask was loaded first and is checked here against the step.
func (g *Game) loadPosition(data GameData) error {
	steps := g.def.Steps
	for i, at := range data.At {
		if at < 0 || at >= len(steps) {
			return invalid("at %v names no step", data.At)
		}
		if i < len(data.At)-1 {
			if steps[at].Word != StepRepeat {
				return invalid("at %v goes inside a %q step", data.At, steps[at].Word)
			}
			steps = steps[at].Steps
			continue
		}
		if steps[at].Word == StepRepeat {
			return invalid("at %v is a repeat, and the game is always inside its steps", data.At)
		}
	}
	g.at = slices.Clone(data.At)
	word := StepWord("")
	if len(g.at) > 0 {
		word = g.step().Word
	}
	live := word == StepTurns || word == StepRound
	for i, p := range data.Over {
		switch {
		case !slices.Contains(g.players, p):
			return invalid("%s is over and is not playing", p)
		case slices.Contains(data.Over[:i], p):
			return invalid("%s is over twice", p)
		case !live && word != StepOpen:
			return invalid("players are over, and the game is not in an open, turns or round step")
		}
	}
	g.over = slices.Clone(data.Over)
	if data.Reporting == "" {
		if data.ReportingMove != "" {
			return invalid("a reporting move %q with no reporting player", data.ReportingMove)
		}
	} else {
		m, ok := g.def.move(data.ReportingMove)
		switch {
		case !live:
			return invalid("counts are due and the game is not in a turns or round step")
		case !slices.Contains(g.players, data.Reporting) || slices.Contains(g.folded, data.Reporting):
			return invalid("counts are due from %s, who is not in the game", data.Reporting)
		case g.ask != nil:
			return invalid("counts are due and an ask is open")
		case !ok || !slices.Contains(g.step().Moves, m.Name):
			return invalid("the reporting move %q is not offered by this step", data.ReportingMove)
		}
		g.reporting, g.reportMove = data.Reporting, data.ReportingMove
	}
	if g.ask != nil && !live {
		return invalid("an ask is open and the game is not in a turns or round step")
	}
	return g.loadSettled(word)
}

// loadSettled refuses a position the runner would already have left: with no
// ask open and no counts due, a step that is over by itself is never where a
// saved game stands.
func (g *Game) loadSettled(word StepWord) error {
	if len(g.at) == 0 || g.ask != nil || g.reporting != "" {
		return nil
	}
	switch {
	case len(g.left()) == 0:
		return invalid("nobody is in the game, and the hand would already be over")
	case word == StepGroup:
		return invalid("the game stands in a group step, which resolves the moment it is entered")
	case word == StepOpen && len(g.pending()) == 0:
		return invalid("everyone still in has paid, and the open step would already have ended")
	case (word == StepTurns || word == StepRound) && len(g.pending()) == 0:
		return invalid("every go is over, and the step would already have ended")
	case (word == StepTurns || word == StepRound) && g.untilHolds(g.step().Until, nil):
		return invalid("the step's until already holds, and the step would already have ended")
	}
	return nil
}
