// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

// Table is a table's game in progress. The game is nil before the first
// deal and kept between hands for its carry; the board and the clock exist only
// while a hand is open. Not safe for concurrent use.
type Table struct {
	rules Rules
	pot   string
	verbs map[string]MoveVerbs

	game  *game.Game
	board *pieces.Board
	turn  *clock.Turn

	// requested gathers the requests of the verb in progress, and is emptied as
	// the next verb starts; it is never saved.
	requested []game.Requested
	// endings gathers the requests the game's steps_ended effects made, for the
	// caller to take once with TakeEndings; it is never saved.
	endings []game.Requested
}

// NewInput is the input to New.
type NewInput struct {
	Rules Rules
}

// New returns a table with nothing dealt. It returns ErrNilInput and whatever
// Rules.Check returns.
func New(in *NewInput) (*Table, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: New", ErrNilInput)
	}
	return build(in.Rules)
}

func build(rules Rules) (*Table, error) {
	if err := rules.Check(); err != nil {
		return nil, err
	}
	t := &Table{rules: rules, pot: potName(rules.Play.Steps), verbs: map[string]MoveVerbs{}}
	t.rules.Verbs = slices.Clone(rules.Verbs)
	for _, v := range t.rules.Verbs {
		t.verbs[v.Move] = v
	}
	return t, nil
}

// Data is the table's state. The rules are configuration and are re-supplied to
// Load. The board and the clock are saved only while a hand is open, together.
type Data struct {
	Game  *game.GameData    `json:"game,omitzero"`
	Board *pieces.BoardData `json:"board,omitzero"`
	Clock *clock.TurnData   `json:"clock,omitzero"`
}

// ToData returns a copy of the table's state.
func (t *Table) ToData() Data {
	var d Data
	if t.game != nil {
		g := t.game.ToData()
		d.Game = &g
	}
	if t.board != nil {
		b := t.board.ToData()
		d.Board = &b
	}
	if t.turn != nil {
		c := t.turn.ToData()
		d.Clock = &c
	}
	return d
}

// Load rebuilds a table from data and the rules it plays. It returns whatever
// Rules.Check returns, and wraps ErrInvalidData (and the leaf's own error) for
// state no verb can produce: a board without a clock or a clock without a
// board, a board with no game or in a game with no hand open, a hand open with
// no board, or a board or clock that does not hold the players still in.
func Load(data Data, rules Rules) (*Table, error) {
	t, err := build(rules)
	if err != nil {
		return nil, err
	}
	if data.Game == nil {
		if data.Board != nil || data.Clock != nil {
			return nil, invalid("a board or a clock with no game")
		}
		return t, nil
	}
	g, err := game.Load(*data.Game, rules.playDef())
	if err != nil {
		return nil, fmt.Errorf("%w: game: %w", ErrInvalidData, err)
	}
	handOpen := waitOf(g).Kind != game.WaitHand
	switch {
	case data.Board == nil && data.Clock == nil:
		if handOpen {
			return nil, invalid("a hand is open and there is no board or clock")
		}
		t.game = g
		return t, nil
	case data.Board == nil && !rules.noPieces():
		return nil, invalid("a clock without a board")
	case data.Clock == nil:
		return nil, invalid("a board without a clock")
	case !handOpen:
		return nil, invalid("a board and a clock, and the game has no hand open")
	case data.Board != nil && rules.noPieces():
		return nil, invalid("a board, and the game has no pieces")
	}
	var board *pieces.Board // a game with no pieces has none
	if data.Board != nil {
		board, err = pieces.LoadBoard(*data.Board, rules.Pieces)
		if err != nil {
			return nil, fmt.Errorf("%w: board: %w", ErrInvalidData, err)
		}
	}
	turn, err := clock.LoadTurn(*data.Clock)
	if err != nil {
		return nil, fmt.Errorf("%w: clock: %w", ErrInvalidData, err)
	}
	if err := agree(data, g, turn); err != nil {
		return nil, err
	}
	t.game, t.board, t.turn = g, board, turn
	return t, nil
}

// agree requires the board to hold the game's players and the clock to hold
// those still in, in play order.
func agree(data Data, g *game.Game, turn *clock.Turn) error {
	gd := g.ToData()
	if data.Board != nil {
		var onBoard []core.EntityID
		for _, p := range data.Board.Players {
			onBoard = append(onBoard, p.Player)
		}
		if !slices.Equal(onBoard, gd.Players) {
			return invalid("the board holds %v, and the hand's players are %v", onBoard, gd.Players)
		}
	}
	var still []core.EntityID
	for _, p := range gd.Players {
		if !slices.Contains(gd.Folded, p) {
			still = append(still, p)
		}
	}
	order, err := turn.Order()
	if err != nil {
		return fmt.Errorf("%w: clock: %w", ErrInvalidData, err)
	}
	if !slices.Equal(order, still) {
		return invalid("the clock holds %v, and the players still in are %v", order, still)
	}
	return nil
}

