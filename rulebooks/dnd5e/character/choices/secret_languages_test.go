// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// SecretLanguagesSuite holds that a secret language (Thieves' Cant,
// Druidic) is one only a grant gives: no language pick may choose it, open
// or with options, and no requirement this package builds offers it
// (rpg-project#2003).
type SecretLanguagesSuite struct {
	suite.Suite
}

func TestSecretLanguagesSuite(t *testing.T) { suite.Run(t, new(SecretLanguagesSuite)) }

// pick is one language submission for the requirement id.
func pick(id ChoiceID, lang languages.Language) *Submissions {
	return submit(Submission{
		Category: shared.ChoiceLanguages, Source: shared.SourceRace, ChoiceID: id,
		Values: []shared.SelectionID{lang},
	})
}

func (s *SecretLanguagesSuite) TestAnOpenPickRefusesASecretLanguage() {
	open := &Requirements{Languages: []*LanguageRequirement{{ID: "open", Count: 1, Label: "Choose 1 language"}}}
	for _, secret := range []languages.Language{languages.ThievesCant, languages.Druidic} {
		result := NewValidator().Validate(open, pick("open", secret))

		s.False(result.Valid, secret)
		s.Require().Len(result.Errors, 1, secret)
		s.Equal("A secret language is given, never picked: "+languages.Display(secret), result.Errors[0].Message)
	}
}

func (s *SecretLanguagesSuite) TestAnOpenPickAcceptsAStandardOrExoticLanguage() {
	open := &Requirements{Languages: []*LanguageRequirement{{ID: "open", Count: 1, Label: "Choose 1 language"}}}
	for _, lang := range []languages.Language{languages.Dwarvish, languages.Draconic} {
		result := NewValidator().Validate(open, pick("open", lang))

		s.True(result.Valid, "%s: %v", lang, result.Errors)
	}
}

func (s *SecretLanguagesSuite) TestAPickWhoseOptionsListASecretLanguageStillRefusesIt() {
	listed := &Requirements{Languages: []*LanguageRequirement{{
		ID: "listed", Count: 1, Label: "Choose 1 language",
		Options: []languages.Language{languages.Dwarvish, languages.ThievesCant},
	}}}

	result := NewValidator().Validate(listed, pick("listed", languages.ThievesCant))

	s.False(result.Valid)
	s.Require().Len(result.Errors, 1)
	s.Equal("A secret language is given, never picked: Thieves' Cant", result.Errors[0].Message)
}

// TestNoRequirementOffersASecretLanguage sweeps every language requirement
// this package builds: every class at every level, with each subclass its
// rows offer, every race and subrace, every background, and every
// subclass's added languages. None lists a language a pick may not choose.
func (s *SecretLanguagesSuite) TestNoRequirementOffersASecretLanguage() {
	var all []*Requirements
	subclasses := map[classes.Subclass]classes.Class{}
	for class := range classes.ClassData {
		all = append(all, GetClassRequirements(class))
		for level := 1; level <= 20; level++ {
			reqs := GetClassRequirementsGainedAtLevel(class, level)
			all = append(all, reqs)
			if reqs != nil && reqs.Subclass != nil {
				for _, sub := range reqs.Subclass.Options {
					subclasses[sub] = class
				}
			}
		}
	}
	for sub, class := range subclasses {
		all = append(all, GetClassRequirementsWithSubclass(class, 1, sub))
		if asks := GetSubclassRequirementsGainedAtLevel(sub, 1); asks != nil {
			all = append(all, &Requirements{Languages: asks.Languages})
		}
	}
	for _, race := range races.AllIncludingSubraces {
		all = append(all, GetRaceRequirements(race))
	}
	for bg := range backgrounds.BackgroundData {
		all = append(all, GetBackgroundRequirements(bg))
	}

	seen := 0
	for _, reqs := range all {
		if reqs == nil {
			continue
		}
		for _, req := range reqs.Languages {
			seen++
			for _, lang := range req.Options {
				s.True(languages.IsPickable(lang), "%s offers %s, which no pick may choose", req.ID, lang)
			}
		}
	}
	s.Positive(seen, "the sweep reached the language requirements")
}

// RaceRequirementsSuite holds the one place that answers which race
// requirements apply to a character: its race's, then its subrace's
// (rpg-project#2003 review).
type RaceRequirementsSuite struct {
	suite.Suite
}

func TestRaceRequirementsSuite(t *testing.T) { suite.Run(t, new(RaceRequirementsSuite)) }

// languageRequirements is every language requirement in reqs.
func languageRequirements(reqs []*Requirements) []*LanguageRequirement {
	var out []*LanguageRequirement
	for _, r := range reqs {
		out = append(out, r.Languages...)
	}
	return out
}

func (s *RaceRequirementsSuite) TestAHighElfIsAskedItsSubracesLanguage() {
	langs := languageRequirements(RaceRequirementsFor(races.Elf, races.HighElf))

	s.Require().Len(langs, 1)
	s.Equal(HighElfLanguage, langs[0].ID)
	s.Equal([]languages.Language{languages.Common, languages.Elvish}, langs[0].Known,
		"the languages an Elf already speaks")
}

func (s *RaceRequirementsSuite) TestAnElfWithNoSubraceIsAskedNoLanguage() {
	for _, none := range []races.Race{"", races.SubraceNone} {
		s.Empty(languageRequirements(RaceRequirementsFor(races.Elf, none)), "%q", none)
	}
}

func (s *RaceRequirementsSuite) TestTheSubracesThatAskNothingAddNothing() {
	for _, sub := range []races.Race{
		races.WoodElf, races.DarkElf, races.MountainDwarf, races.HillDwarf,
		races.LightfootHalfling, races.StoutHalfling, races.ForestGnome, races.RockGnome,
	} {
		parent := sub.ParentRace()
		s.Equal(RaceRequirementsFor(parent, ""), RaceRequirementsFor(parent, sub), sub)
	}
}

func (s *RaceRequirementsSuite) TestAPickOfALanguageAlreadySpokenIsRefused() {
	reqs := &Requirements{Languages: []*LanguageRequirement{{
		ID: "open", Count: 1, Label: "Choose 1 language",
		Known: []languages.Language{languages.Common, languages.Elvish},
	}}}

	refused := NewValidator().Validate(reqs, pick("open", languages.Elvish))
	accepted := NewValidator().Validate(reqs, pick("open", languages.Dwarvish))

	s.False(refused.Valid)
	s.Require().Len(refused.Errors, 1)
	s.Equal("You already speak Elvish: choose a language you do not know", refused.Errors[0].Message)
	s.True(accepted.Valid, "%v", accepted.Errors)
}
