// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

type ms = tablegame.Milestone

// oneDie is a quick game: one die, faces count their number.
func oneDie(low bool) tablegame.Rules {
	return tablegame.Rules{Dice: 1, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6}, Low: low}
}

// twoDice is a two-dice game scored by face, highest wins.
func twoDice() tablegame.Rules {
	return tablegame.Rules{Dice: 2, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6}}
}

func open(t *testing.T, tbl *tablegame.Table, stake int, in ...core.EntityID) *tablegame.OpenHandOutput {
	t.Helper()
	out, err := tbl.OpenHand(&tablegame.OpenHandInput{Stake: stake, In: in})
	require.NoError(t, err)
	return out
}

func roll(t *testing.T, tbl *tablegame.Table, seat core.EntityID, faces ...int) *tablegame.RollOutput {
	t.Helper()
	out, err := tbl.Roll(&tablegame.RollInput{Seat: seat, Faces: faces})
	require.NoError(t, err)
	return out
}

func keep(t *testing.T, tbl *tablegame.Table, seat core.EntityID, picks ...int) *tablegame.KeepOutput {
	t.Helper()
	out, err := tbl.Keep(&tablegame.KeepInput{Seat: seat, Picks: picks})
	require.NoError(t, err)
	return out
}

// playOneDie plays a one-die seat: roll the face, keep it.
func playOneDie(t *testing.T, tbl *tablegame.Table, seat core.EntityID, face int) {
	t.Helper()
	roll(t, tbl, seat, face)
	keep(t, tbl, seat, 0)
}

func settle(t *testing.T, tbl *tablegame.Table) *tablegame.SettleOutput {
	t.Helper()
	out, err := tbl.Settle(&tablegame.SettleInput{})
	require.NoError(t, err)
	return out
}

func TestOpenHand(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	_, err := tbl.Hand()
	require.ErrorIs(t, err, tablegame.ErrNoHand)

	for _, tc := range []struct {
		name  string
		stake int
		in    []core.EntityID
		want  error
	}{
		{"stake 0", 0, []core.EntityID{ana, bo}, tablegame.ErrBadStake},
		{"stake negative", -1, []core.EntityID{ana, bo}, tablegame.ErrBadStake},
		{"one seat", 1, []core.EntityID{ana}, tablegame.ErrBadSeats},
		{"no seats", 1, nil, tablegame.ErrBadSeats},
		{"duplicate seat", 1, []core.EntityID{ana, ana}, tablegame.ErrBadSeats},
		{"not seated", 1, []core.EntityID{ana, di}, tablegame.ErrNotSeated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tbl.OpenHand(&tablegame.OpenHandInput{Stake: tc.stake, In: tc.in})
			require.ErrorIs(t, err, tc.want)
			_, err = tbl.Hand()
			require.ErrorIs(t, err, tablegame.ErrNoHand)
		})
	}

	// play order starts at the button and ignores In's order
	out := open(t, tbl, 2, cy, ana)
	require.Equal(t, 4, out.Pot)
	require.Equal(t, ana, out.First)
	require.Equal(t, []ms{
		{Kind: tablegame.HandOpened, Amount: 4},
		{Kind: tablegame.TurnStarted, Seat: ana},
	}, out.Milestones)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, &tablegame.HandView{
		Stake: 2, Pot: 4, Active: ana,
		Seats: []tablegame.SeatView{{Seat: ana}, {Seat: cy}},
	}, h)

	_, err = tbl.OpenHand(&tablegame.OpenHandInput{Stake: 1, In: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, tablegame.ErrHandOpen)
}

func TestOpenHandButtonLeftOut(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	out := open(t, tbl, 1, cy, bo)
	require.Equal(t, bo, out.First)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []core.EntityID{bo, cy}, []core.EntityID{h.Seats[0].Seat, h.Seats[1].Seat})

	// the button seat is in: it acts first even when In lists it last
	tbl = newTable(t, ladysFavor(), ana, bo, cy)
	out = open(t, tbl, 1, cy, ana)
	require.Equal(t, ana, out.First)
}

