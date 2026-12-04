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
var startsOverTonicBlock = strings.Replace(tonicBlock, `"again":"ignored"`, `"again":"starts over"`, 1)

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

// Test 5: a tonic whose status says starts over carries it in its effect, in
// the effect's JSON as an `again` key; the same tonic with ignored has no such
// key, read the same way.
func TestATonicWhoseStatusStartsOverSaysSoInItsEffect(t *testing.T) {
	startsOver := statusDefinition(t, packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", startsOverTonicBlock)), "tonic-1")
	assert.Equal(t, actions.StatusAgainStartsOver, startsOver.Effect.Status.Again)
	keys := statusKeys(t, startsOver)
	assert.Contains(t, keys, "again")
	assert.JSONEq(t, `"starts over"`, string(keys["again"]))

	ignored := statusDefinition(t, packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", tonicBlock)), "tonic-1")
	ignoredKeys := statusKeys(t, ignored)
	assert.Contains(t, ignoredKeys, "rounds", "the reader shows the status's keys")
	assert.NotContains(t, ignoredKeys, "again", "an ignored answer is left out")
}

// Test 6: saved and loaded, the definition after equals the one before, Again
// included.
func TestTheStartsOverTonicIsOfferedTheSameAfterTheLoad(t *testing.T) {
	c := packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", startsOverTonicBlock))
	before := statusDefinition(t, c, "tonic-1")
	require.Equal(t, actions.StatusAgainStartsOver, before.Effect.Status.Again)

	saved, err := c.ToData()
	require.NoError(t, err)
	loaded, err := LoadFromData(context.Background(), saved, events.NewEventBus())
	require.NoError(t, err)
	_, err = loaded.StartTurn(context.Background(), &StartTurnInput{TurnNumber: 1, Speed: 30})
	require.NoError(t, err)
	after := statusDefinition(t, loaded, "tonic-1")
	assert.Equal(t, before, after)
	assert.Equal(t, actions.StatusAgainStartsOver, after.Effect.Status.Again)
}

// Test 7: a thing that gives a status, stored before the word was carried (the
// golden was taken from origin/main before this change), loads and saves byte
// for byte, and offers an effect that says ignored.
func TestAThingStoredBeforeTheAnswerWasCarriedLoadsAndSavesByteForByte(t *testing.T) {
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

	startsOver := statusDefinition(t, packOwner(t, events.NewEventBus(), effectItem(t, "tonic-1", startsOverTonicBlock)), "tonic-1")
	require.Equal(t, actions.StatusAgainStartsOver, startsOver.Effect.Status.Again, "the reader answers starts over for a thing that says it")
	assert.Equal(t, actions.StatusAgainIgnored, statusDefinition(t, c, "tonic-1").Effect.Status.Again, "and ignored for the stored thing")
}
