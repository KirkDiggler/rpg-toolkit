// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
)

// NotOfferedSuite is the one refusal for an answer a choice did not offer
// (rpg-project#2019), for every kind of option a choice offers: a known
// thing is named as a player reads it and said to be not offered; a thing
// that is no thing at all is quoted as sent and said not to exist.
type NotOfferedSuite struct {
	suite.Suite
}

func TestNotOfferedSuite(t *testing.T) {
	suite.Run(t, new(NotOfferedSuite))
}

// refusal is the one message Validate gives for submission against reqs.
func (s *NotOfferedSuite) refusal(reqs *Requirements, submission Submission) string {
	subs := NewSubmissions()
	subs.Add(submission)
	result := NewValidator().Validate(reqs, subs)
	s.Require().False(result.Valid, "the answer is refused")
	s.Require().Len(result.Errors, 1, "one refusal: %+v", result.Errors)
	return result.Errors[0].Message
}

func (s *NotOfferedSuite) TestEveryKindNamesAKnownThingAndQuotesAnUnknownOne() {
	const choice ChoiceID = "not-offered-test"
	cases := []struct {
		name        string
		reqs        *Requirements
		category    shared.ChoiceCategory
		known       shared.SelectionID
		knownSays   string
		unknownSays string
	}{
		{
			name:     "subclass",
			reqs:     &Requirements{Subclass: &SubclassRequirement{ID: choice, Options: []classes.Subclass{classes.DraconicBloodline}, Label: "Sorcerous Origin"}},
			category: shared.ChoiceSubclass, known: classes.WildMagic,
			knownSays: "Wild Magic is not offered", unknownSays: `There is no subclass called "not-a-thing"`,
		},
		{
			name:     "cantrip",
			reqs:     &Requirements{Cantrips: &CantripRequirement{ID: choice, Count: 1, Options: []spells.Spell{spells.FireBolt}}},
			category: shared.ChoiceCantrips, known: spells.MageHand,
			knownSays: "Mage Hand is not offered", unknownSays: `There is no cantrip called "not-a-thing"`,
		},
		{
			name: "fighting style",
			reqs: &Requirements{FightingStyle: &FightingStyleRequirement{
				ID: choice, Options: []fightingstyles.FightingStyle{fightingstyles.Defense},
			}},
			category: shared.ChoiceFightingStyle, known: fightingstyles.Archery,
			knownSays: "Archery is not offered", unknownSays: `There is no fighting style called "not-a-thing"`,
		},
		{
			name:     "skill",
			reqs:     &Requirements{Skills: &SkillRequirement{ID: choice, Count: 1, Options: []skills.Skill{skills.Arcana}}},
			category: shared.ChoiceSkills, known: skills.Stealth,
			knownSays: "Stealth is not offered", unknownSays: `There is no skill called "not-a-thing"`,
		},
		{
			name:     "tool",
			reqs:     &Requirements{Tools: &ToolRequirement{ID: choice, Count: 1, Options: []string{tools.Lute}}},
			category: shared.ChoiceToolProficiency, known: tools.DisguiseKit,
			knownSays: "Disguise Kit is not offered", unknownSays: `There is no tool called "not-a-thing"`,
		},
		{
			name:     "language",
			reqs:     &Requirements{Languages: []*LanguageRequirement{{ID: choice, Count: 1, Options: []languages.Language{languages.Elvish}}}},
			category: shared.ChoiceLanguages, known: languages.Dwarvish,
			knownSays: "Dwarvish is not offered", unknownSays: `There is no language called "not-a-thing"`,
		},
		{
			name:     "spell",
			reqs:     &Requirements{Spellbook: &SpellbookRequirement{ID: choice, Count: 1, Options: []spells.Spell{spells.MagicMissile}}},
			category: shared.ChoiceSpells, known: spells.Shield,
			knownSays: "Shield is not offered", unknownSays: `There is no spell called "not-a-thing"`,
		},
		{
			name: "equipment from a category",
			reqs: &Requirements{EquipmentCategories: []*EquipmentCategoryRequirement{{
				ID: choice, Choose: 1, Type: shared.EquipmentTypeTool,
				Categories: []shared.EquipmentCategory{equipment.CategoryMusicalInstruments},
			}}},
			category: shared.ChoiceEquipment, known: "longsword",
			knownSays: "Longsword is not offered", unknownSays: `There is no equipment called "not-a-thing"`,
		},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			s.Equal(tc.knownSays, s.refusal(tc.reqs, Submission{
				Category: tc.category, Source: shared.SourceClass, ChoiceID: choice,
				Values: []shared.SelectionID{tc.known},
			}), "a known thing not offered here")
			s.Equal(tc.unknownSays, s.refusal(tc.reqs, Submission{
				Category: tc.category, Source: shared.SourceClass, ChoiceID: choice,
				Values: []shared.SelectionID{"not-a-thing"},
			}), "no such thing at all")
		})
	}
}

// An equipment option (a starting-kit bundle) exists only inside the
// choice that offers it: there is no catalogue of bundles to find another
// one's name in, so one this choice does not hold is no thing here, quoted
// as sent.
func (s *NotOfferedSuite) TestAnEquipmentOptionThisChoiceDoesNotHoldIsQuoted() {
	reqs := &Requirements{Equipment: []*EquipmentRequirement{{
		ID: "not-offered-test", Choose: 1,
		Options: []EquipmentOption{{ID: "kit-a", Label: "A crossbow"}},
	}}}

	s.Equal(`There is no option "sorcerer-weapon-crossbow" in this choice`, s.refusal(reqs, Submission{
		Category: shared.ChoiceEquipment, Source: shared.SourceClass, ChoiceID: "not-offered-test",
		OptionID: "sorcerer-weapon-crossbow", Values: []shared.SelectionID{"sorcerer-weapon-crossbow"},
	}))
}
