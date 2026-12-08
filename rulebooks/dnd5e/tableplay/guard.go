// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// guardPicks is how a guard keeps by default, the way named best-two: of the
// faces showing, keep every face that scores the best or the second-best
// distinct score any face of the die can have; when there is none, keep the
// single best-scoring face showing; then, while fewer than min(KeepAtLeast,
// faces showing) are kept, add the best-scoring face not yet kept. Best is
// lowest when Rules.Low, else highest; ties go to the lower index. The picks are
// indexes into showing, ascending.
func guardPicks(rules tablegame.Rules, showing []int) []int {
	return keepBest(rules, showing, 2)
}

// keepBest keeps every face that scores one of the best n distinct scores any
// face of the die can have; when there is none, the single best-scoring face
// showing; then tops up with the best-scoring face not yet kept until
// min(KeepAtLeast, faces showing) are kept. Ties go to the lower index; the
// picks are indexes into showing, ascending.
func keepBest(rules tablegame.Rules, showing []int, n int) []int {
	if len(showing) == 0 {
		return nil
	}
	score := func(face int) int { return rules.FaceScores[face-1] }
	better := func(a, b int) bool {
		if rules.Low {
			return a < b
		}
		return a > b
	}

	distinct := slices.Clone(rules.FaceScores)
	sort.Ints(distinct)
	distinct = slices.Compact(distinct)
	if !rules.Low {
		slices.Reverse(distinct)
	}
	top := distinct[:min(n, len(distinct))]

	picked := make([]bool, len(showing))
	count := 0
	for i, face := range showing {
		if slices.Contains(top, score(face)) {
			picked[i] = true
			count++
		}
	}

	// bestUnpicked is the best-scoring index not yet picked, lowest on a tie.
	bestUnpicked := func() int {
		best := -1
		for i, face := range showing {
			if picked[i] {
				continue
			}
			if best < 0 || better(score(face), score(showing[best])) {
				best = i
			}
		}
		return best
	}
	if count == 0 {
		picked[bestUnpicked()] = true
		count++
	}
	for count < min(rules.KeepAtLeast, len(showing)) {
		picked[bestUnpicked()] = true
		count++
	}

	picks := make([]int, 0, count)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}
	return picks
}

// finish plays the guards on while a guard is the active seat, then settles
// the hand when it is ready. Every verb that can pass the turn calls it.
func (w *work) finish(ctx context.Context, roller Roller, checker Checker) error {
	if err := w.playOn(ctx, roller, checker); err != nil {
		return err
	}
	return w.settleIfReady()
}

// playOn rolls and keeps for the active seat while the hand is open, not
// ready, and the active seat is a guard's. Before his first roll of a hand the
// guard is told he is dealt in ([MomentDealt]) and may answer that he
// watches; after each roll goes under his cup he is told it ([MomentRolled])
// and his answer, if any, drives a turn and a keep; no answer keeps the best
// two, turns nothing and watches nothing. A roller or teller error ends the
// verb; an answer the table cannot carry out ends it with [ErrBadAnswer].
//
// THE ORDER OF DRAWS: roll, then each ask (see teller.go).
func (w *work) playOn(ctx context.Context, roller Roller, checker Checker) error {
	rules := w.data.Settings.Game.Rules
	// A GUARD'S WHOLE TURN IS ONE RUN OF THIS LOOP, so which roll of his hand
	// a telling is on is counted here, and saved nowhere.
	rollNo := 0
	defer func() { w.rolling = "" }()
	for {
		hand, err := w.table.Hand()
		if errors.Is(err, handplay.ErrNotNow) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		active := string(hand.Active)
		if hand.Ready || !isGuard(w.data.Settings, active) {
			return nil
		}
		kept := 0
		for _, hs := range hand.Seats {
			if hs.Seat == hand.Active {
				kept = len(hs.Kept)
			}
		}
		// WATCHING IS DECIDED ONCE PER HAND, before the guard's first roll of
		// it (a guard keeps at least one die from every roll, so none kept is
		// the first roll). A guard who watches does it through the same seam a
		// player's Watch uses.
		if kept == 0 {
			rollNo = 0
			w.rolling, w.rollNo = active, 0
			cannot, err := w.guardDealt(ctx, active, checker)
			if err != nil {
				return err
			}
			if cannot {
				if err := w.foldGuard(active); err != nil {
					return err
				}
				continue
			}
		}
		// THE TURN PASSES TO HIM before every roll he makes, as a player is
		// told it. A creature that cannot act folds, and nothing is rolled.
		_, cannot, err := w.tell(ctx, active, MomentTurn, "", false)
		if err != nil {
			return err
		}
		if cannot {
			if err := w.foldGuard(active); err != nil {
				return err
			}
			continue
		}
		faces, err := roller.RollN(ctx, rules.Dice-kept, rules.Sides)
		if err != nil {
			return fmt.Errorf("tableplay: guard %s rolls: %w", active, err)
		}
		rolled, err := w.move(&handplay.MoveInput{Player: hand.Active, Move: moveRoll, Faces: faces, At: engineAt(time.Time{})})
		if err != nil {
			return err
		}
		// EVERY GUARD ROLL GOES UNDER THE CUP, as a player's does, whether or
		// not his answer would turn it: rolled (told to him alone, so in
		// effect the record), cupped (told to the table), then shown (told to
		// the table). If the cup appeared only for an answer that turns, the
		// step count would tell the table which guards may cheat
		// (rpg-project#1562, ruling 18). No beat and no wall clock: a guard
		// decides at once.
		if err := w.guardRollsUnderTheCup(rolled.Events, active); err != nil {
			return err
		}
		rollNo++
		w.rolling, w.rollNo = active, rollNo
		rule, answered, err := w.guardRolled(ctx, active, checker)
		if err != nil {
			return err
		}
		if err := w.guardShows(active); err != nil {
			return err
		}
		// WHAT HE KEEPS IS KEPT FROM THE FACES AS THEY ARE NOW, a turned die
		// included.
		faces, err = w.rolledFaces(active)
		if err != nil {
			return err
		}
		picks := guardPicks(rules, faces)
		if answered {
			picks = keepPicks(rules, faces, &rule)
		}
		keep, err := w.move(&handplay.MoveInput{Player: hand.Active, Move: moveKeep, Picks: picks, At: engineAt(time.Time{})})
		if err != nil {
			return err
		}
		if err := w.record(keep.Events, ""); err != nil {
			return err
		}
	}
}

