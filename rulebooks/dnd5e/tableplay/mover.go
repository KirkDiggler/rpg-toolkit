// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// mover.go is A GUARD PLAYED FROM HIS OWN MACHINE (rpg-project#1562, ruling 21).
//
// The table referees and rolls for every seat. A Decider that is also a Mover
// is asked what a guard does at two moments of his hand, and answers with a
// MOVE: whether to watch, a turn, a keep. The table turns the words into dice:
// the host knows no dice rule, and this package knows no machine.
//
// ASKING TELLS NOBODY. An ask writes no step the table is told; the one step it
// writes, [StepMoved], is record only. A guard whose Mover gives no answer plays
// exactly as before: the Decider's way, the old watch, the old turn.

// Moment is which question a guard is asked.
type Moment string

const (
	// MomentDealt is asked once a hand, before the guard's first roll of it.
	// What he decides here is whether to watch; a keep or a turn is skipped,
	// there being nothing rolled yet.
	MomentDealt Moment = "dealt"
	// MomentRolled is asked after each roll, with the roll under the cup: "what
	// do you do now?". A turn is made and he is asked again; a keep is final for
	// this roll.
	MomentRolled Moment = "rolled"
)

// Move is what a guard does. Every part is optional; a move that says nothing
// is no move.
type Move struct {
	// Watch decides whether he watches the hand; nil decides nothing.
	Watch *bool
	// Turn is how he turns a die under the cup: [TurnWorst].
	Turn string
	// Keep is which dice he keeps.
	Keep *KeepRule
}

// KeepRule is which dice a keep names. EXACTLY ONE field is set.
type KeepRule struct {
	// Best keeps the best N dice showing (at least what the game requires).
	Best int
	// BestScores keeps every die that scores one of the best K distinct scores
	// the die can have: the way best-two (K 2) and careful (K 3) keep.
	BestScores int
	// Faces keeps every die showing one of these faces of the game's die.
	Faces []int
}

// MoveAsk is one question put to a guard's Mover.
type MoveAsk struct {
	Member string // the guard's seat
	Table  string // the table's id
	Moment Moment
	// Numbers are the numbers in the open at the table at THIS ask, by name
	// (see [MoveNumberNames]): what a guard can see. A fresh map per ask, so a
	// Mover that changes it changes nothing at the table. Nothing here is
	// another seat's unshown dice or any purse.
	Numbers map[string]int
}

// Mover answers what a guard does. It returns nil for NO ANSWER, which is not an
// error: the guard then plays as a guard without a Mover does. It must not roll
// anything the table has not handed it. An error ends the verb with that error
// wrapped and changes nothing.
//
// A Decider that implements Mover is asked for moves; the Decider is a Mover
// by being one, so no verb's input changes.
type Mover interface {
	Move(ctx context.Context, in *MoveAsk) (*Move, error)
}

// The numbers a Mover's ask is handed besides `showing.<face>`.
const (
	NumberKept        = "kept"         // dice already kept this hand
	NumberDiceLeft    = "dice_left"    // dice still to be rolled again or kept: the game's dice less those kept
	NumberTurnsLeft   = "turns_left"   // turns he may still make this hand
	NumberRoll        = "roll"         // which roll of his hand this is: 0 before the first, 1 on it
	NumberBestShowing = "best_showing" // the best score any die showing counts, 0 with none showing
	// NumberShowingPrefix is `showing.<face>`: how many dice show that face.
	NumberShowingPrefix = "showing."
)

// MoveNumberNames is every fixed number name a Mover's ask is handed, sorted;
// beside them it is handed `showing.<face>` for each face of the game's die.
func MoveNumberNames() []string {
	return []string{NumberBestShowing, NumberDiceLeft, NumberKept, NumberPot, NumberRoll, NumberStake, NumberTurnsLeft}
}

// check refuses a move the game cannot make, before any part of it is made.
func (m *Move) check(game Game) error {
	if m.Watch == nil && m.Turn == "" && m.Keep == nil {
		return fmt.Errorf("%w: it says nothing", ErrBadMove)
	}
	if m.Turn != "" && !slices.Contains(turnWords(), m.Turn) {
		return fmt.Errorf("%w: %q is not a way to turn a die: they are %v", ErrBadMove, m.Turn, turnWords())
	}
	k := m.Keep
	if k == nil {
		return nil
	}
	rules := 0
	if k.Best != 0 {
		rules++
	}
	if k.BestScores != 0 {
		rules++
	}
	if k.Faces != nil {
		rules++
	}
	switch {
	case rules != 1:
		return fmt.Errorf("%w: a keep names exactly one rule, and this names %d", ErrBadMove, rules)
	case k.Best < 0 || k.BestScores < 0:
		return fmt.Errorf("%w: a keep counts from 1", ErrBadMove)
	case k.Faces != nil && len(k.Faces) == 0:
		return fmt.Errorf("%w: a keep of faces names no face", ErrBadMove)
	}
	for _, face := range k.Faces {
		if face < 1 || face > game.Rules.Sides {
			return fmt.Errorf("%w: %d is not a face of a die with %d sides", ErrBadMove, face, game.Rules.Sides)
		}
	}

	return nil
}

