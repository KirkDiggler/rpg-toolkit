// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// AttackCapacityRowsSuite holds the one table of attack capacities
// (rpg-project#2058): one generic price and assembly keyed by capacity, and
// every row a granted attack capacity lets the character make now, in table
// order.
type AttackCapacityRowsSuite struct {
	suite.Suite
	ctx context.Context
}

func TestAttackCapacityRowsSuite(t *testing.T) { suite.Run(t, new(AttackCapacityRowsSuite)) }

func (s *AttackCapacityRowsSuite) SetupTest() { s.ctx = context.Background() }

// onTurn is char on turn 1 of a fight, with banked capacity added.
func (s *AttackCapacityRowsSuite) onTurn(char *Character, banked ...combat.CapacityType) *Character {
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	for _, key := range banked {
		char.BankCapacity(key, 1)
	}
	return char
}

// monk is a level-1 monk created through the draft: Martial Arts, an empty
// main hand.
func (s *AttackCapacityRowsSuite) monk() *Character {
	char, err := levelOneDraftOf(s.T(), classes.Monk).ToCharacter(s.ctx, "monk", events.NewEventBus())
	s.Require().NoError(err)
	return char
}

// dualWielder is a level-1 fighter with a shortsword and a scimitar, both
// light, in the two hands.
func (s *AttackCapacityRowsSuite) dualWielder(main weapons.WeaponID) *Character {
	equipped := map[InventorySlot]string{SlotMainHand: string(main), SlotOffHand: string(weapons.Scimitar)}
	inventory := make([]InventoryItemData, 0, len(equipped))
	slots := EquipmentSlots{}
	for slot, id := range equipped {
		inventory = append(inventory, InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: id, Quantity: 1})
		slots[slot] = id
	}
	char, err := Load(s.ctx, &Data{
		Levels: syntheticLevels(classes.Fighter, 1),
		ID:     "dual", PlayerID: "player-1", Name: "Vex",
		Level: 1, ProficiencyBonus: 2, ClassID: classes.Fighter, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 12, MaxHitPoints: 12,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		Inventory:           inventory,
		EquipmentSlots:      slots,
	})
	s.Require().NoError(err)
	return char
}

// bonusActionAnd is the price of an attack that spends one of key and the
// bonus action beside it.
func bonusActionAnd(key combat.CapacityType) *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Capacity: map[combat.CapacityType]int{key: 1},
	}
}

// swingOf is the attack key's entry swings, assembled straight from the
// sheet with cost as its price and key as what it spends: the unarmed strike
// with Martial Arts for the Martial Arts bonus attack, the off-hand weapon
// for the off-hand attack, the main-hand weapon for the bonus melee attack.
func (s *AttackCapacityRowsSuite) swingOf(char *Character, key combat.CapacityType, cost *combat.SpendProfile) combatActions.Definition {
	var definition combatActions.Definition
	var err error
	switch key {
	case combat.CapacityMartialArtsBonusAttack:
		unarmed := weapons.SpecialWeapons[weapons.UnarmedStrike]
		definition, err = assembleWeaponAttack(char, &unarmed, true, &AssembleAttackInput{Cost: cost})
	case combat.CapacityOffHandAttack:
		definition, err = AssembleAttack(char, &AssembleAttackInput{Slot: SlotOffHand, Cost: cost})
		definition.Attack.IsOffHandAttack = true
	case combat.CapacityBonusMeleeAttack:
		definition, err = AssembleAttack(char, &AssembleAttackInput{Slot: SlotMainHand, Cost: cost})
	default:
		s.FailNow("no swing for " + string(key))
	}
	s.Require().NoError(err)
	definition.Attack.Capacity = key
	return definition
}

// pairRow is the row the generic pair gives for key: its price, then its
// assembly with that price.
func (s *AttackCapacityRowsSuite) pairRow(char *Character, key combat.CapacityType) AttackCapacityRow {
	cost, err := CostOfCapacityAttack(char, key)
	s.Require().NoError(err)
	definition, err := AssembleCapacityAttack(char, &AssembleCapacityAttackInput{Capacity: key, Cost: cost})
	s.Require().NoError(err)
	return AttackCapacityRow{Capacity: key, Definition: definition}
}

// rows is char's AttackCapacityRows, refused never.
func (s *AttackCapacityRowsSuite) rows(char *Character) []AttackCapacityRow {
	rows, err := char.AttackCapacityRows()
	s.Require().NoError(err)
	return rows
}

// A monk who banked the Martial Arts bonus attack has its row, the pair's.
func (s *AttackCapacityRowsSuite) TestABankedMartialArtsAttackIsItsPairsRow() {
	char := s.onTurn(s.monk(), combat.CapacityMartialArtsBonusAttack)

	s.Equal([]AttackCapacityRow{s.pairRow(char, combat.CapacityMartialArtsBonusAttack)}, s.rows(char))
}

