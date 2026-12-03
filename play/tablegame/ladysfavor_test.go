// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestLadysFavorHand plays Lady's Favor end to end: the contract's worked
// example, step for step, with the full milestone transcript.
func TestLadysFavorHand(t *testing.T) {
	tbl, err := tablegame.New(&tablegame.NewInput{Rules: ladysFavor()})
	require.NoError(t, err)
	var transcript []ms
	sit := func(seat core.EntityID) {
		out, err := tbl.Sit(&tablegame.SitInput{Seat: seat})
		require.NoError(t, err)
		transcript = append(transcript, out.Milestones...)
	}
	sit(ana)
	sit(bo)
	sit(cy)
	require.Equal(t, ana, mustButton(t, tbl))

	opened := open(t, tbl, 2, ana, bo, cy)
	transcript = append(transcript, opened.Milestones...)
	require.Equal(t, 6, opened.Pot)
	require.Equal(t, ana, opened.First)

	r := func(seat core.EntityID, faces ...int) {
		transcript = append(transcript, roll(t, tbl, seat, faces...).Milestones...)
	}
	k := func(seat core.EntityID, picks ...int) *tablegame.KeepOutput {
		out := keep(t, tbl, seat, picks...)
		transcript = append(transcript, out.Milestones...)
		return out
	}

	// Ana: 3 3 5 2 6, keeps the threes; 1 4 6, keeps the 1; 3 2, keeps both.
	r(ana, 3, 3, 5, 2, 6)
	require.Equal(t, 0, k(ana, 0, 1).Total)
	r(ana, 1, 4, 6)
	require.Equal(t, 1, k(ana, 0).Total)
	r(ana, 3, 2)
	out := k(ana, 0, 1)
	require.True(t, out.Done)
	require.Equal(t, 3, out.Total)

	// Bo keeps all five.
	r(bo, 6, 6, 5, 4, 4)
	out = k(bo, 0, 1, 2, 3, 4)
	require.True(t, out.Done)
	require.Equal(t, 25, out.Total)

	// Cy: 3 1 2 6 6 keeps 3 1 2; 5 5 keeps one; 4 keeps it.
	r(cy, 3, 1, 2, 6, 6)
	k(cy, 0, 1, 2)
	r(cy, 5, 5)
	k(cy, 0)
	r(cy, 4)
	out = k(cy, 0)
	require.True(t, out.Done)
	require.Equal(t, 12, out.Total)

	// Cy sets the 5 to a 3.
	set, err := tbl.SetFace(&tablegame.SetFaceInput{Seat: cy, Zone: tablegame.ZoneKept, Index: 3, Face: 3})
	require.NoError(t, err)
	require.Equal(t, 5, set.From)
	transcript = append(transcript, set.Milestones...)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.True(t, h.Ready)
	require.Equal(t, []tablegame.SeatView{
		{Seat: ana, Kept: []int{3, 3, 1, 3, 2}, Done: true, Total: 3},
		{Seat: bo, Kept: []int{6, 6, 5, 4, 4}, Done: true, Total: 25},
		{Seat: cy, Kept: []int{3, 1, 2, 3, 4}, Done: true, Total: 7},
	}, h.Seats)

	res := settle(t, tbl)
	transcript = append(transcript, res.Milestones...)
	require.Equal(t, []core.EntityID{ana}, res.Winners)
	require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 6}}, res.Payouts)
	require.Equal(t, 0, res.Carry)
	require.Equal(t, bo, mustButton(t, tbl))

	require.Equal(t, []ms{
		{Kind: tablegame.SeatTaken, Seat: ana},
		{Kind: tablegame.ButtonMoved, Seat: ana},
		{Kind: tablegame.SeatTaken, Seat: bo},
		{Kind: tablegame.SeatTaken, Seat: cy},
		{Kind: tablegame.HandOpened, Amount: 6},
		{Kind: tablegame.TurnStarted, Seat: ana},

		{Kind: tablegame.Rolled, Seat: ana, Faces: []int{3, 3, 5, 2, 6}},
		{Kind: tablegame.Kept, Seat: ana, Faces: []int{3, 3}},
		{Kind: tablegame.Rolled, Seat: ana, Faces: []int{1, 4, 6}},
		{Kind: tablegame.Kept, Seat: ana, Faces: []int{1}},
		{Kind: tablegame.Rolled, Seat: ana, Faces: []int{3, 2}},
		{Kind: tablegame.Kept, Seat: ana, Faces: []int{3, 2}},
		{Kind: tablegame.SeatDone, Seat: ana, Amount: 3},
		{Kind: tablegame.TurnStarted, Seat: bo},

		{Kind: tablegame.Rolled, Seat: bo, Faces: []int{6, 6, 5, 4, 4}},
		{Kind: tablegame.Kept, Seat: bo, Faces: []int{6, 6, 5, 4, 4}},
		{Kind: tablegame.SeatDone, Seat: bo, Amount: 25},
		{Kind: tablegame.TurnStarted, Seat: cy},

		{Kind: tablegame.Rolled, Seat: cy, Faces: []int{3, 1, 2, 6, 6}},
		{Kind: tablegame.Kept, Seat: cy, Faces: []int{3, 1, 2}},
		{Kind: tablegame.Rolled, Seat: cy, Faces: []int{5, 5}},
		{Kind: tablegame.Kept, Seat: cy, Faces: []int{5}},
		{Kind: tablegame.Rolled, Seat: cy, Faces: []int{4}},
		{Kind: tablegame.Kept, Seat: cy, Faces: []int{4}},
		{Kind: tablegame.SeatDone, Seat: cy, Amount: 12},
		{Kind: tablegame.HandReady},

		{Kind: tablegame.FaceSet, Seat: cy, Zone: tablegame.ZoneKept, Index: 3, From: 5, To: 3},

		{Kind: tablegame.Paid, Seat: ana, Amount: 6},
		{Kind: tablegame.Settled},
		{Kind: tablegame.ButtonMoved, Seat: bo},
	}, transcript)
}
