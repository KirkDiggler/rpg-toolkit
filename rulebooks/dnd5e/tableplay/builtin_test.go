// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// builtinWord is the word of the built-in contest, a PLACEHOLDER OF OURS, as is
// the status below.
const (
	builtinWord   = "drinking-contest" // (placeholder)
	builtinStatus = "tipsy"            // (placeholder)
)

func TestABuiltinContestIsAGameATableCanPlay(t *testing.T) {
	g, err := tableplay.BuiltinGame(builtinWord, builtinStatus)
	require.NoError(t, err)
	require.NotNil(t, g.Authored, "the contest is an authored game")
	assert.NotEmpty(t, g.ID)
	assert.NotEmpty(t, g.Name)

	settings := contestSettings()
	settings.Game = g
	data := newTable(t, settings, "alice") // NewSitting checks the game as written
	data.Button = "alice"
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	assert.Equal(t, g.ID, view.Game.ID)
}

func TestABuiltinContestsFailedDrinkGivesTheStatusNamed(t *testing.T) {
	g, err := tableplay.BuiltinGame(builtinWord, builtinStatus)
	require.NoError(t, err)
	var gave []game.Effect
	for _, e := range g.Authored.Play.On {
		if e.Request.Kind == tableplay.KindGiveStatus {
			gave = append(gave, e)
		}
	}
	require.Len(t, gave, 1)
	assert.Equal(t, game.AskFailed, gave[0].Moment)
	assert.Equal(t, game.ThePlayer, gave[0].To)
	var body struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(gave[0].Request.Body, &body))
	assert.Equal(t, builtinStatus, body.ID)

	other, err := tableplay.BuiltinGame(builtinWord, "other (placeholder)")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(other.Authored.Play.On[0].Request.Body, &body))
	assert.Equal(t, "other (placeholder)", body.ID, "the status is the one asked for, never remembered")
}

func TestABuiltinContestWithNoStatusGivesNone(t *testing.T) {
	g, err := tableplay.BuiltinGame(builtinWord, "")
	require.NoError(t, err)
	assert.Empty(t, g.Authored.Play.On)
}

func TestAnUnknownBuiltinWordIsRefusedByNameAndListsTheValidOnes(t *testing.T) {
	_, err := tableplay.BuiltinGame(builtinWord, "")
	require.NoError(t, err, "positive first: the known word is taken")

	_, err = tableplay.BuiltinGame("no-such-game", "")
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), "no-such-game")
	assert.Contains(t, err.Error(), builtinWord, "the refusal names the valid words")
}

func TestEachBuiltinGameIsAFreshCopy(t *testing.T) {
	a, err := tableplay.BuiltinGame(builtinWord, builtinStatus)
	require.NoError(t, err)
	require.NotEmpty(t, a.Authored.Play.Scores)
	a.Authored.Play.Scores[0].Name = "edited (placeholder)"
	a.Authored.Play.Moves[0].Name = "edited (placeholder)"
	b, err := tableplay.BuiltinGame(builtinWord, builtinStatus)
	require.NoError(t, err)
	assert.NotEqual(t, "edited (placeholder)", b.Authored.Play.Scores[0].Name)
	assert.NotEqual(t, "edited (placeholder)", b.Authored.Play.Moves[0].Name)
}
