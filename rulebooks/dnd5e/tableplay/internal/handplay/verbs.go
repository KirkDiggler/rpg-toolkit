// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"fmt"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
)

// DealInput is the input to Deal. Players are in play order.
type DealInput struct {
	Players []core.EntityID
}

// Deal starts a hand for the players, in play order: the first deal starts the
// game, every later one is its next hand. It builds the players' pieces and a
// clock in the order given. It returns ErrNilInput; ErrNotNow while a hand is
// open or unless the game waits on the next hand; and the leaves' refusal of
// players that are none, zero or repeated.
func (t *Table) Deal(in *DealInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Deal", ErrNilInput)
	}
	if t.turn != nil {
		return nil, notNow("Deal needs the hand over, and a hand is open")
	}
	return t.run("Deal", true, func(events *[]Event) error {
		var board *pieces.Board // a game with no pieces has no board
		if !t.rules.noPieces() {
			b, err := pieces.New(&pieces.NewInput{Rules: t.rules.Pieces, Players: in.Players})
			if err != nil {
				return fmt.Errorf("Deal: %w", err)
			}
			board = b
		}
		turn := &clock.Turn{}
		if _, err := turn.SetOrder(&clock.SetOrderInput{Order: in.Players}); err != nil {
			return fmt.Errorf("Deal: %w", err)
		}
		if t.game == nil {
			// NewTable then NextHand, not New: New hands back nothing, and the first
			// hand's effects (its start) would be lost.
			g, err := game.NewTable(&game.NewTableInput{Definition: t.rules.Play})
			if err != nil {
				return leave("Deal", err)
			}
			t.game = g
		}
		dealt, err := t.game.NextHand(&game.NextHandInput{Players: in.Players})
		if err != nil {
			return leave("Deal", err)
		}
		t.requested = append(t.requested, dealt.Requested...)
		t.board, t.turn = board, turn
		return t.groupEvents(dealt.Milestones, events)
	})
}

// PaidInput is the input to Paid.
type PaidInput struct {
	Player core.EntityID
	Amount int
}

// Paid records a stake that landed. When the last stake lands the hand opens:
// HandOpened with the pot, then TurnStarted for the first seat. It returns
// ErrNilInput, ErrNotNow unless a hand is open and waits on stakes, and the
// game's refusal.
func (t *Table) Paid(in *PaidInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Paid", ErrNilInput)
	}
	if err := t.needHand("Paid"); err != nil {
		return nil, err
	}
	return t.run("Paid", false, func(events *[]Event) error {
		paid, err := t.game.Paid(&game.PaidInput{Player: in.Player, Amount: in.Amount})
		if err != nil {
			return leave("Paid", err)
		}
		t.requested = append(t.requested, paid.Requested...)
		return t.groupEvents(paid.Milestones, events)
	})
}

// OfferedInput is the input to Offered.
type OfferedInput struct {
	Player core.EntityID
}

// Offered lists the moves Player may make now: whose go it is comes from the
// clock, and the counts are the player's pieces in each place. The list is empty
// while the game waits on anything but moves. It returns ErrNilInput, ErrNotNow
// unless a hand is open, and the game's refusal.
func (t *Table) Offered(in *OfferedInput) ([]string, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Offered", ErrNilInput)
	}
	if err := t.needHand("Offered"); err != nil {
		return nil, err
	}
	counts, err := t.counts(in.Player)
	if err != nil {
		return nil, err
	}
	out, err := t.game.Offered(&game.OfferedInput{Player: in.Player, Active: t.active(), Counts: counts})
	if err != nil {
		return nil, leave("Offered", err)
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}

// MoveInput is the input to Move. Faces (to a roll) and Face (to a turn) count
// from 1; Picks and Index count from 0; At is the time of the move.
type MoveInput struct {
	Player core.EntityID
	Move   string
	Picks  []int
	Index  int
	Face   int
	Faces  []int
	At     time.Time
}

