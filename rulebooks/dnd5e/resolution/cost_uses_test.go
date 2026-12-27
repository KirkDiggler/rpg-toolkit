// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CostUsesTestSuite pins the uses a pause states ([Cost.Uses]): stated
// from the offer's pool half, and paid by the taking, exactly once.
type CostUsesTestSuite struct {
	suite.Suite
}

// TestCostUsesSuite runs [CostUsesTestSuite].
func TestCostUsesSuite(t *testing.T) {
	suite.Run(t, new(CostUsesTestSuite))
}

// clawAtTheStorm is the wolf's claw at a hero holding Wrath of the Storm
// with uses of it left.
func (s *CostUsesTestSuite) clawAtTheStorm(uses int) *Output {
	hero := wrathHero(s.T())
	hero.Statuses = []status.Data{{ID: "wrath_of_the_storm", Have: map[string]int{"uses": uses}, With: map[string]any{"uses": 2, "save_dc": 13}}}
	out, err := wolfStrikesHero(s.T(), hero, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}}}))
	s.Require().NoError(err)
	return out
}

// TestAStormWithUsesLeftStatesOneUse: with two uses left the pause states
// one reaction and one use of the storm, and charges neither yet.
func (s *CostUsesTestSuite) TestAStormWithUsesLeftStatesOneUse() {
	out := s.clawAtTheStorm(2)
	s.Require().NotNil(out.Posed)
	s.Equal([]StatusUse{{Holder: heroID, Status: "wrath_of_the_storm", Resource: "uses", N: 1}}, out.Posed.Cost.Uses)
	s.Equal(2, heroUses(out, "wrath_of_the_storm"), "nothing is spent at the pause")
}

// TestAStormWithNoUsesLeftIsNotOffered: with no use left the storm's yes
// cannot be paid, so nothing is posed and the claw finishes.
func (s *CostUsesTestSuite) TestAStormWithNoUsesLeftIsNotOffered() {
	out := s.clawAtTheStorm(0)
	s.Nil(out.Posed, "a short pool is not offered")
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(struck.Hit)
	s.Empty(struck.StatusDamage)
}
