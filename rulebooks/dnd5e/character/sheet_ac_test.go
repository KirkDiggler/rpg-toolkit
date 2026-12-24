// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// SheetACTestSuite pins the armor class the sheet itself contributes — what
// the courier adds held statuses on top of — and that the chain fold over it
// is unchanged.
type SheetACTestSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestSheetACTestSuite(t *testing.T) { suite.Run(t, new(SheetACTestSuite)) }

func (s *SheetACTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// wearer is a DEX 14 character with the given items equipped by slot.
func (s *SheetACTestSuite) wearer(equipped map[InventorySlot]string) *Character {
	char := &Character{
		id:   "sheet-ac",
		name: "Wearer",
		abilityScores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		equipmentSlots: make(EquipmentSlots),
		bus:            s.bus,
	}
	for slot, id := range equipped {
		item := armor.All[id]
		char.inventory = append(char.inventory, InventoryItem{Equipment: &item, Quantity: 1})
		char.equipmentSlots.Set(slot, id)
	}
	return char
}

func (s *SheetACTestSuite) TestChainMailAndAShield() {
	char := s.wearer(map[InventorySlot]string{SlotArmor: armor.ChainMail, SlotOffHand: armor.Shield})

	sheet := char.SheetAC()

	s.Equal(18, sheet.Total, "chain mail 16, no DEX, shield 2")
	s.Require().Len(sheet.Components, 2)
	s.Equal(combat.ACSourceArmor, sheet.Components[0].Type)
	s.Equal(armor.ChainMail, sheet.Components[0].Source.ID)
	s.Equal(combat.ACSourceShield, sheet.Components[1].Type)
	s.Equal(armor.Shield, sheet.Components[1].Source.ID)
	s.True(char.WearsArmor())
	s.True(char.HasShieldEquipped())

	effective, err := char.EffectiveAC(s.ctx)
	s.Require().NoError(err)
	s.Equal(sheet, effective, "with nothing on the chain, the fold is the sheet")
}

func (s *SheetACTestSuite) TestUnarmored() {
	char := s.wearer(nil)

	sheet := char.SheetAC()

	s.Equal(12, sheet.Total, "10 + DEX 2")
	s.Require().Len(sheet.Components, 2)
	s.Equal(combat.ACSourceBase, sheet.Components[0].Type)
	s.Nil(sheet.Components[0].Source)
	s.Equal(combat.ACSourceAbility, sheet.Components[1].Type)
	s.Equal(refs.Abilities.Dexterity(), sheet.Components[1].Source)
	s.False(char.WearsArmor())
}

func (s *SheetACTestSuite) TestAShieldAloneIsNotArmor() {
	char := s.wearer(map[InventorySlot]string{SlotOffHand: armor.Shield})

	s.False(char.WearsArmor())
	s.True(char.HasShieldEquipped())
	s.Equal(14, char.SheetAC().Total, "10 + DEX 2 + shield 2")
}

// The old Defense condition rides the chain: EffectiveAC still counts it, the
// sheet's own number does not.
func (s *SheetACTestSuite) TestTheDefenseConditionIsLeftOutOfTheSheet() {
	char := s.wearer(map[InventorySlot]string{SlotArmor: armor.ChainMail})
	defense := conditions.NewFightingStyleDefenseCondition(char.id)
	s.Require().NoError(defense.Apply(s.ctx, s.bus))

	effective, err := char.EffectiveAC(s.ctx)
	s.Require().NoError(err)
	s.Equal(17, effective.Total, "chain mail 16 + Defense 1")

	sheet := char.SheetAC()
	s.Equal(16, sheet.Total)
	for _, component := range sheet.Components {
		s.NotEqual(combat.ACSourceFeature, component.Type)
		s.NotEqual(refs.Conditions.FightingStyleDefense(), component.Source)
	}
}

func (s *SheetACTestSuite) TestEachCallIsANewBreakdown() {
	char := s.wearer(nil)
	first := char.SheetAC()
	first.AddComponent(combat.ACComponent{Type: combat.ACSourceCondition, Value: 5})

	s.Equal(12, char.SheetAC().Total)
}
