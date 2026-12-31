// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package armor

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"

// CoveredBy reports whether a single armour-proficiency grant covers this
// armour: light, medium and heavy armour each by their own grant, a shield
// by shields. The armour twin of weapons.Weapon.CoveredBy.
func (a Armor) CoveredBy(grant proficiencies.Armor) bool {
	switch a.Category {
	case CategoryLight:
		return grant == proficiencies.ArmorLight
	case CategoryMedium:
		return grant == proficiencies.ArmorMedium
	case CategoryHeavy:
		return grant == proficiencies.ArmorHeavy
	case CategoryShield:
		return grant == proficiencies.ArmorShields
	default:
		return false
	}
}
