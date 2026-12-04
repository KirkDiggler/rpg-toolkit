// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestVerbsAreAtomic: every refused verb leaves the table exactly as it was (R5).
func TestVerbsAreAtomic(t *testing.T) {
	between := func(t *testing.T) *tablegame.Table { return newTable(t, ladysFavor(), ana, bo, cy) }
	// mid: ana has rolled and kept two dice and has three showing.
	mid := func(t *testing.T) *tablegame.Table {
		tbl := between(t)
		open(t, tbl, 2, ana, bo, cy)
		roll(t, tbl, ana, 3, 3, 5, 2, 6)
		keep(t, tbl, ana, 0, 1)
		roll(t, tbl, ana, 1, 4, 6)
		return tbl
	}
	// fresh: a hand is open and ana has not rolled.
	fresh := func(t *testing.T) *tablegame.Table {
		tbl := between(t)
		open(t, tbl, 2, ana, bo, cy)
		return tbl
	}
	cases := []struct {
		name  string
		setup func(*testing.T) *tablegame.Table
		call  func(*tablegame.Table) error
		want  error
	}{
		{"Sit zero", mid, func(tb *tablegame.Table) error { _, e := tb.Sit(&tablegame.SitInput{}); return e }, tablegame.ErrBadSeat},
		{"Sit duplicate", mid, func(tb *tablegame.Table) error { _, e := tb.Sit(&tablegame.SitInput{Seat: bo}); return e }, tablegame.ErrDuplicateSeat},
		{"Leave not seated", mid, func(tb *tablegame.Table) error { _, e := tb.Leave(&tablegame.LeaveInput{Seat: di}); return e }, tablegame.ErrNotSeated},
		{"OpenHand hand open", mid, func(tb *tablegame.Table) error {
			_, e := tb.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana, bo}})
			return e
		}, tablegame.ErrHandOpen},
		{"OpenHand stake", between, func(tb *tablegame.Table) error {
			_, e := tb.OpenHand(&tablegame.OpenHandInput{Stake: 0, In: []core.EntityID{ana, bo}})
			return e
		}, tablegame.ErrBadStake},
		{"OpenHand seats", between, func(tb *tablegame.Table) error {
			_, e := tb.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana}})
			return e
		}, tablegame.ErrBadSeats},
		{"OpenHand not seated", between, func(tb *tablegame.Table) error {
			_, e := tb.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana, di}})
			return e
		}, tablegame.ErrNotSeated},
		{"Roll no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1, 1, 1}})
			return e
		}, tablegame.ErrNoHand},
		{"Roll not active", fresh, func(tb *tablegame.Table) error {
			_, e := tb.Roll(&tablegame.RollInput{Seat: bo, Faces: []int{1, 1, 1, 1, 1}})
			return e
		}, tablegame.ErrNotActive},
		{"Roll must keep", mid, func(tb *tablegame.Table) error {
			_, e := tb.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1}})
			return e
		}, tablegame.ErrMustKeep},
		{"Roll bad dice", fresh, func(tb *tablegame.Table) error {
			_, e := tb.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1}})
			return e
		}, tablegame.ErrBadDice},
		{"Roll bad face", fresh, func(tb *tablegame.Table) error {
			_, e := tb.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1, 1, 9}})
			return e
		}, tablegame.ErrBadFace},
		{"Keep no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0}})
			return e
		}, tablegame.ErrNoHand},
		{"Keep not active", mid, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: bo, Picks: []int{0}})
			return e
		}, tablegame.ErrNotActive},
		{"Keep must roll", fresh, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0}})
			return e
		}, tablegame.ErrMustRoll},
		{"Keep bad pick", mid, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0, 7}})
			return e
		}, tablegame.ErrBadPick},
		{"Keep repeated pick", mid, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{1, 1}})
			return e
		}, tablegame.ErrBadPick},
		{"Keep too few", mid, func(tb *tablegame.Table) error {
			_, e := tb.Keep(&tablegame.KeepInput{Seat: ana})
			return e
		}, tablegame.ErrKeepTooFew},
		{"SetFace no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Face: 1})
			return e
		}, tablegame.ErrNoHand},
		{"SetFace not in hand", mid, func(tb *tablegame.Table) error {
			_, e := tb.SetFace(&tablegame.SetFaceInput{Seat: di, Zone: tablegame.ZoneKept, Face: 1})
			return e
		}, tablegame.ErrNotInHand},
		{"SetFace zone", mid, func(tb *tablegame.Table) error {
			_, e := tb.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: "pile", Face: 1})
			return e
		}, tablegame.ErrBadZone},
		{"SetFace index", mid, func(tb *tablegame.Table) error {
			_, e := tb.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneRolled, Index: 3, Face: 1})
			return e
		}, tablegame.ErrBadPick},
		{"SetFace face", mid, func(tb *tablegame.Table) error {
			_, e := tb.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 0, Face: 0})
			return e
		}, tablegame.ErrBadFace},
		{"Fold no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.Fold(&tablegame.FoldInput{Seat: ana})
			return e
		}, tablegame.ErrNoHand},
		{"Fold not in hand", mid, func(tb *tablegame.Table) error {
			_, e := tb.Fold(&tablegame.FoldInput{Seat: di})
			return e
		}, tablegame.ErrNotInHand},
		{"Settle no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.Settle(&tablegame.SettleInput{})
			return e
		}, tablegame.ErrNoHand},
		{"Settle not ready", mid, func(tb *tablegame.Table) error {
			_, e := tb.Settle(&tablegame.SettleInput{})
			return e
		}, tablegame.ErrHandNotReady},
		{"AddToPot no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.AddToPot(&tablegame.AddToPotInput{Amount: 1})
			return e
		}, tablegame.ErrNoHand},
		{"AddToPot amount", mid, func(tb *tablegame.Table) error {
			_, e := tb.AddToPot(&tablegame.AddToPotInput{Amount: 0})
			return e
		}, tablegame.ErrBadAmount},
		{"TakeFromPot no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.TakeFromPot(&tablegame.TakeFromPotInput{Amount: 1})
			return e
		}, tablegame.ErrNoHand},
		{"TakeFromPot more than the pot", mid, func(tb *tablegame.Table) error {
			_, e := tb.TakeFromPot(&tablegame.TakeFromPotInput{Amount: 7})
			return e
		}, tablegame.ErrBadAmount},
		{"CallOff no hand", between, func(tb *tablegame.Table) error {
			_, e := tb.CallOff(&tablegame.CallOffInput{})
			return e
		}, tablegame.ErrNoHand},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl := tc.setup(t)
			before := tbl.ToData()
			err := tc.call(tbl)
			require.ErrorIs(t, err, tc.want)
			require.Equal(t, before, tbl.ToData())
		})
	}
}
