// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// The cleric's reaction statuses hold no count (rpg-project#1964): a
// holder's uses of warding_flare and wrath_of_the_storm are a pool of
// that name on its own sheet, which an offer's cost names under
// status.PoolCost. These fixtures put that pool on a sheet a test already
// builds; a test that drafts a cleric gets it from the draft
// (OfferPoolCostSuite).

// flareUses and stormUses are the two pools.
const (
	flareUses = resources.WardingFlare
	stormUses = resources.WrathOfTheStorm
)

// withPool is d holding n of n in the pool key on its sheet.
func withPool(d *character.Data, key coreResources.ResourceKey, n int) *character.Data {
	if d.Resources == nil {
		d.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{}
	}
	d.Resources[key] = character.RecoverableResourceData{Current: n, Maximum: n}
	return d
}

// pooled is p, a character, holding n of n in the pool key on its sheet.
func pooled(p Participant, key coreResources.ResourceKey, n int) Participant {
	withPool(p.Character, key, n)
	return p
}

// poolLeft is what out wrote back of id's pool key, or -1 when it wrote
// nothing of id or id holds no such pool.
func poolLeft(out *Output, id string, key coreResources.ResourceKey) int {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID != id {
			continue
		}
		if pool, ok := sheet.Resources[key]; ok {
			return pool.Current
		}
	}
	return -1
}
