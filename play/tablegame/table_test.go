// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

const (
	ana core.EntityID = "ana"
	bo  core.EntityID = "bo"
	cy  core.EntityID = "cy"
	di  core.EntityID = "di"
)

func newTable(t *testing.T, rules tablegame.Rules, seats ...core.EntityID) *tablegame.Table {
	t.Helper()
	tbl, err := tablegame.New(&tablegame.NewInput{Rules: rules})
	require.NoError(t, err)
	for _, s := range seats {
		_, err := tbl.Sit(&tablegame.SitInput{Seat: s})
		require.NoError(t, err)
	}
	return tbl
}

func mustSeats(t *testing.T, tbl *tablegame.Table) []core.EntityID {
	t.Helper()
	s, err := tbl.Seats()
	require.NoError(t, err)
	return s
}

func mustButton(t *testing.T, tbl *tablegame.Table) core.EntityID {
	t.Helper()
	b, err := tbl.Button()
	require.NoError(t, err)
	return b
}

func TestSit(t *testing.T) {
	tbl := newTable(t, ladysFavor())
	seats, err := tbl.Seats()
	require.NoError(t, err)
	require.NotNil(t, seats)
	require.Empty(t, seats)
	_, err = tbl.Button()
	require.ErrorIs(t, err, tablegame.ErrNoSeats)

	out, err := tbl.Sit(&tablegame.SitInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []tablegame.Milestone{
		{Kind: tablegame.SeatTaken, Seat: ana},
		{Kind: tablegame.ButtonMoved, Seat: ana},
	}, out.Milestones)
	require.Equal(t, ana, mustButton(t, tbl))

	out, err = tbl.Sit(&tablegame.SitInput{Seat: bo})
	require.NoError(t, err)
	require.Equal(t, []tablegame.Milestone{{Kind: tablegame.SeatTaken, Seat: bo}}, out.Milestones)
	require.Equal(t, []core.EntityID{ana, bo}, mustSeats(t, tbl))
	require.Equal(t, ana, mustButton(t, tbl))

	_, err = tbl.Sit(&tablegame.SitInput{Seat: ana})
	require.ErrorIs(t, err, tablegame.ErrDuplicateSeat)
	_, err = tbl.Sit(&tablegame.SitInput{Seat: ""})
	require.ErrorIs(t, err, tablegame.ErrBadSeat)
	require.Equal(t, []core.EntityID{ana, bo}, mustSeats(t, tbl))
}

func TestSitDuringHand(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo)
	_, err := tbl.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	_, err = tbl.Sit(&tablegame.SitInput{Seat: cy})
	require.NoError(t, err)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Len(t, h.Seats, 2)
	for _, s := range h.Seats {
		require.NotEqual(t, cy, s.Seat)
	}
	_, err = tbl.Fold(&tablegame.FoldInput{Seat: cy})
	require.ErrorIs(t, err, tablegame.ErrNotInHand)
}

func TestLeave(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	_, err := tbl.Leave(&tablegame.LeaveInput{Seat: di})
	require.ErrorIs(t, err, tablegame.ErrNotSeated)

	out, err := tbl.Leave(&tablegame.LeaveInput{Seat: bo})
	require.NoError(t, err)
	require.Equal(t, []tablegame.Milestone{{Kind: tablegame.SeatLeft, Seat: bo}}, out.Milestones)
	require.Equal(t, []core.EntityID{ana, cy}, mustSeats(t, tbl))
	require.Equal(t, ana, mustButton(t, tbl))
}

func TestButton(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	out, err := tbl.Leave(&tablegame.LeaveInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []tablegame.Milestone{
		{Kind: tablegame.SeatLeft, Seat: ana},
		{Kind: tablegame.ButtonMoved, Seat: bo},
	}, out.Milestones)
	require.Equal(t, bo, mustButton(t, tbl))

	// the button passes to the next seat in table order, wrapping
	_, err = tbl.Leave(&tablegame.LeaveInput{Seat: cy})
	require.NoError(t, err)
	require.Equal(t, bo, mustButton(t, tbl))
	tbl = newTable(t, ladysFavor(), ana, bo, cy)
	_, err = tbl.Settle(&tablegame.SettleInput{})
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	_, err = tbl.Leave(&tablegame.LeaveInput{Seat: ana})
	require.NoError(t, err)
	_, err = tbl.Leave(&tablegame.LeaveInput{Seat: bo})
	require.NoError(t, err)
	_, err = tbl.Leave(&tablegame.LeaveInput{Seat: cy})
	require.NoError(t, err)
	_, err = tbl.Button()
	require.ErrorIs(t, err, tablegame.ErrNoSeats)
	require.Empty(t, mustSeats(t, tbl))

	// settling walks the button around the order and wraps
	tbl = newTable(t, ladysFavor(), ana, bo, cy)
	for _, want := range []core.EntityID{bo, cy, ana} {
		_, err = tbl.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana, bo}})
		require.NoError(t, err)
		h, err := tbl.Hand()
		require.NoError(t, err)
		_, err = tbl.Fold(&tablegame.FoldInput{Seat: h.Seats[1].Seat})
		require.NoError(t, err)
		_, err = tbl.Settle(&tablegame.SettleInput{})
		require.NoError(t, err)
		require.Equal(t, want, mustButton(t, tbl))
	}
}

// buttonAt walks the button to seat want by settling hands where the second seat folds.
func buttonAt(t *testing.T, tbl *tablegame.Table, want core.EntityID) {
	t.Helper()
	for mustButton(t, tbl) != want {
		open(t, tbl, 1, ana, bo)
		h, err := tbl.Hand()
		require.NoError(t, err)
		_, err = tbl.Fold(&tablegame.FoldInput{Seat: h.Seats[1].Seat})
		require.NoError(t, err)
		settle(t, tbl)
	}
}

// TestButtonHolderLeavesMiddleAndEnd: the button passes to the next seat in
// table order, and wraps to the first when the last seat held it.
func TestButtonHolderLeavesMiddleAndEnd(t *testing.T) {
	for _, tc := range []struct{ name, holder, next core.EntityID }{
		{"middle", bo, cy},
		{"end", cy, ana},
	} {
		t.Run(string(tc.name), func(t *testing.T) {
			tbl := newTable(t, ladysFavor(), ana, bo, cy)
			buttonAt(t, tbl, tc.holder)
			out, err := tbl.Leave(&tablegame.LeaveInput{Seat: tc.holder})
			require.NoError(t, err)
			require.Equal(t, []tablegame.Milestone{
				{Kind: tablegame.SeatLeft, Seat: tc.holder},
				{Kind: tablegame.ButtonMoved, Seat: tc.next},
			}, out.Milestones)
			require.Equal(t, tc.next, mustButton(t, tbl))
		})
	}
}
