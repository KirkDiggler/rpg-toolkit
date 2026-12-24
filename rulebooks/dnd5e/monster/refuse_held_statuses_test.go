// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RefuseHeldStatusesSuite: a creature that holds the raging STATUS and no
// condition is refused its Rage, on its stored sheet and live, as one that
// holds the raging condition is.
type RefuseHeldStatusesSuite struct {
	suite.Suite
}

func TestMonsterRefuseHeldStatusesSuite(t *testing.T) { suite.Run(t, new(RefuseHeldStatusesSuite)) }

// ragingSheet is a creature with Rage and Second Wind holding raging as a
// status, and no condition.
func (s *RefuseHeldStatusesSuite) ragingSheet() *monster.Data {
	in := humanOver(rageAndSecondWindLets)
	made, err := monster.FromTemplate(&in)
	s.Require().NoError(err)
	sheet := made.ToData()
	s.Require().Empty(sheet.Conditions)
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	s.Require().NoError(err)
	raging, err := status.ToData(given.Status)
	s.Require().NoError(err)
	sheet.Statuses = append(sheet.Statuses, raging)
	return sheet
}

func (s *RefuseHeldStatusesSuite) TestTheStoredSheetListsRageRefused() {
	byGrant := map[string]monster.Ability{}
	for _, a := range abilitiesOf(s.T(), s.ragingSheet()) {
		byGrant[a.Grant] = a
	}
	s.Equal("already raging", byGrant["rage"].Refused)
	s.True(byGrant["rage"].Payable, "the price is the gate's answer, unchanged")
	s.Empty(byGrant["second-wind"].Refused)
}

func (s *RefuseHeldStatusesSuite) TestTheLiveCreatureIsRefusedItsRage() {
	creature, err := monster.LoadFromData(context.Background(), s.ragingSheet(), events.NewEventBus())
	s.Require().NoError(err)
	_, err = creature.GrantedAbility(&monster.GrantedAbilityInput{Grant: "rage"})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
}

func (s *RefuseHeldStatusesSuite) TestACalmCreatureIsNotRefused() {
	in := humanOver(rageAndSecondWindLets)
	made, err := monster.FromTemplate(&in)
	s.Require().NoError(err)
	for _, a := range abilitiesOf(s.T(), made.ToData()) {
		s.Empty(a.Refused, a.Grant)
	}
}
