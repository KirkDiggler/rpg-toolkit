// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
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
func (w *work) finish(ctx context.Context, roller Roller, decider Decider, checker Checker) error {
	if err := w.playOn(ctx, roller, deciderOr(decider), checker); err != nil {
		return err
	}
	return w.settleIfReady()
}

// playOn rolls and keeps for the active seat while the hand is open, not
// ready, and the active seat is a guard's. Before each roll the decider names
// the way the guard keeps; a name no way answers to ends the verb before the
// roll (ErrUnknownWay). A roller or decider error ends it.
func (w *work) playOn(ctx context.Context, roller Roller, decider Decider, checker Checker) error {
	rules := w.data.Settings.Game.Rules
	// A DECIDER THAT IS ALSO A MOVER is asked what the guard does (mover.go);
	// one that is not, or one with no answer, plays as it always has.
	mover, _ := decider.(Mover)
	// A GUARD'S WHOLE TURN IS ONE RUN OF THIS LOOP, so which roll of his hand a
	// Mover's ask is on is counted here, and saved nowhere.
	rollNo := 0
	for {
		hand, err := w.table.Hand()
		if errors.Is(err, tablegame.ErrNoHand) {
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
		way, err := decider.Way(ctx, &WayAsk{
			Member: active, Table: w.data.Settings.ID, Decision: decisionKeep,
			// A FRESH MAP at every ask, read now: a pot that grew since the last
			// ask is seen grown.
			Numbers: map[string]int{NumberPot: hand.Pot, NumberStake: w.data.Settings.Stake.Copper},
		})
		if err != nil {
			return fmt.Errorf("tableplay: guard %s chooses a way: %w", active, err)
		}
		if !w.data.Settings.Game.knowsWay(way) {
			return fmt.Errorf("%w: %q for guard %s", ErrUnknownWay, way, active)
		}
		// WATCHING IS DECIDED ONCE PER HAND, before the guard's first roll of it
		// (a guard keeps at least one die from every roll, so none kept is the
		// first roll); keeping is decided before each roll. A guard who watches
		// does it through the same seam a player's Watch uses.
		if kept == 0 {
			rollNo = 0 // a guard keeps at least one die from every roll: none kept is his first
			moved := false
			if mover != nil {
				var err error
				if moved, err = w.guardMovesDealt(ctx, mover, active, rollNo, checker); err != nil {
					return err
				}
			}
			if !moved {
				if err := w.guardWatches(ctx, active, way, hand.Pot, checker); err != nil {
					return err
				}
			}
		}
		faces, err := roller.RollN(ctx, rules.Dice-kept, rules.Sides)
		if err != nil {
			return fmt.Errorf("tableplay: guard %s rolls: %w", active, err)
		}
		rolled, err := w.table.Roll(&tablegame.RollInput{Seat: hand.Active, Faces: faces})
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		// EVERY GUARD ROLL GOES UNDER THE CUP, as a player's does, whether or
		// not his way would turn it: rolled (told to him alone, so in effect the
		// record), cupped (told to the table), then shown (told to the table). If
		// the cup appeared only for a way that can turn, the step count would
		// tell the table which guards may cheat (rpg-project#1562, ruling 18).
		// No beat and no wall clock: a guard decides at once.
		if err := w.guardRollsUnderTheCup(rolled.Milestones, active); err != nil {
			return err
		}
		var movePicked []int
		moved := false
		if mover != nil {
			var err error
			if movePicked, moved, err = w.guardMovesRolled(ctx, mover, active, rollNo+1, checker); err != nil {
				return err
			}
		}
		if !moved {
			if err := w.guardTurns(ctx, active, way, checker); err != nil {
				return err
			}
		}
		rollNo++
		if err := w.guardShows(active); err != nil {
			return err
		}
		// WHAT HE KEEPS IS KEPT FROM THE FACES AS THEY ARE NOW, a turned die
		// included.
		if hand, herr := w.table.Hand(); herr == nil {
			for _, hs := range hand.Seats {
				if string(hs.Seat) == active {
					faces = slices.Clone(hs.Rolled)
				}
			}
		}
		picks := movePicked
		if !moved {
			var err error
			if picks, err = w.data.Settings.Game.picksFor(way, faces); err != nil {
				return fmt.Errorf("tableplay: guard %s keeps: %w", active, err)
			}
		}
		keep, err := w.table.Keep(&tablegame.KeepInput{Seat: hand.Active, Picks: picks})
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		if err := w.record(keep.Milestones, "", keep); err != nil {
			return err
		}
	}
}

// settleIfReady settles a ready hand: a player's payout becomes a wallet
// change, a guard's goes into its purse, and the hand is counted.
func (w *work) settleIfReady() error {
	hand, err := w.table.Hand()
	if errors.Is(err, tablegame.ErrNoHand) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if !hand.Ready {
		return nil
	}
	settled, err := w.table.Settle(&tablegame.SettleInput{})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	for _, p := range settled.Payouts {
		member := string(p.Seat)
		if isGuard(w.data.Settings, member) {
			w.data.Purses[member] += p.Amount
		} else {
			w.wallets = append(w.wallets, WalletChange{Member: member, Delta: p.Amount})
		}
	}
	w.data.Hands++
	result := HandResult{Hand: w.data.Hands, Pot: hand.Pot, Carry: settled.Carry}
	for _, r := range settled.Results {
		result.Seats = append(result.Seats, ResultSeat{
			Member: string(r.Seat), Kept: slices.Clone(r.Kept), Done: r.Done, Total: r.Total,
		})
	}
	for _, winner := range settled.Winners {
		result.Winners = append(result.Winners, string(winner))
	}
	for _, p := range settled.Payouts {
		result.Paid = append(result.Paid, Payment{Member: string(p.Seat), Amount: p.Amount})
	}
	w.data.Results = keepResult(w.data.Results, result)
	return w.record(settled.Milestones, "", nil)
}

// guardRollsUnderTheCup records a guard's roll as a player's goes under the
// cup: the faces told to him alone, a cupped step told to every other seat.
// The cup is the table's own for the moment only: [work.guardShows] lifts it
// inside the same move, so no saved sitting ever holds a guard's cup.
func (w *work) guardRollsUnderTheCup(milestones []tablegame.Milestone, guard string) error {
	w.data.Cup = &Cup{Seat: guard}
	w.cupper = guard
	err := w.record(milestones, "", nil)
	w.cupper = ""

	return err
}

// guardShows brings a guard's roll up in front of the whole table: one public
// shown step carrying the faces as they are now, never slow.
func (w *work) guardShows(guard string) error {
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
