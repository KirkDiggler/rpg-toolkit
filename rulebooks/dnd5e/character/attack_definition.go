// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/weaponattack"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// AssembleAttackInput identifies the equipped weapon to compile, plus the
// optional price chosen by the caller's action-economy policy. The grip is
// not an input: it is decided from what the other hand holds ([gripOf]).
type AssembleAttackInput struct {
	Slot InventorySlot
	Cost *combat.SpendProfile
}

// AssembleAttack derives an inert shared attack definition from a character's
// sheet and equipped weapon. It compiles static evidence only; situational
// effects continue to contribute through resolution chains.
func AssembleAttack(c *Character, in *AssembleAttackInput) (combatActions.Definition, error) {
	if c == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no character to assemble an attack for")
	}
	if in == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no attack input")
	}

	weapon, unarmed, err := equippedWeapon(c, in.Slot)
	if err != nil {
		return combatActions.Definition{}, err
	}

	return assembleWeaponAttack(c, weapon, unarmed, in)
}

// assembleWeaponAttack hands the character's own numbers to the shared
// assembly. The character is the [weaponattack.Wielder] — it already answers
// all three of that interface's questions — and the one thing only this
// package can work out, what the other hand holds, is read here once
// ([Character.otherHand]) and passed down: the weapon there, for the weapon
// context, and the grip it leaves ([gripOf]).
func assembleWeaponAttack(
	c *Character,
	weapon *weapons.Weapon,
	unarmed bool,
	in *AssembleAttackInput,
) (combatActions.Definition, error) {
	other := c.otherHand(in.Slot)
	return weaponattack.Assemble(&weaponattack.Input{
		Wielder:          c,
		Weapon:           weapon,
		TwoHanded:        gripOf(weapon, other),
		Cost:             in.Cost,
		OffHandWeaponRef: other.weaponRef(),
		Slot:             string(in.Slot),
		AlwaysProficient: unarmed,
	})
}

// heldOpposite is what the hand opposite the attacking one holds: nothing
// at all (Empty), or an item, which may be a weapon (Weapon non-nil). A
// slot that is not a hand has no opposite, and reads as neither empty nor a
// weapon.
type heldOpposite struct {
	Empty  bool
	Weapon *weapons.Weapon
}

// otherHand reads the hand opposite slot: the one place the character's
// hands are read for an attack. A slot that names an item the inventory does
// not hold is not empty: something is said to be there.
func (c *Character) otherHand(slot InventorySlot) heldOpposite {
	var other InventorySlot
	switch slot {
	case SlotMainHand:
		other = SlotOffHand
	case SlotOffHand:
		other = SlotMainHand
	default:
		return heldOpposite{}
	}
	if c.equipmentSlots.Get(other) == "" {
		return heldOpposite{Empty: true}
	}
	return heldOpposite{Weapon: c.GetEquippedSlot(other).AsWeapon()}
}

// weaponRef is the ref of the weapon held opposite, nil when none is.
func (h heldOpposite) weaponRef() *core.Ref {
	if h.Weapon == nil {
		return nil
	}
	return refs.Weapons.ByID(string(h.Weapon.ID))
}

// gripOf is whether weapon is wielded in two hands beside what the other
// hand holds. A versatile weapon is wielded in two hands when the other hand
// is empty (no weapon, no shield, nothing held); with anything there it is
// in one hand.
//
// Two hands when the other hand is free is the DEFAULT, not the rule: the
// rules give the grip to the wielder, and choosing it can cost something.
// Today it costs a Dueling fighter with a versatile weapon and no shield
// their +2: a longsword that was 1d8 + 2 is 1d10, because Dueling reads
// one hand. The wielder's choice is rpg-project#2041, a wield preference
// stored with the equipment and read here; it is not built, and nothing
// here picks the better grip for the wielder. A weapon that is not
// versatile is never put in two hands here: a two-handed weapon already is
// (weaponattack reads its property), and a one-handed weapon or an unarmed
// strike stays in one.
func gripOf(weapon *weapons.Weapon, other heldOpposite) bool {
	return weapon != nil && weapon.HasProperty(weapons.PropertyVersatile) && other.Empty
}

func equippedWeapon(c *Character, slot InventorySlot) (*weapons.Weapon, bool, error) {
	if slot == "" {
		return nil, false, rpgerr.New(rpgerr.CodeInvalidArgument, "no equipment slot named")
	}

	equipped := c.GetEquippedSlot(slot)
	if equipped == nil {
		itemID := c.equipmentSlots.Get(slot)
		if itemID == "" {
			switch slot {
			case SlotMainHand, SlotOffHand:
				weapon := weapons.SpecialWeapons[weapons.UnarmedStrike]
				return &weapon, true, nil
			default:
				return nil, false, rpgerr.Newf(rpgerr.CodeInvalidArgument, "%q holds no weapon", slot)
			}
		}
		return nil, false, rpgerr.Newf(
			rpgerr.CodeInvalidArgument, "%q names %q which is not in the inventory", slot, itemID)
	}

	weapon := equipped.AsWeapon()
	if weapon == nil {
		return nil, false, rpgerr.Newf(rpgerr.CodeInvalidArgument, "%q holds no weapon", slot)
	}
	return weapon, false, nil
}
