// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// SheetFactsCallSuite pins task M1: the facts a character's sheet offers its
// held statuses in one call (status.SheetFacts), and what its hands wield
// (status.WieldFacts per hand).
type SheetFactsCallSuite struct{ suite.Suite }

func TestSheetFactsCallSuite(t *testing.T) { suite.Run(t, new(SheetFactsCallSuite)) }

// holder is a DEX 14 character holding nothing.
func (s *SheetFactsCallSuite) holder() *Character {
	return &Character{
		id:   "sheet-facts",
		name: "Holder",
		abilityScores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		equipmentSlots: make(EquipmentSlots),
	}
}

func (s *SheetFactsCallSuite) wear(char *Character, slot InventorySlot, id armor.ArmorID) {
	item := armor.All[id]
	char.inventory = append(char.inventory, InventoryItem{Equipment: &item, Quantity: 1})
	char.equipmentSlots.Set(slot, id)
}

func (s *SheetFactsCallSuite) wield(char *Character, slot InventorySlot, id weapons.WeaponID) {
	item := weapons.All[id]
	char.inventory = append(char.inventory, InventoryItem{Equipment: &item, Quantity: 1})
	char.equipmentSlots.Set(slot, id)
}

func (s *SheetFactsCallSuite) TestChainMailLongswordAndShield() {
	char := s.holder()
	s.wear(char, SlotArmor, armor.ChainMail)
	s.wield(char, SlotMainHand, weapons.Longsword)
	s.wear(char, SlotOffHand, armor.Shield)

	facts := char.SheetFacts()

	s.Equal(status.SaysYes, facts.Armored)
	s.Equal(status.SaysYes, facts.Shield)
	s.Equal(18, facts.Sheet, "the sheet's own: chain mail 16, shield 2")
	s.Equal([]status.WieldFacts{{Slot: "main_hand", Item: string(weapons.Longsword)}}, char.Wielded(),
		"the shield hand wields nothing; a longsword is no monk weapon")
}

func (s *SheetFactsCallSuite) TestUnarmoredEmptyHanded() {
	char := s.holder()

	facts := char.SheetFacts()

	s.Equal(status.SaysNo, facts.Armored)
	s.Equal(status.SaysNo, facts.Shield)
	s.Equal(12, facts.Sheet, "10 + DEX 2")
	s.Nil(char.Wielded())
}

// A shield in hand alone does not make its holder armored.
func (s *SheetFactsCallSuite) TestAShieldAloneIsNotArmor() {
	char := s.holder()
	s.wear(char, SlotOffHand, armor.Shield)

	facts := char.SheetFacts()

	s.Equal(status.SaysNo, facts.Armored)
	s.Equal(status.SaysYes, facts.Shield)
}

// A monk weapon in the main hand and a dagger in the off hand: both wielded,
// each with its own monk-weapon answer from weapons.IsMonkWeapon.
func (s *SheetFactsCallSuite) TestAMonkWeaponInTheMainHand() {
	char := s.holder()
	s.wield(char, SlotMainHand, weapons.Shortsword)
	s.wield(char, SlotOffHand, weapons.Greataxe)

	s.Equal([]status.WieldFacts{
		{Slot: "main_hand", Item: string(weapons.Shortsword), MonkWeapon: true},
		{Slot: "off_hand", Item: string(weapons.Greataxe), MonkWeapon: false},
	}, char.Wielded())
}

// A slot naming an item the inventory does not hold wields nothing.
func (s *SheetFactsCallSuite) TestAnItemTheInventoryLacksIsNotWielded() {
	char := s.holder()
	char.equipmentSlots.Set(SlotMainHand, "lost-thing")

	s.Nil(char.Wielded())
}

// Numbers are the sheet's own, and the map is the caller's.
func (s *SheetFactsCallSuite) TestNumbersAreTheSheetsOwn() {
	char := s.holder()

	facts := char.SheetFacts()

	s.Equal(char.Numbers(), facts.Numbers)
	facts.Numbers["str_mod"] = 9
	s.Equal(2, char.SheetFacts().Numbers["str_mod"])
}

// A normally created level 3 rogue: its class level reaches a status
// through the facts.
func (s *SheetFactsCallSuite) TestSheetFactsSayRogueLevelThree() {
	facts := newLevel3Rogue(s.T()).SheetFacts()

	s.Equal(3, facts.Numbers["rogue_level"])
	s.Equal(3, facts.Numbers["level"])
}

// No status a created character holds saves a level: a level is read from
// the sheet when it is asked, never carried.
func (s *SheetFactsCallSuite) TestNoHeldStatusCarriesALevel() {
	for _, char := range []*Character{
		newLevel3Rogue(s.T()), newLevel3Monk(s.T()), newLevel3Barbarian(s.T()), newLevel3Fighter(s.T()),
	} {
		s.Require().NotEmpty(char.statuses)
		for _, held := range char.statuses {
			for name := range held.With {
				s.NotContains(name, "level", "%s %s", char.GetID(), held.ID)
			}
			for name := range held.Have {
				s.NotContains(name, "level", "%s %s", char.GetID(), held.ID)
			}
		}
	}
}
