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

// Every action-banked capacity is an entry, but two: the Attack action's
// own swings, which Strike spends, and the flurry strike, which has no
// trio yet. Adding its trio is adding its entry.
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