func TestRoll(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo)
	_, err := tbl.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1, 1, 1}})
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	open(t, tbl, 1, ana, bo)

	for _, tc := range []struct {
		name  string
		seat  core.EntityID
		faces []int
		want  error
	}{
		{"not active", bo, []int{1, 1, 1, 1, 1}, tablegame.ErrNotActive},
		{"not in hand", cy, []int{1, 1, 1, 1, 1}, tablegame.ErrNotActive},
		{"too few dice", ana, []int{1, 1, 1, 1}, tablegame.ErrBadDice},
		{"too many dice", ana, []int{1, 1, 1, 1, 1, 1}, tablegame.ErrBadDice},
		{"no dice", ana, nil, tablegame.ErrBadDice},
		{"face 0", ana, []int{0, 1, 1, 1, 1}, tablegame.ErrBadFace},
		{"face 7", ana, []int{1, 1, 1, 7, 1}, tablegame.ErrBadFace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tbl.Roll(&tablegame.RollInput{Seat: tc.seat, Faces: tc.faces})
			require.ErrorIs(t, err, tc.want)
		})
	}

	out := roll(t, tbl, ana, 3, 3, 5, 2, 6)
	require.Equal(t, []ms{{Kind: tablegame.Rolled, Seat: ana, Faces: []int{3, 3, 5, 2, 6}}}, out.Milestones)
	_, err = tbl.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1, 1, 1}})
	require.ErrorIs(t, err, tablegame.ErrMustKeep)

	// only the dice not kept are rolled again
	keep(t, tbl, ana, 0, 1)
	_, err = tbl.Roll(&tablegame.RollInput{Seat: ana, Faces: []int{1, 1, 1, 1, 1}})
	require.ErrorIs(t, err, tablegame.ErrBadDice)
	roll(t, tbl, ana, 1, 4, 6)
}

func TestKeep(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo)
	_, err := tbl.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0}})
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	open(t, tbl, 1, ana, bo)
	_, err = tbl.Keep(&tablegame.KeepInput{Seat: bo, Picks: []int{0}})
	require.ErrorIs(t, err, tablegame.ErrNotActive)
	_, err = tbl.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0}})
	require.ErrorIs(t, err, tablegame.ErrMustRoll)
	roll(t, tbl, ana, 3, 3, 5, 2, 6)

	for _, tc := range []struct {
		name  string
		seat  core.EntityID
		picks []int
		want  error
	}{
		{"not active", bo, []int{0}, tablegame.ErrNotActive},
		{"index too high", ana, []int{5}, tablegame.ErrBadPick},
		{"index negative", ana, []int{-1}, tablegame.ErrBadPick},
		{"index repeated", ana, []int{1, 1}, tablegame.ErrBadPick},
		{"keeps none", ana, nil, tablegame.ErrKeepTooFew},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tbl.Keep(&tablegame.KeepInput{Seat: tc.seat, Picks: tc.picks})
			require.ErrorIs(t, err, tc.want)
		})
	}

	// picks are kept in pick order; the rest are discarded
	out := keep(t, tbl, ana, 4, 2)
	require.Equal(t, []ms{{Kind: tablegame.Kept, Seat: ana, Faces: []int{6, 5}}}, out.Milestones)
	require.False(t, out.Done)
	require.Equal(t, 11, out.Total)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, tablegame.SeatView{Seat: ana, Kept: []int{6, 5}, Total: 11}, h.Seats[0])
	require.Equal(t, ana, h.Active)
}

func TestKeepFinishesSeat(t *testing.T) {
	tbl := newTable(t, twoDice(), ana, bo)
	open(t, tbl, 1, ana, bo)
	roll(t, tbl, ana, 3, 4)
	out := keep(t, tbl, ana, 0, 1)
	require.True(t, out.Done)
	require.Equal(t, 7, out.Total)
	require.Equal(t, []ms{
		{Kind: tablegame.Kept, Seat: ana, Faces: []int{3, 4}},
		{Kind: tablegame.SeatDone, Seat: ana, Amount: 7},
		{Kind: tablegame.TurnStarted, Seat: bo},
	}, out.Milestones)
	roll(t, tbl, bo, 1, 1)
	out = keep(t, tbl, bo, 0, 1)
	require.Equal(t, []ms{
		{Kind: tablegame.Kept, Seat: bo, Faces: []int{1, 1}},
		{Kind: tablegame.SeatDone, Seat: bo, Amount: 2},
		{Kind: tablegame.HandReady},
	}, out.Milestones)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.True(t, h.Ready)
	require.Equal(t, core.EntityID(""), h.Active)
	_, err = tbl.Roll(&tablegame.RollInput{Seat: bo, Faces: []int{1}})
	require.ErrorIs(t, err, tablegame.ErrNotActive)
}

