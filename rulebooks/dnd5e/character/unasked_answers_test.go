// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// A fighter draft given race as it is set with answers; creation refuses
// any answer the race did not ask for (rpg-project#2008).
func (s *LevelOneRowsSuite) fighterAs(race *SetRaceInput) *Draft {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	s.Require().NoError(draft.SetRace(race))
	return draft
}

func (s *LevelOneRowsSuite) TestAWoodElfIsRefusedALanguageAndASkillItWasNotAsked() {
	draft := s.fighterAs(&SetRaceInput{RaceID: races.Elf, SubraceID: races.WoodElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Draconic},
		Skills:    []skills.Skill{skills.Arcana},
	}})

	s.False(draft.IsRaceComplete(), "the race step is not done while it holds an unasked answer")
	_, err := draft.ToCharacter(s.ctx, "wood-elf-1", s.bus)
	s.Require().Error(err)
	s.Contains(err.Error(), "Your race does not ask you to choose a language: Draconic")
}

func (s *LevelOneRowsSuite) TestADragonbornIsRefusedADraconicPick() {
	draft := s.fighterAs(&SetRaceInput{RaceID: races.Dragonborn, Choices: RaceChoices{
		Languages: []languages.Language{languages.Draconic},
	}})

	_, err := draft.ToCharacter(s.ctx, "dragonborn-1", s.bus)
	s.Require().Error(err, "not created speaking Draconic twice")
	s.Contains(err.Error(), "Your race does not ask you to choose a language")
}

func (s *LevelOneRowsSuite) TestAHighElfIsRefusedACantripNothingAsksFor() {
	draft := s.fighterAs(&SetRaceInput{RaceID: races.Elf, SubraceID: races.HighElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Dwarvish},
		Cantrips:  []spells.Spell{spells.FireBolt},
	}})

	_, err := draft.ToCharacter(s.ctx, "high-elf-1", s.bus)
	s.Require().Error(err)
	s.Contains(err.Error(), "Your race does not ask you to choose a cantrip: Fire Bolt")
}

func (s *LevelOneRowsSuite) TestARaceAnswerIsRecordedUnderTheChoiceThatAsks() {
	draft := s.fighterAs(&SetRaceInput{RaceID: races.Elf, SubraceID: races.HighElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Dwarvish},
	}})

	var recorded []choices.ChoiceID
	for _, choice := range draft.choices {
		if choice.Source == shared.SourceRace {
			recorded = append(recorded, choice.ChoiceID)
		}
	}
	s.Equal([]choices.ChoiceID{choices.HighElfLanguage}, recorded)
	s.True(draft.IsRaceComplete())
	_, err := draft.ToCharacter(s.ctx, "high-elf-2", s.bus)
	s.Require().NoError(err, "an asked answer still creates")
}

func (s *LevelOneRowsSuite) TestAClassAnswerNothingAsksForIsRefused() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	draft.choices = append(draft.choices, choices.ChoiceData{
		Category: shared.ChoiceCantrips, Source: shared.SourceClass, ChoiceID: "fighter-cantrips",
		SpellSelection: []spells.Spell{spells.FireBolt},
	})

	_, err := draft.ToCharacter(s.ctx, "fighter-cantrip-1", s.bus)
	s.Require().Error(err)
	s.Contains(err.Error(), "Your class does not ask you to choose a cantrip")
}

func (s *LevelOneRowsSuite) TestABackgroundIsRefusedALanguageItDoesNotAskFor() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{
		BackgroundID: backgrounds.Acolyte,
		Choices:      BackgroundChoices{Languages: []languages.Language{languages.Celestial, languages.Infernal}},
	}))

	_, err := draft.ToCharacter(s.ctx, "acolyte-1", s.bus)
	s.Require().Error(err, "no background asks for a language yet: an Acolyte's two are not built")
	s.Contains(err.Error(), "Your background does not ask you to choose a language: Celestial, Infernal")
}
