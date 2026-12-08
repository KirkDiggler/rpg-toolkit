// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func TestOfferedListsAMoveWhoseWhenHolds(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.Contains(t, offered(t, g, ana, map[string]int{"cup": 0}), "roll")
}

func TestOfferedLeavesOutAMoveWhoseWhenFails(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	// positive first: the same game offers the move when the test holds.
	require.Contains(t, offered(t, g, ana, map[string]int{"cup": 0}), "roll")
	require.NotContains(t, offered(t, g, ana, map[string]int{"cup": 5}), "roll")
}

func TestOfferedRefusesACountNotHandedIn(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Offered(&game.OfferedInput{Player: ana, Active: ana})
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "cup")
}

func TestEveryTestKindReadsWhatItNames(t *testing.T) {
	def := game.Definition{
		Moves: []game.Move{
			{Name: "holds", When: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 2}}},
			{Name: "notempty", When: []game.Test{{Kind: game.TestNotEmpty, Count: "kept"}}},
			{Name: "left", When: []game.Test{{Kind: game.TestPlayersLeft, N: 2}}},
			{Name: "reaches", When: []game.Test{{Kind: game.TestReaches, Count: "luck", N: 4}}},
		},
		Scores: []game.Score{{Name: "luck", PerPlayer: true, Start: 3}},
	}
	g := newGame(t, def, ana, bo)
	hold := func(kept int) []string { return offered(t, g, ana, map[string]int{"kept": kept}) }

	require.ElementsMatch(t, []string{"notempty", "left"}, hold(1))
	require.ElementsMatch(t, []string{"holds", "notempty", "left"}, hold(2))
	require.ElementsMatch(t, []string{"left"}, hold(0))

	_, err := g.Add(&game.AddInput{Score: "luck", Player: ana, Amount: 1})
	require.NoError(t, err)
	require.Contains(t, hold(0), "reaches")
	require.NotContains(t, offered(t, g, bo, map[string]int{"kept": 0}), "reaches", "luck is each player's own")

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.NotContains(t, hold(0), "left", "one player is left, not two")
}

func TestAnOnTurnMoveIsOfferedOnlyToTheActivePlayer(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	counts := map[string]int{"cup": 0}
	require.ElementsMatch(t, []string{"roll", "watch", "palm"}, offered(t, g, ana, counts))
	other := offered(t, g, bo, counts)
	require.NotContains(t, other, "roll")
	require.Contains(t, other, "watch")
}

func TestOfferedRefusesAPlayerNotInTheGame(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Offered(&game.OfferedInput{Player: cy, Active: ana, Counts: map[string]int{"cup": 0}})
	require.ErrorIs(t, err, game.ErrNotInGame)

	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = g.Offered(&game.OfferedInput{Player: bo, Active: ana, Counts: map[string]int{"cup": 0}})
	require.ErrorIs(t, err, game.ErrNotInGame)
}

func TestAMoveMadeOncePerHandIsOfferedOnce(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	counts := map[string]int{"cup": 0}
	require.Contains(t, offered(t, g, ana, counts), "watch")
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "watch", Counts: counts})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 9})
	require.NoError(t, err)
	require.NotContains(t, offered(t, g, ana, counts), "watch")
	require.Contains(t, offered(t, g, bo, counts), "watch", "the other player has not made it")
}
