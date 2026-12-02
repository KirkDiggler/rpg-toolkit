// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestQueriesReturnCopies: nothing a query or an Output hands out aliases
// the table's own state.
func TestQueriesReturnCopies(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo)
	open(t, tbl, 1, ana, bo)

	faces := []int{3, 3, 5, 2, 6}
	rolled := roll(t, tbl, ana, faces...)
	faces[0] = 6 // the caller's slice
	rolled.Milestones[0].Faces[1] = 6
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{3, 3, 5, 2, 6}, h.Seats[0].Rolled)

	h.Seats[0].Rolled[0] = 1
	h.Seats = h.Seats[:1]
	h2, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{3, 3, 5, 2, 6}, h2.Seats[0].Rolled)
	require.Len(t, h2.Seats, 2)

	picks := []int{0, 1}
	kept := keep(t, tbl, ana, picks...)
	picks[0] = 4
	kept.Milestones[0].Faces[0] = 6
	h3, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{3, 3}, h3.Seats[0].Kept)
	h3.Seats[0].Kept[0] = 6

	seats := mustSeats(t, tbl)
	seats[0] = di
	require.Equal(t, []core.EntityID{ana, bo}, mustSeats(t, tbl))

	data := tbl.ToData()
	data.Seats[0] = di
	data.Hand.Seats[0].Kept[0] = 6
	require.Equal(t, []core.EntityID{ana, bo}, mustSeats(t, tbl))
	h4, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{3, 3}, h4.Seats[0].Kept)

	// settle's outputs
	set, err := tbl.Fold(&tablegame.FoldInput{Seat: bo})
	require.NoError(t, err)
	require.NotEmpty(t, set.Milestones)
	res := settle(t, tbl)
	res.Results[0].Kept[0] = 6
	res.Winners[0] = di
	res.Payouts[0].Amount = 99
	res.Milestones[0].Amount = 99
	c, err := tbl.Carry()
	require.NoError(t, err)
	require.Equal(t, 0, c)
}

// TestLoadCopiesData: LoadTable does not alias the data it is given.
func TestLoadCopiesData(t *testing.T) {
	data := tablegame.TableData{
		Seats: []core.EntityID{ana, bo}, Button: ana,
		Hand: &tablegame.HandData{Stake: 1, Pot: 2, Active: 0, Seats: []tablegame.HandSeatData{
			{Seat: ana, Kept: []int{1}, Rolled: []int{2, 3, 4, 5}}, {Seat: bo},
		}},
	}
	tbl, err := tablegame.LoadTable(data, ladysFavor())
	require.NoError(t, err)
	data.Seats[0] = di
	data.Hand.Seats[0].Kept[0] = 6
	h, err := tbl.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{1}, h.Seats[0].Kept)
	require.Equal(t, []core.EntityID{ana, bo}, mustSeats(t, tbl))
}
