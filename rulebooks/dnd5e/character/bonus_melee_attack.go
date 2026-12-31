// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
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

// CostOfBonusMeleeAttack compiles the price of a bonus melee attack: one
// bonus action and one banked bonus melee attack, as the off-hand attack's
// price is. It refuses a nil character, and a main hand that cannot make a
// melee weapon attack (a ranged weapon, or something that is no weapon).
func CostOfBonusMeleeAttack(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price a bonus melee attack for")
	}
	if !CanMakeBonusMeleeAttack(c) {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, errNoMeleeMainHand)
	}

	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{
			coreCombat.ActionBonus: 1,
		},
		Capacity: map[combat.CapacityType]int{
			combat.CapacityBonusMeleeAttack: 1,
		},
	}, nil
}

// AssembleBonusMeleeAttack compiles the main-hand weapon as the bonus melee
// attack, an ordinary attack with input's price. It refuses a nil character
// or input, and a main hand that cannot make a melee weapon attack.
func AssembleBonusMeleeAttack(
	c *Character, input *AssembleBonusMeleeAttackInput,
) (combatActions.Definition, error) {
	if c == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no character to assemble a bonus melee attack for")
	}
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no bonus melee attack input")
	}
	if !CanMakeBonusMeleeAttack(c) {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeInvalidArgument, errNoMeleeMainHand)
	}

	definition, err := AssembleAttack(c, &AssembleAttackInput{Slot: SlotMainHand, Cost: input.Cost})
	if err != nil {
		return combatActions.Definition{}, err
	}
	if err := definition.Validate(); err != nil {
		return combatActions.Definition{}, rpgerr.Wrap(err, "assembled bonus melee attack is invalid")
	}
	return definition, nil
}
