// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// openedAt returns a three-seat table with a hand open at the stake, ana's
// button, and an optional carry from an earlier hand.
func openedAt(t *testing.T, stake, carry int) *tablegame.Table {
	t.Helper()
	tbl, err := tablegame.LoadTable(tablegame.TableData{
		Seats: []core.EntityID{ana, bo, cy}, Button: ana, Carry: carry,
	}, ladysFavor())
	require.NoError(t, err)
	open(t, tbl, stake, ana, bo, cy)
	return tbl
}

func addToPot(t *testing.T, tbl *tablegame.Table, amount int) *tablegame.AddToPotOutput {
	t.Helper()
	out, err := tbl.AddToPot(&tablegame.AddToPotInput{Amount: amount})
	require.NoError(t, err)
	return out
}

func takeFromPot(t *testing.T, tbl *tablegame.Table, amount int) *tablegame.TakeFromPotOutput {
	t.Helper()
	out, err := tbl.TakeFromPot(&tablegame.TakeFromPotInput{Amount: amount})
	require.NoError(t, err)
	return out
}

func callOff(t *testing.T, tbl *tablegame.Table) *tablegame.CallOffOutput {
	t.Helper()
	out, err := tbl.CallOff(&tablegame.CallOffInput{})
	require.NoError(t, err)
	return out
}

func potOf(t *testing.T, tbl *tablegame.Table) int {
	t.Helper()
	h, err := tbl.Hand()
	require.NoError(t, err)
	return h.Pot
}

func carryOf(t *testing.T, tbl *tablegame.Table) int {
	t.Helper()
	c, err := tbl.Carry()
	require.NoError(t, err)
	return c
}

func returned(out *tablegame.CallOffOutput) int {
	sum := 0
	for _, r := range out.Returns {
		sum += r.Amount
	}
	return sum
}

func TestAddToPot(t *testing.T) {
	t.Run("adds to the pot and says so", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		out := addToPot(t, tbl, 5)
		require.Equal(t, 11, out.Pot)
		require.Equal(t, 11, potOf(t, tbl))
		require.Equal(t, []ms{{Kind: tablegame.PotAdded, Amount: 5}}, out.Milestones)
	})
	t.Run("does not add between hands", func(t *testing.T) {
		tbl := newTable(t, ladysFavor(), ana, bo)
		_, err := tbl.AddToPot(&tablegame.AddToPotInput{Amount: 1})
		require.ErrorIs(t, err, tablegame.ErrNoHand)
		require.Equal(t, 0, carryOf(t, tbl))
	})
	t.Run("does not add less than one", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		addToPot(t, tbl, 1) // one is allowed
		for _, a := range []int{0, -3} {
			before := tbl.ToData()
			_, err := tbl.AddToPot(&tablegame.AddToPotInput{Amount: a})
			require.ErrorIs(t, err, tablegame.ErrBadAmount)
			require.Equal(t, before, tbl.ToData())
		}
	})
}

func TestTakeFromPot(t *testing.T) {
	t.Run("takes from the pot and says so", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		out := takeFromPot(t, tbl, 4)
		require.Equal(t, 2, out.Pot)
		require.Equal(t, 2, potOf(t, tbl))
		require.Equal(t, []ms{{Kind: tablegame.PotTaken, Amount: 4}}, out.Milestones)
	})
	t.Run("can take the whole pot", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		require.Equal(t, 0, takeFromPot(t, tbl, 6).Pot)
	})
	t.Run("does not take more than the pot holds", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		before := tbl.ToData()
		_, err := tbl.TakeFromPot(&tablegame.TakeFromPotInput{Amount: 7})
		require.ErrorIs(t, err, tablegame.ErrBadAmount)
		require.Equal(t, before, tbl.ToData())
	})
	t.Run("does not take less than one", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		takeFromPot(t, tbl, 1) // one is allowed
		before := tbl.ToData()
		for _, a := range []int{0, -1} {
			_, err := tbl.TakeFromPot(&tablegame.TakeFromPotInput{Amount: a})
			require.ErrorIs(t, err, tablegame.ErrBadAmount)
		}
		require.Equal(t, before, tbl.ToData())
	})
	t.Run("does not take between hands", func(t *testing.T) {
		tbl := newTable(t, ladysFavor(), ana, bo)
		_, err := tbl.TakeFromPot(&tablegame.TakeFromPotInput{Amount: 1})
		require.ErrorIs(t, err, tablegame.ErrNoHand)
	})
	t.Run("a pot below the stake saves and loads", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		takeFromPot(t, tbl, 5)
		raw, err := json.Marshal(tbl.ToData())
		require.NoError(t, err)
		var d tablegame.TableData
		require.NoError(t, json.Unmarshal(raw, &d))
		loaded, err := tablegame.LoadTable(d, ladysFavor())
		require.NoError(t, err)
		require.Equal(t, tbl.ToData(), loaded.ToData())
	})
}

