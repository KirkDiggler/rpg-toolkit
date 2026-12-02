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

const needsASlot = "an item that lets its holder do something needs a slot to be worn in"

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

// A grant or a pool with no slot is half an item.
func TestAGrantOrAPoolWithNoSlotIsRefusedSayingItNeedsASlot(t *testing.T) {
	withGrant := cloakDescription()
	withGrant.Slots = nil
	withPool := cloakDescription()
	withPool.Slots = nil
	withPool.Grants = nil

	for name, d := range map[string]magicitems.Description{"grant and pool": withGrant, "pool alone": withPool} {
		t.Run(name, func(t *testing.T) {
			err := d.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), needsASlot)
			assert.Contains(t, err.Error(), `"Lieutenant's cloak"`)
		})
	}

	t.Run("grant alone", func(t *testing.T) {
		d := cloakDescription()
		d.Slots, d.Pools = nil, nil
		for name, g := range d.Grants {
			g.Pool, g.Uses = "", 0
			d.Grants[name] = g
		}
		err := d.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), needsASlot)
	})
}

func TestACompiledBlockWithLetsOrChargesAndNoSlotIsRefusedSayingItNeedsASlot(t *testing.T) {
	blocks := map[string]string{
		"lets":    `{"name": "Cloak", "lets": [{"use": "second wind", "with": {"level": 1}}]}`,
		"charges": `{"name": "Cloak", "charges": {"max": 1}}`,
		"both": `{"name": "Cloak", "charges": {"max": 1, "refills": {"on": ["long rest"]}},
			"lets": [{"use": "second wind", "with": {"level": 1}, "cost": {"charges": 1}}]}`,
	}
	for name, block := range blocks {
		t.Run(name, func(t *testing.T) {
			_, err := compile(t, "cloak", block)
			require.Error(t, err)
			assert.Contains(t, err.Error(), needsASlot)
			assert.Contains(t, err.Error(), `item "cloak"`)
		})
	}
}

// A slot keeps today's rules: it still needs something to let.
func TestAnItemWithASlotStillNeedsSomethingToLet(t *testing.T) {
	_, err := compile(t, "cloak", `{"name": "Cloak", "slot": "cloak"}`)
	require.Error(t, err)

	d := cloakDescription()
	d.Grants, d.Pools = nil, nil
	require.Error(t, d.Validate())
}
