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

// bindShillelagh writes the enchantment the caster's club or quarterstaff in
// hand takes: the shillelagh status with her spellcasting ability. One such
// weapon is written into its With; two make the cast offer a choice of hand,
// and the status reads what each option adds (its hand and item).
// It reports false, binding nothing, for a caster with no spellcasting
// ability or no such weapon in hand.
func bindShillelagh(profile *actions.CastProfile, input CastDefinitionInput) bool {
	if input.SpellcastingAbility == "" {
		return false
	}
	var held []HeldWeapon
	for _, weapon := range input.HeldWeapons {
		if weapon.WeaponID != weapons.Club && weapon.WeaponID != weapons.Quarterstaff {
			continue
		}
		if weapon.Slot == "" || weapon.ItemID == "" {
			continue
		}
		held = append(held, weapon)
	}
	if len(held) == 0 {
		return false
	}
	effect := actions.CastEffect{Recipient: actions.CastRecipientCaster,
		Status: rulebookStatus(statusShillelagh, map[string]any{shillelaghAbility: string(input.SpellcastingAbility)})}
	if len(held) == 1 {
		effect.Status.With[shillelaghSlot] = held[0].Slot
		effect.Status.With[shillelaghItem] = held[0].ItemID
	} else {
		effect.WithByOption = map[string]map[string]any{}
		for _, weapon := range held {
			label := weapon.Name + " (" + weapon.Slot + ")"
			effect.WithByOption[weapon.Slot] = map[string]any{shillelaghSlot: weapon.Slot, shillelaghItem: weapon.ItemID}
			profile.Options = append(profile.Options, actions.CastOption{
				ID: weapon.Slot, Label: label,
				Description: "Imbue " + label + ": it deals 1d8 magical bludgeoning damage and uses the better of Strength or your spellcasting ability.",
			})
		}
	}
	profile.Effects = []actions.CastEffect{effect}
	return true
}