// A two-weapon fighter who banked the off-hand attack has its row, the
// pair's.
func (s *AttackCapacityRowsSuite) TestABankedOffHandAttackIsItsPairsRow() {
	char := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityOffHandAttack)

	s.Equal([]AttackCapacityRow{s.pairRow(char, combat.CapacityOffHandAttack)}, s.rows(char))
}

// A frenzied two-weapon fighter holds two banked capacities and has both
// rows, in table order: the off-hand attack, then the bonus melee attack.
func (s *AttackCapacityRowsSuite) TestEveryBankedCapacityHasItsRowInTableOrder() {
	char := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityBonusMeleeAttack, combat.CapacityOffHandAttack)

	s.Equal([]AttackCapacityRow{
		s.pairRow(char, combat.CapacityOffHandAttack),
		s.pairRow(char, combat.CapacityBonusMeleeAttack),
	}, s.rows(char))
}

// A nil character is refused, not answered with no rows.
func (s *AttackCapacityRowsSuite) TestANilCharacterIsRefused() {
	var char *Character
	rows, err := char.AttackCapacityRows()
	s.Require().Error(err)
	s.Nil(rows)
}

// Nothing banked, no row: the static check alone shows nothing.
func (s *AttackCapacityRowsSuite) TestNothingBankedHasNoRow() {
	for _, rows := range [][]AttackCapacityRow{s.rows(s.onTurn(s.dualWielder(weapons.Shortsword))), s.rows(s.onTurn(s.monk()))} {
		s.NotNil(rows, "empty, never nil: a host ranges over it")
		s.Empty(rows)
	}
}

// A banked capacity whose static check fails today has no row: the
// off-hand attack banked, then a rapier, which is not light, in the main
// hand.
func (s *AttackCapacityRowsSuite) TestABankedCapacityTheSheetCannotMakeHasNoRow() {
	char := s.onTurn(s.dualWielder(weapons.Rapier), combat.CapacityOffHandAttack)

	s.False(CanMakeOffHandAttack(char))
	s.Empty(s.rows(char))
}

// Every action-banked capacity is an entry, but two: the Attack action's
// own swings, which Strike spends, and the flurry strike, whose entry is
// rpg-project#2060's. Adding a capacity is adding its entry.
func (s *AttackCapacityRowsSuite) TestEveryActionBankedCapacityIsAnEntryButTwo() {
	entries := map[capacity.Type]bool{}
	for _, entry := range attackCapacities {
		s.False(entries[entry.capacity], "%s is one entry", entry.capacity)
		entries[entry.capacity] = true
	}
	for _, key := range []capacity.Type{capacity.Attack, capacity.OffHandAttack, capacity.MartialArtsBonusAttack,
		capacity.FlurryStrike, capacity.BonusMeleeAttack} {
		s.Require().True(capacity.IsActionBanked(key), key)
		want := key != capacity.Attack && key != capacity.FlurryStrike
		s.Equal(want, entries[key], key)
	}
	s.Len(entries, 3)
}

// The price of each entry is one of its capacity and what it spends beside
// it: the bonus action, for all three.
func (s *AttackCapacityRowsSuite) TestThePriceIsOneOfTheCapacityAndWhatItSpendsBesideIt() {
	for key, char := range map[combat.CapacityType]*Character{
		combat.CapacityMartialArtsBonusAttack: s.onTurn(s.monk()),
		combat.CapacityOffHandAttack:          s.onTurn(s.dualWielder(weapons.Shortsword)),
		combat.CapacityBonusMeleeAttack:       s.onTurn(s.dualWielder(weapons.Shortsword)),
	} {
		cost, err := CostOfCapacityAttack(char, key)
		s.Require().NoError(err, key)
		s.Equal(bonusActionAnd(key), cost, key)
	}
}

// The assembly is the entry's swing with the price as its Cost, and names
// the capacity it spends on the attack.
func (s *AttackCapacityRowsSuite) TestTheAssemblyNamesTheCapacityItSpends() {
	for key, char := range map[combat.CapacityType]*Character{
		combat.CapacityMartialArtsBonusAttack: s.onTurn(s.monk()),
		combat.CapacityOffHandAttack:          s.onTurn(s.dualWielder(weapons.Shortsword)),
		combat.CapacityBonusMeleeAttack:       s.onTurn(s.dualWielder(weapons.Shortsword)),
	} {
		cost := bonusActionAnd(key)
		definition, err := AssembleCapacityAttack(char, &AssembleCapacityAttackInput{Capacity: key, Cost: cost})
		s.Require().NoError(err, key)
		s.Require().NotNil(definition.Attack, key)
		s.Equal(key, definition.Attack.Capacity, key)
		s.Equal(s.swingOf(char, key, cost), definition, key)
		s.NoError(definition.Validate(), key)
	}
}

