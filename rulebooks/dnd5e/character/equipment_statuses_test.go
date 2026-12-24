// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// EquipmentStatusesSuite makes the Shillelagh release claims of
// attack_definition_test (TestShillelaghBindingSurvivesReloadButNotReleaseOrRecast,
// TestShillelaghFollowsDirectTransferOfOneOwnedWeapon) on the sheet's
// statuses: a Shillelagh status goes when its hand lets go of its weapon.
type EquipmentStatusesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestEquipmentStatusesSuite(t *testing.T) { suite.Run(t, new(EquipmentStatusesSuite)) }

func (s *EquipmentStatusesSuite) SetupTest() { s.ctx = context.Background() }

// holding loads a sheet with a club in each of the given hands.
func (s *EquipmentStatusesSuite) holding(hands ...InventorySlot) *Character {
	data := &Data{
		ID: "druid", PlayerID: "player-1", Name: "Briar", Level: 1,
		ClassID: classes.Fighter, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 12, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 18, abilities.CHA: 8,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		EquipmentSlots: EquipmentSlots{},
	}
	for _, hand := range hands {
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Club), Quantity: 1})
		data.EquipmentSlots[hand] = string(weapons.Club)
	}
	c, err := Load(s.ctx, data)
	s.Require().NoError(err)
	return c
}

// cast gives the sheet a Shillelagh status bound to the club in hand, as a
// casting would.
func (s *EquipmentStatusesSuite) cast(c *Character, hand InventorySlot) {
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: "shillelagh", With: map[string]any{
		"slot": string(hand), "item": string(weapons.Club), "ability": "wis",
	}})
	s.Require().NoError(err)
	saved, err := status.ToData(given.Status)
	s.Require().NoError(err)
	c.statuses = append(c.statuses, saved)
}

// dice is the damage dice the held statuses give a club in hand, "" for none.
func (s *EquipmentStatusesSuite) dice(c *Character, hand InventorySlot) string {
	held, err := status.RulebookGame().LoadHeld(c.Statuses())
	s.Require().NoError(err)
	uses, err := status.ReadWield(held, status.WieldFacts{Slot: string(hand), Item: string(weapons.Club)}, c.Numbers())
	s.Require().NoError(err)
	if len(uses) == 0 {
		return ""
	}
	return uses[0].Use.Dice
}

func (s *EquipmentStatusesSuite) held(c *Character) int {
	count := 0
	for _, d := range c.Statuses() {
		if d.ID == "shillelagh" {
			count++
		}
	}
	return count
}

// The status survives a reload, holds on the hand it was cast on only, and
// goes when that hand lets go: on a pure loaded sheet too, and re-equipping
// the club does not bring it back.
func (s *EquipmentStatusesSuite) TestTheBindingSurvivesReloadButNotRelease() {
	c := s.holding(SlotMainHand, SlotOffHand)
	s.cast(c, SlotMainHand)
	s.Equal("1d8", s.dice(c, SlotMainHand))
	s.Empty(s.dice(c, SlotOffHand))

	reloaded, err := Load(s.ctx, mustToData(s.T(), c))
	s.Require().NoError(err)
	s.Equal("1d8", s.dice(reloaded, SlotMainHand))

	s.Require().NoError(c.UnequipItem(SlotOffHand))
	s.Equal(1, s.held(c), "letting go of the other club keeps it")
	s.Require().NoError(c.UnequipItem(SlotMainHand))
	s.Zero(s.held(c), "letting go of its club ends it")
	s.Require().NoError(c.EquipItem(SlotMainHand, string(weapons.Club)))
	s.Zero(s.held(c), "putting the club back does not revive it")

	s.Require().NoError(reloaded.UnequipItem(SlotMainHand))
	s.Zero(s.held(reloaded), "a pure loaded sheet loses it at once too")
}

// Moving the one club straight into the other hand keeps the status, bound
// to the hand it was cast on (the status's binding does not move, unlike
// the condition's); it ends when the club leaves the other hand.
func (s *EquipmentStatusesSuite) TestADirectTransferKeepsItUntilTheClubIsLetGo() {
	c := s.holding(SlotMainHand)
	s.cast(c, SlotMainHand)

	s.Require().NoError(c.EquipItem(SlotOffHand, string(weapons.Club)))
	s.Require().Equal(1, s.held(c))
	s.Equal(string(SlotMainHand), c.Statuses()[len(c.Statuses())-1].With["slot"], "the binding stays on its hand")

	s.Require().NoError(c.UnequipItem(SlotOffHand))
	s.Zero(s.held(c))
}

// Other statuses are not touched by equipping.
func (s *EquipmentStatusesSuite) TestOtherStatusesStay() {
	c := s.holding(SlotMainHand)
	c.statuses = append(c.statuses, status.FreeReactions()...)
	s.cast(c, SlotMainHand)

	s.Require().NoError(c.UnequipItem(SlotMainHand))

	s.Equal(status.FreeReactions(), c.Statuses())
}
