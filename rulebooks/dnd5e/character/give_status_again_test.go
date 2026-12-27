// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// statusKeys is the reader every again below is read with: the keys of the
// status as the definition's effect is written, not of the block inside it.
func statusKeys(t *testing.T, def *actions.Definition) map[string]json.RawMessage {
	t.Helper()
	require.NotNil(t, def.Effect)
	require.NotNil(t, def.Effect.Status)
	raw, err := json.Marshal(def.Effect.Status)
	require.NoError(t, err)
	keys := map[string]json.RawMessage{}
	require.NoError(t, json.Unmarshal(raw, &keys))
	return keys
}

// Test 5: a tonic's effect carries no again of its own: its status says it in
// the game (rpg-project#1932), whichever of the words it is, and the giving
// is the same either way.
func TestATonicsStatusSaysItsAgainInTheGame(t *testing.T) {
	startsOver := statusDefinition(t, bullsOwner(t, tonicBlock, "starts over"), "tonic-1")
	keys := statusKeys(t, startsOver)
	assert.Contains(t, keys, "rounds", "the reader shows the status's keys")
	assert.NotContains(t, keys, "again", "the giving does not say it")

	refused := statusDefinition(t, bullsOwner(t, tonicBlock, "refused"), "tonic-1")
	assert.NotContains(t, statusKeys(t, refused), "again")
	assert.Equal(t, startsOver.Effect, refused.Effect, "what a second giving does is the game's, not the giving's")
}

// Test 6: saved and loaded, the definition after equals the one before.
func TestTheStartsOverTonicIsOfferedTheSameAfterTheLoad(t *testing.T) {
	c := bullsOwner(t, tonicBlock, "starts over")
	before := statusDefinition(t, c, "tonic-1")

	saved, err := c.ToData()
	require.NoError(t, err)
	loaded, err := LoadFromData(context.Background(), saved, events.NewEventBus())
	require.NoError(t, err)
	loaded.ReadStatusesIn(bullsGame(t, "starts over"))
	_, err = loaded.StartTurn(context.Background(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	assert.Equal(t, before, statusDefinition(t, loaded, "tonic-1"))
}

// Test 7: a stored thing that gives a status loads and saves byte for byte.
func TestAStoredStatusThingLoadsAndSavesByteForByte(t *testing.T) {
	golden, err := os.ReadFile("testdata/status_tonic_before_again.golden.json")
	require.NoError(t, err)
	var stored magicitems.Data
	require.NoError(t, json.Unmarshal(golden, &stored))

	c := packOwner(t, events.NewEventBus(), stored)
	saved, err := c.ToData()
	require.NoError(t, err)
	rows := authoredOf(saved)
	require.Len(t, rows, 1)
	again, err := json.Marshal(rows[0])
	require.NoError(t, err)
	assert.Equal(t, string(golden), string(again))
}
