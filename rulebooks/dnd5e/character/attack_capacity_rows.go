// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// AttackCapacityRow is one attack a granted capacity lets the character make
// now: the capacity it spends and the attack assembled, whose Cost is its
// price. A host shows it beside the Attack action's own swing and names no
// capacity itself.
type AttackCapacityRow struct {
	// Capacity is the banked capacity the attack spends.
	Capacity combat.CapacityType
	// Definition is the attack, assembled with its price as Cost.
	Definition combatActions.Definition
}

// AssembleCapacityAttackInput names the capacity an attack spends and
// supplies its compiled price ([CostOfCapacityAttack]).
type AssembleCapacityAttackInput struct {
	// Capacity is the banked capacity the attack spends.
	Capacity combat.CapacityType
	// Cost is the attack's price, carried as the definition's Cost.
	Cost *combat.SpendProfile
}

// attackCapacity is one entry of the table, all data: a granted attack
// capacity, what it spends beside itself, the static check that the sheet
// can make it now with the words it is refused in, and its swing, the
// attack assembled from the sheet with the price as its Cost.
type attackCapacity struct {
	capacity combat.CapacityType
	// besides is what the attack spends beside one of its capacity: the
	// bonus action for every entry today. A flurry strike's would be
	// nothing, its bonus action paid when Flurry of Blows was pressed.
	besides map[coreCombat.ActionType]int
	canMake func(*Character) bool
	cannot  string
	swing   func(*Character, *AssembleAttackInput) (combatActions.Definition, error)
}

// attackCapacities is every granted attack capacity a character can spend on
// an attack of its own, in the order their rows are shown (rpg-project#2058).
// Adding a capacity is adding its entry; [CostOfCapacityAttack] and
// [AssembleCapacityAttack] are its price and its assembly.
//
// Two action-banked capacities have none: the Attack action's own swings,
// which Strike spends, and the flurry strike, whose entry is
// rpg-project#2060's. Written down, not built: a capacity with a choice
// inside it, and a reaction-timed one.
var attackCapacities = []attackCapacity{
	{
		capacity: combat.CapacityMartialArtsBonusAttack,
		besides:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		canMake:  CanMakeMartialArtsBonusAttack,
		cannot:   errNoMartialArtsAttack,
		swing:    martialArtsSwing,
	},
	{
		capacity: combat.CapacityOffHandAttack,
		besides:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		canMake:  CanMakeOffHandAttack,
		cannot:   errNoTwoLightWeapons,
		swing:    offHandSwing,
	},
	{
		capacity: combat.CapacityBonusMeleeAttack,
		besides:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		canMake:  CanMakeBonusMeleeAttack,
		cannot:   errNoMeleeMainHand,
		swing:    bonusMeleeSwing,
	},
}

// attackCapacityEntry is key's entry, refused by name when it has none.
func attackCapacityEntry(key combat.CapacityType) (attackCapacity, error) {
	for _, entry := range attackCapacities {
		if entry.capacity == key {
			return entry, nil
		}
	}
	return attackCapacity{}, rpgerr.Newf(rpgerr.CodeInvalidArgument, "no attack capacity entry for %q", key)
}

// CostOfCapacityAttack compiles the price of the attack that spends key:
// one of key and what its entry spends beside it. It refuses a nil
// character, a capacity with no entry, by name, and a sheet that cannot make
// the attack now, in the entry's words.
func CostOfCapacityAttack(c *Character, key combat.CapacityType) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.Newf(rpgerr.CodeNil, "no character to price a %s for", key)
	}
	entry, err := attackCapacityEntry(key)
	if err != nil {
		return nil, err
	}
	if !entry.canMake(c) {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, entry.cannot)
	}
	slots := make(map[coreCombat.ActionType]int, len(entry.besides))
	for slot, count := range entry.besides {
		slots[slot] = count
	}
	return &combat.SpendProfile{
		Slots:    slots,
		Capacity: map[combat.CapacityType]int{key: 1},
	}, nil
}

// AssembleCapacityAttack assembles the attack that spends input.Capacity,
// with input.Cost as its price, and names that capacity on the attack
// ([combatActions.AttackProfile.Capacity]): one fact for every capacity
// attack, read in place of a flag per feature. It refuses a nil character or
// input, a capacity with no entry, by name, and a sheet that cannot make the
// attack now, in the entry's words; an assembly that does not validate is
// an error.
func AssembleCapacityAttack(c *Character, input *AssembleCapacityAttackInput) (combatActions.Definition, error) {
	if c == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no character to assemble a capacity attack for")
	}
	if input == nil {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeNil, "no capacity attack input")
	}
	entry, err := attackCapacityEntry(input.Capacity)
	if err != nil {
		return combatActions.Definition{}, err
	}
	if !entry.canMake(c) {
		return combatActions.Definition{}, rpgerr.New(rpgerr.CodeInvalidArgument, entry.cannot)
	}
	definition, err := entry.swing(c, &AssembleAttackInput{Cost: input.Cost})
	if err != nil {
		return combatActions.Definition{}, err
	}
	if definition.Attack == nil {
		return combatActions.Definition{}, rpgerr.Newf(rpgerr.CodeInternal, "the %s swing assembled no attack", input.Capacity)
	}
	definition.Attack.Capacity = input.Capacity
	if err := definition.Validate(); err != nil {
		return combatActions.Definition{}, rpgerr.Wrapf(err, "assembled %s is invalid", input.Capacity)
	}
	return definition, nil
}

// AttackCapacityRows is every attack a granted capacity lets the character
// make now, one row per table entry whose capacity is banked
// ([Character.CapacityLeft]) and whose static check passes on the sheet as
// it is, in table order. A banked capacity the sheet cannot make (the
// off-hand attack after a weapon was swapped) has no row. Empty, never nil,
// when there is none.
//
// Each row is [CostOfCapacityAttack] and [AssembleCapacityAttack] for its
// entry. It refuses a nil character, and returns their error, wrapped, when
// a capacity that passed its check cannot be priced or assembled.
func (c *Character) AttackCapacityRows() ([]AttackCapacityRow, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to answer attack capacities for")
	}
	rows := make([]AttackCapacityRow, 0)
	for _, entry := range attackCapacities {
		if c.CapacityLeft(entry.capacity) <= 0 || !entry.canMake(c) {
			continue
		}
		cost, err := CostOfCapacityAttack(c, entry.capacity)
		if err != nil {
			return nil, rpgerr.Wrapf(err, "price the %s", entry.capacity)
		}
		definition, err := AssembleCapacityAttack(c, &AssembleCapacityAttackInput{Capacity: entry.capacity, Cost: cost})
		if err != nil {
			return nil, rpgerr.Wrapf(err, "assemble the %s", entry.capacity)
		}
		rows = append(rows, AttackCapacityRow{Capacity: entry.capacity, Definition: definition})
	}
	return rows, nil
}
