// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package magicitems_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

func keyDescription() magicitems.Description {
	return magicitems.Description{
		Ref:  core.Ref{Module: "site", Type: "items", ID: "brass-key"},
		Name: "Brass key",
	}
}

// A carried item: no slot, no grant, no pool.
func TestAnItemWithNoSlotNoGrantAndNoPoolIsValidAndCompiles(t *testing.T) {
	item, err := magicitems.New("brass-key-1", keyDescription(), madKing())
	require.NoError(t, err)
	require.NoError(t, item.Validate())
	assert.Empty(t, item.Left)

	d := mustCompile(t, "brass-key", `{"name": "Brass key"}`)
	assert.Equal(t, keyDescription(), d)
	assert.Empty(t, d.Slots)
	assert.Empty(t, d.Grants)
	assert.Empty(t, d.Pools)
}

func TestACarriedItemKeepsItsUniqueWord(t *testing.T) {
	d := mustCompile(t, "brass-key", `{"name": "Brass key", "unique": true}`)
	assert.True(t, d.Unique)
}

func TestACarriedItemRoundTripsThroughJSON(t *testing.T) {
	item, err := magicitems.New("brass-key-1", keyDescription(), madKing())
	require.NoError(t, err)
	raw, err := json.Marshal(item)
	require.NoError(t, err)

	var back magicitems.Data
	require.NoError(t, json.Unmarshal(raw, &back))
	require.NoError(t, back.Validate())
	assert.Equal(t, item, back)
}

// A slot keeps today's rules: it still needs something to let.
func TestAnItemWithASlotStillNeedsSomethingToLet(t *testing.T) {
	_, err := compile(t, "cloak", `{"name": "Cloak", "slot": "cloak"}`)
	require.Error(t, err)

	d := cloakDescription()
	d.Grants, d.Pools = nil, nil
	require.Error(t, d.Validate())
}
