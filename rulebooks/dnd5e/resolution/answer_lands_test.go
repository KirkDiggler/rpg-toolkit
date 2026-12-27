// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
)

// AnswerLandsTestSuite resumes the wolf's hit on the wrath hero, paused on
// the storm's post-hit offer, over a hero who no longer holds the storm:
// the status ended while the pause waited, so a yes to it lands nowhere.
type AnswerLandsTestSuite struct {
	suite.Suite
}

// TestAnswerLandsSuite runs [AnswerLandsTestSuite].
func TestAnswerLandsSuite(t *testing.T) {
	suite.Run(t, new(AnswerLandsTestSuite))
}

// resumedWithoutTheStorm poses the storm's offer on the wolf's hit, takes
// it, and resumes over a hero holding no statuses and one reaction.
func (s *AnswerLandsTestSuite) resumedWithoutTheStorm() *Output {
	t := s.T()
	out, err := wolfStrikesHero(t, wrathHero(t), NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
	}))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "precondition: the storm's offer posed")
	machine, err := Resume(&ResumeInput{
		Pause: *out.Posed, Answer: Take(stormLightning),
		Roller: &actionRoller{damage: [][]int{{5, 5}, {3}}, singles: []int{20}},
	})
	s.Require().NoError(err)
	hero := wrathHero(t)
	hero.Statuses = nil
	resumed, err := wolfStrikesHero(t, hero, machine)
	s.Require().NoError(err)
	return resumed
}

// TestAYesToAStatusThatEndedIsNotCharged: the hero keeps the reaction the
// pause priced. Catches: a door that charges a yes before asking whether
// it lands ([payIfLands]), which spends the reaction on nothing.
func (s *AnswerLandsTestSuite) TestAYesToAStatusThatEndedIsNotCharged() {
	resumed := s.resumedWithoutTheStorm()

	var hero *character.Data
	for _, sheet := range resumed.DirtyCharacters {
		if sheet.ID == heroID {
			hero = sheet
		}
	}
	if hero != nil && hero.ActionEconomy != nil {
		s.Equal(1, hero.ActionEconomy.ReactionsRemaining, "the reaction is not spent on a storm the hero no longer holds")
	}
}

// TestAYesToAStatusThatEndedIsNeitherToldNorDone: no taking is told and no
// storm damage lands. Catches: a resume that answers without asking
// whether the offering status is still held ([courier.holds]).
func (s *AnswerLandsTestSuite) TestAYesToAStatusThatEndedIsNeitherToldNorDone() {
	resumed := s.resumedWithoutTheStorm()

	s.Empty(takenOffers(resumed), "no taking of a storm nobody holds")
	struck, ok := resumed.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Empty(struck.StatusDamage, "the storm deals nothing")
}