// Move makes a move of the game and carries it out on the player's pieces: a
// roll takes Faces, a move takes Picks (at least the rule's AtLeast, or all of
// them when fewer lie in the place), a turn takes Index and Face, a reveal takes
// At. Unless the move opens an ask, the game then takes the player's counts and
// a go that is over ends on the clock. It returns ErrNilInput; ErrNotNow unless a
// hand is open; the game's refusal (ErrNotOffered among them); the pieces'
// refusal (ErrTooSoon among them); and ErrKeepTooFew. It is atomic.
func (t *Table) Move(in *MoveInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Move", ErrNilInput)
	}
	if err := t.needHand("Move"); err != nil {
		return nil, err
	}
	return t.run("Move", false, func(events *[]Event) error {
		counts, err := t.counts(in.Player)
		if err != nil {
			return err
		}
		applied, err := t.game.Apply(&game.ApplyInput{Player: in.Player, Active: t.active(), Move: in.Move, Counts: counts})
		if err != nil {
			return leave("Move", err)
		}
		if err := t.carryOut(in, events); err != nil {
			return err
		}
		if applied.Waits != nil {
			return nil // the move asks: the counts follow the answer
		}
		return t.advance(in.Player, events)
	})
}

// carryOut does to the pieces what the move's MoveVerbs say.
func (t *Table) carryOut(in *MoveInput, events *[]Event) error {
	v, ok := t.verbs[in.Move]
	if !ok {
		return nil
	}
	switch v.Verb {
	case VerbRoll:
		idx := make([]int, len(in.Faces))
		for i, f := range in.Faces {
			idx[i] = f - 1
		}
		if _, err := t.board.Roll(&pieces.RollInput{Player: in.Player, From: v.From, To: v.To, Faces: idx, At: in.At}); err != nil {
			return fmt.Errorf("Move %s: %w", in.Move, err)
		}
		*events = append(*events, Event{Kind: Rolled, Seat: in.Player, Faces: slices.Clone(in.Faces)})
	case VerbReveal:
		if _, err := t.board.Reveal(&pieces.RevealInput{Player: in.Player, From: v.From[0], To: v.To, At: in.At}); err != nil {
			return fmt.Errorf("Move %s: %w", in.Move, err)
		}
	case VerbMove:
		return t.carryMove(in, v, events)
	case VerbTurn:
		index, face, err := t.TurnOf(in.Player, in.Move, in.Index, in.Face)
		if err != nil {
			return fmt.Errorf("Move %s: %w", in.Move, err)
		}
		out, err := t.board.Turn(&pieces.TurnInput{Player: in.Player, Place: v.From[0], Index: index, Face: face - 1})
		if err != nil {
			return fmt.Errorf("Move %s: %w", in.Move, err)
		}
		*events = append(*events, Event{Kind: FaceSet, Seat: in.Player, Zone: v.From[0], Index: index, From: out.From + 1, To: face})
	}
	return nil
}

// TurnOf is what a turn move would do to the player's pieces now, judged by the
// move's own rule and changing nothing: the index of the piece it turns and the
// face (counting from 1) it turns it to, or the refusal, by its reason. Pick
// any takes index; highest and lowest read the value of the face each piece
// shows (ties to the lower index) and ignore index. A face named (not 0) must
// be one of the move's Faces; with none named it is the first of them the piece
// is not already showing, and a piece showing them all is refused ErrBadFace.
// THE ONE RULE for a turn: carrying it out and judging it before anything is
// rolled or paid both read it here. It is refused pieces.ErrBadPick or
// pieces.ErrBadFace wrapped, ErrNotNow when no hand is open, and for a move that
// is not a turn.
func (t *Table) TurnOf(player core.EntityID, move string, index, face int) (int, int, error) {
	v, ok := t.verbs[move]
	if !ok || v.Verb != VerbTurn {
		return 0, 0, fmt.Errorf("%w: %q is not a turn", ErrBadRules, move)
	}
	if t.board == nil {
		return 0, 0, notNow("no hand is open")
	}
	held, err := t.board.Pieces(&pieces.PiecesInput{Player: player, Place: v.From[0]})
	if err != nil {
		return 0, 0, err
	}
	if len(held) == 0 {
		return 0, 0, fmt.Errorf("%w: no piece in %q to turn", pieces.ErrBadPick, v.From[0])
	}
	switch v.Pick {
	case PickAny:
		if index < 0 || index >= len(held) {
			return 0, 0, fmt.Errorf("%w: %d of %d pieces in %q", pieces.ErrBadPick, index, len(held), v.From[0])
		}
	default:
		index = t.pickAmong(held, v.Pick)
	}
	if face != 0 {
		sides := t.sidesOf(held[index])
		switch {
		case len(v.Faces) > 0 && !slices.Contains(v.Faces, face):
			return 0, 0, fmt.Errorf("%w: face %d is not one of the faces %v this move turns to", pieces.ErrBadFace, face, v.Faces)
		case face < 1 || face > sides:
			return 0, 0, fmt.Errorf("%w: face %d is not a face of the piece (faces 1..%d)", pieces.ErrBadFace, face, sides)
		}
		return index, face, nil
	}
	if len(v.Faces) == 0 {
		return 0, 0, fmt.Errorf("%w: this move lists no faces, so name a face to turn to", pieces.ErrBadFace)
	}
	showing := held[index].Face + 1
	for _, f := range v.Faces {
		if f != showing {
			return index, f, nil
		}
	}
	return 0, 0, fmt.Errorf("%w: the piece already shows %d, and every face this move turns to (%v) is already shown", pieces.ErrBadFace, showing, v.Faces)
}

