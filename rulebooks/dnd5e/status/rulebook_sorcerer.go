// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// sorcererDraconicResilience is the Draconic Bloodline sorcerer's Draconic
// Resilience (2014, level 1): while it wears no armor its armor class is
// 13 + its Dexterity modifier, and its hit point maximum rises by 1 for
// each sorcerer level (rpg-project#2004).
//
// The armor class is a [Bonus] of 3 on the unarmored sheet's own 10 +
// Dexterity, the shape Unarmored Defense chose, not a [Base] of 13 +
// Dexterity: the sheet's total already counts a held shield, and a Base
// replaces that total, so it would drop the shield. A shield still adds,
// as the rule says. In armor the When does not apply and nothing changes.
//
// A departure while two unarmored formulas can be held: 5e has a creature
// with two ways to work out its armor class use one of them, and a Bonus
// adds to the other's instead. No character can hold this beside
// Unarmored Defense today (a barbarian or monk multiclass cannot be built),
// and mage armor is not a status; whichever arrives first must not stack
// with this.
//
// The hit point raise reads "sorcerer_level", the holder's levels in the
// class; a holder with none is refused rather than read as level 0.
var sorcererDraconicResilience = Status{
	Name:  "draconic_resilience",
	Title: "Draconic Resilience",
	Detail: "While you wear no armor, your armor class is 13 + your Dexterity modifier. " +
		"Your hit point maximum rises by 1 for each sorcerer level.",
	Again: effects.Ignore,
	Effects: []Effect{
		{
			Name: "dragon scales", On: []effects.Subject{ArmorClass},
			When: []effects.When{{FacetArmored: {No}}},
			Do:   []Do{Bonus{Amount: 3}},
		},
		{
			Name: "draconic toughness", On: []effects.Subject{MaxHitPoints},
			Do: []Do{Bonus{AmountFrom: "sorcerer_level"}},
		},
	},
}

// sorcererDragonAncestor is the Draconic Bloodline's Dragon Ancestor (2014,
// sorcerer 1), given by its row (rpg-project#2084). It is a mark: its pick
// is a dragon type, a kind of choice that does not exist, and what it
// gives at levels 1 to 3 (Draconic, and a doubled proficiency bonus on a
// Charisma check with a dragon) follows the pick. Until then its detail
// says it is not in play.
var sorcererDragonAncestor = Status{
	Name:  "dragon_ancestor",
	Title: "Dragon Ancestor",
	Detail: NotInPlayWords + " Will let you choose a type of dragon as your ancestor. You speak, read and write Draconic, " +
		"and your proficiency bonus is doubled for a Charisma check made to interact with dragons.",
	Again: effects.Ignore,
}

// sorcererStatuses is the sorcerer's features as the rulebook's statuses:
// Draconic Resilience and Dragon Ancestor, which the Draconic Bloodline's
// level 1 row gives.
func sorcererStatuses() []Status {
	return []Status{sorcererDraconicResilience, sorcererDragonAncestor}
}
