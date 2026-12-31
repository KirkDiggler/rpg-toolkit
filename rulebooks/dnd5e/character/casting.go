// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// CastDefinition compiles content with this character's current casting facts.
// Knowing or preparing the spell is the caller's access check.
func (c *Character) CastDefinition(id spells.Spell) *actions.Definition {
	input := spells.CastDefinitionInput{Spell: id, SpellSaveDC: c.SpellSaveDC()}
	class := classes.ClassData[c.classID]
	if class != nil && class.SpellcastingAbility != "" {
		ability := class.SpellcastingAbility
		input.SpellcastingAbility = ability
		input.SpellAttackBonus = c.ProficiencyBonus() + c.GetAbilityModifier(ability)
		input.HealingModifiers = []healing.Modifier{{Source: events.RollSource{
			Ref:  &core.Ref{Module: refs.Module, Type: refs.TypeAbilities, ID: string(ability)},
			Name: ability.Display(), Label: "Spellcasting modifier", SourceID: c.id,
		}, Amount: c.GetAbilityModifier(ability)}}
		if data := spells.GetData(id); data != nil && c.holdsStatus(refs.Statuses.DiscipleOfLife().ID) {
			input.HealingModifiers = append(input.HealingModifiers, features.DiscipleOfLife(healing.Context{Spell: true, SpellLevel: data.Level}, c.id)...)
		}
	}
	for _, slot := range []InventorySlot{SlotMainHand, SlotOffHand} {
		equipped := c.GetEquippedSlot(slot)
		if equipped == nil {
			continue
		}
		weapon := equipped.AsWeapon()
		if weapon == nil {
			continue
		}
		input.HeldWeapons = append(input.HeldWeapons, spells.HeldWeapon{Slot: string(slot), ItemID: c.equipmentSlots.Get(slot), WeaponID: weapon.ID, Name: weapon.Name})
	}
	return spells.CastDefinition(input)
}

// holdsStatus is whether the sheet holds the status called id. Disciple of
// Life is a mark the Life Domain's row gives and a cast reads by its id:
// whoever holds it heals the more, and nothing else names the domain.
func (c *Character) holdsStatus(id string) bool {
	for _, held := range c.statuses {
		if held.ID == id {
			return true
		}
	}
	return false
}