// sidesOf is how many faces the piece's source has.
func (t *Table) sidesOf(p pieces.Piece) int {
	for _, src := range t.rules.Pieces.Sources {
		if src.ID == p.Source {
			return len(src.Faces)
		}
	}
	return 0
}

// TurnTargets is what a turn move accepts now, read from [Table.TurnOf] so that
// what is offered is exactly what it takes: the pieces it may turn (counting
// from 0: every piece for pick any, the one piece the pick chooses for highest
// and lowest) and the faces (counting from 1) it may turn them to: the move's
// own list in its order, or every face the pieces have, less any a piece
// refuses. A die may be turned to the face it already shows when that face is
// listed. Any listed piece to any listed face is accepted; nothing else is. Empty
// when no piece is there to turn; ErrNotNow when no hand is open.
func (t *Table) TurnTargets(player core.EntityID, move string) (pcs, faces []int, err error) {
	v, ok := t.verbs[move]
	if !ok || v.Verb != VerbTurn {
		return nil, nil, fmt.Errorf("%w: %q is not a turn", ErrBadRules, move)
	}
	if t.board == nil {
		return nil, nil, notNow("no hand is open")
	}
	held, err := t.board.Pieces(&pieces.PiecesInput{Player: player, Place: v.From[0]})
	if err != nil {
		return nil, nil, err
	}
	if len(held) == 0 {
		return nil, nil, nil
	}
	candidates := slices.Clone(v.Faces)
	if len(candidates) == 0 {
		most := 0
		for _, src := range t.rules.Pieces.Sources {
			most = max(most, len(src.Faces))
		}
		for f := 1; f <= most; f++ {
			candidates = append(candidates, f)
		}
	}
	var indexes []int
	if v.Pick == PickAny {
		for i := range held {
			indexes = append(indexes, i)
		}
	} else if i, _, err := t.TurnOf(player, move, 0, candidates[0]); err == nil {
		indexes = []int{i}
	}
	for _, i := range indexes {
		var ok []int
		for _, f := range candidates {
			if _, _, err := t.TurnOf(player, move, i, f); err == nil {
				ok = append(ok, f)
			}
		}
		if len(ok) == 0 {
			continue
		}
		if pcs == nil {
			faces = ok
		} else {
			faces = slices.DeleteFunc(faces, func(f int) bool { return !slices.Contains(ok, f) })
		}
		pcs = append(pcs, i)
	}
	if len(faces) == 0 {
		return nil, nil, nil
	}
	return pcs, faces, nil
}

// pickAmong is the index of the piece a pick chooses: the highest or the lowest
// value shown, ties to the lower index.
func (t *Table) pickAmong(held []pieces.Piece, pick string) int {
	index := 0
	for i, p := range held {
		a, b := t.valueOf(p), t.valueOf(held[index])
		if (pick == PickHighest && a > b) || (pick == PickLowest && a < b) {
			index = i
		}
	}
	return index
}

