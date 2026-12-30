// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// OneAnswerPerChoiceSuite holds the validator to one answer per choice id
// (rpg-toolkit#3147): a second submission for a choice is refused, naming the
// choice, whatever either answer says and in either order.
type OneAnswerPerChoiceSuite struct {
	suite.Suite
}

func TestOneAnswerPerChoiceSuite(t *testing.T) { suite.Run(t, new(OneAnswerPerChoiceSuite)) }

// oneAnswerCase is one category's requirement asking for a single answer, two
// answers it offers, and one it does not.
type oneAnswerCase struct {
	category  shared.ChoiceCategory
	id        ChoiceID
	reqs      *Requirements
	first     shared.SelectionID
	second    shared.SelectionID
	unoffered shared.SelectionID
}

// cases is one requirement per category the validator reads.
func (s *OneAnswerPerChoiceSuite) cases() map[string]oneAnswerCase {
	return map[string]oneAnswerCase{
		"skills": {
			category: shared.ChoiceSkills, id: "test-skills",
			reqs: &Requirements{Skills: &SkillRequirement{
				ID: "test-skills", Count: 1, Label: "Choose a skill",
				Options: []skills.Skill{skills.Athletics, skills.History},
			}},
			first: skills.Athletics, second: skills.History, unoffered: skills.Stealth,
		},
		"equipment": {
			category: shared.ChoiceEquipment, id: "test-equipment",
			reqs: &Requirements{Equipment: []*EquipmentRequirement{{
				ID: "test-equipment", Choose: 1, Label: "Choose your pack",
				Options: []EquipmentOption{{ID: "test-a"}, {ID: "test-b"}},
			}}},
			first: "test-a", second: "test-b", unoffered: "test-z",
		},
		"languages": {
			category: shared.ChoiceLanguages, id: "test-language",
			reqs: &Requirements{Languages: []*LanguageRequirement{{
				ID: "test-language", Count: 1, Label: "Choose a language",
				Options: []languages.Language{languages.Dwarvish, languages.Elvish},
			}}},
			first: languages.Dwarvish, second: languages.Elvish, unoffered: languages.Giant,
		},
		"tools": {
			category: shared.ChoiceToolProficiency, id: "test-tools",
			reqs: &Requirements{Tools: &ToolRequirement{
				ID: "test-tools", Count: 1, Label: "Choose a tool",
				Options: []string{string(proficiencies.ToolBrewer), string(proficiencies.ToolSmith)},
			}},
			first: string(proficiencies.ToolBrewer), second: string(proficiencies.ToolSmith),
			unoffered: string(proficiencies.ToolThieves),
		},
		"subclass": {
			category: shared.ChoiceSubclass, id: "test-subclass",
			reqs: &Requirements{Subclass: &SubclassRequirement{
				ID: "test-subclass", Label: "Choose an archetype",
				Options: []classes.Subclass{classes.Champion, classes.BattleMaster},
			}},
			first: classes.Champion, second: classes.BattleMaster, unoffered: classes.EldritchKnight,
		},
		"cantrips": {
			category: shared.ChoiceCantrips, id: "test-cantrips",
			reqs: &Requirements{Cantrips: &CantripRequirement{
				ID: "test-cantrips", Count: 1, Label: "Choose a cantrip",
				Options: []spells.Spell{spells.SacredFlame, spells.Guidance},
			}},
			first: spells.SacredFlame, second: spells.Guidance, unoffered: spells.FireBolt,
		},
		"spells": {
			category: shared.ChoiceSpells, id: "test-spells",
			reqs: &Requirements{Spellbook: &SpellbookRequirement{
				ID: "test-spells", Count: 1, SpellLevel: 1, Label: "Choose a spell",
				Options: []spells.Spell{spells.Bane, spells.Command},
			}},
			first: spells.Bane, second: spells.Command, unoffered: spells.Shield,
		},
		"fighting style": {
			category: shared.ChoiceFightingStyle, id: "test-style",
			reqs: &Requirements{FightingStyle: &FightingStyleRequirement{
				ID: "test-style", Label: "Choose a fighting style",
				Options: []fightingstyles.FightingStyle{fightingstyles.Defense, fightingstyles.Dueling},
			}},
			first: fightingstyles.Defense, second: fightingstyles.Dueling, unoffered: fightingstyles.Archery,
		},
		"expertise": {
			// Expertise names no options, so the third answer is only a
			// different one.
			category: shared.ChoiceExpertise, id: "test-expertise",
			reqs: &Requirements{Expertise: &ExpertiseRequirement{
				ID: "test-expertise", Count: 1, Label: "Choose expertise",
			}},
			first: skills.Stealth, second: skills.Perception, unoffered: skills.Athletics,
		},
	}
}

