// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// The flurry strike: one unarmed strike made from the two that pressing
// Flurry of Blows banks ([combat.CapacityFlurryStrike]; the press is 1 ki
// and the bonus action, rpg-project#2060). It is one entry in the table of
// attack capacities ([attackCapacities]).

// AssembleFlurryStrikeInput supplies the compiled price for a flurry
// strike.
type AssembleFlurryStrikeInput struct {
	Cost *combat.SpendProfile
}

// CanMakeFlurryStrike reports whether the sheet can make a flurry strike
// now. An unarmed strike needs no weapon, hand or training, so any sheet
// can: whether one is banked is the ledger's ([Character.CapacityLeft]).
func CanMakeFlurryStrike(c *Character) bool {
	return c != nil
}

// CostOfFlurryStrike compiles the price of one flurry strike: one banked
// flurry strike and no slot, because the bonus action was paid when Flurry
// of Blows was pressed.
func CostOfFlurryStrike(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price a flurry strike for")
	}
	return &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1},
	}, nil
}

// AssembleFlurryStrike compiles the flurry strike: the unarmed strike,
// assembled as the Martial Arts bonus attack's is, so the Martial Arts die
// applies to it as it does to any unarmed strike (rpg-project#2036), with
// input.Cost as its price.
func AssembleFlurryStrike(c *Character, input *AssembleFlurryStrikeInput) (combatActions.Definition, error) {
	if c == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no character to assemble a flurry strike for")
	}
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no flurry strike input")
	}
	unarmed := weapons.SpecialWeapons[weapons.UnarmedStrike]
	definition, err := assembleWeaponAttack(c, &unarmed, true, &AssembleAttackInput{Cost: input.Cost})
	if err != nil {
		return combatActions.Definition{}, err
	}
	if err := definition.Validate(); err != nil {
		return combatActions.Definition{}, rpgerr.Wrap(err, "assembled flurry strike is invalid")
	}
	return definition, nil
}
