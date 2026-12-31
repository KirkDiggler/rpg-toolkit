// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// ClassAnswerWordsSuite pins the sentences of the class-answer refusals
// that no class's content reaches today (rpg-project#2046).
type ClassAnswerWordsSuite struct {
	suite.Suite
}

func TestClassAnswerWordsSuite(t *testing.T) {
	suite.Run(t, new(ClassAnswerWordsSuite))
}

// One pick is "was", any other count "were".
func (s *ClassAnswerWordsSuite) TestWrongPickCountAgreesWithTheCount() {
	s.Equal("Two martial weapons asks you to choose 2, and 1 was chosen", WrongPickCount("Two martial weapons", 2, 1))
	s.Equal("Two martial weapons asks you to choose 2, and 0 were chosen", WrongPickCount("Two martial weapons", 2, 0))
	s.Equal("Two martial weapons asks you to choose 2, and 3 were chosen", WrongPickCount("Two martial weapons", 2, 3))
}

// An option with no label is "This option": every option has a label
// today, so only this test holds the fallback.
func (s *ClassAnswerWordsSuite) TestAnUnlabelledOptionIsThisOption() {
	s.Equal("This option asks you to choose 1, and 2 were chosen", WrongPickCount("", 1, 2))
}

// Expertise in a skill no catalogue knows quotes the id as sent, so an
// empty or invented id reads as one (rpg-project#2052).
func (s *ClassAnswerWordsSuite) TestExpertiseInAnUnknownSkillQuotesIt() {
	s.Equal(`Expertise needs a skill you are proficient in: "zz-skill" is not one`, ExpertiseNotProficient("zz-skill"))
	s.Equal(`Expertise needs a skill you are proficient in: "" is not one`, ExpertiseNotProficient(""))
}

// An equipment answer that names an option and no items chose nothing: it
// is refused whatever order answerValues reads the option and the items in.
func (s *ClassAnswerWordsSuite) TestAnEquipmentAnswerWithAnOptionAndNoItemsChoseNothing() {
	empty := NothingChosen([]ChoiceData{{
		Category: shared.ChoiceEquipment, Source: shared.SourceClass,
		ChoiceID: FighterArmor, OptionID: FighterArmorChainMail,
	}})

	s.Require().NotNil(empty)
	s.Equal("Your class's choice of equipment has nothing chosen", empty.Message)
}