// PickOf is the piece a pick (highest or lowest) chooses among the player's
// pieces in the place the turn move turns from, read by the value of the face
// each shows, ties to the lower index: the one rule [Table.TurnOf] uses, for a
// caller that chooses by a pick of its own (a creature's row). Pick any is the
// mover's to choose and is refused ErrBadRules, as is a move that turns nothing.
func (t *Table) PickOf(player core.EntityID, move, pick string) (int, error) {
	v, ok := t.verbs[move]
	if !ok || v.Verb != VerbTurn {
		return 0, fmt.Errorf("%w: %q is not a turn", ErrBadRules, move)
	}
	if pick != PickHighest && pick != PickLowest {
		return 0, fmt.Errorf("%w: pick %q is not one a rule can make: %s or %s", ErrBadRules, pick, PickHighest, PickLowest)
	}
	if t.board == nil {
		return 0, notNow("no hand is open")
	}
	held, err := t.board.Pieces(&pieces.PiecesInput{Player: player, Place: v.From[0]})
	if err != nil {
		return 0, err
	}
	if len(held) == 0 {
		return 0, fmt.Errorf("%w: no piece in %q to pick", pieces.ErrBadPick, v.From[0])
	}
	return t.pickAmong(held, pick), nil
}

// FacesIn is the faces (counting from 1) of the player's own pieces in a place,
// in the order they lie: what that player sees of their own pieces there. It is
// empty for a place the player may not see (a place seen by nobody, or one that
// only counts), and ErrNotNow with no hand open. It is the one reading of "how
// many of his pieces in this place show that face".
func (t *Table) FacesIn(player core.EntityID, place string) ([]int, error) {
	if t.board == nil {
		return nil, notNow("no hand is open")
	}
	var spec *pieces.Place
	for i := range t.rules.Pieces.Places {
		if t.rules.Pieces.Places[i].ID == place {
			spec = &t.rules.Pieces.Places[i]
		}
	}
	if spec == nil {
		return nil, fmt.Errorf("%w: %q is no place of the game", ErrBadRules, place)
	}
	if spec.CountOnly || spec.Seen == pieces.SeenNobody {
		return nil, nil
	}
	held, err := t.board.Pieces(&pieces.PiecesInput{Player: player, Place: place})
	if err != nil {
		return nil, err
	}
	faces := make([]int, 0, len(held))
	for _, p := range held {
		if p.Face >= 0 {
			faces = append(faces, p.Face+1)
		}
	}
	return faces, nil
}

// SeenPlaces is the places a player may see the faces of, in the game's order:
// every place that is not count-only and not seen by nobody.
func (t *Table) SeenPlaces() []string {
	var out []string
	for _, pl := range t.rules.Pieces.Places {
		if !pl.CountOnly && pl.Seen != pieces.SeenNobody {
			out = append(out, pl.ID)
		}
	}
	return out
}

// valueOf is the value of the face a piece shows.
func (t *Table) valueOf(p pieces.Piece) int {
	for _, src := range t.rules.Pieces.Sources {
		if src.ID == p.Source && p.Face >= 0 && p.Face < len(src.Faces) {
			return src.Faces[p.Face].Value
		}
	}
	return 0
}

func (t *Table) carryMove(in *MoveInput, v MoveVerbs, events *[]Event) error {
	src, err := t.board.Pieces(&pieces.PiecesInput{Player: in.Player, Place: v.From[0]})
	if err != nil {
		return fmt.Errorf("Move %s: %w", in.Move, err)
	}
	if _, err := t.board.Move(&pieces.MoveInput{
		Player: in.Player, From: v.From[0], To: v.To, Picks: in.Picks, Rest: v.Rest, At: in.At,
	}); err != nil {
		return fmt.Errorf("Move %s: %w", in.Move, err)
	}
	if need := min(v.AtLeast, len(src)); len(in.Picks) < need {
		return fmt.Errorf("%w: Move %s: %d picked, and at least %d are needed", ErrKeepTooFew, in.Move, len(in.Picks), need)
	}
	faces := make([]int, len(in.Picks))
	for i, p := range in.Picks {
		faces[i] = src[p].Face + 1
	}
	*events = append(*events, Event{Kind: Kept, Seat: in.Player, Faces: faces})
	return nil
}

