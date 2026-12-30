// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"slices"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// givePool puts a pool on the sheet under key, for a test that needs a pool
// no row gives (or a row's pool at a count no rest would leave). It is the
// one way a test writes a pool onto a sheet: the sheet itself hands none out.
// The resource is copied, its lines included, so the test keeps no hold on
// what the sheet holds.
func givePool(c *Character, key coreResources.ResourceKey, r pools.Resource) {
	if c.resources == nil {
		c.resources = pools.Pool{}
	}
	r.Refills = slices.Clone(r.Refills)
	c.resources[string(key)] = r
}

// heldPool reads the pool the sheet holds under key, as a copy; the zero
// resource when the sheet holds none. Use ResourceStatus to tell a missing
// pool from an empty one.
func heldPool(c *Character, key coreResources.ResourceKey) pools.Resource {
	r := c.resources[string(key)]
	r.Refills = slices.Clone(r.Refills)
	return r
}

// fillsOnBothRests is the two refill lines of a pool a short rest and a long
// rest each fill all the way, written out as a row writes them.
func fillsOnBothRests() []pools.Refill {
	return []pools.Refill{
		{On: string(status.ShortRest), Fill: pools.Amount{All: true}},
		{On: string(status.LongRest), Fill: pools.Amount{All: true}},
	}
}

// fillsOnLongRest is the one refill line of a pool a long rest fills all
// the way and a short rest does not.
func fillsOnLongRest() []pools.Refill {
	return []pools.Refill{{On: string(status.LongRest), Fill: pools.Amount{All: true}}}
}
