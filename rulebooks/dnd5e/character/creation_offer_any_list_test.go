// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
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
