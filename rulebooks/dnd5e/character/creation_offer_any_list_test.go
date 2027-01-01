// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// OfferAnyListSuite pins review 6575478970 on rpg-toolkit#3268
// (rpg-project#2077): a question whose list is nil ("any skill", "any
// pickable language") keeps it nil when the offer only adds a note about a
// later step's pick. Only leaving something out writes the list out.
type OfferAnyListSuite struct {
	suite.Suite
}

func TestOfferAnyListSuite(t *testing.T) { suite.Run(t, new(OfferAnyListSuite)) }

// nothingHeld holds nothing; later names the Rogue for Stealth and the
// Knowledge Domain for Dwarvish.
func nothingHeld() heldNow {
	return heldNow{
		skill:    func(skills.Skill) bool { return false },
		tool:     func(string) bool { return false },
		language: func(languages.Language) bool { return false },
		later: func(_ shared.ChoiceCategory, id string) string {
			return map[string]string{"stealth": "Rogue", "dwarvish": "Knowledge Domain"}[id]
		},
	}
}

// TestAnAnySkillListStaysAnyBesideANote: nothing held, a later pick named.
func (s *OfferAnyListSuite) TestAnAnySkillListStaysAnyBesideANote() {
	reqs := &choices.Requirements{Skills: &choices.SkillRequirement{ID: "any", Count: 2, Label: "Choose 2 skills"}}
	offerHeld(reqs, nothingHeld())
	s.Nil(reqs.Skills.Options, "still any skill")
	s.Equal("Choose 2 skills (Stealth is your Rogue pick)", reqs.Skills.Label)
}

// TestAnAnyLanguageListStaysAnyBesideANote: the same for a language.
func (s *OfferAnyListSuite) TestAnAnyLanguageListStaysAnyBesideANote() {
	reqs := &choices.Requirements{Languages: []*choices.LanguageRequirement{{ID: "any", Count: 1, Label: "Choose 1 language"}}}
	offerHeld(reqs, nothingHeld())
	s.Nil(reqs.Languages[0].Options, "still any pickable language")
	s.Equal("Choose 1 language (Dwarvish is your Knowledge Domain pick)", reqs.Languages[0].Label)
}

// TestAShrunkQuestionKeepsItsOwnWords pins review 6580641801 on
// rpg-toolkit#3304 (rpg-project#1949): a bard holding all but two skills is
// asked College of Lore's question for the two left, and the question still
// says whose it is.
func (s *OfferAnyListSuite) TestAShrunkQuestionKeepsItsOwnWords() {
	lore := choices.GetSubclassRequirementsGainedAtLevel(classes.Lore, 3).AdditionalSkills
	s.Require().Len(lore, 1)
	reqs := &choices.Requirements{AdditionalSkills: lore}
	held := nothingHeld()
	held.later = nil
	held.skill = func(sk skills.Skill) bool { return sk != skills.Arcana && sk != skills.Stealth }
	offerHeld(reqs, held)
	s.Require().Len(reqs.AdditionalSkills, 1)
	got := reqs.AdditionalSkills[0]
	s.Equal(2, got.Count)
	s.True(strings.HasPrefix(got.Label, "Choose 2 skills (College of Lore) ("), got.Label)
}

// TestAShrunkQuestionSaysItsNounsNumber: "Choose 2 Knowledge Domain
// skills" asking one is "Choose 1 Knowledge Domain skill"; a label not
// written "Choose <count> …" is said plainly.
func (s *OfferAnyListSuite) TestAShrunkQuestionSaysItsNounsNumber() {
	for label, want := range map[string]string{
		"Choose 2 Knowledge Domain skills": "Choose 1 Knowledge Domain skill",
		"Pick some skills":                 "Choose 1 skill",
	} {
		reqs := &choices.Requirements{Skills: &choices.SkillRequirement{ID: "x", Count: 2, Label: label,
			Options: []skills.Skill{skills.Arcana, skills.History}}}
		held := nothingHeld()
		held.later = nil
		held.skill = func(sk skills.Skill) bool { return sk == skills.History }
		offerHeld(reqs, held)
		s.Equal(want+" (History is already yours)", reqs.Skills.Label, label)
	}
}
