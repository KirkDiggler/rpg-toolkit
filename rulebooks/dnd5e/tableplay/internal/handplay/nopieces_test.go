// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// noPieces is a game that keeps nothing on a board: pay a stake, then rounds of
// one move that asks, the shared score "bar" rising each round after the first,
// an answer below it putting its player out, the last one in taking the pot.
// Every number and name is a placeholder of ours.
func noPieces() handplay.Rules {
	return handplay.Rules{
		Play: game.Definition{
			ID:   "no-pieces",
			Name: "A game with no pieces (placeholder)",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: "pot"},
				{
					Word:  game.StepRepeat,
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
					Raise: []game.Raise{{Score: "bar", Amount: 1}},
					Steps: []game.Step{{Word: game.StepRound, Moves: []string{"try"}}},
				},
				{Word: game.StepSettle, From: "pot"},
			},
			Moves: []game.Move{
				{Name: "try", OnTurn: true, Ask: "check", Sets: "last", OutBelow: "bar"},
			},
			Scores: []game.Score{
				{Name: "pot"},
				{Name: "bar", PerHand: true, Start: 10}, // (placeholder)
				{Name: "last", PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
		},
	}
}

func TestAGameWithNoPiecesChecks(t *testing.T) {
	require.NoError(t, noPieces().Check())
	// the same rules build a table: nothing to deal onto, nothing to refuse.
	_, err := handplay.New(&handplay.NewInput{Rules: noPieces()})
	require.NoError(t, err)
}

func TestKeptWithoutPiecesIsRefused(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the rules without a Kept pass")

	r := noPieces()
	r.Kept = "kept"
	err := r.Check()
	require.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "Kept", "the message names the field")
	assert.Contains(t, err.Error(), "no pieces", "and why: the pieces have no place for it")
}

func TestAMoveWithVerbsButNoPiecesIsRefused(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the rules without verbs pass")

	r := noPieces()
	r.Verbs = []handplay.MoveVerbs{{Move: "try", Verb: handplay.VerbReveal, From: []string{"cup"}, To: "showing"}}
	err := r.Check()
	require.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "Verbs", "the message names the field")
	assert.Contains(t, err.Error(), "no pieces", "and why: there is nothing for a verb to act on")
}
