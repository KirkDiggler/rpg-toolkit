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
		if mods := GetSubclassModifications(sub); mods != nil {
			all = append(all, &Requirements{Languages: mods.AdditionalLanguages})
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
