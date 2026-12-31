// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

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
// (rpg-project#2058): every row a granted attack capacity lets the
// character make now, each its trio's price and assembly, in table order.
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

// trioRow is the row a capacity's own trio gives: its price, then its
// assembly with that price.
func (s *AttackCapacityRowsSuite) trioRow(char *Character, key combat.CapacityType) AttackCapacityRow {
	var definition combatActions.Definition
	switch key {
	case combat.CapacityMartialArtsBonusAttack:
		cost, err := CostOfMartialArtsBonusAttack(char)
		s.Require().NoError(err)
		definition, err = AssembleMartialArtsBonusAttack(char, &AssembleMartialArtsBonusAttackInput{Cost: cost})
		s.Require().NoError(err)
	case combat.CapacityOffHandAttack:
		cost, err := CostOfOffHandAttack(char)
		s.Require().NoError(err)
		definition, err = AssembleOffHandAttack(char, &AssembleOffHandAttackInput{Cost: cost})
		s.Require().NoError(err)
	case combat.CapacityBonusMeleeAttack:
		cost, err := CostOfBonusMeleeAttack(char)
		s.Require().NoError(err)
		definition, err = AssembleBonusMeleeAttack(char, &AssembleBonusMeleeAttackInput{Cost: cost})
		s.Require().NoError(err)
	case combat.CapacityFlurryStrike:
		cost, err := CostOfFlurryStrike(char)
		s.Require().NoError(err)
		definition, err = AssembleFlurryStrike(char, &AssembleFlurryStrikeInput{Cost: cost})
		s.Require().NoError(err)
	default:
		s.FailNow("no trio for " + string(key))
	}
	return AttackCapacityRow{Capacity: key, Definition: definition}
}

// rows is char's AttackCapacityRows, refused never.
func (s *AttackCapacityRowsSuite) rows(char *Character) []AttackCapacityRow {
	rows, err := char.AttackCapacityRows()
	s.Require().NoError(err)
	return rows
}

// A monk who banked the Martial Arts bonus attack has its row, the trio's.
func (s *AttackCapacityRowsSuite) TestABankedMartialArtsAttackIsItsTriosRow() {
	char := s.onTurn(s.monk(), combat.CapacityMartialArtsBonusAttack)

	s.Equal([]AttackCapacityRow{s.trioRow(char, combat.CapacityMartialArtsBonusAttack)}, s.rows(char))
}

// A two-weapon fighter who banked the off-hand attack has its row, the
// trio's.
func (s *AttackCapacityRowsSuite) TestABankedOffHandAttackIsItsTriosRow() {
	char := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityOffHandAttack)

	s.Equal([]AttackCapacityRow{s.trioRow(char, combat.CapacityOffHandAttack)}, s.rows(char))
}

// A frenzied two-weapon fighter holds two banked capacities and has both
// rows, in table order: the off-hand attack, then the bonus melee attack.
func (s *AttackCapacityRowsSuite) TestEveryBankedCapacityHasItsRowInTableOrder() {
	char := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityBonusMeleeAttack, combat.CapacityOffHandAttack)

	s.Equal([]AttackCapacityRow{
		s.trioRow(char, combat.CapacityOffHandAttack),
		s.trioRow(char, combat.CapacityBonusMeleeAttack),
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

// Every action-banked capacity is an entry but one, the Attack action's own
// swings, which Strike spends. It ranges the vocabulary, so a new
// action-banked capacity with no entry fails here.
func (s *AttackCapacityRowsSuite) TestEveryActionBankedCapacityIsAnEntryButAttack() {
	entries := map[capacity.Type]bool{}
	for _, entry := range attackCapacities {
		s.False(entries[entry.capacity], "%s is one entry", entry.capacity)
		s.True(capacity.IsActionBanked(entry.capacity), "%s is action-banked", entry.capacity)
		entries[entry.capacity] = true
	}
	for _, key := range capacity.Types() {
		want := capacity.IsActionBanked(key) && key != capacity.Attack
		s.Equal(want, entries[key], key)
	}
}

// A monk holding banked flurry strikes has the flurry strike's row: its
// price is one flurry strike and no slot (the bonus action was paid when
// Flurry of Blows was pressed), its attack the unarmed strike.
func (s *AttackCapacityRowsSuite) TestABankedFlurryStrikeIsItsTriosRow() {
	char := s.onTurn(s.monk(), combat.CapacityFlurryStrike)

	s.Equal([]AttackCapacityRow{s.trioRow(char, combat.CapacityFlurryStrike)}, s.rows(char))
}

// The flurry strike's price is one flurry strike, and nothing else.
func (s *AttackCapacityRowsSuite) TestAFlurryStrikeCostsOneFlurryStrikeAndNoSlot() {
	cost, err := CostOfFlurryStrike(s.onTurn(s.monk()))

	s.Require().NoError(err)
	s.Equal(&combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1}}, cost)
}

// The flurry strike is the unarmed strike, assembled as the Martial Arts
// bonus attack's is, so the Martial Arts die applies as it does to any
// unarmed strike; its Cost is the price it was given.
func (s *AttackCapacityRowsSuite) TestAFlurryStrikeIsTheUnarmedStrike() {
	char := s.onTurn(s.monk())
	cost, err := CostOfFlurryStrike(char)
	s.Require().NoError(err)

	definition, err := AssembleFlurryStrike(char, &AssembleFlurryStrikeInput{Cost: cost})
	s.Require().NoError(err)

	unarmed := weapons.SpecialWeapons[weapons.UnarmedStrike]
	want, err := assembleWeaponAttack(char, &unarmed, true, &AssembleAttackInput{Cost: cost})
	s.Require().NoError(err)
	s.Equal(want, definition)
	s.Equal(cost, definition.Cost)
	s.NoError(definition.Validate())
	spent, err := definition.SpentCapacity()
	s.NoError(err)
	s.Equal(combat.CapacityFlurryStrike, spent)
}

// A nil character is refused by the flurry strike's doors; a nil input by
// its assembly.
func (s *AttackCapacityRowsSuite) TestTheFlurryStrikesDoorsRefuseNil() {
	var none *Character
	_, err := CostOfFlurryStrike(none)
	s.Error(err)
	_, err = AssembleFlurryStrike(none, &AssembleFlurryStrikeInput{})
	s.Error(err)
	_, err = AssembleFlurryStrike(s.monk(), nil)
	s.Error(err)
	s.False(CanMakeFlurryStrike(none))
}

// Every row says which capacity it spends, read from its own price: the
// row's capacity, for every entry.
func (s *AttackCapacityRowsSuite) TestEveryRowSaysWhichCapacityItSpends() {
	dual := s.onTurn(s.dualWielder(weapons.Shortsword), combat.CapacityOffHandAttack, combat.CapacityBonusMeleeAttack)
	monk := s.onTurn(s.monk(), combat.CapacityMartialArtsBonusAttack, combat.CapacityFlurryStrike)

	rows := append(s.rows(dual), s.rows(monk)...)
	s.Require().Len(rows, 4)
	for _, row := range rows {
		spent, err := row.Definition.SpentCapacity()
		s.NoError(err, row.Capacity)
		s.Equal(row.Capacity, spent)
	}
}
