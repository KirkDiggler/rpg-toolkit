// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
)

// SheetFacts is what the character's sheet says about it, in one call: the
// facts the courier and session's status reads give a held status (whether
// it wears armor, its hands, its numbers) beside its sheet armor class, spell
// save DC and hit points. See [contributions.SheetFacts] for each field.
//
// It reads the sheet only — no status, condition or bus — so it cannot fail.
// Each call returns new values the caller may change.
func (c *Character) SheetFacts() contributions.SheetFacts {
	worn := c.GetEquippedSlot(SlotArmor).AsArmor()
	mainItem, mainHand := c.handFacts(SlotMainHand)
	offItem, offHand := c.handFacts(SlotOffHand)
	return contributions.SheetFacts{
		Armored:      contributions.Known(worn != nil && worn.Category != armor.CategoryShield),
		Shield:       contributions.Known(c.HasShieldEquipped()),
		ArmorClass:   c.SheetAC().Total,
		Numbers:      c.Numbers(),
		SpellSaveDC:  c.SpellSaveDC(),
		HitPoints:    c.GetHitPoints(),
		MaxHitPoints: c.GetMaxHitPoints(),
		MainHand:     contributions.Known(mainHand),
		OffHand:      contributions.Known(offHand),
		MainHandItem: contributions.Known(mainItem),
		OffHandItem:  contributions.Known(offItem),
	}
}

// handFacts is the item id slot names and what the hand holds: empty when
// the slot names nothing, shield or weapon by the inventory's item, and other
// for an item that is neither or one the inventory does not hold.
func (c *Character) handFacts(slot InventorySlot) (string, contributions.Hand) {
	id := c.equipmentSlots.Get(slot)
	if id == "" {
		return "", contributions.HandEmpty
	}
	held := c.GetEquippedSlot(slot)
	if a := held.AsArmor(); a != nil && a.Category == armor.CategoryShield {
		return id, contributions.HandShield
	}
	if held.AsWeapon() != nil {
		return id, contributions.HandWeapon
	}
	return id, contributions.HandOther
}
