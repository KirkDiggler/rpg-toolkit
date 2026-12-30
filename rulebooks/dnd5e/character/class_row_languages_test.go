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

// A Half-Elf's language pick may name Thieves' Cant today (its options are
// "any language"), so a Half-Elf rogue who picks it would hold it from two
// sources. It is held once.
func (s *LevelOneRowsSuite) TestAClassLanguageIsHeldOnce() {
	draft := levelOneDraftOf(s.T(), classes.Rogue)
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID: races.HalfElf,
		Choices: RaceChoices{
			Skills:    []skills.Skill{skills.Arcana, skills.Nature},
			Languages: []languages.Language{languages.ThievesCant},
		},
	}))
	char, err := draft.ToCharacter(s.ctx, "half-elf-rogue-1", s.bus)
	s.Require().NoError(err)

	data := s.savedAndLoaded(char)

	s.Equal([]languages.Language{languages.Common, languages.Elvish, languages.ThievesCant}, data.Languages)
}

func (s *LevelOneRowsSuite) TestAFightersLanguagesAreTheRaceAndThePickOnly() {
	char, err := levelOneDraftOf(s.T(), classes.Fighter).ToCharacter(s.ctx, "fighter-1", s.bus)
	s.Require().NoError(err)

	data := s.savedAndLoaded(char)

	s.Equal([]languages.Language{languages.Common, languages.Dwarvish}, data.Languages,
		"the fighter's row names no language")
}
