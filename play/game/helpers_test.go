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

// ladys is a small definition shaped like Lady's Favor: lowest wins, a pot, a
// carry, a cheat with three uses, a watch that asks the rulebook.
func ladys() game.Definition {
	return game.Definition{
		ID:   "ladys-favor",
		Name: "Lady's Favor",
		Steps: []game.Step{
			{Word: game.StepOpen, Into: "pot"},
			{Word: game.StepTurns, Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}}},
			{Word: game.StepSettle},
		},
		Moves: []game.Move{
			{Name: "roll", OnTurn: true, When: []game.Test{{Kind: game.TestEmpty, Count: "cup"}}},
			{Name: "watch", OncePerHand: true, Ask: "perception", Sets: "watch"},
			{Name: "palm", Uses: "palm-uses"},
		},
		Scores: []game.Score{
			{Name: "pot"},
			{Name: "carry"},
			{Name: "watch", PerPlayer: true, PerHand: true},
			{Name: "palm-uses", PerPlayer: true, PerHand: true, Start: 3},
		},
		Winner: game.WinLowest,
		Tie:    game.TieSplit,
		Pot:    "pot",
		Carry:  "carry",
	}
}

func newGame(t *testing.T, def game.Definition, players ...core.EntityID) *game.Game {
	t.Helper()
	g, err := game.New(&game.NewInput{Definition: def, Players: players})
	require.NoError(t, err)
	return g
}

func offered(t *testing.T, g *game.Game, player core.EntityID, counts map[string]int) []string {
	t.Helper()
	out, err := g.Offered(&game.OfferedInput{Player: player, Active: ana, Counts: counts})
	require.NoError(t, err)
	return out
}

func score(t *testing.T, g *game.Game, name string, player core.EntityID) int {
	t.Helper()
	n, err := g.Score(&game.ScoreInput{Name: name, Player: player})
	require.NoError(t, err)
	return n
}