// advance hands the game the player's counts after a move. A go that ends is
// SeatDone with the player's total, and the clock passes it on.
func (t *Table) advance(player core.EntityID, events *[]Event) error {
	counts, err := t.counts(player)
	if err != nil {
		return err
	}
	out, err := t.game.Advance(&game.AdvanceInput{Player: player, Counts: counts})
	if err != nil {
		return leave("Advance", err)
	}
	t.requested = append(t.requested, out.Requested...)
	for i, m := range out.Milestones {
		if m.Kind == game.GroupResolved {
			if err := t.groupEvent(out.Milestones, i, events); err != nil {
				return err
			}
			continue
		}
		if m.Kind != game.GoEnded {
			continue
		}
		total, err := t.total(m.Player)
		if err != nil {
			return fmt.Errorf("total of %s: %w", m.Player, err)
		}
		*events = append(*events, Event{Kind: SeatDone, Seat: m.Player, Amount: total})
		if _, err := t.turn.End(&clock.EndInput{Actor: m.Player}); err != nil {
			return fmt.Errorf("the go of %s ends: %w", m.Player, err)
		}
	}
	return nil
}

// groupEvents adds an event for each group step the milestones resolved.
func (t *Table) groupEvents(ms []game.Milestone, events *[]Event) error {
	for i, m := range ms {
		if m.Kind == game.GroupResolved {
			if err := t.groupEvent(ms, i, events); err != nil {
				return err
			}
		}
	}
	return nil
}

// groupEvent adds the event for the group step resolved at ms[i]. The target is
// the one the result was read against: the score as the verb returns, less every
// change to it that the milestones after this one made. The step is met when the
// result reached it.
func (t *Table) groupEvent(ms []game.Milestone, i int, events *[]Event) error {
	m := ms[i]
	step := t.rules.stepAt(m.At)
	target, err := t.game.Score(&game.ScoreInput{Name: step.Beats})
	if err != nil {
		return leave("GroupResolved", err)
	}
	for _, later := range ms[i+1:] {
		if later.Kind == game.ScoreChanged && later.Score == step.Beats {
			target -= later.Amount
		}
	}
	met := m.Amount >= target
	*events = append(*events, Event{Kind: GroupResolved, Seat: m.Player, Amount: m.Amount, Score: m.Score, Method: m.Key, Target: target, Met: met})
	return nil
}

// AnswerInput is the input to Answer. Total is the rulebook's plain result.
type AnswerInput struct {
	Player core.EntityID
	Key    string
	Total  int
	// Edge breaks a tie between equal totals of a group step; the table never
	// reads it.
	Edge int
}

// Answer closes the open ask with the number the caller worked out, and the
// game then takes the player's counts as after any move. It returns ErrNilInput,
// ErrNotNow unless a hand is open, and game.ErrNoAsk unless that ask is open.
func (t *Table) Answer(in *AnswerInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Answer", ErrNilInput)
	}
	if err := t.needHand("Answer"); err != nil {
		return nil, err
	}
	return t.run("Answer", false, func(events *[]Event) error {
		ans, err := t.game.Answer(&game.AnswerInput{Key: in.Key, Player: in.Player, Result: in.Total, Edge: in.Edge})
		if err != nil {
			return leave("Answer", err)
		}
		t.requested = append(t.requested, ans.Requested...)
		for _, m := range ans.Milestones {
			if m.Kind == game.AskFailed { // the answer put the player out: no counts follow
				if err := t.out(Event{Kind: SeatOut, Seat: in.Player, Move: m.Move}, events); err != nil {
					return err
				}
				return t.groupEvents(ans.Milestones, events)
			}
		}
		return t.advance(in.Player, events)
	})
}

// FoldInput is the input to Fold.
type FoldInput struct {
	Player core.EntityID
}

