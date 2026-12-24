// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// HeldWeapon is one equipped weapon candidate supplied by the caster's sheet.
// Content decides eligibility; session and the client do not encode that rule.
type HeldWeapon struct {
	Slot     string
	ItemID   string
	WeaponID weapons.WeaponID
	Name     string
}

// The shillelagh status's holes: the hand ("slot") and the item in it
// ("item") the enchantment is on, and the caster's spellcasting ability.
const (
	shillelaghSlot    = "slot"
	shillelaghItem    = "item"
	shillelaghAbility = "ability"
)

// bindShillelagh gives the caster the shillelagh status for the club or
// quarterstaff she holds, with her spellcasting ability. One such weapon is
// written into the giving; two make the cast offer a choice of hand, each
// option writing its own hand and item. It reports false, and binds nothing,
// for a caster with no spellcasting ability or no such weapon in hand.
func bindShillelagh(profile *actions.CastProfile, input CastDefinitionInput) bool {
	if input.SpellcastingAbility == "" {
		return false
	}
	type held struct{ slot, item, label string }
	var candidates []held
	for _, weapon := range input.HeldWeapons {
		if weapon.WeaponID != weapons.Club && weapon.WeaponID != weapons.Quarterstaff {
			continue
		}
		if weapon.Slot == "" || weapon.ItemID == "" {
			continue
		}
		candidates = append(candidates, held{slot: weapon.Slot, item: weapon.ItemID, label: weapon.Name + " (" + weapon.Slot + ")"})
	}
	if len(candidates) == 0 {
		return false
	}
	effect := give(actions.CastRecipientCaster, statusShillelagh,
		map[string]any{shillelaghAbility: string(input.SpellcastingAbility)})
	if len(candidates) == 1 {
		effect.Status.With[shillelaghSlot] = candidates[0].slot
		effect.Status.With[shillelaghItem] = candidates[0].item
	} else {
		effect.WithByOption = map[string]map[string]any{}
		for _, weapon := range candidates {
			profile.Options = append(profile.Options, actions.CastOption{
				ID: weapon.slot, Label: weapon.label,
				Description: "Imbue " + weapon.label + ": it deals 1d8 magical bludgeoning damage and uses the better of Strength or your spellcasting ability.",
			})
			effect.WithByOption[weapon.slot] = map[string]any{shillelaghSlot: weapon.slot, shillelaghItem: weapon.item}
		}
	}
	profile.Effects = []actions.CastEffect{effect}
	return true
}
