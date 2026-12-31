// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// AssembleMartialArtsBonusAttackInput supplies the compiled price for a
// Martial Arts bonus unarmed strike.
type AssembleMartialArtsBonusAttackInput struct {
	Cost *combat.SpendProfile
}

// errNoMartialArtsAttack is the words a Martial Arts bonus attack is refused
// in when the sheet's main-hand attack is not an eligible Martial Arts one.
const errNoMartialArtsAttack = "Martial Arts bonus attack requires an eligible unarmored Martial Arts attack"

// martialArtsSwing is the Martial Arts bonus attack's swing: an unarmed
// strike, with Martial Arts.
func martialArtsSwing(c *Character, in *AssembleAttackInput) (combatActions.Definition, error) {
	unarmed := weapons.SpecialWeapons[weapons.UnarmedStrike]
	return assembleWeaponAttack(c, &unarmed, true, in)
}

// CostOfMartialArtsBonusAttack is [CostOfCapacityAttack] for
// [combat.CapacityMartialArtsBonusAttack].
//
// Deprecated: call [CostOfCapacityAttack]; this stays until the nested
// modules that call it move to the pair.
func CostOfMartialArtsBonusAttack(c *Character) (*combat.SpendProfile, error) {
	return CostOfCapacityAttack(c, combat.CapacityMartialArtsBonusAttack)
}

// AssembleMartialArtsBonusAttack is [AssembleCapacityAttack] for
// [combat.CapacityMartialArtsBonusAttack].
//
// Deprecated: call [AssembleCapacityAttack]; this stays until the nested
// modules that call it move to the pair.
func AssembleMartialArtsBonusAttack(
	c *Character, input *AssembleMartialArtsBonusAttackInput,
) (combatActions.Definition, error) {
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no Martial Arts bonus attack input")
	}
	return AssembleCapacityAttack(c, &AssembleCapacityAttackInput{
		Capacity: combat.CapacityMartialArtsBonusAttack, Cost: input.Cost,
	})
}