// restore puts the table back to the state data saved, after a verb refused.
func (t *Table) restore(data Data) error {
	back, err := Load(data, t.rules)
	if err != nil {
		return err
	}
	t.game, t.board, t.turn = back.game, back.board, back.turn
	return nil
}

// needHand refuses a verb that needs a hand open.
func (t *Table) needHand(verb string) error {
	if t.game == nil || t.turn == nil {
		return notNow("%s needs a hand open", verb)
	}
	return nil
}

// leave wraps an error of a leaf for the verb that met it. A game that is not
// waiting on the verb is also this package's ErrNotNow.
func leave(verb string, err error) error {
	if errors.Is(err, game.ErrNotNow) {
		return fmt.Errorf("%w: %s: %w", ErrNotNow, verb, err)
	}
	return fmt.Errorf("%s: %w", verb, err)
}

// Output is what a verb caused: its events in order, and what the game waits on.
type Output struct {
	Events []Event
	Next   game.Wait
	// Requested is what the game's effects asked for in this verb, in the order
	// the moments happened. The table reads none of it: the caller carries each
	// request out, as the game handed it back (body byte for byte).
	Requested []game.Requested
}

// before is what a verb finds: what the game waited on and whose go it was.
type before struct {
	kind    game.WaitKind
	active  core.EntityID
	dealing bool
}

// waitOf is what the game waits on. Next never fails; it returns an error
// only to match the leaves' shape.
func waitOf(g *game.Game) game.Wait {
	w, _ := g.Next()
	return w
}

func turnsRunning(k game.WaitKind) bool {
	return k == game.WaitMoves || k == game.WaitAsk || k == game.WaitCounts
}

// active is whose go it is while the hand is being played; nobody while the
// stakes are paid, at the settle or between hands.
func (t *Table) active() core.EntityID {
	if t.game == nil || t.turn == nil || !turnsRunning(waitOf(t.game).Kind) {
		return ""
	}
	a, err := t.turn.Active()
	if err != nil {
		return ""
	}
	return a
}

// run makes a verb atomic: it saves the state, runs the verb, adds the events
// the table owes for what changed (the hand opening, a turn starting, the hand
// ready) and, when the verb is refused, puts everything back.
func (t *Table) run(verb string, dealing bool, fn func(*[]Event) error) (*Output, error) {
	saved := t.ToData()
	savedEndings := slices.Clone(t.endings)
	t.requested = nil
	b := before{dealing: dealing, active: t.active()}
	if t.game != nil {
		b.kind = waitOf(t.game).Kind
	}
	var events []Event
	err := fn(&events)
	if err == nil && t.turn != nil {
		err = t.transitions(b, &events)
	}
	if err != nil {
		t.requested = nil
		t.endings = savedEndings
		if rerr := t.restore(saved); rerr != nil {
			return nil, fmt.Errorf("%s: %w; and the table could not be restored: %w", verb, err, rerr)
		}
		return nil, err
	}
	if t.turn != nil && waitOf(t.game).Kind == game.WaitHand {
		// the steps ended with no settle to close the hand
		events = append(events, Event{Kind: HandClosed})
		t.endHand()
	}
	w, _ := t.game.Next()
	return &Output{Events: events, Next: w, Requested: t.requested}, nil
}

// transitions adds the events of what the game moved on to: the hand opening,
// whose go it is now, and the hand ready for its settle.
func (t *Table) transitions(b before, events *[]Event) error {
	w := waitOf(t.game)
	if (b.dealing || b.kind == game.WaitPay) && w.Kind != game.WaitPay && w.Kind != game.WaitHand {
		pot, err := t.potNow()
		if err != nil {
			return err
		}
		*events = append(*events, Event{Kind: HandOpened, Amount: pot})
	}
	if now := t.active(); now != "" && now != b.active {
		*events = append(*events, Event{Kind: TurnStarted, Seat: now})
	}
	if w.Kind == game.WaitSettle && b.kind != game.WaitSettle {
		*events = append(*events, Event{Kind: HandReady})
	}
	return nil
}

// potNow reads the pot.
func (t *Table) potNow() (int, error) {
	if t.pot == "" {
		return 0, nil
	}
	n, err := t.game.Score(&game.ScoreInput{Name: t.pot})
	if err != nil {
		return 0, leave("pot", err)
	}
	return n, nil
}

// endHand drops the board and the clock: a hand is over.
func (t *Table) endHand() {
	t.board, t.turn = nil, nil
}

// total is a player's kept faces' stated values: zero with no pieces.
func (t *Table) total(player core.EntityID) (int, error) {
	if t.board == nil {
		return 0, nil
	}
	return t.board.Sum(&pieces.SumInput{Player: player, Place: t.rules.Kept})
}

