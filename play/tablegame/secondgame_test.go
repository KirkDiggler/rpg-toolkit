// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestSecondGameFromTheSamePieces: three eight-sided dice, keep two at a
// time, highest wins; a two-way tie on an odd pot splits and carries.
func TestSecondGameFromTheSamePieces(t *testing.T) {
	rules := tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 2, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}, Low: false}
	tbl := newTable(t, rules, ana, bo, cy)
	require.Equal(t, 9, open(t, tbl, 3, ana, bo, cy).Pot)

	roll(t, tbl, ana, 8, 8, 1)
	keep(t, tbl, ana, 0, 1)
	roll(t, tbl, ana, 2)
	require.Equal(t, 18, keep(t, tbl, ana, 0).Total)

	roll(t, tbl, bo, 1, 8, 8)
	keep(t, tbl, bo, 1, 2)
	roll(t, tbl, bo, 2)
	require.Equal(t, 18, keep(t, tbl, bo, 0).Total)

	roll(t, tbl, cy, 1, 1, 1)
	keep(t, tbl, cy, 0, 1)
	roll(t, tbl, cy, 1)
	require.Equal(t, 3, keep(t, tbl, cy, 0).Total)

	out := settle(t, tbl)
	require.Equal(t, []core.EntityID{ana, bo}, out.Winners)
	require.Equal(t, []tablegame.Payout{{Seat: ana, Amount: 4}, {Seat: bo, Amount: 4}}, out.Payouts)
	require.Equal(t, 1, out.Carry)
	require.Equal(t, []ms{
		{Kind: tablegame.Paid, Seat: ana, Amount: 4},
		{Kind: tablegame.Paid, Seat: bo, Amount: 4},
		{Kind: tablegame.Settled},
		{Kind: tablegame.ButtonMoved, Seat: bo},
	}, out.Milestones)
}
