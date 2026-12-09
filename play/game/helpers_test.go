// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

const (
	ana core.EntityID = "ana"
	bo  core.EntityID = "bo"
	cy  core.EntityID = "cy"
)

// stake is what every player pays at the open step of the tests' games.
const stake = 20

// ladys is a Lady's Favor shaped definition: pay a stake, take turns until
// five dice are kept, settle lowest-wins. palm and watch may be made on any go.
func ladys() game.Definition {
	return game.Definition{
		ID:   "ladys-favor",
		Name: "Lady's Favor",
		Steps: []game.Step{
			{Word: game.StepOpen, Cost: "stake", Into: "pot"},
			{
				Word:  game.StepTurns,
				Moves: []string{"roll", "keep", "watch", "palm"},
				Done:  []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}},
				Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
			},
			{Word: game.StepSettle, From: "pot"},
		},
		Moves: []game.Move{
			{Name: "roll", OnTurn: true, When: []game.Test{{Kind: game.TestEmpty, Count: "cup"}}},
			{Name: "keep", OnTurn: true},
			{Name: "watch", OncePerHand: true, Ask: &game.Request{Kind: "perception"}, Sets: "watch"},
			{Name: "palm", Uses: "palm-uses"},
		},
		Scores: []game.Score{
			{Name: "pot"},
			{Name: "watch", PerPlayer: true, PerHand: true},
			{Name: "palm-uses", PerPlayer: true, PerHand: true, Start: 3},
		},
		Winner: game.WinLowest,
		Tie:    game.TieSplit,
	}
}

// settleDef is a game that is only its settle step, for the settle tests.
func settleDef() game.Definition {
	return game.Definition{
		Steps:  []game.Step{{Word: game.StepSettle, From: "pot"}},
		Scores: []game.Score{{Name: "pot"}},
		Winner: game.WinLowest,
		Tie:    game.TieSplit,
	}
}

// payAll pays the stake for every player the game waits on, while it waits on
// a payment.
func payAll(t *testing.T, g *game.Game) {
	t.Helper()
	for {
		w, err := g.Next()
		require.NoError(t, err)
		if w.Kind != game.WaitPay {
			return
		}
		for _, p := range w.Players {
			_, err := g.Paid(&game.PaidInput{Player: p, Amount: stake})
			require.NoError(t, err)
		}
	}
}

// newGame starts a game and pays its open step, so the game waits on moves.
func newGame(t *testing.T, def game.Definition, players ...core.EntityID) *game.Game {
	t.Helper()
	g, err := game.New(&game.NewInput{Definition: def, Players: players})
	require.NoError(t, err)
	payAll(t, g)
	return g
}

// newUnpaid starts a game and leaves it where it begins.
func newUnpaid(t *testing.T, def game.Definition, players ...core.EntityID) *game.Game {
	t.Helper()
	g, err := game.New(&game.NewInput{Definition: def, Players: players})
	require.NoError(t, err)
	return g
}

// offered lists the moves offered to player when ana has the go.
func offered(t *testing.T, g *game.Game, player core.EntityID, counts map[string]int) []string {
	t.Helper()
	out, err := g.Offered(&game.OfferedInput{Player: player, Active: ana, Counts: counts})
	require.NoError(t, err)
	var kept []string
	for _, m := range out {
		if m != "pass" { // the OnTurn move turnsOf adds so a step's goes can end
			kept = append(kept, m)
		}
	}
	return kept
}

func score(t *testing.T, g *game.Game, name string, player core.EntityID) int {
	t.Helper()
	n, err := g.Score(&game.ScoreInput{Name: name, Player: player})
	require.NoError(t, err)
	return n
}

func next(t *testing.T, g *game.Game) game.Wait {
	t.Helper()
	w, err := g.Next()
	require.NoError(t, err)
	return w
}
