// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// AssembleOffHandAttackInput supplies the compiled price for a two-weapon
// bonus attack. Equipment and attack evidence come from the character.
type AssembleOffHandAttackInput struct {
	Cost *combat.SpendProfile
}

// CanMakeOffHandAttack reports whether the character currently wields a light
// melee weapon in each hand.
func CanMakeOffHandAttack(c *Character) bool {
	if c == nil {
		return false
	}

	mainID, mainOK := lightMeleeWeaponID(c, SlotMainHand)
	offID, offOK := lightMeleeWeaponID(c, SlotOffHand)
	if !mainOK || !offOK {
		return false
	}

	if mainID == offID {
		return ownedQuantity(c, mainID) >= 2
	}
	return true
}

// errNoTwoLightWeapons is the words a two-weapon attack is refused in when
// the two hands do not hold two light melee weapons.
const errNoTwoLightWeapons = "two-weapon attack requires two light melee weapons"

// offHandSwing is the off-hand attack's swing: the off-hand weapon, as the
// two-weapon bonus attack.
func offHandSwing(c *Character, in *AssembleAttackInput) (combatActions.Definition, error) {
	definition, err := AssembleAttack(c, &AssembleAttackInput{Slot: SlotOffHand, Cost: in.Cost})
	if err != nil {
		return combatActions.Definition{}, err
	}
	definition.Attack.IsOffHandAttack = true
	return definition, nil
}

// AssembleOffHandAttack is [AssembleCapacityAttack] for
// [combat.CapacityOffHandAttack].
//
// Deprecated: call [AssembleCapacityAttack]; this stays until the nested
// modules that call it move to the pair.
func AssembleOffHandAttack(
	c *Character, input *AssembleOffHandAttackInput,
) (combatActions.Definition, error) {
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no two-weapon attack input")
	}
	return AssembleCapacityAttack(c, &AssembleCapacityAttackInput{
		Capacity: combat.CapacityOffHandAttack, Cost: input.Cost,
	})
}

func lightMeleeWeaponID(c *Character, slot InventorySlot) (string, bool) {
	itemID := c.equipmentSlots.Get(slot)
	if itemID == "" || ownedQuantity(c, itemID) <= 0 {
		return "", false
	}

	equipped := c.GetEquippedSlot(slot)
	if equipped == nil {
		return "", false
	}
	weapon := equipped.AsWeapon()
	if weapon == nil || !weapon.IsMelee() || !weapon.HasProperty(weapons.PropertyLight) {
		return "", false
	}
	return itemID, true
}

func ownedQuantity(c *Character, itemID string) int {
	quantity := 0
	for _, item := range c.inventory {
		if item.Equipment != nil && string(item.Equipment.EquipmentID()) == itemID {
			quantity += item.Quantity
		}
	}
	return quantity
}