// Every row's attack names the capacity of its row.
func (s *AttackCapacityRowsSuite) TestEveryRowsAttackNamesItsCapacity() {
	char := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityBonusMeleeAttack, combat.CapacityOffHandAttack)

	rows := s.rows(char)
	s.Require().Len(rows, 2)
	for _, row := range rows {
		s.Equal(row.Capacity, row.Definition.Attack.Capacity)
	}
}

// A capacity with no entry is refused by both doors, by name: the Attack
// action's own swings, the flurry strike until its entry, and none.
func (s *AttackCapacityRowsSuite) TestACapacityWithNoEntryIsRefused() {
	char := s.onTurn(s.monk())
	for _, key := range []combat.CapacityType{combat.CapacityAttack, combat.CapacityFlurryStrike, ""} {
		cost, err := CostOfCapacityAttack(char, key)
		s.Require().Error(err, key)
		s.Nil(cost)
		s.Contains(err.Error(), "no attack capacity entry for \""+string(key)+"\"")

		_, err = AssembleCapacityAttack(char, &AssembleCapacityAttackInput{Capacity: key, Cost: &combat.SpendProfile{}})
		s.Require().Error(err, key)
		s.Contains(err.Error(), "no attack capacity entry for \""+string(key)+"\"")
	}
}

// A sheet that cannot make the attack is refused by both doors in the
// entry's words: two light melee weapons, an empty-handed Martial Arts
// attack, a melee weapon in the main hand.
func (s *AttackCapacityRowsSuite) TestASheetThatCannotMakeItIsRefusedInTheEntrysWords() {
	cases := []struct {
		key   combat.CapacityType
		char  *Character
		words string
	}{
		{combat.CapacityOffHandAttack, s.dualWielder(weapons.Rapier), "two-weapon attack requires two light melee weapons"},
		{combat.CapacityMartialArtsBonusAttack, s.dualWielder(weapons.Shortsword),
			"Martial Arts bonus attack requires an eligible unarmored Martial Arts attack"},
		{combat.CapacityBonusMeleeAttack, s.dualWielder(weapons.Shortbow), errNoMeleeMainHand},
	}
	for _, c := range cases {
		cost, err := CostOfCapacityAttack(c.char, c.key)
		s.Require().Error(err, c.key)
		s.Nil(cost)
		s.Contains(err.Error(), c.words)

		_, err = AssembleCapacityAttack(c.char, &AssembleCapacityAttackInput{Capacity: c.key, Cost: bonusActionAnd(c.key)})
		s.Require().Error(err, c.key)
		s.Contains(err.Error(), c.words)
	}
}

// A nil character and a nil input are refused, never answered.
func (s *AttackCapacityRowsSuite) TestNilIsRefusedByThePair() {
	var none *Character
	cost, err := CostOfCapacityAttack(none, combat.CapacityBonusMeleeAttack)
	s.Error(err)
	s.Nil(cost)
	_, err = AssembleCapacityAttack(none, &AssembleCapacityAttackInput{Capacity: combat.CapacityBonusMeleeAttack})
	s.Error(err)
	_, err = AssembleCapacityAttack(s.monk(), nil)
	s.Error(err)
}

// The named doors each capacity had are the pair, kept for the nested
// modules that call them until they move to the pair.
func (s *AttackCapacityRowsSuite) TestTheNamedDoorsAreThePair() {
	monk := s.onTurn(s.monk())
	dual := s.onTurn(s.dualWielder(weapons.Shortsword))

	maCost, err := CostOfMartialArtsBonusAttack(monk)
	s.Require().NoError(err)
	s.Equal(bonusActionAnd(combat.CapacityMartialArtsBonusAttack), maCost)
	maAttack, err := AssembleMartialArtsBonusAttack(monk, &AssembleMartialArtsBonusAttackInput{Cost: maCost})
	s.Require().NoError(err)
	s.Equal(s.pairRow(monk, combat.CapacityMartialArtsBonusAttack).Definition, maAttack)

	offCost, err := CostOfOffHandAttack(dual)
	s.Require().NoError(err)
	s.Equal(bonusActionAnd(combat.CapacityOffHandAttack), offCost)
	offAttack, err := AssembleOffHandAttack(dual, &AssembleOffHandAttackInput{Cost: offCost})
	s.Require().NoError(err)
	s.Equal(s.pairRow(dual, combat.CapacityOffHandAttack).Definition, offAttack)

	meleeCost, err := CostOfBonusMeleeAttack(dual)
	s.Require().NoError(err)
	s.Equal(bonusActionAnd(combat.CapacityBonusMeleeAttack), meleeCost)
	meleeAttack, err := AssembleBonusMeleeAttack(dual, &AssembleBonusMeleeAttackInput{Cost: meleeCost})
	s.Require().NoError(err)
	s.Equal(s.pairRow(dual, combat.CapacityBonusMeleeAttack).Definition, meleeAttack)
}
