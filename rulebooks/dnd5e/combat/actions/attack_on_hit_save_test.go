// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// OnHitSaveSuite holds AttackProfile.OnHitSave to its rules: it gates the
// statuses a hit gives, with one ability, negated on a success, made once.
type OnHitSaveSuite struct {
	suite.Suite
}

func TestOnHitSaveSuite(t *testing.T) { suite.Run(t, new(OnHitSaveSuite)) }

// bite is the wolf's bite as a declaration: 2d4+2 piercing, and on a hit
// prone unless the target makes a DC 11 Strength save.
func (s *OnHitSaveSuite) bite() combatActions.AttackProfile {
	return combatActions.AttackProfile{
		Category:      combatActions.AttackCategoryWeapon,
		Delivery:      combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
		AttackBonus:   4,
		Damage:        []damage.Damage{{Dice: "2d4", Type: damage.Piercing, FlatBonus: 2}},
		OnHitStatuses: []combatActions.StatusGiving{{ID: "prone"}},
		OnHitSave:     saves.NewSaveGate(abilities.STR, 11),
	}
}

func (s *OnHitSaveSuite) TestTheBiteIsValid() {
	s.Require().NoError(s.bite().Validate())
}

func (s *OnHitSaveSuite) TestNoSaveIsValidAsBefore() {
	bite := s.bite()
	bite.OnHitSave = nil
	s.Require().NoError(bite.Validate())
}

func (s *OnHitSaveSuite) TestASaveGatingNoStatusIsRefused() {
	bite := s.bite()
	bite.OnHitStatuses = nil
	s.Require().ErrorContains(bite.Validate(), "on-hit save gates no on-hit status")
}

func (s *OnHitSaveSuite) TestASaveBesideAnOnHitConditionIsRefused() {
	bite := s.bite()
	bite.OnHit = []combatActions.ConditionApplication{{Ref: *refs.Conditions.Prone()}}
	s.Require().ErrorContains(bite.Validate(), "on-hit save cannot sit beside an on-hit condition")
}

func (s *OnHitSaveSuite) TestASaveOfTwoAbilitiesIsRefused() {
	bite := s.bite()
	bite.OnHitSave.Abilities = []abilities.Ability{abilities.STR, abilities.DEX}
	s.Require().ErrorContains(bite.Validate(), "on-hit save must name exactly one ability, got 2")
}

func (s *OnHitSaveSuite) TestASaveOfNoAbilityIsRefused() {
	bite := s.bite()
	bite.OnHitSave.Abilities = nil
	s.Require().ErrorContains(bite.Validate(), "on-hit save must name exactly one ability, got 0")
}

func (s *OnHitSaveSuite) TestASaveThatHalvesIsRefused() {
	bite := s.bite()
	bite.OnHitSave.OnSuccess = saves.Half
	s.Require().ErrorContains(bite.Validate(), "on-hit save must negate the statuses on success")
}

func (s *OnHitSaveSuite) TestARecurringSaveIsRefused() {
	bite := s.bite()
	bite.OnHitSave.Recurrence = saves.RecurrenceEndOfTurn
	s.Require().ErrorContains(bite.Validate(), `on-hit save must be made once, got recurrence "end_of_turn"`)
}

func (s *OnHitSaveSuite) TestAnInvalidGateIsRefused() {
	bite := s.bite()
	bite.OnHitSave.DC = nil
	s.Require().ErrorContains(bite.Validate(), "on-hit save is invalid")
}

// A clone's gate is its own: changing the clone's abilities or DC leaves the
// original's.
func (s *OnHitSaveSuite) TestACloneOwnsItsGate() {
	original := s.bite()
	clone := original.Clone()
	s.Require().NotNil(clone.OnHitSave)
	s.NotSame(original.OnHitSave, clone.OnHitSave)

	clone.OnHitSave.Abilities[0] = abilities.DEX
	clone.OnHitSave.OnSuccess = saves.Half

	s.Equal([]abilities.Ability{abilities.STR}, original.OnHitSave.Abilities)
	s.Equal(saves.Negated, original.OnHitSave.OnSuccess)
	s.Require().NoError(original.Validate())
}

func (s *OnHitSaveSuite) TestTheGateSurvivesTheWire() {
	raw, err := json.Marshal(s.bite())
	s.Require().NoError(err)
	var back combatActions.AttackProfile
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Require().NotNil(back.OnHitSave)
	s.Equal([]abilities.Ability{abilities.STR}, back.OnHitSave.Abilities)
	s.Equal(11, back.OnHitSave.DC.DC(saves.DCInput{}))
	s.Equal(saves.Negated, back.OnHitSave.OnSuccess)
	s.Equal(saves.RecurrenceNone, back.OnHitSave.Recurrence)
	s.Require().NoError(back.Validate())
}