// Fold takes a player out of the hand with the stake in the pot, and off the
// clock. When nobody is left the hand is void: HandVoided with the pot, which
// stays in the game for the next hand. It returns ErrNilInput, ErrNotNow unless
// a hand is open, and game.ErrNotInGame for a player not in.
func (t *Table) Fold(in *FoldInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Fold", ErrNilInput)
	}
	if err := t.needHand("Fold"); err != nil {
		return nil, err
	}
	return t.run("Fold", false, func(events *[]Event) error {
		folded, err := t.game.Fold(&game.FoldInput{Player: in.Player})
		if err != nil {
			return leave("Fold", err)
		}
		t.requested = append(t.requested, folded.Requested...)
		if err := t.out(Event{Kind: SeatFolded, Seat: in.Player}, events); err != nil {
			return err
		}
		return t.groupEvents(folded.Milestones, events)
	})
}

// out takes a player the game has put out off the clock, and says why with the
// event it is handed: SeatFolded for a seat that chose to, SeatOut for one whose
// move failed. Either way, when nobody is left the hand is void (HandVoided with
// the pot, which stays).
func (t *Table) out(why Event, events *[]Event) error {
	*events = append(*events, why)
	if _, err := t.turn.Remove(&clock.RemoveInput{ID: why.Seat}); err != nil {
		return fmt.Errorf("Fold: %w", err)
	}
	if waitOf(t.game).Kind == game.WaitHand {
		pot, err := t.potNow()
		if err != nil {
			return err
		}
		*events = append(*events, Event{Kind: HandVoided, Amount: pot})
		t.endHand()
	}
	return nil
}

// SettleInput is the input to Settle.
type SettleInput struct{}

// SettleOutput is the result of Settle.
type SettleOutput struct {
	Events  []Event
	Winners []core.EntityID
	Shares  []game.Share
	Carry   int
	Next    game.Wait
	// Requested is what the game's effects asked for at the settle.
	Requested []game.Requested
}

// Settle closes a hand that waits on its settle. Each player still in is
// summed over the Kept place, the game ranks the totals and splits the pot, and
// what does not divide stays in the pot for the next hand. One player left wins
// the whole pot. It returns ErrNilInput and ErrNotNow unless a hand is open and
// the game waits on the settle.
func (t *Table) Settle(in *SettleInput) (*SettleOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: Settle", ErrNilInput)
	}
	if err := t.needHand("Settle"); err != nil {
		return nil, err
	}
	var out *SettleOutput
	ran, err := t.run("Settle", false, func(events *[]Event) error {
		w := waitOf(t.game)
		if w.Kind != game.WaitSettle {
			return fmt.Errorf("%w: Settle needs the game waiting on %s, and it waits on %s: %w", ErrNotNow, game.WaitSettle, w.Kind, game.ErrNotNow)
		}
		totals := make(map[core.EntityID]int, len(w.Players))
		for _, p := range w.Players {
			n, err := t.total(p)
			if err != nil {
				return fmt.Errorf("Settle: total of %s: %w", p, err)
			}
			totals[p] = n
		}
		res, err := t.game.Settle(&game.SettleInput{Totals: totals})
		if err != nil {
			return leave("Settle", err)
		}
		t.requested = append(t.requested, res.Requested...)
		for _, s := range res.Shares {
			*events = append(*events, Event{Kind: Paid, Seat: s.Player, Amount: s.Amount})
		}
		*events = append(*events, Event{Kind: Settled})
		t.endHand()
		out = &SettleOutput{Events: *events, Winners: res.Winners, Shares: res.Shares, Carry: res.Carry, Next: res.Next}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out.Requested = ran.Requested
	return out, nil
}

// EndHandInput is the input to EndHand.
type EndHandInput struct{}

// EndHand closes the hand with no winner and no payment: the game ends its
// steps, and the board and the clock go. The whole pot stays in the game and
// joins the next hand. To return the stakes as a table does, use CallOff. It returns ErrNilInput and ErrNotNow
// unless a hand is open.
func (t *Table) EndHand(in *EndHandInput) (*Output, error) {
	if in == nil {
		return nil, fmt.Errorf("%w: EndHand", ErrNilInput)
	}
	if err := t.needHand("EndHand"); err != nil {
		return nil, err
	}
	return t.run("EndHand", false, func(*[]Event) error {
		ended, err := t.game.EndHand(&game.EndHandInput{})
		if err != nil {
			return leave("EndHand", err)
		}
		t.requested = append(t.requested, ended.Requested...)
		t.endHand()
		return nil
	})
}
