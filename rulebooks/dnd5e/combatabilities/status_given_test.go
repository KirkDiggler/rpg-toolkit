// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AbilitiesGiveStatusesSuite holds each combat ability's giving against the
// rulebook: the status it gives beside its condition is the rulebook's, and
// with the giver the courier fills it is everything that status asks for.
type AbilitiesGiveStatusesSuite struct {
	suite.Suite
}

func TestAbilitiesGiveStatusesSuite(t *testing.T) { suite.Run(t, new(AbilitiesGiveStatusesSuite)) }

// give gives the ability's status from the rulebook game, as the courier
// does, with the giver filled, and returns its id.
func (s *AbilitiesGiveStatusesSuite) give(ability actions.GivesStatus, to actions.EffectTarget) string {
	effect := ability.StatusGiven()
	s.Require().NoError(effect.Validate())
	s.Equal(to, effect.To)
	s.Require().NotNil(effect.Status)
	out, err := status.RulebookGame().Give(&status.GiveInput{
		ID: effect.Status.ID, With: map[string]any{status.GiverHole: "hero-1"},
	})
	s.Require().NoError(err, effect.Status.ID)
	return out.Status.Name
}

func (s *AbilitiesGiveStatusesSuite) TestDodgeGivesDodging() {
	s.Equal("dodging", s.give(combatabilities.NewDodge("dodge-1"), actions.EffectSelf))
}

func (s *AbilitiesGiveStatusesSuite) TestDisengageGivesDisengaging() {
	s.Equal("disengaging", s.give(combatabilities.NewDisengage("disengage-1"), actions.EffectSelf))
}

func (s *AbilitiesGiveStatusesSuite) TestHelpGivesTheAllyHelped() {
	s.Equal("helped", s.give(combatabilities.NewHelp("help-1"), actions.EffectOther))
}

func (s *AbilitiesGiveStatusesSuite) TestHideGivesHidden() {
	s.Equal("hidden", s.give(combatabilities.NewHide("hide-1"), actions.EffectSelf))
}

// Door: Hide.StatusGiven. The Hide action gives hidden only through Hide's
// check (rpg-project#2027): Stealth against the passive Perception of the
// watchers. The giving is HideGiving, the one definition every Hide shares.
func (s *AbilitiesGiveStatusesSuite) TestHideGivesHiddenOnlyThroughItsCheck() {
	effect := combatabilities.NewHide("hide-1").StatusGiven()

	s.Equal(combatabilities.HideGiving(), effect)
	s.Require().NotNil(effect.Test)
	s.Require().NotNil(effect.Test.Check)
	s.Equal(actions.CheckGate{
		Skill: skills.Stealth,
		Against: actions.CheckAgainst{Passive: &actions.PassiveScore{
			Skill: skills.Perception, Of: actions.CheckOfWatchers,
		}},
	}, *effect.Test.Check)
	s.Equal(combatabilities.HideCheck(), *effect.Test.Check)
}

// Door: HideGiving. Each call is the caller's own: changing one giving's
// check changes no other Hide's.
func (s *AbilitiesGiveStatusesSuite) TestEveryHideGivingIsItsOwn() {
	first := combatabilities.HideGiving()
	first.Test.Check.Against.Passive.Of = "somebody"
	first.Status.ID = "seen"

	again := combatabilities.HideGiving()
	s.Equal(actions.CheckOfWatchers, again.Test.Check.Against.Passive.Of)
	s.Equal("hidden", again.Status.ID)
	s.Equal(actions.CheckOfWatchers, combatabilities.HideCheck().Against.Passive.Of)
}
