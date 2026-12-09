// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func TestAGameWithNoPiecesRefusesWhatWouldDoNothing(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the game as it stands passes")

	t.Run("a setup step", func(t *testing.T) {
		r := noPieces()
		r.Play.Steps = append([]game.Step{{Word: game.StepSetup, Do: []string{"lay-table"}}}, r.Play.Steps...)
		err := r.Check()
		require.ErrorIs(t, err, handplay.ErrBadRules)
		assert.Contains(t, err.Error(), "setup step", "the table has no verb to carry one out")
	})
	t.Run("a move with no ask", func(t *testing.T) {
		r := noPieces()
		r.Play.Moves = append(r.Play.Moves, game.Move{Name: "idle", OnTurn: true})
		r.Play.Steps[1].Steps[0].Moves = []string{"try", "idle"}
		err := r.Check()
		require.ErrorIs(t, err, handplay.ErrBadRules)
		assert.Contains(t, err.Error(), `"idle"`, "the message names the move")
		assert.Contains(t, err.Error(), "no Ask")
	})
	t.Run("pieces that only start", func(t *testing.T) {
		r := noPieces()
		r.Pieces.Start = []pieces.Holding{{Source: "d6", Count: 1, Place: "cup"}}
		err := r.Check()
		require.ErrorIs(t, err, handplay.ErrBadRules, "a start is pieces, not none: it is checked as pieces")
		assert.NotContains(t, err.Error(), "no pieces")
	})
	t.Run("pieces that only have a source", func(t *testing.T) {
		r := noPieces()
		r.Pieces.Sources = []pieces.Source{{ID: "d6", Kind: pieces.KindDie, Faces: []pieces.Face{{Name: "1", Value: 1}}}}
		err := r.Check()
		require.ErrorIs(t, err, handplay.ErrBadRules, "a source is pieces, not none: Kept is then wanted")
		assert.Contains(t, err.Error(), "Kept is empty")
	})
}
