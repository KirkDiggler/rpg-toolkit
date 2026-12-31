// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// ProficiencyNeeded is why option cannot be taken by a character holding
// weaponProfs and armorProfs, in a player's words ("needs Martial Weapons
// proficiency"), or "" when it can: an option that is not IfProficient
// always can, and one that is can when every weapon and armour among its
// items is covered by a proficiency held (weapons.Weapon.CoveredBy,
// armor.Armor.CoveredBy). It asks only what is held, never what gave it, so
// a Dwarf's combat training counts as a domain's does. The offer and the
// judge both read it: the offer to mark the option ([EquipmentOption]
// Unavailable), the judge through that mark.
func ProficiencyNeeded(option EquipmentOption, weaponProfs []proficiencies.Weapon, armorProfs []proficiencies.Armor) string {
	if !option.IfProficient {
		return ""
	}
	for _, item := range option.Items {
		if w, err := weapons.GetByID(item.ID); err == nil {
			if !slices.ContainsFunc(weaponProfs, w.CoveredBy) {
				return "needs " + givenWeapon(weaponCategory(w)).Title + " proficiency"
			}
			continue
		}
		if a, err := armor.GetByID(item.ID); err == nil && !slices.ContainsFunc(armorProfs, a.CoveredBy) {
			return "needs " + givenArmor(string(armorCategory(a))).Title + " proficiency"
		}
	}
	return ""
}

// weaponCategory is the category grant that would cover w: martial or
// simple.
func weaponCategory(w weapons.Weapon) string {
	if w.IsMartial() {
		return string(proficiencies.WeaponMartial)
	}
	return string(proficiencies.WeaponSimple)
}

// armorCategory is the grant that would cover a.
func armorCategory(a armor.Armor) proficiencies.Armor {
	switch a.Category {
	case armor.CategoryLight:
		return proficiencies.ArmorLight
	case armor.CategoryMedium:
		return proficiencies.ArmorMedium
	case armor.CategoryShield:
		return proficiencies.ArmorShields
	default:
		return proficiencies.ArmorHeavy
	}
}

// UnavailablePick is the judge's refusal of a pick of an unavailable
// option: its label and why, "Warhammer needs Martial Weapons proficiency".
func UnavailablePick(option EquipmentOption) string {
	label := option.Label
	if label == "" {
		label = "This option"
	}
	return label + " " + option.Unavailable
}
