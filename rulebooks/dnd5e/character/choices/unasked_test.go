// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// UnaskedSuite is the one refusal of an answer no requirement asks for
// (rpg-project#2008): its choice id, the empty one included, is not among
// the ids of the requirements that apply. It is said as what the source
// did not ask for.
type UnaskedSuite struct {
	suite.Suite
}

func TestUnaskedSuite(t *testing.T) {
	suite.Run(t, new(UnaskedSuite))
}

func (s *UnaskedSuite) answers(subs ...Submission) *Submissions {
	out := NewSubmissions()
	for _, sub := range subs {
		out.Add(sub)
	}
	return out
}

func (s *UnaskedSuite) TestAnAnswerARequirementAsksForPasses() {
	human := RaceRequirementsFor(races.Human, "")

	s.Nil(Unasked(s.answers(Submission{
		Category: shared.ChoiceLanguages, Source: shared.SourceRace, ChoiceID: HumanLanguage,
		Values: []shared.SelectionID{languages.Dwarvish},
	}), human...))
}

func (s *UnaskedSuite) TestAnAnswerWithNoChoiceIdIsRefused() {
	woodElf := RaceRequirementsFor(races.Elf, races.WoodElf)

	refused := Unasked(s.answers(Submission{
		Category: shared.ChoiceLanguages, Source: shared.SourceRace,
		Values: []shared.SelectionID{languages.Draconic},
	}), woodElf...)

	s.Require().NotNil(refused)
	s.Equal("Your race does not ask you to choose a language: Draconic", refused.Message)
	s.Equal(shared.ChoiceLanguages, refused.Category)
	s.Equal(shared.SourceRace, refused.Source)
}

func (s *UnaskedSuite) TestAnAnswerToAChoiceNobodyOffersIsRefused() {
	refused := Unasked(s.answers(Submission{
		Category: shared.ChoiceCantrips, Source: shared.SourceClass, ChoiceID: "fighter-cantrips",
		Values: []shared.SelectionID{spells.FireBolt},
	}), GetClassRequirements("fighter"))

	s.Require().NotNil(refused)
	s.Equal("Your class does not ask you to choose a cantrip: Fire Bolt", refused.Message)
	s.Equal(ChoiceID("fighter-cantrips"), refused.ChoiceID)
}

func (s *UnaskedSuite) TestEveryKindIsSaidInWords() {
	for category, words := range map[shared.ChoiceCategory]string{
		shared.ChoiceSkills:          "a skill",
		shared.ChoiceLanguages:       "a language",
		shared.ChoiceCantrips:        "a cantrip",
		shared.ChoiceSpells:          "a spell",
		shared.ChoiceToolProficiency: "a tool",
		shared.ChoiceEquipment:       "equipment",
		shared.ChoiceSubclass:        "a subclass",
		shared.ChoiceFightingStyle:   "a fighting style",
		shared.ChoiceExpertise:       "expertise",
	} {
		refused := Unasked(s.answers(Submission{Category: category, Source: shared.SourceBackground}))
		s.Require().NotNil(refused, category)
		s.Equal("Your background does not ask you to choose "+words, refused.Message, category)
	}
}

func (s *UnaskedSuite) TestTheFirstUnaskedAnswerIsTheOneRefused() {
	refused := Unasked(s.answers(
		Submission{Category: shared.ChoiceLanguages, Source: shared.SourceRace, ChoiceID: HumanLanguage},
		Submission{Category: shared.ChoiceSkills, Source: shared.SourceRace, Values: []shared.SelectionID{"arcana", "not-a-thing"}},
		Submission{Category: shared.ChoiceCantrips, Source: shared.SourceRace},
	), RaceRequirementsFor(races.Human, "")...)

	s.Require().NotNil(refused)
	s.Equal(`Your race does not ask you to choose a skill: Arcana, "not-a-thing"`, refused.Message,
		"each answer named as a player reads it; one that is no such thing quoted as sent")
}

// Equipment named as items is named from the equipment catalogue; a bundle
// (an option id) has no catalogue outside its choice and is quoted.
func (s *UnaskedSuite) TestEquipmentIsNamedAsItemsAndQuotedAsABundle() {
	items := Unasked(s.answers(Submission{
		Category: shared.ChoiceEquipment, Source: shared.SourceBackground, Values: []shared.SelectionID{"longsword"},
	}))
	s.Require().NotNil(items)
	s.Equal("Your background does not ask you to choose equipment: Longsword", items.Message)

	bundle := Unasked(s.answers(Submission{
		Category: shared.ChoiceEquipment, Source: shared.SourceBackground,
		OptionID: "soldier-kit-a", Values: []shared.SelectionID{"soldier-kit-a"},
	}))
	s.Require().NotNil(bundle)
	s.Equal(`Your background does not ask you to choose equipment: "soldier-kit-a"`, bundle.Message)
}
