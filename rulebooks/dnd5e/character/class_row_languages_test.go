// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// class_row_languages_test.go is rpg-project#2003: creation gives the
// languages a class's level 1 row lists, read from the row the way its
// proficiencies and kit are, held once, and kept across a save and a load.

func (s *LevelOneRowsSuite) TestARogueIsCreatedSpeakingThievesCant() {
	char, err := levelOneDraftOf(s.T(), classes.Rogue).ToCharacter(s.ctx, "rogue-1", s.bus)
	s.Require().NoError(err)

	data := s.savedAndLoaded(char)

	s.Equal([]languages.Language{languages.Common, languages.Dwarvish, languages.ThievesCant}, data.Languages,
		"the race's, the pick, then the class row's")
}

func (s *LevelOneRowsSuite) TestADruidIsCreatedSpeakingDruidic() {
	char, err := levelOneDraftOf(s.T(), classes.Druid).ToCharacter(s.ctx, "druid-1", s.bus)
	s.Require().NoError(err)

	data := s.savedAndLoaded(char)

	s.Equal([]languages.Language{languages.Common, languages.Dwarvish, languages.Druidic}, data.Languages)
}

// openPickDraft is a level 1 fighter whose race is one with an open
// language pick ("any language a pick may choose"), picking lang.
func openPickDraft(s *LevelOneRowsSuite, race races.Race, lang languages.Language) *Draft {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	input := &SetRaceInput{RaceID: race, Choices: RaceChoices{Languages: []languages.Language{lang}}}
	switch race {
	case races.HalfElf:
		input.Choices.Skills = []skills.Skill{skills.Arcana, skills.Nature}
	case races.HighElf:
		input.RaceID, input.SubraceID = races.Elf, races.HighElf
	}
	s.Require().NoError(draft.SetRace(input))
	return draft
}

func (s *LevelOneRowsSuite) TestAHalfElfOrHighElfCannotPickASecretLanguage() {
	for _, race := range []races.Race{races.HalfElf, races.HighElf} {
		for _, secret := range []languages.Language{languages.ThievesCant, languages.Druidic} {
			s.Run(string(race)+"/"+string(secret), func() {
				_, err := openPickDraft(s, race, secret).ToCharacter(s.ctx, "open-pick-1", s.bus)

				s.Require().Error(err)
				s.Contains(err.Error(), "A secret language is given, never picked: "+languages.Display(secret))
			})
		}
	}
}

func (s *LevelOneRowsSuite) TestAHalfElfOrHighElfMayPickAnExoticLanguage() {
	for race, want := range map[races.Race][]languages.Language{
		races.HalfElf: {languages.Common, languages.Elvish, languages.Draconic},
		races.HighElf: {languages.Common, languages.Elvish, languages.Draconic},
	} {
		s.Run(string(race), func() {
			char, err := openPickDraft(s, race, languages.Draconic).ToCharacter(s.ctx, "open-pick-1", s.bus)
			s.Require().NoError(err)

			s.Equal(want, s.savedAndLoaded(char).Languages)
		})
	}
}

// No pick may choose Thieves' Cant, so a rogue cannot hold it twice through
// creation. The compile still lists a class row's language once: here the
// draft records a pick of it directly (SetRace records, ToCharacter
// validates), and the compile is read before validation would refuse it.
func (s *LevelOneRowsSuite) TestAClassLanguageIsHeldOnce() {
	draft := levelOneDraftOf(s.T(), classes.Rogue)
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID: races.HalfElf,
		Choices: RaceChoices{
			Skills:    []skills.Skill{skills.Arcana, skills.Nature},
			Languages: []languages.Language{languages.ThievesCant},
		},
	}))

	got := draft.compileLanguages(races.GetData(races.HalfElf))

	s.Equal([]languages.Language{languages.Common, languages.Elvish, languages.ThievesCant}, got)
}

func (s *LevelOneRowsSuite) TestAFightersLanguagesAreTheRaceAndThePickOnly() {
	char, err := levelOneDraftOf(s.T(), classes.Fighter).ToCharacter(s.ctx, "fighter-1", s.bus)
	s.Require().NoError(err)

	data := s.savedAndLoaded(char)

	s.Equal([]languages.Language{languages.Common, languages.Dwarvish}, data.Languages,
		"the fighter's row names no language")
}
