// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// AttackCapacityRow is one attack a banked capacity lets the character
// make: the capacity it spends and the attack assembled, whose Cost is its
// price. Whether the price can be paid now (its bonus action may already be
// spent) is the caller's [combat.CanPay], not the row's. A host shows it
// beside the Attack action's own swing and names no capacity itself; which
// capacity an attack spends is read from its price
// ([combatActions.Definition.SpentCapacity]).
type AttackCapacityRow struct {
	// Capacity is the banked capacity the attack spends.
	Capacity combat.CapacityType
	// Definition is the attack, assembled with its price as Cost.
	Definition combatActions.Definition
}

// attackCapacity is one entry of the table: a granted attack capacity, the
// static check that the sheet can make it now, its price, and its assembly
// with that price. Each is the capacity's own trio.
type attackCapacity struct {
	capacity combat.CapacityType
	canMake  func(*Character) bool
	cost     func(*Character) (*combat.SpendProfile, error)
	assemble func(*Character, *combat.SpendProfile) (combatActions.Definition, error)
}

// attackCapacities is every granted attack capacity a character can spend on
// an attack of its own, in the order their rows are shown (rpg-project#2058).
//
// The table owns SPENDING only. For a capacity a held status's grant banks
// (Frenzy's bonus melee attack) or a feature's own press banks (Flurry of
// Blows' strikes), adding the capacity is adding its entry. One the Attack
// action banks also needs its branch in [CostOfAttack] (the Martial Arts
// bonus attack, else the off-hand attack): the bank side is not data yet.
//
// One action-banked capacity has no entry: the Attack action's own swings,
// which Strike spends. Written down, not built: a capacity with a choice
// inside it, and a reaction-timed one.
var attackCapacities = []attackCapacity{
	{
		capacity: combat.CapacityMartialArtsBonusAttack,
		canMake:  CanMakeMartialArtsBonusAttack,
		cost:     CostOfMartialArtsBonusAttack,
		assemble: func(c *Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
			return AssembleMartialArtsBonusAttack(c, &AssembleMartialArtsBonusAttackInput{Cost: cost})
		},
	},
	{
		capacity: combat.CapacityOffHandAttack,
		canMake:  CanMakeOffHandAttack,
		cost:     CostOfOffHandAttack,
		assemble: func(c *Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
			return AssembleOffHandAttack(c, &AssembleOffHandAttackInput{Cost: cost})
		},
	},
	{
		capacity: combat.CapacityBonusMeleeAttack,
		canMake:  CanMakeBonusMeleeAttack,
		cost:     CostOfBonusMeleeAttack,
		assemble: func(c *Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
			return AssembleBonusMeleeAttack(c, &AssembleBonusMeleeAttackInput{Cost: cost})
		},
	},
	{
		capacity: combat.CapacityFlurryStrike,
		canMake:  CanMakeFlurryStrike,
		cost:     CostOfFlurryStrike,
		assemble: func(c *Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
			return AssembleFlurryStrike(c, &AssembleFlurryStrikeInput{Cost: cost})
		},
	},
}

// AttackCapacityRows is every attack a banked capacity lets the character
// make, one row per table entry whose capacity is banked
// ([Character.CapacityLeft]) and whose static check passes on the sheet as
// it is, in table order. A row does not say its price can be paid now: a
// bonus action already spent leaves the row listed, and the caller's
// [combat.CanPay] answers it. A banked capacity the sheet cannot make (the
// off-hand attack after a weapon was swapped) has no row. Empty, never nil,
// when there is none.
//
// It refuses a nil character, and returns the trio's error, wrapped, when a
// capacity that passed its check cannot be priced or assembled.
func (c *Character) AttackCapacityRows() ([]AttackCapacityRow, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to answer attack capacities for")
	}
	rows := make([]AttackCapacityRow, 0)
	for _, entry := range attackCapacities {
		if c.CapacityLeft(entry.capacity) <= 0 || !entry.canMake(c) {
			continue
		}
		cost, err := entry.cost(c)
		if err != nil {
			return nil, rpgerr.Wrapf(err, "price the %s", entry.capacity)
		}
		definition, err := entry.assemble(c, cost)
		if err != nil {
			return nil, rpgerr.Wrapf(err, "assemble the %s", entry.capacity)
		}
		rows = append(rows, AttackCapacityRow{Capacity: entry.capacity, Definition: definition})
	}
	return rows, nil
}
