// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// The bonus melee attack: one melee weapon attack made as a bonus action with
// the main-hand weapon, spent from [combat.CapacityBonusMeleeAttack], which a
// held status's grant banks (Frenzy; Great Weapon Master's attack after a
// critical hit or a kill). An empty main hand is an unarmed strike, a melee
// weapon attack in 2014.
//
// It is its own capacity, not the off-hand attack (the other hand's light
// weapon, banked by the Attack action) or the Martial Arts bonus attack (an
// unarmed strike banked by a qualifying Attack action): each is spent on its
// own assembly, so a frenzied two-weapon fighter holds two and spends the one
// she uses, with the one bonus action she has.

// errNoMeleeMainHand is the words a bonus melee attack is refused in when
// the main hand cannot make a melee weapon attack.
const errNoMeleeMainHand = "a bonus melee attack needs a melee weapon in the main hand"

// AssembleBonusMeleeAttackInput supplies the compiled price for a bonus
// melee attack. The weapon comes from the character's main hand.
type AssembleBonusMeleeAttackInput struct {
	Cost *combat.SpendProfile
}

// CanMakeBonusMeleeAttack reports whether the character's main hand can make
// a melee weapon attack: a melee weapon, or an empty hand (an unarmed strike).
// It says nothing about whether one is banked; [combat.CanPay] does.
func CanMakeBonusMeleeAttack(c *Character) bool {
	if c == nil {
		return false
	}
	weapon, _, err := equippedWeapon(c, SlotMainHand)
	return err == nil && weapon.IsMelee()
}

// bonusMeleeSwing is the bonus melee attack's swing: the main-hand weapon.
func bonusMeleeSwing(c *Character, in *AssembleAttackInput) (combatActions.Definition, error) {
	return AssembleAttack(c, &AssembleAttackInput{Slot: SlotMainHand, Cost: in.Cost})
}

// CostOfBonusMeleeAttack is [CostOfCapacityAttack] for
// [combat.CapacityBonusMeleeAttack].
//
// Deprecated: call [CostOfCapacityAttack]; this stays until the nested
// modules that call it move to the pair.
func CostOfBonusMeleeAttack(c *Character) (*combat.SpendProfile, error) {
	return CostOfCapacityAttack(c, combat.CapacityBonusMeleeAttack)
}

// AssembleBonusMeleeAttack is [AssembleCapacityAttack] for
// [combat.CapacityBonusMeleeAttack].
//
// Deprecated: call [AssembleCapacityAttack]; this stays until the nested
// modules that call it move to the pair.
func AssembleBonusMeleeAttack(
	c *Character, input *AssembleBonusMeleeAttackInput,
) (combatActions.Definition, error) {
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no bonus melee attack input")
	}
	return AssembleCapacityAttack(c, &AssembleCapacityAttackInput{
		Capacity: combat.CapacityBonusMeleeAttack, Cost: input.Cost,
	})
}