func TestKeepAtLeastWithOneDieLeft(t *testing.T) {
	rules := tablegame.Rules{Dice: 3, Sides: 6, KeepAtLeast: 2, FaceScores: []int{1, 2, 3, 4, 5, 6}}
	tbl := newTable(t, rules, ana, bo)
	open(t, tbl, 1, ana, bo)
	roll(t, tbl, ana, 6, 5, 4)
	_, err := tbl.Keep(&tablegame.KeepInput{Seat: ana, Picks: []int{0}})
	require.ErrorIs(t, err, tablegame.ErrKeepTooFew)
	keep(t, tbl, ana, 0, 1)
	roll(t, tbl, ana, 2)
	_, err = tbl.Keep(&tablegame.KeepInput{Seat: ana, Picks: nil})
	require.ErrorIs(t, err, tablegame.ErrKeepTooFew)
	out := keep(t, tbl, ana, 0)
	require.True(t, out.Done)
	require.Equal(t, 13, out.Total)
}

func TestSetFace(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	_, err := tbl.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 0, Face: 1})
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	open(t, tbl, 1, ana, bo)
	roll(t, tbl, ana, 3, 3, 5, 2, 6)
	keep(t, tbl, ana, 0, 1)
	roll(t, tbl, ana, 1, 4, 6)

	for _, tc := range []struct {
		name string
		in   tablegame.SetFaceInput
		want error
	}{
		{"not in hand", tablegame.SetFaceInput{Seat: cy, Zone: tablegame.ZoneKept, Index: 0, Face: 1}, tablegame.ErrNotInHand},
		{"bad zone", tablegame.SetFaceInput{Seat: ana, Zone: "pile", Index: 0, Face: 1}, tablegame.ErrBadZone},
		{"kept index high", tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 2, Face: 1}, tablegame.ErrBadPick},
		{"kept index negative", tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: -1, Face: 1}, tablegame.ErrBadPick},
		{"rolled index high", tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneRolled, Index: 3, Face: 1}, tablegame.ErrBadPick},
		{"rolled zone of a seat with none showing", tablegame.SetFaceInput{Seat: bo, Zone: tablegame.ZoneRolled, Index: 0, Face: 1}, tablegame.ErrBadPick},
		{"face 0", tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 0, Face: 0}, tablegame.ErrBadFace},
		{"face 7", tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneRolled, Index: 0, Face: 7}, tablegame.ErrBadFace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tbl.SetFace(&tc.in)
			require.ErrorIs(t, err, tc.want)
		})
	}

	out, err := tbl.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 1, Face: 6})
	require.NoError(t, err)
	require.Equal(t, 3, out.From)
	require.Equal(t, []ms{{Kind: tablegame.FaceSet, Seat: ana, Zone: tablegame.ZoneKept, Index: 1, From: 3, To: 6}}, out.Milestones)

	out, err = tbl.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneRolled, Index: 2, Face: 1})
	require.NoError(t, err)
	require.Equal(t, 6, out.From)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{3, 6}, h.Seats[0].Kept)
	require.Equal(t, []int{1, 4, 1}, h.Seats[0].Rolled)
	require.Equal(t, 6, h.Seats[0].Total)

	// a seat that is not active may be changed, and so may the same face
	out, err = tbl.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 0, Face: 3})
	require.NoError(t, err)
	require.Equal(t, []ms{{Kind: tablegame.FaceSet, Seat: ana, Zone: tablegame.ZoneKept, Index: 0, From: 3, To: 3}}, out.Milestones)
}

func TestSetFaceOnOthersAndDoneSeats(t *testing.T) {
	tbl := newTable(t, twoDice(), ana, bo)
	open(t, tbl, 1, ana, bo)
	roll(t, tbl, ana, 3, 4)
	keep(t, tbl, ana, 0, 1)
	roll(t, tbl, bo, 1, 2)
	// ana is done, bo is active: bo's rolled and ana's kept both change
	out, err := tbl.SetFace(&tablegame.SetFaceInput{Seat: ana, Zone: tablegame.ZoneKept, Index: 0, Face: 6})
	require.NoError(t, err)
	require.Equal(t, 3, out.From)
	_, err = tbl.SetFace(&tablegame.SetFaceInput{Seat: bo, Zone: tablegame.ZoneRolled, Index: 1, Face: 6})
	require.NoError(t, err)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, 10, h.Seats[0].Total)
	require.Equal(t, []int{1, 6}, h.Seats[1].Rolled)
	require.Equal(t, bo, h.Active)
}

