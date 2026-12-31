// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// CunningActionSuite is the rogue's Cunning Action described as options
// (rpg-project#1987): Dash and Disengage for a bonus action, no pool.
type CunningActionSuite struct {
	suite.Suite
	feature features.Feature
}

func TestCunningActionSuite(t *testing.T) { suite.Run(t, new(CunningActionSuite)) }

// rogue is an owner with a speed, for the options that read it.
type rogue struct{ speed int }

func (rogue) GetID() string            { return "test-rogue" }
func (rogue) GetType() core.EntityType { return "character" }
func (r rogue) GetSpeed() int          { return r.speed }

func (s *CunningActionSuite) SetupTest() {
	out, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref: refs.Features.CunningAction().String(), Config: json.RawMessage(`{}`), CharacterID: "test-rogue",
	})
	s.Require().NoError(err)
	s.feature = out.Feature
}

// optionsFor asks the feature for its options with owner.
func (s *CunningActionSuite) optionsFor(owner core.Entity) ([]features.Option, error) {
	describes, ok := s.feature.(features.DescribesOptions)
	s.Require().True(ok, "Cunning Action describes its options")
	return describes.Options(owner)
}

// option is the option under key, for a rogue at speed 30.
func (s *CunningActionSuite) option(key string) features.Option {
	options, err := s.optionsFor(rogue{speed: 30})
	s.Require().NoError(err)
	for _, option := range options {
		if option.Key == key {
			return option
		}
	}
	s.Failf("no option", "no option %q", key)
	return features.Option{}
}

// Door: CunningAction.Options. Three options, in the rule's order, each a
// bonus action and nothing more.
func (s *CunningActionSuite) TestCunningActionOffersDashDisengageAndHide() {
	options, err := s.optionsFor(rogue{speed: 30})
	s.Require().NoError(err)

	keys := make([]string, 0, len(options))
	for _, option := range options {
		keys = append(keys, option.Key)
		s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, option.Definition.Cost.Slots, option.Key)
		s.Empty(option.Definition.Cost.Pools, "%s spends no pool", option.Key)
		s.Equal(*refs.Features.CunningAction(), option.Definition.Ref)
		s.Equal(option.Name, option.Definition.Name)
	}
	s.Equal([]string{"dash", "disengage", "hide"}, keys)
	s.Equal("Cunning Action: Dash", options[0].Name)
	s.Equal("Cunning Action: Disengage", options[1].Name)
	s.Equal("Cunning Action: Hide", options[2].Name)
}

// Door: CunningAction.Options. Hide is exactly one bonus action, and its
// body is the Hide action's own giving: hidden on the rogue, only through
// Hide's check (combatabilities.HideGiving, never a copy).
func (s *CunningActionSuite) TestCunningActionHideCostsABonusActionAndGivesHiddenThroughHidesCheck() {
	hide := s.option("hide")

	s.Require().NoError(hide.Definition.Validate())
	s.Equal(&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}}, hide.Definition.Cost,
		"exactly one bonus slot")
	status, onUser := hide.Definition.StatusOnUser()
	s.True(onUser)
	s.Equal("hidden", status)
	s.Require().NotNil(hide.Definition.Effect)
	s.Equal(combatabilities.HideGiving(), *hide.Definition.Effect)
}

// Door: actions.Describe. A player reads Hide's check from the
// description's facts, in the rulebook's words, never from words the option
// writes itself.
func (s *CunningActionSuite) TestCunningActionHideTellsItsCheckByItsFacts() {
	hide := s.option("hide")

	described, err := actions.Describe(&actions.DescribeInput{Definition: *hide.Definition})
	s.Require().NoError(err)
	s.Require().NotNil(described.Facts.Test)
	s.Equal("Stealth against the passive Perception of everyone not on your side who can see you",
		described.Facts.Test.Words())
	s.NotContains(hide.Definition.Description, "Stealth", "the check's words are the facts', not the prose's")
}

func (s *CunningActionSuite) TestCunningActionDashIsHerSpeedInMovementForABonusAction() {
	for _, speed := range []int{30, 35} {
		options, err := s.optionsFor(rogue{speed: speed})
		s.Require().NoError(err)
		dash := options[0]

		s.Require().NoError(dash.Definition.Validate())
		s.True(dash.Definition.OnlyItsPrice(), "no profile: it is its price")
		s.Equal(map[combat.CapacityType]int{combat.CapacityMovement: 1}, dash.Definition.Cost.GrantsInSpeeds,
			"one of her speed, measured when she pays, never a fixed 30")
		s.Empty(dash.Definition.Cost.Grants)
	}
}

func (s *CunningActionSuite) TestCunningActionDisengageGivesDisengaging() {
	disengage := s.option("disengage")

	s.Require().NoError(disengage.Definition.Validate())
	s.Equal(&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}}, disengage.Definition.Cost,
		"exactly one bonus slot")
	s.Require().NotNil(disengage.Definition.Effect)
	s.Equal(actions.EffectSelf, disengage.Definition.Effect.To)
	status, onUser := disengage.Definition.StatusOnUser()
	s.True(onUser)
	s.Equal("disengaging", status)
}

// Each option says its own words; the feature names all three.
func (s *CunningActionSuite) TestEachOptionDescribesItselfAndTheFeatureNamesAllThree() {
	s.Equal("Dash as a bonus action: you gain extra movement equal to your speed this turn.",
		s.option("dash").Definition.Description)
	s.Equal("Disengage as a bonus action, so your movement does not provoke opportunity attacks.",
		s.option("disengage").Definition.Description)
	s.Equal("Hide as a bonus action: if your check succeeds, you are hidden.",
		s.option("hide").Definition.Description)
	s.NotContains(s.option("dash").Definition.Description, "Disengage")
	s.NotContains(s.option("disengage").Definition.Description, "Dash")
	s.Equal("Dash, Disengage or Hide as a bonus action.", s.feature.Description())
}

// An owner with no speed is described all the same, Hide with the pair:
// the description reads no speed.
func (s *CunningActionSuite) TestCunningActionDescribesAnOwnerWithNoSpeed() {
	for name, owner := range map[string]core.Entity{"speed 0": rogue{speed: 0}, "no owner": nil} {
		options, err := s.optionsFor(owner)

		s.Require().NoError(err, name)
		var keys []string
		for _, option := range options {
			keys = append(keys, option.Key)
		}
		s.Equal([]string{"dash", "disengage", "hide"}, keys, name)
	}
}

func (s *CunningActionSuite) TestCunningActionActivateRefusesAsDescribed() {
	err := s.feature.Activate(context.Background(), rogue{speed: 30}, features.FeatureInput{})

	s.ErrorIs(err, features.ErrUsedFromItsDescription)
}

func (s *CunningActionSuite) TestCunningActionNeedsATurn() {
	s.True(features.NeedsATurn(*refs.Features.CunningAction()))
	err := features.RefuseOffATurn(*refs.Features.CunningAction())

	s.Require().Error(err)
	s.Equal("only in a fight", err.Error())
}

func (s *CunningActionSuite) TestCunningActionSurvivesToJSONAndLoad() {
	raw, err := s.feature.ToJSON()
	s.Require().NoError(err)

	loaded, err := features.LoadJSON(raw)

	s.Require().NoError(err)
	s.Equal(refs.Features.CunningAction(), loaded.Ref())
	s.Equal("Cunning Action", loaded.Name())
	_, described := loaded.(features.DescribesOptions)
	s.True(described)
}
