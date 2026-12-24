// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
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

// bindShillelagh writes the enchantment the caster's club or quarterstaff in
// hand takes: the shillelagh condition, and beside it the shillelagh status
// with her spellcasting ability. One such weapon is written into both; two
// make the cast offer a choice of hand, which the condition reads by its
// option key and the status by what each option adds (its hand and item).
// It reports false, binding nothing, for a caster with no spellcasting
// ability or no such weapon in hand.
func bindShillelagh(profile *actions.CastProfile, input CastDefinitionInput) bool {
	if input.SpellcastingAbility == "" {
		return false
	}
	config := conditions.ShillelaghConfig{Ability: input.SpellcastingAbility}
	for _, weapon := range input.HeldWeapons {
		if weapon.WeaponID != weapons.Club && weapon.WeaponID != weapons.Quarterstaff {
			continue
		}
		if weapon.Slot == "" || weapon.ItemID == "" {
			continue
		}
		label := weapon.Name + " (" + weapon.Slot + ")"
		config.Weapons = append(config.Weapons, conditions.HeldWeapon{Slot: weapon.Slot, ItemID: weapon.ItemID, Label: label})
	}
	if len(config.Weapons) == 0 {
		return false
	}
	effect := actions.CastEffect{Recipient: actions.CastRecipientCaster, Ref: *refs.Conditions.Shillelagh(),
		Status: rulebookStatus(statusShillelagh, map[string]any{shillelaghAbility: string(input.SpellcastingAbility)})}
	if len(config.Weapons) == 1 {
		config.WeaponSlot = config.Weapons[0].Slot
		effect.Status.With[shillelaghSlot] = config.Weapons[0].Slot
		effect.Status.With[shillelaghItem] = config.Weapons[0].ItemID
	} else {
		effect.OptionKey = "weapon_slot"
		effect.WithByOption = map[string]map[string]any{}
		for _, weapon := range config.Weapons {
			effect.WithByOption[weapon.Slot] = map[string]any{shillelaghSlot: weapon.Slot, shillelaghItem: weapon.ItemID}
			profile.Options = append(profile.Options, actions.CastOption{
				ID: weapon.Slot, Label: weapon.Label,
				Description: "Imbue " + weapon.Label + ": it deals 1d8 magical bludgeoning damage and uses the better of Strength or your spellcasting ability.",
			})
		}
	}
	// This structure contains only strings and slices, so marshaling cannot fail.
	effect.Parameters, _ = json.Marshal(config)
	profile.Effects = []actions.CastEffect{effect}
	return true
}