func TestFold(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	_, err := tbl.Fold(&tablegame.FoldInput{Seat: ana})
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	open(t, tbl, 2, ana, bo, cy)
	_, err = tbl.Fold(&tablegame.FoldInput{Seat: di})
	require.ErrorIs(t, err, tablegame.ErrNotInHand)

	// the active seat folds: its stake stays, the turn passes
	out, err := tbl.Fold(&tablegame.FoldInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: ana},
		{Kind: tablegame.TurnStarted, Seat: bo},
	}, out.Milestones)
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, 6, h.Pot)
	require.Equal(t, bo, h.Active)
	require.Len(t, h.Seats, 2)
	require.Equal(t, []core.EntityID{ana, bo, cy}, mustSeats(t, tbl))

	// a seat that is not active folds: no new turn
	roll(t, tbl, bo, 1, 1, 1, 1, 1)
	out, err = tbl.Fold(&tablegame.FoldInput{Seat: cy})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: cy},
		{Kind: tablegame.HandReady},
	}, out.Milestones)
	h, err = tbl.Hand()
	require.NoError(t, err)
	require.True(t, h.Ready)
	require.Equal(t, core.EntityID(""), h.Active)
	require.Empty(t, h.Seats[0].Rolled) // faces showing are cleared

	// the last seat folds: the pot becomes carry, the hand is voided
	out, err = tbl.Fold(&tablegame.FoldInput{Seat: bo})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: bo},
		{Kind: tablegame.HandVoided, Amount: 6},
		{Kind: tablegame.ButtonMoved, Seat: bo},
	}, out.Milestones)
	_, err = tbl.Hand()
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	c, err := tbl.Carry()
	require.NoError(t, err)
	require.Equal(t, 6, c)
	require.Equal(t, bo, mustButton(t, tbl))
	next := open(t, tbl, 1, ana, bo)
	require.Equal(t, 8, next.Pot)
}

func TestFoldActiveSeatLastToAct(t *testing.T) {
	tbl := newTable(t, twoDice(), ana, bo)
	open(t, tbl, 1, ana, bo)
	roll(t, tbl, ana, 3, 4)
	keep(t, tbl, ana, 0, 1)
	out, err := tbl.Fold(&tablegame.FoldInput{Seat: bo})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: bo},
		{Kind: tablegame.HandReady},
	}, out.Milestones)
}

func TestLeaveDuringHand(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	open(t, tbl, 1, ana, bo, cy)
	out, err := tbl.Leave(&tablegame.LeaveInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: ana},
		{Kind: tablegame.TurnStarted, Seat: bo},
		{Kind: tablegame.SeatLeft, Seat: ana},
		{Kind: tablegame.ButtonMoved, Seat: bo},
	}, out.Milestones)
	require.Equal(t, []core.EntityID{bo, cy}, mustSeats(t, tbl))
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, bo, h.Active)
	require.Equal(t, 3, h.Pot)

	// a seat not in the hand leaves with no fold
	tbl = newTable(t, ladysFavor(), ana, bo, cy)
	open(t, tbl, 1, ana, bo)
	out, err = tbl.Leave(&tablegame.LeaveInput{Seat: cy})
	require.NoError(t, err)
	require.Equal(t, []ms{{Kind: tablegame.SeatLeft, Seat: cy}}, out.Milestones)

	// a seat in the hand leaves and the hand is ready for the one left
	out, err = tbl.Leave(&tablegame.LeaveInput{Seat: bo})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: bo},
		{Kind: tablegame.HandReady},
		{Kind: tablegame.SeatLeft, Seat: bo},
	}, out.Milestones)

	// the last seat in the hand leaves a table of one: the hand is voided
	out, err = tbl.Leave(&tablegame.LeaveInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []ms{
		{Kind: tablegame.SeatFolded, Seat: ana},
		{Kind: tablegame.HandVoided, Amount: 2},
		{Kind: tablegame.ButtonMoved, Seat: ana},
		{Kind: tablegame.SeatLeft, Seat: ana},
		{Kind: tablegame.ButtonMoved},
	}, out.Milestones)
	_, err = tbl.Hand()
	require.ErrorIs(t, err, tablegame.ErrNoHand)
	_, err = tbl.Button()
	require.ErrorIs(t, err, tablegame.ErrNoSeats)
}