// answer is one submission for c's choice.
func (c oneAnswerCase) answer(value shared.SelectionID) Submission {
	sub := Submission{
		Category: c.category, Source: shared.SourceClass, ChoiceID: c.id,
		Values: []shared.SelectionID{value},
	}
	if c.category == shared.ChoiceEquipment {
		sub.OptionID = value
	}
	return sub
}

// submit is the submissions holding each answer in order.
func submit(answers ...Submission) *Submissions {
	subs := NewSubmissions()
	for _, a := range answers {
		subs.Add(a)
	}
	return subs
}

func (s *OneAnswerPerChoiceSuite) TestOneAnswerIsAccepted() {
	for name, c := range s.cases() {
		result := NewValidator().Validate(c.reqs, submit(c.answer(c.first)))
		s.True(result.Valid, "%s: %v", name, result.Errors)
	}
}

func (s *OneAnswerPerChoiceSuite) TestASecondAnswerIsRefused() {
	for name, c := range s.cases() {
		for order, answers := range map[string][]Submission{
			"two offered":           {c.answer(c.first), c.answer(c.second)},
			"two offered, reversed": {c.answer(c.second), c.answer(c.first)},
			"the same answer twice": {c.answer(c.first), c.answer(c.first)},
			"an unoffered second":   {c.answer(c.first), c.answer(c.unoffered)},
			"an unoffered first":    {c.answer(c.unoffered), c.answer(c.first)},
		} {
			result := NewValidator().Validate(c.reqs, submit(answers...))

			s.False(result.Valid, "%s, %s", name, order)
			s.Require().Len(result.Errors, 1,
				"%s, %s: the second answer is refused before either is read: %v", name, order, result.Errors)
			s.Equal(c.id, result.Errors[0].ChoiceID, "%s, %s", name, order)
			s.Equal(c.category, result.Errors[0].Category, "%s, %s", name, order)
			s.Contains(result.Errors[0].Message, string(c.id), "%s, %s: the refusal names the choice", name, order)
			s.Contains(result.Errors[0].Message, "more than once", "%s, %s", name, order)
		}
	}
}

func (s *OneAnswerPerChoiceSuite) TestTheRefusalCountsEveryAnswer() {
	for name, c := range s.cases() {
		result := NewValidator().Validate(c.reqs, submit(c.answer(c.first), c.answer(c.first), c.answer(c.first)))

		s.False(result.Valid, name)
		s.Require().Len(result.Errors, 1, "%s: one refusal for the one choice: %v", name, result.Errors)
		s.Contains(result.Errors[0].Message, "(3 answers)", name)
	}
}

func (s *OneAnswerPerChoiceSuite) TestCreationRefusesASecondAnswerOnce() {
	// Creation validates every source's requirements against one pool; the
	// second answer is one refusal, not one per source.
	subs := submit(
		Submission{Category: shared.ChoiceSkills, Source: shared.SourceClass, ChoiceID: FighterSkills,
			Values: []shared.SelectionID{skills.Athletics, skills.History}},
		Submission{Category: shared.ChoiceSkills, Source: shared.SourceClass, ChoiceID: FighterSkills,
			Values: []shared.SelectionID{skills.Athletics, skills.Perception}},
	)

	result := NewValidator().ValidateCharacterCreation(classes.Fighter, races.Human, backgrounds.Soldier, subs)

	s.False(result.Valid)
	s.Require().Len(result.Errors, 1, "%v", result.Errors)
	s.Equal(FighterSkills, result.Errors[0].ChoiceID)
	s.Contains(result.Errors[0].Message, "more than once")
}

func (s *OneAnswerPerChoiceSuite) TestAnswersWithNoChoiceIDAreNotOneChoice() {
	// A race's recorded choices can carry no id (a high elf's cantrip, a
	// non-half-elf's skills); two of them are two answers to nothing, not two
	// answers to one choice.
	subs := submit(
		Submission{Category: shared.ChoiceCantrips, Source: shared.SourceRace,
			Values: []shared.SelectionID{spells.FireBolt}},
		Submission{Category: shared.ChoiceSkills, Source: shared.SourceRace,
			Values: []shared.SelectionID{skills.Stealth}},
	)

	result := NewValidator().Validate(&Requirements{}, subs)

	s.True(result.Valid, "%v", result.Errors)
}
