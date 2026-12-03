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

// guardPicks is how a guard keeps: of the faces showing, keep every face that
// scores the best or the second-best distinct score any face of the die can
// have; when there is none, keep the single best-scoring face showing; then,
// while fewer than min(KeepAtLeast, faces showing) are kept, add the
// best-scoring face not yet kept. Best is lowest when Rules.Low, else highest;
// ties go to the lower index. The picks are indexes into showing, ascending.
func guardPicks(rules tablegame.Rules, showing []int) []int {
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
	top := distinct[:min(2, len(distinct))]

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
func (w *work) finish(ctx context.Context, roller Roller) error {
	if err := w.playOn(ctx, roller); err != nil {
		return err
	}
	return w.settleIfReady()
}

// playOn rolls and keeps for the active seat while the hand is open, not
// ready, and the active seat is a guard's. A roller error ends it.
func (w *work) playOn(ctx context.Context, roller Roller) error {
	rules := w.data.Settings.Game.Rules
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
		faces, err := roller.RollN(ctx, rules.Dice-kept, rules.Sides)
		if err != nil {
			return fmt.Errorf("tableplay: guard %s rolls: %w", active, err)
		}
		rolled, err := w.table.Roll(&tablegame.RollInput{Seat: hand.Active, Faces: faces})
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		if err := w.record(rolled.Milestones, "", nil); err != nil {
			return err
		}
		keep, err := w.table.Keep(&tablegame.KeepInput{Seat: hand.Active, Picks: guardPicks(rules, faces)})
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
