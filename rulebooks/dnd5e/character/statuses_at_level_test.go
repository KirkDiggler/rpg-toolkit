// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusesAtLevelSuite holds StatusesAtLevel to what the rules make: a
// created character holds its level-1 answer, and a character advanced to a
// level holds that level's.
type StatusesAtLevelSuite struct {
	suite.Suite
	ctx context.Context
}

func TestStatusesAtLevelSuite(t *testing.T) { suite.Run(t, new(StatusesAtLevelSuite)) }

func (s *StatusesAtLevelSuite) SetupTest() { s.ctx = context.Background() }

// of is StatusesAtLevel for the character as it stands.
func (s *StatusesAtLevelSuite) of(char *Character, level int, style *fightingstyles.FightingStyle) []status.Data {
	out, err := StatusesAtLevel(&StatusesAtLevelInput{
		Class: char.classID, Level: level, Subclass: char.subclassID,
		FightingStyle: style, Scores: char.AbilityScores(),
	})
	s.Require().NoError(err)
	return out.Statuses
}

func (s *StatusesAtLevelSuite) TestACreatedCharacterHoldsItsLevelOne() {
	defense := fightingstyles.Defense
	for name, made := range map[string]struct {
		draft *Draft
		style *fightingstyles.FightingStyle
	}{
		"fighter with Defense": {newFighterDraft(s.T()), &defense},
		"barbarian":            {newBarbarianDraft(s.T()), nil},
		"monk":                 {newMonkDraft(s.T()), nil},
		"rogue":                {newRogueDraft(s.T()), nil},
		"tempest cleric":       {s.clericDraft(classes.TempestDomain), nil},
		"light cleric":         {s.clericDraft(classes.LightDomain), nil},
		"life cleric":          {s.clericDraft(classes.LifeDomain), nil},
	} {
		char, err := made.draft.ToCharacter(s.ctx, "c-1", events.NewEventBus())
		s.Require().NoError(err, name)
		s.Equal(char.Statuses(), s.of(char, 1, made.style), name)
	}
}

func (s *StatusesAtLevelSuite) TestATempestClericHoldsWrathWithItsUses() {
	char, err := s.clericDraft(classes.TempestDomain).ToCharacter(s.ctx, "c-1", events.NewEventBus())
	s.Require().NoError(err)
	wrath, ok := status.Find(s.of(char, 1, nil), refs.Features.WrathOfTheStorm().ID)
	s.Require().True(ok)
	s.Equal(max(1, char.AbilityScores().Modifier(abilities.WIS)), wrath.With[status.NumberUses])
}

func (s *StatusesAtLevelSuite) TestAnAdvancedCharacterHoldsItsLevel() {
	defense := fightingstyles.Defense
	for name, made := range map[string]struct {
		draft *Draft
		style *fightingstyles.FightingStyle
		// chosen is what level 2 asks for, answered.
		chosen []choices.ChoiceData
	}{
		"fighter with Defense": {newFighterDraft(s.T()), &defense, nil},
		"barbarian":            {newBarbarianDraft(s.T()), nil, nil},
		"paladin with Defense": {newPaladinDraft(s.T()), &defense, []choices.ChoiceData{paladinStyle(defense)}},
	} {
		char, err := made.draft.ToCharacter(s.ctx, "c-1", events.NewEventBus())
		s.Require().NoError(err, name)
		char.experience = ExperienceThresholdForLevel(2)
		_, err = char.Advance(s.ctx, &AdvanceInput{
			ClassID: char.classID, HitPointMethod: HitPointMethodAverage, Choices: made.chosen,
		})
		s.Require().NoError(err, name)
		s.Equal(char.Statuses(), s.of(char, 2, made.style), name)
	}
}

func (s *StatusesAtLevelSuite) TestRefusals() {
	for name, in := range map[string]*StatusesAtLevelInput{
		"no input":      nil,
		"level 0":       {Class: classes.Fighter, Level: 0},
		"level 21":      {Class: classes.Fighter, Level: 21},
		"unknown style": {Class: classes.Fighter, Level: 1, FightingStyle: juggling()},
		"unknown style below the level its class asks for one": {
			Class: classes.Paladin, Level: 1, FightingStyle: juggling(),
		},
		"unknown style for a class that never asks for one": {
			Class: classes.Bard, Level: 3, FightingStyle: juggling(),
		},
	} {
		out, err := StatusesAtLevel(in)
		s.Require().Error(err, name)
		s.Nil(out, name)
		s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err), name)
	}
}

// juggling is a fighting style the rulebook does not name.
func juggling() *fightingstyles.FightingStyle {
	f := fightingstyles.FightingStyle("juggling")
	return &f
}

// clericDraft is ClericFinalizeSuite's cleric with the given domain.
func (s *StatusesAtLevelSuite) clericDraft(domain classes.Subclass) *Draft {
	c := &ClericFinalizeSuite{}
	c.SetT(s.T())
	input := c.classInput()
	input.SubclassID = domain
	if domain == classes.LightDomain {
		// The domain grants Light, so it is not chosen.
		input.Choices.Cantrips = []spells.Spell{spells.SacredFlame, spells.Guidance, spells.TollTheDead}
	}
	return c.draft(input)
}
