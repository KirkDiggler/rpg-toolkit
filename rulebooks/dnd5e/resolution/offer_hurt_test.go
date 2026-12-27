// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// OfferHurtTestSuite pins what Wrath of the Storm's offer, heard on hurt,
// does when the blow that hurt its holder leaves the holder unable to
// answer.
type OfferHurtTestSuite struct {
	suite.Suite
}

// TestOfferHurtSuite runs [OfferHurtTestSuite].
func TestOfferHurtSuite(t *testing.T) {
	suite.Run(t, new(OfferHurtTestSuite))
}

// TestABlowThatDropsTheHolderToZeroGivesNoOffer: the wolf's claw drops the
// hero, who holds Wrath of the Storm and a reaction, from 2 hit points to
// 0. The storm hears hurt but its holder is down: nothing is posed, nothing
// is charged and the strike finishes with the blow. On 20 hit points the
// same blow is offered the storm.
func (s *OfferHurtTestSuite) TestABlowThatDropsTheHolderToZeroGivesNoOffer() {
	strike := func() Machine {
		return NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
			Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}}})
	}

	standing := wrathHero(s.T())
	out, err := wolfStrikesHero(s.T(), standing, strike())
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "precondition: a hero left standing is offered the storm")

	down := wrathHero(s.T())
	down.HitPoints = 2
	out, err = wolfStrikesHero(s.T(), down, strike())
	s.Require().NoError(err)
	s.Nil(out.Posed, "a holder dropped to 0 is offered nothing")
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(struck.Hit)
	s.False(struck.Continued)
	s.Empty(struck.StatusDamage, "the storm did not answer")
	s.Equal(2, heroUses(out, "wrath_of_the_storm"), "no Wrath point spent")
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == heroID {
			s.Equal(0, sheet.HitPoints, "the blow landed")
			if sheet.ActionEconomy != nil {
				s.Equal(1, sheet.ActionEconomy.ReactionsRemaining, "no reaction spent")
			}
		}
	}
}
