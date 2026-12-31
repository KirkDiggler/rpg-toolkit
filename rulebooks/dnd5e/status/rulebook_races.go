// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// raceDwarvenToughness is the Hill Dwarf's Dwarven Toughness (2014): her
// hit point maximum rises by 1, and by 1 again every level she gains
// (rpg-project#2089). It answers the hit point maximum as Draconic
// Resilience does, read from "level", the holder's character level, so a
// level taken raises it and nothing is stored in the sheet's base. Its
// race's trait row names it (races.Trait.Status).
var raceDwarvenToughness = Status{
	Name:   "dwarven_toughness",
	Title:  "Dwarven Toughness",
	Detail: "Your hit point maximum rises by 1 for each level you have.",
	Again:  effects.Ignore,
	Effects: []Effect{
		{
			Name: "dwarven toughness", On: []effects.Subject{MaxHitPoints},
			Do: []Do{Bonus{AmountFrom: "level"}},
		},
	},
}

// racesStatuses is the races' traits that play as statuses and are no
// sense (the senses are [sensesStatuses]): Dwarven Toughness.
func racesStatuses() []Status {
	return []Status{raceDwarvenToughness}
}