// foldGuard folds a guard's seat for the hand through the path FoldSeat uses:
// his cup cleared, the leaf's fold recorded and told as any fold is. Nothing is
// rolled for him, the turn passes, and his stake stays in the pot.
func (w *work) foldGuard(guard string) error {
	if w.data.Cup != nil && w.data.Cup.Seat == guard {
		w.data.Cup = nil
	}
	folded, err := w.fold(guard)
	if err != nil {
		return err
	}

	return w.record(folded, "")
}

// settleIfReady settles a ready hand: a player's payout becomes a wallet
// change, a guard's goes into its purse, and the hand is counted.
func (w *work) settleIfReady() error {
	hand, err := w.table.Hand()
	if errors.Is(err, handplay.ErrNotNow) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if !hand.Ready {
		return nil
	}
	settled, err := w.table.Settle(&handplay.SettleInput{})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	for _, p := range settled.Shares {
		member := string(p.Player)
		if isGuard(w.data.Settings, member) {
			w.data.Purses[member] += p.Amount
		} else {
			w.wallets = append(w.wallets, WalletChange{Member: member, Delta: p.Amount})
		}
	}
	w.data.Hands++
	result := HandResult{Hand: w.data.Hands, Pot: hand.Pot, Carry: settled.Carry}
	for _, r := range hand.Seats {
		result.Seats = append(result.Seats, ResultSeat{
			Member: string(r.Seat), Kept: slices.Clone(r.Kept), Done: r.Done, Total: r.Total,
		})
	}
	for _, winner := range settled.Winners {
		result.Winners = append(result.Winners, string(winner))
	}
	for _, p := range settled.Shares {
		result.Paid = append(result.Paid, Payment{Member: string(p.Player), Amount: p.Amount})
	}
	w.data.Results = keepResult(w.data.Results, result)
	return w.record(append(settled.Events, w.passButton()), "")
}

// guardRollsUnderTheCup records a guard's roll as a player's goes under the
// cup: the faces told to him alone, a cupped step told to every other seat.
// The cup is the table's own for the moment only: [work.guardShows] lifts it
// inside the same move, so no saved sitting ever holds a guard's cup.
func (w *work) guardRollsUnderTheCup(events []handplay.Event, guard string) error {
	w.data.Cup = &Cup{Seat: guard}
	w.cupper = guard
	err := w.record(events, "")
	w.cupper = ""

	return err
}

// guardShows brings a guard's roll up in front of the whole table: one public
// shown step carrying the faces as they are now, never slow.
func (w *work) guardShows(guard string) error {
	if _, err := w.move(&handplay.MoveInput{Player: core.EntityID(guard), Move: moveShow, At: engineAt(time.Time{})}); err != nil {
		return err
	}
	hand, err := w.table.Hand()
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	var faces []int
	for _, hs := range hand.Seats {
		if string(hs.Seat) == guard {
			faces = slices.Clone(hs.Rolled)
		}
	}
	w.data.Cup = nil
	view, err := buildView(w.data, w.table, sight{})
	if err != nil {
		return err
	}
	w.steps = append(w.steps, Step{Kind: StepShown, Seat: guard, Faces: faces, View: view})

	return nil
}
