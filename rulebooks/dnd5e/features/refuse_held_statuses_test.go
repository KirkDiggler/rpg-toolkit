// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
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

func (s *RefuseHeldStatusesSuite) TestARulebookStatusThatIsNotRefusedIsNotRefused() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "dodging"})
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{{ID: "dodging"}}}))
}

// bullsGame is the rulebook with a thing's status on the world's list, its
// again written as again.
func bullsGame(s *RefuseHeldStatusesSuite, again string) *status.Game {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"bulls-strength": json.RawMessage(
		`{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}],"again":"` + again + `"}`)})
	s.Require().NoError(err)
	return game
}

func (s *RefuseHeldStatusesSuite) TestAThingsStatusSaysItsOwnAgainInTheGame() {
	held := []status.Data{{ID: "bulls-strength"}}
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "bulls-strength"})
	err := RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: held, Game: bullsGame(s, "refused")})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Equal("already holding Bull's strength", err.Error())

	for _, again := range []string{"starts over", "stacks", "one applies"} {
		s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: held, Game: bullsGame(s, again)}), again)
	}
}

func (s *RefuseHeldStatusesSuite) TestAThingsStatusTheGameDoesNotHaveCannotBeAnswered() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "bulls-strength"})
	err := RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{{ID: "bulls-strength"}}})
	s.Require().Error(err, "not knowing is not \"not refused\"")
	s.True(errors.Is(err, status.ErrNotInGame))
	s.Equal(`status: no status called "bulls-strength" on the world's list`, err.Error())
}

func (s *RefuseHeldStatusesSuite) TestAWorldStatusInTheGameSaysItsOwnAgain() {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"site_glow": json.RawMessage(
		`{"name":"Glow","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`)})
	s.Require().NoError(err)
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "site_glow"})
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{{ID: "site_glow"}}, Game: game}))
}

func (s *RefuseHeldStatusesSuite) TestAGivingToAnotherIsNotTheUsersToRefuse() {
	d := givingTo(actions.EffectOther, actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{s.raging()}}))
}

func (s *RefuseHeldStatusesSuite) TestADescriptionGivingNoStatusIsNotRefused() {
	d := &actions.Definition{Name: "Use"}
	s.NoError(RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{s.raging()}}))
}

func (s *RefuseHeldStatusesSuite) TestAStatusTheGameDoesNotHaveCannotBeTold() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "site_glow"})
	err := RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: []status.Data{{ID: "site_glow"}}})
	s.Require().Error(err, "not knowing is not 'not refused'")
	s.True(errors.Is(err, status.ErrNotInGame))
	s.Equal(`status: no status called "site_glow" on the world's list`, err.Error())
}

// A thing whose world status is gone from the list is refused before
// anything is paid, held or not, as status.ErrNotInGame in the list's
// words, as the root's Give refuses it.
func (s *RefuseHeldStatusesSuite) TestAGoneWorldStatusIsNotInTheGame() {
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "toughened"})
	for _, held := range [][]status.Data{nil, {{ID: "toughened"}}} {
		err := RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Statuses: held, Game: bullsGame(s, "refused")})
		s.Require().Error(err)
		s.True(errors.Is(err, status.ErrNotInGame))
		s.Equal(`status: no status called "toughened" on the world's list`, err.Error(), "the world list's words, no prefix")
	}
}

// A world status that does not read keeps the machinery's words and
// CodeInvalidArgument: the game has it, and cannot say.
func (s *RefuseHeldStatusesSuite) TestAWorldStatusThatDoesNotReadCannotBeTold() {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"broken": json.RawMessage(`{"name":"Broken","again":"sometimes"}`)})
	s.Require().NoError(err)
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "broken"})
	err = RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: d, Game: game})
	s.Require().Error(err)
	s.False(errors.Is(err, status.ErrNotInGame))
	s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
	s.Contains(err.Error(), `cannot tell whether a second giving of "broken" is refused`)
}

func (s *RefuseHeldStatusesSuite) TestNoInputIsRefused() {
	s.Equal(rpgerr.CodeNil, rpgerr.GetCode(RefuseHeldStatuses(nil)))
	s.Equal(rpgerr.CodeNil, rpgerr.GetCode(RefuseHeldStatuses(&RefuseHeldStatusesInput{})))
}

// bothHolder reports its statuses, as a live sheet does.
type bothHolder struct {
	statuses []status.Data
}

func (h *bothHolder) GetID() string            { return "holder-1" }
func (h *bothHolder) GetType() core.EntityType { return EntityTypeFeature }
func (h *bothHolder) Statuses() []status.Data  { return h.statuses }

// A live holder is asked of its statuses.
func (s *RefuseHeldStatusesSuite) TestALiveHolderOfStatusesOnlyIsAskedOfThem() {
	holder := &bothHolder{statuses: []status.Data{s.raging()}}
	err := RefuseHeldStatus(&RefuseHeldStatusInput{Definition: rageDescription(s.T()), Holder: holder})
	s.Require().Error(err)
	s.Equal("already raging", err.Error())

	barbarian := newStubEntityWithRage("holder-1", 3)
	barbarian.statuses = []status.Data{s.raging()}
	can := newRageForTest("rage-feature").CanActivate(context.Background(), barbarian, FeatureInput{})
	s.Require().Error(can, "the feature's own check reads the same system")
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(can))
	s.Equal("already raging", can.Error())
}

// gameStatusHolder is a live holder read by its statuses alone.
type gameStatusHolder struct{ held []status.Data }

func (h *gameStatusHolder) GetID() string            { return "holder-1" }
func (h *gameStatusHolder) GetType() core.EntityType { return EntityTypeFeature }
func (h *gameStatusHolder) Statuses() []status.Data  { return h.held }

func (s *RefuseHeldStatusesSuite) TestALiveHolderIsAskedInItsGame() {
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"site_glow": json.RawMessage(
		`{"name":"Glow","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().NoError(err)
	d := givingTo(actions.EffectSelf, actions.StatusGiving{ID: "site_glow"})
	holder := &gameStatusHolder{held: []status.Data{{ID: "site_glow"}}}
	err = RefuseHeldStatus(&RefuseHeldStatusInput{Definition: d, Holder: holder, Game: game})
	s.Require().Error(err)
	s.Equal("already holding Glow", err.Error())
}
