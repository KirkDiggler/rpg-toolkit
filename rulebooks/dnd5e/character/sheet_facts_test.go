// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// SheetFactsTestSuite pins the facts a character's sheet offers in one call:
// what the courier's fact makers dig out of a sheet today.
type SheetFactsTestSuite struct{ suite.Suite }

func TestSheetFactsTestSuite(t *testing.T) { suite.Run(t, new(SheetFactsTestSuite)) }

// holder is a DEX 14 character at 9 of 12 hit points.
func (s *SheetFactsTestSuite) holder() *Character {
	return &Character{
		id:   "sheet-facts",
		name: "Holder",
		abilityScores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		hitPoints:      9,
		maxHitPoints:   12,
		equipmentSlots: make(EquipmentSlots),
	}
}

func (s *SheetFactsTestSuite) wear(char *Character, slot InventorySlot, id armor.ArmorID) {
	item := armor.All[id]
	char.inventory = append(char.inventory, InventoryItem{Equipment: &item, Quantity: 1})
	char.equipmentSlots.Set(slot, id)
}

func (s *SheetFactsTestSuite) wield(char *Character, slot InventorySlot, id weapons.WeaponID) {
	item := weapons.All[id]
	char.inventory = append(char.inventory, InventoryItem{Equipment: &item, Quantity: 1})
	char.equipmentSlots.Set(slot, id)
}

func (s *SheetFactsTestSuite) TestChainMailLongswordAndShield() {
	char := s.holder()
	s.wear(char, SlotArmor, armor.ChainMail)
	s.wield(char, SlotMainHand, weapons.Longsword)
	s.wear(char, SlotOffHand, armor.Shield)

	facts := char.SheetFacts()

	s.Equal(contributions.Known(true), facts.Armored)
	s.Equal(contributions.Known(true), facts.Shield)
	s.Equal(18, facts.ArmorClass, "the sheet's own: chain mail 16, shield 2")
	s.Equal(contributions.Known(contributions.HandWeapon), facts.MainHand)
	s.Equal(contributions.Known(string(weapons.Longsword)), facts.MainHandItem)
	s.Equal(contributions.Known(contributions.HandShield), facts.OffHand)
	s.Equal(contributions.Known(string(armor.Shield)), facts.OffHandItem)
}

// Empty hands and no armor are known answers, not unknowns.
func (s *SheetFactsTestSuite) TestUnarmoredEmptyHandedIsKnown() {
	facts := s.holder().SheetFacts()

	s.Equal(contributions.Known(false), facts.Armored)
	s.Equal(contributions.Known(false), facts.Shield)
	s.Equal(12, facts.ArmorClass, "10 + DEX 2")
	s.Equal(contributions.Known(contributions.HandEmpty), facts.MainHand)
	s.Equal(contributions.Known(contributions.HandEmpty), facts.OffHand)
	s.Equal(contributions.Known(""), facts.MainHandItem)
	s.Equal(contributions.Known(""), facts.OffHandItem)
}

// A shield in hand alone does not make its holder armored.
func (s *SheetFactsTestSuite) TestAShieldAloneIsNotArmor() {
	char := s.holder()
	s.wear(char, SlotOffHand, armor.Shield)

	facts := char.SheetFacts()

	s.Equal(contributions.Known(false), facts.Armored)
	s.Equal(contributions.Known(true), facts.Shield)
}

// A slot naming an item the inventory does not hold has something in it the
// shape has no word for.
func (s *SheetFactsTestSuite) TestAnItemTheInventoryLacksIsOther() {
	char := s.holder()
	char.equipmentSlots.Set(SlotMainHand, "lost-thing")

	facts := char.SheetFacts()

	s.Equal(contributions.Known(contributions.HandOther), facts.MainHand)
	s.Equal(contributions.Known("lost-thing"), facts.MainHandItem)
}

// Numbers, spell save DC and hit points are the sheet's own answers.
func (s *SheetFactsTestSuite) TestTheSheetsOwnAnswers() {
	char := s.holder()

	facts := char.SheetFacts()

	s.Equal(char.Numbers(), facts.Numbers)
	s.Equal(char.SpellSaveDC(), facts.SpellSaveDC)
	s.Equal(9, facts.HitPoints)
	s.Equal(12, facts.MaxHitPoints)
	facts.Numbers["str_mod"] = 9
	s.Equal(2, char.SheetFacts().Numbers["str_mod"], "the map is the caller's")
}

// A normally created rogue: its class levels arrive through Numbers.
func (s *SheetFactsTestSuite) TestACreatedRogueCarriesItsLevels() {
	char := newLevel3Rogue(s.T())

	facts := char.SheetFacts()

	s.Equal(3, facts.Numbers["rogue_level"])
	s.Equal(3, facts.Numbers["level"])
	s.Zero(facts.SpellSaveDC, "a rogue casts nothing")
}
