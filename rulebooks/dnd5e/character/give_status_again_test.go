// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// startsOverTonicBlock is the tonic whose status says a second giving starts over.
var startsOverTonicBlock = strings.Replace(tonicBlock, `"again":"refused"`, `"again":"starts over"`, 1)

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
// its own block (rpg-project#1932), whichever of the words it is.
func TestATonicsStatusSaysItsAgainInItsOwnBlock(t *testing.T) {
	startsOver := statusDefinition(t, packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", startsOverTonicBlock)), "tonic-1")
	keys := statusKeys(t, startsOver)
	assert.Contains(t, keys, "rounds", "the reader shows the status's keys")
	assert.NotContains(t, keys, "again", "the giving does not say it")
	assert.Contains(t, string(startsOver.Effect.Status.Defined), `"again":"starts over"`)

	refused := statusDefinition(t, packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", tonicBlock)), "tonic-1")
	assert.NotContains(t, statusKeys(t, refused), "again")
	assert.Contains(t, string(refused.Effect.Status.Defined), `"again":"refused"`)
}

// Test 6: saved and loaded, the definition after equals the one before.
func TestTheStartsOverTonicIsOfferedTheSameAfterTheLoad(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", startsOverTonicBlock))
	before := statusDefinition(t, c, "tonic-1")

	saved, err := c.ToData()
	require.NoError(t, err)
	loaded, err := LoadFromData(context.Background(), saved, events.NewEventBus())
	require.NoError(t, err)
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