func TestCallOff(t *testing.T) {
	t.Run("returns each stake from an untouched pot and closes the hand", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		out := callOff(t, tbl)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 2}, {Seat: bo, Amount: 2}, {Seat: cy, Amount: 2}}, out.Returns)
		require.Equal(t, 0, out.Carry)
		_, err := tbl.Hand()
		require.ErrorIs(t, err, tablegame.ErrNoHand)
		require.Equal(t, 0, carryOf(t, tbl))
	})
	t.Run("keeps an earlier carry as the carry", func(t *testing.T) {
		tbl := openedAt(t, 2, 5)
		out := callOff(t, tbl)
		require.Equal(t, 6, returned(out))
		require.Equal(t, 5, out.Carry)
		require.Equal(t, 5, carryOf(t, tbl))
	})
	t.Run("after a take every seat gets less, equally", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		takeFromPot(t, tbl, 4) // pot 2, three seats: 0 each, 2 carried
		out := callOff(t, tbl)
		require.Equal(t, 0, returned(out))
		require.Equal(t, 2, out.Carry)

		tbl = openedAt(t, 4, 0)
		takeFromPot(t, tbl, 5) // pot 7, three seats: 2 each, 1 carried
		out = callOff(t, tbl)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 2}, {Seat: bo, Amount: 2}, {Seat: cy, Amount: 2}}, out.Returns)
		require.Equal(t, 1, out.Carry)
	})
	t.Run("after an add each seat is still returned only its stake", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		addToPot(t, tbl, 4)
		out := callOff(t, tbl)
		require.Equal(t, 6, returned(out))
		require.Equal(t, 4, out.Carry)
	})
	t.Run("returns a folded seat its stake too", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		_, err := tbl.Fold(&tablegame.FoldInput{Seat: bo})
		require.NoError(t, err)
		out := callOff(t, tbl)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 2}, {Seat: bo, Amount: 2}, {Seat: cy, Amount: 2}}, out.Returns)
	})
	t.Run("returns a seat that folded and then left the table", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		_, err := tbl.Leave(&tablegame.LeaveInput{Seat: bo})
		require.NoError(t, err)
		out := callOff(t, tbl)
		require.Equal(t, 3, len(out.Returns))
		require.Equal(t, bo, out.Returns[1].Seat)
	})
	t.Run("moves the button as a settle does, after the called-off milestone", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		out := callOff(t, tbl)
		require.Equal(t, []ms{{Kind: tablegame.HandCalledOff, Amount: 6}, {Kind: tablegame.ButtonMoved, Seat: bo}}, out.Milestones)
		require.Equal(t, bo, mustButton(t, tbl))
	})
	t.Run("does not call off between hands", func(t *testing.T) {
		tbl := newTable(t, ladysFavor(), ana, bo)
		before := tbl.ToData()
		_, err := tbl.CallOff(&tablegame.CallOffInput{})
		require.ErrorIs(t, err, tablegame.ErrNoHand)
		require.Equal(t, before, tbl.ToData())
	})
	t.Run("the next hand opens on the carry", func(t *testing.T) {
		tbl := openedAt(t, 2, 5)
		callOff(t, tbl)
		require.Equal(t, 11, open(t, tbl, 2, ana, bo, cy).Pot)
	})
}

// TestPotVerbsConserveCoins: across every mix of add, take and call off,
// what was in the pot equals what was returned plus the carry (R6).
func TestPotVerbsConserveCoins(t *testing.T) {
	cases := []struct {
		name  string
		carry int
		steps func(*testing.T, *tablegame.Table)
	}{
		{"untouched", 0, func(*testing.T, *tablegame.Table) {}},
		{"with a carry", 3, func(*testing.T, *tablegame.Table) {}},
		{"added", 0, func(t *testing.T, tb *tablegame.Table) { addToPot(t, tb, 7) }},
		{"taken", 2, func(t *testing.T, tb *tablegame.Table) { takeFromPot(t, tb, 5) }},
		{"taken to nothing", 0, func(t *testing.T, tb *tablegame.Table) { takeFromPot(t, tb, 6) }},
		{"added then taken", 1, func(t *testing.T, tb *tablegame.Table) { addToPot(t, tb, 9); takeFromPot(t, tb, 4) }},
		{"a seat folded", 1, func(t *testing.T, tb *tablegame.Table) {
			_, err := tb.Fold(&tablegame.FoldInput{Seat: cy})
			require.NoError(t, err)
			takeFromPot(t, tb, 2)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl := openedAt(t, 2, tc.carry)
			tc.steps(t, tbl)
			pot := potOf(t, tbl)
			out := callOff(t, tbl)
			require.Equal(t, pot, returned(out)+out.Carry)
			// The carry is derived as pot minus returned, so the sum alone
			// cannot fail; no share and no carry may be negative.
			require.GreaterOrEqual(t, out.Carry, 0)
			for _, r := range out.Returns {
				require.GreaterOrEqual(t, r.Amount, 0)
			}
			require.Equal(t, out.Carry, carryOf(t, tbl))
		})
	}
	t.Run("coins in minus coins out equals returns plus carry", func(t *testing.T) {
		tbl := openedAt(t, 2, 1) // 7 in
		addToPot(t, tbl, 4)      // +4
		takeFromPot(t, tbl, 3)   // -3 out
		out := callOff(t, tbl)
		require.Equal(t, 7+4-3, returned(out)+out.Carry)
	})
}

func TestDealtSurvivesASaveAndFold(t *testing.T) {
	t.Run("a hand records every seat dealt in", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		_, err := tbl.Fold(&tablegame.FoldInput{Seat: bo})
		require.NoError(t, err)
		d := tbl.ToData()
		require.Equal(t, []core.EntityID{ana, bo, cy}, d.Hand.Dealt)
		require.Len(t, d.Hand.Seats, 2)
	})
	t.Run("an old saved hand loads with Dealt from its seats", func(t *testing.T) {
		tbl := openedAt(t, 2, 0)
		d := tbl.ToData()
		d.Hand.Dealt = nil
		loaded, err := tablegame.LoadTable(d, ladysFavor())
		require.NoError(t, err)
		require.Equal(t, []core.EntityID{ana, bo, cy}, loaded.ToData().Hand.Dealt)
	})
	t.Run("Dealt does not alias the caller's data", func(t *testing.T) {
		d := openedAt(t, 2, 0).ToData()
		loaded, err := tablegame.LoadTable(d, ladysFavor())
		require.NoError(t, err)
		d.Hand.Dealt[0] = di
		require.Equal(t, ana, loaded.ToData().Hand.Dealt[0])
	})
}