func TestSettle(t *testing.T) {
	t.Run("low wins", func(t *testing.T) {
		tbl := newTable(t, oneDie(true), ana, bo)
		open(t, tbl, 1, ana, bo)
		playOneDie(t, tbl, ana, 5)
		playOneDie(t, tbl, bo, 2)
		out := settle(t, tbl)
		require.Equal(t, []core.EntityID{bo}, out.Winners)
		require.Equal(t, []tablegame.Payout{{Seat: bo, Amount: 2}}, out.Payouts)
		require.Equal(t, []tablegame.Result{
			{Seat: ana, Kept: []int{5}, Done: true, Total: 5},
			{Seat: bo, Kept: []int{2}, Done: true, Total: 2},
		}, out.Results)
		require.Equal(t, 0, out.Carry)
		require.Equal(t, []ms{
			{Kind: tablegame.Paid, Seat: bo, Amount: 2},
			{Kind: tablegame.Settled},
			{Kind: tablegame.ButtonMoved, Seat: bo},
		}, out.Milestones)
		require.Equal(t, bo, mustButton(t, tbl))
		_, err := tbl.Hand()
		require.ErrorIs(t, err, tablegame.ErrNoHand)
	})
	t.Run("high wins", func(t *testing.T) {
		tbl := newTable(t, oneDie(false), ana, bo)
		open(t, tbl, 1, ana, bo)
		playOneDie(t, tbl, ana, 5)
		playOneDie(t, tbl, bo, 2)
		out := settle(t, tbl)
		require.Equal(t, []core.EntityID{ana}, out.Winners)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 2}}, out.Payouts)
	})
	t.Run("one seat left wins without being done", func(t *testing.T) {
		tbl := newTable(t, ladysFavor(), ana, bo, cy)
		open(t, tbl, 2, ana, bo, cy)
		roll(t, tbl, ana, 1, 1, 1, 1, 1)
		_, err := tbl.Fold(&tablegame.FoldInput{Seat: bo})
		require.NoError(t, err)
		_, err = tbl.Fold(&tablegame.FoldInput{Seat: cy})
		require.NoError(t, err)
		out := settle(t, tbl)
		require.Equal(t, []core.EntityID{ana}, out.Winners)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 6}}, out.Payouts)
		require.Equal(t, []tablegame.Result{{Seat: ana, Done: false, Total: 0}}, out.Results)
	})
	t.Run("three-way tie on a pot of 7", func(t *testing.T) {
		tbl, err := tablegame.LoadTable(tablegame.TableData{
			Seats: []core.EntityID{ana, bo, cy}, Button: ana, Carry: 1,
		}, oneDie(true))
		require.NoError(t, err)
		out := open(t, tbl, 2, ana, bo, cy)
		require.Equal(t, 7, out.Pot)
		playOneDie(t, tbl, ana, 3)
		playOneDie(t, tbl, bo, 3)
		playOneDie(t, tbl, cy, 3)
		res := settle(t, tbl)
		require.Equal(t, []core.EntityID{ana, bo, cy}, res.Winners)
		require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 2}, {Seat: bo, Amount: 2}, {Seat: cy, Amount: 2}}, res.Payouts)
		require.Equal(t, 1, res.Carry)
		require.Equal(t, []ms{
			{Kind: tablegame.Paid, Seat: ana, Amount: 2},
			{Kind: tablegame.Paid, Seat: bo, Amount: 2},
			{Kind: tablegame.Paid, Seat: cy, Amount: 2},
			{Kind: tablegame.Settled},
			{Kind: tablegame.ButtonMoved, Seat: bo},
		}, res.Milestones)
		c, err := tbl.Carry()
		require.NoError(t, err)
		require.Equal(t, 1, c)
		// the carry is in the next hand's pot, and the button moved one seat
		next := open(t, tbl, 2, ana, bo, cy)
		require.Equal(t, 7, next.Pot)
		require.Equal(t, bo, next.First)
		c, err = tbl.Carry()
		require.NoError(t, err)
		require.Equal(t, 0, c)
	})
	t.Run("errors", func(t *testing.T) {
		tbl := newTable(t, oneDie(true), ana, bo)
		_, err := tbl.Settle(&tablegame.SettleInput{})
		require.ErrorIs(t, err, tablegame.ErrNoHand)
		open(t, tbl, 1, ana, bo)
		_, err = tbl.Settle(&tablegame.SettleInput{})
		require.ErrorIs(t, err, tablegame.ErrHandNotReady)
		playOneDie(t, tbl, ana, 1)
		_, err = tbl.Settle(&tablegame.SettleInput{})
		require.ErrorIs(t, err, tablegame.ErrHandNotReady)
	})
}

// TestFoldFromReadyHandSendsNoSecondHandReady: a fold from a hand that was
// already ready reports the fold and nothing else.
func TestFoldFromReadyHandSendsNoSecondHandReady(t *testing.T) {
	tbl := newTable(t, oneDie(true), ana, bo, cy)
	open(t, tbl, 1, ana, bo, cy)
	playOneDie(t, tbl, ana, 1)
	playOneDie(t, tbl, bo, 2)
	playOneDie(t, tbl, cy, 3)
	out, err := tbl.Fold(&tablegame.FoldInput{Seat: ana})
	require.NoError(t, err)
	require.Equal(t, []ms{{Kind: tablegame.SeatFolded, Seat: ana}}, out.Milestones)
}
