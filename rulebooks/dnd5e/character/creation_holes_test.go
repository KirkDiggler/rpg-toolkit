// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// Door: SetRace (rpg-api's UpdateRace). A subrace of another race is
// refused in player words, and so is a subrace that is no subrace at all
// (rpg-project#2038); the race's own subrace is still taken.
func (s *LevelOneRowsSuite) TestSetRaceRefusesASubraceOfAnotherRace() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)

	err := draft.SetRace(&SetRaceInput{RaceID: races.Dragonborn, SubraceID: races.WoodElf})
	s.Require().Error(err)
	s.Equal("Wood Elf is not a subrace of Dragonborn", err.Error())

	err = draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: "not-a-thing"})
	s.Require().Error(err)
	s.Equal(`There is no subrace called "not-a-thing"`, err.Error())

	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: races.WoodElf}))
}

// Door: ToCharacter. A saved draft holding a subrace of another race is
// refused at creation, and its race step is not complete.
func (s *LevelOneRowsSuite) TestCreationRefusesASavedSubraceOfAnotherRace() {
	draft := s.fighterAs(&SetRaceInput{RaceID: races.Dragonborn})
	draft.subrace = races.WoodElf

	s.False(draft.IsRaceComplete())
	_, err := draft.ToCharacter(s.ctx, "dragonborn-wood-elf", s.bus)
	s.Require().Error(err)
	s.Contains(err.Error(), "Wood Elf is not a subrace of Dragonborn")
}

// Door: ToCharacter. An answer with nothing selected is refused, under any
// choice id (the empty one, an invented one, one that is asked), and so is
// never written into the level record.
func (s *LevelOneRowsSuite) TestCreationRefusesAnAnswerWithNothingChosen() {
	for _, id := range []choices.ChoiceID{"", "invented", choices.FighterFightingStyle} {
		draft := levelOneDraftOf(s.T(), classes.Fighter)
		draft.choices = append(draft.choices, choices.ChoiceData{
			Category: shared.ChoiceLanguages, Source: shared.SourceRace, ChoiceID: id,
		})

		_, err := draft.ToCharacter(s.ctx, "empty-answer", s.bus)
		s.Require().Error(err, "choice id %q", id)
		s.Contains(err.Error(), "Your race's choice of a language has nothing chosen", "choice id %q", id)
	}
}

// Door: Advance. A level's asked choice answered a second time with nothing
// selected is refused, and the level is not taken.
func (s *LevelUpSuite) TestAdvanceRefusesAnAnswerWithNothingChosen() {
	char := s.bard()

	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Bard,
		HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{
			spellChoice("bard-spells-2", spells.HealingWord),
			{Category: shared.ChoiceSpells, Source: shared.SourceClass, ChoiceID: "bard-spells-2"},
		},
	})

	s.Require().Error(err)
	s.Nil(out)
	s.ErrorContains(err, "Your class's choice of a spell has nothing chosen")
	s.Equal(1, char.GetLevel(), "the level is not taken")
}
