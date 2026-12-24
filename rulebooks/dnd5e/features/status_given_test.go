// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FeaturesGiveStatusesSuite holds each feature's giving against the
// rulebook: the status it gives beside its condition is the rulebook's, and
// with what the courier fills (the giver) it is everything that status asks
// for.
type FeaturesGiveStatusesSuite struct {
	suite.Suite
}

func TestFeaturesGiveStatusesSuite(t *testing.T) { suite.Run(t, new(FeaturesGiveStatusesSuite)) }

// give gives effect's status from the rulebook game, as the courier does,
// with the giver filled.
func (s *FeaturesGiveStatusesSuite) give(effect actions.EffectProfile) status.Data {
	s.Require().NoError(effect.Validate())
	s.Require().NotNil(effect.Status)
	s.Require().True(effect.Status.Rulebook())
	with := map[string]any{status.GiverHole: "hero-1"}
	for name, value := range effect.Status.With {
		with[name] = value
	}
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: effect.Status.ID, With: with})
	s.Require().NoError(err, effect.Status.ID)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

func (s *FeaturesGiveStatusesSuite) TestRageGivesItsBonusByLevel() {
	for level, bonus := range map[int]int{1: 2, 8: 2, 9: 3, 15: 3, 16: 4, 20: 4} {
		d, err := newRageForTest("rage-feature").Definition(newStubEntityWithRage("barbarian-1", level))
		s.Require().NoError(err)
		s.Require().NotNil(d.Effect.Condition, "the raging condition is still given until the flip")
		data := s.give(*d.Effect)
		s.Equal("raging", data.ID)
		s.Equal(bonus, data.With["damage_bonus"], "level %d", level)
	}
}

func (s *FeaturesGiveStatusesSuite) TestAnNPCRageGivesItsFixedBonus() {
	d, err := DescribeFromRef(&DescribeFromRefInput{
		Ref:        *refs.Features.Rage(),
		Parameters: json.RawMessage(`{"damage_bonus": 3}`),
		Giver: dnd5eEvents.RollSource{
			Ref: refs.Classes.Barbarian(), Name: "Orc War Chief", Label: "Orc War Chief", SourceID: "orc-1",
		},
	})
	s.Require().NoError(err)
	data := s.give(*d.Effect)
	s.Equal("raging", data.ID)
	s.Equal(3, data.With["damage_bonus"])
}

func (s *FeaturesGiveStatusesSuite) TestTheByLevelEntryGivesNoStatusWithoutALevel() {
	d, err := DescribeFromRef(&DescribeFromRefInput{
		Ref:        *refs.Features.Rage(),
		Parameters: json.RawMessage(`{"damage_bonus": "barbarian level"}`),
		Giver: dnd5eEvents.RollSource{
			Ref: refs.Classes.Barbarian(), Name: "Barbarian", Label: "Barbarian", SourceID: "barbarian-1",
		},
	})
	s.Require().NoError(err)
	s.Nil(d.Effect.Status, "no level, no number: the barbarian's Definition gives it")
}

func (s *FeaturesGiveStatusesSuite) TestRageDamageBonusIsTheRageTable() {
	for level, bonus := range map[int]int{1: 2, 9: 3, 16: 4} {
		s.Equal(bonus, rageDamageBonus(level), "level %d", level)
	}
}

func (s *FeaturesGiveStatusesSuite) TestRecklessAttackGivesItsStatus() {
	effect := (&RecklessAttack{}).StatusGiven()
	s.Equal(actions.EffectSelf, effect.To)
	s.Equal("reckless_attack", s.give(effect).ID)
}

func (s *FeaturesGiveStatusesSuite) TestStepOfTheWindDisengageGivesDisengaging() {
	effect := (&StepOfTheWind{}).StatusGiven()
	s.Equal(actions.EffectSelf, effect.To)
	s.Equal("disengaging", s.give(effect).ID)
}

func (s *FeaturesGiveStatusesSuite) TestBardicInspirationGivesTheDieToTheTarget() {
	effect := (&BardicInspiration{}).StatusGiven()
	s.Equal(actions.EffectOther, effect.To, "a creature other than the bard")
	data := s.give(effect)
	s.Equal("inspired", data.ID)
	s.Equal("1d6", data.With["die"])
	s.Equal("hero-1", data.With[status.GiverHole], "the bard who gave it")
}
