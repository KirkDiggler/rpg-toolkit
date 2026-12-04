// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package magicitems_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// draughtBlock is a healing draught as an author writes it: no slot, one
// charge that never refills, and what its carrier may do with it.
const draughtBlock = `{"name": "Healing draught", "charges": {"max": 1},
	"lets": [{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1}}]}`

// Test 1: an item with no slot, one grant and one pool is valid and compiles
// from the author's block.
func TestAnItemWithNoSlotOneGrantAndOnePoolIsValidAndCompiles(t *testing.T) {
	d := mustCompile(t, "healing-draught", draughtBlock)

	assert.Empty(t, d.Slots, "nothing says where it is worn")
	assert.Equal(t, map[string]magicitems.Pool{"charges": {Maximum: 1}}, d.Pools)
	require.Contains(t, d.Grants, "second-wind")
	assert.Equal(t, "charges", d.Grants["second-wind"].Pool)
	assert.Equal(t, 1, d.Grants["second-wind"].Uses)
	assert.Empty(t, d.Pools["charges"].RestoreOn, "no refills word: the charge never comes back")
	require.NoError(t, d.Validate())
	assert.False(t, d.Carried(), "a thing used from the pack is not only carried")

	t.Run("a grant with no pool is valid too", func(t *testing.T) {
		d := mustCompile(t, "plain", `{"name": "Whistle", "lets": [{"use": "second wind", "with": {"level": 1}}]}`)
		require.NoError(t, d.Validate())
		assert.Empty(t, d.Pools)
	})

	t.Run("a pool that refills is valid", func(t *testing.T) {
		d := mustCompile(t, "tonic", `{"name": "Tonic", "charges": {"max": 2, "refills": {"on": ["short rest"]}},
			"lets": [{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1}}]}`)
		require.NoError(t, d.Validate())
		assert.Equal(t, []coreResources.ResetType{coreResources.ResetShortRest}, d.Pools["charges"].RestoreOn)
	})
}

// Test 2: what is still refused, each with a sentence that names the item.
func TestWhatIsStillRefusedWithAGrantOrAPoolNamesTheItem(t *testing.T) {
	t.Run("a slot and no grants", func(t *testing.T) {
		d := cloakDescription()
		d.Grants, d.Pools = nil, nil
		err := d.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), `item "Lieutenant's cloak" grants nothing: it names no grant`)
	})

	t.Run("no slot, a pool and no grant: described", func(t *testing.T) {
		d := cloakDescription()
		d.Slots, d.Grants = nil, nil
		err := d.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), `item "Lieutenant's cloak" keeps charges that nothing can spend: it names no grant to spend them on`)
	})

	t.Run("no slot, a pool and no grant: written", func(t *testing.T) {
		_, err := compile(t, "flask", `{"name": "Flask", "charges": {"max": 1}}`)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `item "flask"`)
		assert.Contains(t, err.Error(), `item "Flask" keeps charges that nothing can spend: it names no grant to spend them on`)
	})

	t.Run("a slot and no grants: written", func(t *testing.T) {
		_, err := compile(t, "cloak", `{"name": "Cloak", "slot": "cloak"}`)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `item "cloak"`)
	})
}