// movePicks is the picks a keep makes of the faces showing: indexes into
// showing, ascending, never fewer than the game requires.
func movePicks(rules tablegame.Rules, showing []int, k *KeepRule) []int {
	switch {
	case k.Best != 0:
		return bestDicePicks(rules, showing, k.Best)
	case k.BestScores != 0:
		return keepBest(rules, showing, k.BestScores)
	default:
		return keepFacesPicks(rules, showing, k.Faces)
	}
}

// bestDicePicks keeps the n best dice showing, ties to the lower index, and
// never fewer than the game requires.
func bestDicePicks(rules tablegame.Rules, showing []int, n int) []int {
	if len(showing) == 0 {
		return nil
	}
	need := min(max(n, min(rules.KeepAtLeast, len(showing))), len(showing))
	picked := make([]bool, len(showing))
	for count := 0; count < need; count++ {
		best := -1
		for i, face := range showing {
			if picked[i] {
				continue
			}
			if best < 0 {
				best = i
				continue
			}
			a, b := rules.FaceScores[face-1], rules.FaceScores[showing[best]-1]
			if (rules.Low && a < b) || (!rules.Low && a > b) {
				best = i
			}
		}
		picked[best] = true
	}
	picks := make([]int, 0, need)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}

// moveNumbers is the numbers a guard's ask is handed: a fresh map, read now,
// from what he can see. Nothing is another seat's unshown dice.
func (w *work) moveNumbers(guard string, roll int) (map[string]int, error) {
	hand, err := w.table.Hand()
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	rules := w.data.Settings.Game.Rules
	var kept, rolled []int
	for _, hs := range hand.Seats {
		if string(hs.Seat) == guard {
			kept, rolled = hs.Kept, hs.Rolled
		}
	}
	out := map[string]int{
		NumberPot: hand.Pot, NumberStake: w.data.Settings.Stake.Copper,
		NumberKept: len(kept), NumberDiceLeft: rules.Dice - len(kept),
		NumberRoll: roll, NumberTurnsLeft: w.turnsLeft(guard),
	}
	best := 0
	for face := 1; face <= rules.Sides; face++ {
		out[NumberShowingPrefix+strconv.Itoa(face)] = 0
	}
	for i, face := range rolled {
		out[NumberShowingPrefix+strconv.Itoa(face)]++
		score := rules.FaceScores[face-1]
		if i == 0 || (rules.Low && score < best) || (!rules.Low && score > best) {
			best = score
		}
	}
	out[NumberBestShowing] = best

	return out, nil
}

// turnsLeft is how many turns a guard may still make this hand: none when the
// table allows none, the cheat's own count less those made, and with no limit
// the number of dice (a turn improves one die, so no more are worth making).
func (w *work) turnsLeft(guard string) int {
	cheat, allowed := allowedCheat(w.data.Settings)
	if !allowed {
		return 0
	}
	if cheat.UsesPerHand == 0 {
		return w.data.Settings.Game.Rules.Dice
	}

	return max(cheat.UsesPerHand-w.data.Turns[guard], 0)
}

// askMove asks the Mover and judges the answer before anything is made of it.
func (w *work) askMove(ctx context.Context, mover Mover, guard string, moment Moment, roll int) (move *Move, answered bool, err error) {
	numbers, err := w.moveNumbers(guard, roll)
	if err != nil {
		return nil, false, err
	}
	move, err = mover.Move(ctx, &MoveAsk{Member: guard, Table: w.data.Settings.ID, Moment: moment, Numbers: numbers})
	if err != nil {
		return nil, false, fmt.Errorf("tableplay: guard %s is asked what he does: %w", guard, err)
	}
	if move == nil {
		return nil, false, nil
	}
	if err := move.check(w.data.Settings.Game); err != nil {
		return nil, false, fmt.Errorf("tableplay: guard %s moves: %w", guard, err)
	}

	return move, true, nil
}

