// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// drinkRound is a round of one OnTurn move whose ask is answered against the shared
// score "dc"; below it the player is out. The numbers are placeholders: they
// are ours, not the operator's.
func drinkRound() game.Definition {
	return game.Definition{
		ID:   "drinking-contest",
		Name: "Drinking contest (placeholder)",
		Steps: []game.Step{
			{Word: game.StepRound, Moves: []string{"drink"}},
		},
		Moves: []game.Move{
			{Name: "drink", OnTurn: true, Ask: &game.Request{Kind: "con-save"}, Sets: "last", OutBelow: "dc"},
		},
		Scores: []game.Score{
			{Name: "dc", Start: 10}, // (placeholder)
			{Name: "last", PerPlayer: true},
		},
	}
}

// drinks makes player drink as the one whose go it is and answers the ask.
func drinks(t *testing.T, g *game.Game, player core.EntityID, result int) *game.AnswerOutput {
	t.Helper()
	_, err := g.Apply(&game.ApplyInput{Player: player, Active: player, Move: "drink"})
	require.NoError(t, err)
	out, err := g.Answer(&game.AnswerInput{Key: "con-save", Player: player, Result: result})
	require.NoError(t, err)
	return out
}

func TestAnAnswerBelowTheScorePutsThePlayerOut(t *testing.T) {
	g := newGame(t, drinkRound(), ana, bo, cy)

	// positive first: an answer at the score stays in, and the game waits on counts.
	out := drinks(t, g, ana, 10)
	require.Equal(t, game.WaitCounts, out.Next.Kind)
	require.NotContains(t, kindsOf(out.Milestones), game.AskFailed)
	_, err := g.Offered(&game.OfferedInput{Player: ana, Active: bo})
	require.NoError(t, err, "ana is still in the game")
	_, err = g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)

	// one below puts bo out, naming the failed ask before the fold.
	out = drinks(t, g, bo, 9)
	require.Equal(t, []game.Milestone{
		{Kind: game.AskAnswered, Player: bo, Move: "drink", Key: "con-save", Amount: 9, Score: "last"},
		{Kind: game.AskFailed, Player: bo, Move: "drink", Key: "con-save", Amount: 9, Score: "dc"},
		{Kind: game.PlayerFolded, Player: bo},
	}, out.Milestones)
	require.Equal(t, game.WaitMoves, out.Next.Kind, "cy still has a go; nobody waits on bo's counts")
	require.Equal(t, []core.EntityID{cy}, out.Next.Players)
	require.Equal(t, 9, score(t, g, "last", bo), "the answer is still stored")
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.ErrorIs(t, err, game.ErrNotInGame, "bo is already out")
}

func kindsOf(ms []game.Milestone) []game.MilestoneKind {
	out := make([]game.MilestoneKind, len(ms))
	for i, m := range ms {
		out[i] = m.Kind
	}
	return out
}

func TestCheckRefusesOutBelowNamingNoSharedScore(t *testing.T) {
	require.NoError(t, check(drinkRound()), "positive first")

	def := drinkRound()
	def.Moves[0].OutBelow = "nope"
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"nope"`)
	require.Contains(t, err.Error(), "no score")

	def = drinkRound()
	def.Moves[0].OutBelow = "last" // per player
	err = check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "per player")
}

func TestOutBelowWithNoAskIsRefused(t *testing.T) {
	def := drinkRound()
	def.Moves[0].Ask, def.Moves[0].Sets = nil, ""
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "out_below")
	require.Contains(t, err.Error(), "asks nothing")
}