// counts are the places' counts of one player, by place ID.
func (t *Table) counts(player core.EntityID) (map[string]int, error) {
	out := make(map[string]int, len(t.rules.Pieces.Places))
	if t.board == nil {
		return out, nil
	}
	for _, pl := range t.rules.Pieces.Places {
		held, err := t.board.Pieces(&pieces.PiecesInput{Player: player, Place: pl.ID})
		if err != nil {
			return nil, fmt.Errorf("counts: %w", err)
		}
		out[pl.ID] = len(held)
	}
	return out, nil
}

// PotName is the shared score the stakes land in and the settle splits, as the
// game names it: empty when it names none.
func (t *Table) PotName() string { return t.pot }

// ScoreDefs is the scores the game declares, in declaration order: a copy.
// Rules is the rules the table plays, as it was loaded with. They are read-only:
// the table is the one holder of its rules, and a reader that wants them asks it
// rather than building them again.
func (t *Table) Rules() Rules { return t.rules }

func (t *Table) ScoreDefs() []game.Score { return slices.Clone(t.rules.Play.Scores) }

// Dealt is the players dealt into the hand the game last started, in play order,
// out seats included: the hand's own list, which stays after the hand closes
// until the next deal. Nil before the first deal.
func (t *Table) Dealt() []core.EntityID {
	if t.game == nil {
		return nil
	}
	return slices.Clone(t.game.ToData().Players)
}

// Next returns what the game waits on, or ErrNotNow before the first deal.
func (t *Table) Next() (game.Wait, error) {
	if t.game == nil {
		return game.Wait{}, notNow("nothing is dealt")
	}
	return t.game.Next()
}

// Score reads a score of the game; player is read only for a per-player score.
func (t *Table) Score(name string, player core.EntityID) (int, error) {
	if t.game == nil {
		return 0, notNow("nothing is dealt")
	}
	n, err := t.game.Score(&game.ScoreInput{Name: name, Player: player})
	if err != nil {
		return 0, leave("Score", err)
	}
	return n, nil
}

// Made says whether the player has made the once-a-hand move in the open hand:
// the game's own mark, which is the one record of it. It is false with no hand
// open.
func (t *Table) Made(player core.EntityID, move string) bool {
	if t.game == nil || t.turn == nil {
		return false
	}
	for _, m := range t.game.ToData().Made {
		if m.Player == player && m.Move == move {
			return true
		}
	}

	return false
}

// ToDataBetweenHands is ToData with what only a hand holds put back as the next
// hand will find it, while no hand is open: the moves made once a hand are
// gone and every per-hand score is at its Start. While a hand is open it is
// ToData. The table itself is not changed.
//
// IT EXISTS BECAUSE play/game RESETS PER-HAND STATE ONLY WHEN THE NEXT HAND
// STARTS: until then a closed hand's watch rolls and uses linger in the game's
// data, so a saved sitting would depend on who watched or turned in the hand
// that closed. The reset rule is the game's (its NextHand); this is the one
// copy of it outside the game, to be removed when the game resets at the end
// of a hand.
func (t *Table) ToDataBetweenHands() Data {
	d := t.ToData()
	// A HAND IS OPEN WHILE THE CLOCK EXISTS: a game with no pieces has no board.
	if d.Game == nil || d.Clock != nil {
		return d
	}
	d.Game.Made = nil
	for _, def := range t.rules.Play.Scores {
		if !def.PerHand {
			continue
		}
		if !def.PerPlayer {
			d.Game.Shared[def.Name] = def.Start
			continue
		}
		for player := range d.Game.PerPlayer[def.Name] {
			d.Game.PerPlayer[def.Name][player] = def.Start
		}
	}
	return d
}

// endingTag marks, in the definition the game plays, the request of an effect on
// steps_ended, so the table can tell the requests of the hand's ending from every
// other. The game never reads a request, and the tag never leaves this package.
const endingTag = "\x00steps_ended:"

// playDef is the definition the game plays: the rules' own, with each steps_ended
// effect's request tagged.
func (r Rules) playDef() game.Definition {
	def := r.Play
	def.On = slices.Clone(r.Play.On)
	for i := range def.On {
		if def.On[i].Moment == game.StepsEnded {
			def.On[i].Request.Kind = endingTag + def.On[i].Request.Kind
		}
	}
	return def
}

// collect sorts the requests the game handed back: those of a steps_ended effect
// go to the endings, with their kind as the author wrote it, the rest to requested.
func (t *Table) collect(reqs []game.Requested) {
	for _, r := range reqs {
		if kind, ok := strings.CutPrefix(r.Request.Kind, endingTag); ok {
			r.Request.Kind = kind
			t.endings = append(t.endings, r)
			continue
		}
		t.requested = append(t.requested, r)
	}
}

// TakeEndings returns the requests the game's steps_ended effects made since the
// last call, in the order the game handed them back, and forgets them. A request
// is for one player in the hand when its steps ended.
func (t *Table) TakeEndings() []game.Requested {
	out := t.endings
	t.endings = nil
	return out
}