// noteMoved writes the record-only step that says what the table did with an
// answer.
func (w *work) noteMoved(guard string, moment Moment, detail []string) error {
	return w.stepFor(Step{Kind: StepMoved, Seat: guard, RecordOnly: true, Moment: string(moment), Detail: detail}, sight{})
}

// guardMovesDealt asks a guard whether to watch, once a hand before his first
// roll. It reports whether he answered. A watch he already holds is not made
// again; a keep or a turn is skipped, there being nothing rolled.
func (w *work) guardMovesDealt(ctx context.Context, mover Mover, guard string, roll int, checker Checker) (bool, error) {
	move, answered, err := w.askMove(ctx, mover, guard, MomentDealt, roll)
	if err != nil || !answered {
		return false, err
	}
	var detail []string
	switch {
	case move.Watch == nil:
	case !*move.Watch:
		detail = append(detail, "does not watch")
	default:
		if _, held := w.data.Watch[guard]; held {
			detail = append(detail, "already watching")
			break
		}
		if checker == nil {
			return false, fmt.Errorf("%w: guard %s watches, and no Checker was given", ErrNilInput, guard)
		}
		if err := w.guardWatchRoll(ctx, guard, checker); err != nil {
			return false, err
		}
		detail = append(detail, "watches")
	}
	if move.Turn != "" || move.Keep != nil {
		detail = append(detail, "skipped the turn and the keep: nothing is rolled yet")
	}

	return true, w.noteMoved(guard, MomentDealt, detail)
}

// guardMovesRolled asks a guard what he does with the roll under his cup, and
// asks again after a turn that keeps nothing, at most turnsLeft+1 times. It
// returns the keep he made, as picks of the faces after any turn, and whether
// he answered at all: a first ask with no answer returns false and changes
// nothing, so the old way plays.
//
// A turn the table cannot make (none allowed, none left, nothing to improve) is
// skipped, the reason recorded, and a keep on the same row is still made. A row
// that only turned is asked again, with fresh numbers; when the asks run out, or
// he answers nothing after the first, the default keep (best-two) is made and
// the fall back is recorded.
func (w *work) guardMovesRolled(ctx context.Context, mover Mover, guard string, roll int, checker Checker) (picks []int, answered bool, err error) {
	bound := w.turnsLeft(guard) + 1
	for ask := 1; ; ask++ {
		move, ok, err := w.askMove(ctx, mover, guard, MomentRolled, roll)
		if err != nil {
			return nil, false, err
		}
		if !ok {
			if ask == 1 {
				return nil, false, nil
			}

			return w.fallBack(guard, "no answer after a turn")
		}
		var detail []string
		if move.Watch != nil {
			detail = append(detail, "skipped the watch: it is decided before the first roll")
		}
		if move.Turn != "" {
			turned, why, err := w.turnWorst(ctx, guard, checker, "makes a move that turns")
			if err != nil {
				return nil, false, err
			}
			if turned {
				detail = append(detail, "turned his "+move.Turn+" die")
			} else {
				detail = append(detail, "skipped the turn: "+why)
			}
		}
		if move.Keep != nil {
			faces, err := w.rolledFaces(guard)
			if err != nil {
				return nil, false, err
			}
			detail = append(detail, "kept")
			if err := w.noteMoved(guard, MomentRolled, detail); err != nil {
				return nil, false, err
			}

			return movePicks(w.data.Settings.Game.Rules, faces, move.Keep), true, nil
		}
		if err := w.noteMoved(guard, MomentRolled, detail); err != nil {
			return nil, false, err
		}
		if ask >= bound {
			return w.fallBack(guard, "he only turned, and the asks ran out")
		}
	}
}

// fallBack keeps the default way and records that it did.
func (w *work) fallBack(guard, why string) ([]int, bool, error) {
	faces, err := w.rolledFaces(guard)
	if err != nil {
		return nil, false, err
	}
	if err := w.noteMoved(guard, MomentRolled, []string{"fell back to keeping the best two: " + why}); err != nil {
		return nil, false, err
	}

	return guardPicks(w.data.Settings.Game.Rules, faces), true, nil
}

// rolledFaces is the faces a guard has rolled and not kept, as they are now.
func (w *work) rolledFaces(guard string) ([]int, error) {
	hand, err := w.table.Hand()
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	for _, hs := range hand.Seats {
		if string(hs.Seat) == guard {
			return slices.Clone(hs.Rolled), nil
		}
	}

	return nil, nil
}
