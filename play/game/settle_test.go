// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func withPot(t *testing.T, def game.Definition, pot int, players ...core.EntityID) *game.Game {
	t.Helper()
	g := newGame(t, def, players...)
	_, err := g.Add(&game.AddInput{Score: "pot", Amount: pot})
	require.NoError(t, err)
	return g
}

func settle(t *testing.T, g *game.Game, totals map[core.EntityID]int) *game.SettleOutput {
	t.Helper()
	out, err := g.Settle(&game.SettleInput{Totals: totals})
	require.NoError(t, err)
	return out
}

func TestSettleLowestWins(t *testing.T) {
	g := withPot(t, ladys(), 30, ana, bo, cy)
	out := settle(t, g, map[core.EntityID]int{ana: 12, bo: 7, cy: 9})
	require.Equal(t, []core.EntityID{bo}, out.Winners)
	require.Equal(t, []game.Share{{Player: bo, Amount: 30}}, out.Shares)
	require.Zero(t, out.Carry)
	require.Equal(t, 0, score(t, g, "pot", ana), "the pot is paid out")
}

func TestSettleHighestWins(t *testing.T) {
	def := ladys()
	def.Winner = game.WinHighest
	g := withPot(t, def, 30, ana, bo, cy)
	out := settle(t, g, map[core.EntityID]int{ana: 12, bo: 7, cy: 9})
	require.Equal(t, []core.EntityID{ana}, out.Winners)
}

func TestSettleTieSplitsAndCarriesTheRemainder(t *testing.T) {
	g := withPot(t, ladys(), 25, ana, bo, cy)
	out := settle(t, g, map[core.EntityID]int{ana: 8, bo: 15, cy: 8})
	require.Equal(t, []core.EntityID{ana, cy}, out.Winners, "in the order players were given")
	require.Equal(t, []game.Share{{Player: ana, Amount: 12}, {Player: cy, Amount: 12}}, out.Shares)
	require.Equal(t, 1, out.Carry)
	require.Equal(t, 1, score(t, g, "carry", ana), "the remainder is the game's carry")
	require.Equal(t, 0, score(t, g, "pot", ana))
	require.Equal(t, game.Milestone{Kind: game.Settled, Amount: 1}, out.Milestones[len(out.Milestones)-1])
}

func TestSettleConservesThePot(t *testing.T) {
	for pot := 0; pot <= 13; pot++ {
		for n := 1; n <= 4; n++ {
			players := []core.EntityID{"a", "b", "c", "d"}[:n]
			totals := map[core.EntityID]int{}
			for _, p := range players {
				totals[p] = 5
			}
			out := settle(t, withPot(t, ladys(), pot, players...), totals)
			paid := out.Carry
			for _, s := range out.Shares {
				paid += s.Amount
			}
			require.Equal(t, pot, paid, "pot %d among %d", pot, n)
		}
	}
}

func TestSettleOneLeftWinsAll(t *testing.T) {
	g := withPot(t, ladys(), 25, ana, bo, cy)
	for _, p := range []core.EntityID{bo, cy} {
		_, err := g.Fold(&game.FoldInput{Player: p})
		require.NoError(t, err)
	}
	// the seat left need not be done and brings no total.
	out := settle(t, g, nil)
	require.Equal(t, []core.EntityID{ana}, out.Winners)
	require.Equal(t, []game.Share{{Player: ana, Amount: 25}}, out.Shares)
	require.Zero(t, out.Carry)
}

func TestSettleLeavesAFoldedPlayerOutOfTheCount(t *testing.T) {
	g := withPot(t, ladys(), 20, ana, bo, cy)
	_, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	out := settle(t, g, map[core.EntityID]int{ana: 9, cy: 11})
	require.Equal(t, []core.EntityID{ana}, out.Winners)

	g = withPot(t, ladys(), 20, ana, bo, cy)
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 9, bo: 1, cy: 11}})
	require.ErrorIs(t, err, game.ErrNotInGame, "a folded player has no total")
}

func TestSettleWithEveryoneFoldedCarriesThePot(t *testing.T) {
	g := withPot(t, ladys(), 20, ana, bo)
	for _, p := range []core.EntityID{ana, bo} {
		_, err := g.Fold(&game.FoldInput{Player: p})
		require.NoError(t, err)
	}
	out := settle(t, g, nil)
	require.Empty(t, out.Winners)
	require.Equal(t, 20, out.Carry)
	require.Equal(t, 20, score(t, g, "carry", ana))
}

func TestSettleRefusesWhatItCannotSettle(t *testing.T) {
	g := withPot(t, ladys(), 25, ana, bo)
	_, err := g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1}})
	require.ErrorIs(t, err, game.ErrInvalidData, "bo has no total")
	_, err = g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1, bo: 2, cy: 3}})
	require.ErrorIs(t, err, game.ErrNotInGame)
	require.Equal(t, 25, score(t, g, "pot", ana), "a refused settle pays nothing")

	_, err = apply(g, ana, "watch")
	require.NoError(t, err)
	_, err = g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1, bo: 2}})
	require.ErrorIs(t, err, game.ErrWaiting)

	noRule := ladys()
	noRule.Winner = ""
	_, err = newGame(t, noRule, ana, bo).Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1, bo: 2}})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	noPot := ladys()
	noPot.Pot = ""
	_, err = newGame(t, noPot, ana, bo).Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1, bo: 2}})
	require.ErrorIs(t, err, game.ErrBadDefinition)
}
