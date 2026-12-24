// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RefuseHeldStatusesSuite holds the rulebook's rule over held statuses: a
// description that gives its user a status it already holds is refused,
// unless a second giving starts over.
type RefuseHeldStatusesSuite struct {
	suite.Suite
}

func TestRefuseHeldStatusesSuite(t *testing.T) { suite.Run(t, new(RefuseHeldStatusesSuite)) }

// raging is the raging status as a sheet saves it.
func (s *RefuseHeldStatusesSuite) raging() status.Data {
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	s.Require().NoError(err)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

// givingTo is a description that gives its user (or to) the status giving.
func givingTo(to actions.EffectTarget, g actions.StatusGiving) *actions.Definition {
	return &actions.Definition{Name: "Use", Effect: &actions.EffectProfile{To: to, Status: &g}}
}

func (s *RefuseHeldStatusesSuite) TestHeldIsRefusedWithTheTitle() {
	err := RefuseHeldStatuses(&RefuseHeldStatusesInput{
		Definition: rageDescription(s.T()), Statuses: []status.Data{s.raging()},
	})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Equal("already raging", err.Error())
}

func (s *RefuseHeldStatusesSuite) TestNotHeldIsNotRefused() {
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: rageDescription(s.T())}))
}

func (s *RefuseHeldStatusesSuite) TestASecondGivingThatStartsOverIsNotRefused() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": 2}, Again: actions.StatusAgainStartsOver})
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{s.raging()}}))
}

func (s *RefuseHeldStatusesSuite) TestAGivingToAnotherIsNotTheUsersToRefuse() {
	d := givingTo(actions.EffectOther, actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{s.raging()}}))
}

func (s *RefuseHeldStatusesSuite) TestADescriptionGivingNoStatusIsNotRefused() {
	d := &actions.Definition{Name: "Use"}
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{s.raging()}}))
}

func (s *RefuseHeldStatusesSuite) TestASitesStatusIsNamedByItsID() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "site_glow"})
	err := RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{{ID: "site_glow"}}})
	s.Require().Error(err)
	s.Equal("already holding site_glow", err.Error())
}

func (s *RefuseHeldStatusesSuite) TestNoInputIsRefused() {
	s.Equal(rpgerr.CodeNil, rpgerr.GetCode(RefuseHeldStatuses(nil)))
	s.Equal(rpgerr.CodeNil, rpgerr.GetCode(RefuseHeldStatuses(&RefuseHeldStatusesInput{})))
}

// bothHolder reports conditions and statuses, as a live sheet does.
type bothHolder struct {
	conditions []dnd5eEvents.ConditionBehavior
	statuses   []status.Data
}

func (h *bothHolder) GetID() string                                  { return "holder-1" }
func (h *bothHolder) GetType() core.EntityType                       { return EntityTypeFeature }
func (h *bothHolder) GetConditions() []dnd5eEvents.ConditionBehavior { return h.conditions }
func (h *bothHolder) Statuses() []status.Data                        { return h.statuses }

// A live holder holding no condition is asked of its statuses.
func (s *RefuseHeldStatusesSuite) TestALiveHolderOfStatusesOnlyIsAskedOfThem() {
	holder := &bothHolder{statuses: []status.Data{s.raging()}}
	err := RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rageDescription(s.T()), Holder: holder})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())

	barbarian := &statusStub{StubEntity: newStubEntityWithRage("holder-1", 3), statuses: []status.Data{s.raging()}}
	can := newRageForTest("rage-feature").CanActivate(context.Background(), barbarian, FeatureInput{})
	s.Require().Error(can, "the feature's own check reads the same system")
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(can))
	s.Equal("already raging", can.Error())
}

// statusStub is a barbarian stub that also reports its statuses.
type statusStub struct {
	*StubEntity
	statuses []status.Data
}

func (h *statusStub) Statuses() []status.Data { return h.statuses }

// A live holder holding a condition is read of its conditions alone: one
// system per sheet, never both.
func (s *RefuseHeldStatusesSuite) TestALiveHolderOfAConditionIsReadOfItsConditions() {
	holder := &bothHolder{conditions: []dnd5eEvents.ConditionBehavior{ragingCondition(s.T())}}
	err := RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rageDescription(s.T()), Holder: holder})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())

	holder.conditions = []dnd5eEvents.ConditionBehavior{conditions.NewRecklessAttackCondition("holder-1")}
	holder.statuses = []status.Data{s.raging()}
	s.NoError(RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rageDescription(s.T()), Holder: holder}),
		"a sheet still holding a condition is read as today")
}
