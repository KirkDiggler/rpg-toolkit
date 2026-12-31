// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// creation_one_judge_test.go is rpg-project#2046: the findings of the
// creation-holes review, each at the door a player's answer reaches it.

// rogueExpertIn is a level 1 rogue draft (Human, Hermit: Medicine and
// Religion from the background) whose class skills are Acrobatics,
// Athletics, Deception and Insight and whose expertise is expertise.
func (s *LevelOneRowsSuite) rogueExpertIn(expertise ...skills.Skill) *Draft {
	draft := levelOneDraftOf(s.T(), classes.Rogue)
	input := levelOneClassInput(s.T(), classes.Rogue, func([]classes.Subclass) classes.Subclass { return "" })
	input.Choices.Skills = []skills.Skill{skills.Acrobatics, skills.Athletics, skills.Deception, skills.Insight}
	input.Choices.Expertise = expertise
	s.Require().NoError(draft.SetClass(input), "the class step cannot know yet what a background will grant")
	return draft
}

// Door: ToCharacter. Expertise in a skill the character does not have is
// refused with the skill by its name. It is not refused at SetClass or
// ValidateChoices: a background chosen after the class may grant the skill.
func (s *LevelOneRowsSuite) TestExpertiseInASkillTheCharacterLacksIsNamed() {
	draft := s.rogueExpertIn(skills.Acrobatics, skills.Intimidation)
	s.Require().NoError(draft.ValidateChoices(), "refused where the whole sheet is known, not before")

	_, err := draft.ToCharacter(s.ctx, "rogue-1", s.bus)

	s.Require().Error(err)
	s.EqualError(err, "Expertise needs a skill you are proficient in: Intimidation is not one")
}

// Door: ToCharacter. A skill the background grants is a skill the
// character has, so expertise in it is taken, whatever order the steps ran.
func (s *LevelOneRowsSuite) TestExpertiseInASkillTheBackgroundGrantsIsTaken() {
	draft := s.rogueExpertIn(skills.Acrobatics, skills.Medicine)

	_, err := draft.ToCharacter(s.ctx, "rogue-2", s.bus)

	s.Require().NoError(err)
}

// halfElfPicking is a fighter draft whose half-elf skill picks are picks.
func (s *LevelOneRowsSuite) halfElfPicking(picks ...skills.Skill) *Draft {
	return s.fighterAs(&SetRaceInput{RaceID: races.HalfElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Dwarvish},
		Skills:    picks,
	}})
}

// Door: ValidateChoices and ToCharacter, as for every race answer. A
// half-elf's open skill pick is any skill, and only a skill: an empty or
// invented one is refused in the words an open language pick uses, and
// never reaches the sheet.
func (s *LevelOneRowsSuite) TestAHalfElfSkillPickMustBeASkill() {
	for _, tc := range []struct {
		pick skills.Skill
		says string
	}{
		{"", `There is no skill called ""`},
		{"zz-skill", `There is no skill called "zz-skill"`},
	} {
		draft := s.halfElfPicking(skills.Arcana, tc.pick)

		err := draft.ValidateChoices()
		s.Require().Error(err, "pick %q", tc.pick)
		s.Contains(err.Error(), tc.says)
		s.False(draft.IsRaceComplete(), "pick %q", tc.pick)

		char, err := draft.ToCharacter(s.ctx, "half-elf-1", s.bus)
		s.Require().Error(err, "pick %q", tc.pick)
		s.Contains(err.Error(), tc.says)
		s.Nil(char)
	}
}

// Door: ToCharacter. The first bad pick is the one named, every time.
func (s *LevelOneRowsSuite) TestAHalfElfsFirstBadSkillPickIsTheOneNamed() {
	for range 20 {
		_, err := s.halfElfPicking("zz-first", "zz-second").ToCharacter(s.ctx, "half-elf-2", s.bus)
		s.Require().Error(err)
		s.Contains(err.Error(), `There is no skill called "zz-first"`)
	}
}

// Door: ToCharacter. Two real skills are still the half-elf's to choose.
func (s *LevelOneRowsSuite) TestAHalfElfPicksAnyTwoSkills() {
	char, err := s.halfElfPicking(skills.Arcana, skills.Stealth).ToCharacter(s.ctx, "half-elf-3", s.bus)

	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)
	s.Contains(data.Skills, skills.Arcana)
	s.Contains(data.Skills, skills.Stealth)
}

// Door: ToCharacter. An answer with nothing chosen under a choice nothing
// asks reads as unasked, not as if the choice existed; under a choice that
// is asked, it reads as nothing chosen.
func (s *LevelOneRowsSuite) TestAnEmptyAnswerSaysWhetherAnythingAsked() {
	for _, tc := range []struct {
		id   choices.ChoiceID
		says string
	}{
		{"", "Your race does not ask you to choose a language"},
		{"invented", "Your race does not ask you to choose a language"},
		{choices.HumanLanguage, "Your race's choice of a language has nothing chosen"},
	} {
		draft := levelOneDraftOf(s.T(), classes.Fighter)
		draft.choices = append(draft.choices, choices.ChoiceData{
			Category: shared.ChoiceLanguages, Source: shared.SourceRace, ChoiceID: tc.id,
		})

		_, err := draft.ToCharacter(s.ctx, "empty-answer", s.bus)
		s.Require().Error(err, "choice id %q", tc.id)
		s.EqualError(err, tc.says, "choice id %q", tc.id)
	}
}

// Door: ToCharacter. An equipment answer that names an option and no items
// chose nothing, and is refused rather than kept with no items.
func (s *LevelOneRowsSuite) TestAnEquipmentAnswerWithAnOptionAndNoItemsChoseNothing() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	for i := range draft.choices {
		if draft.choices[i].ChoiceID == choices.FighterArmor {
			s.Require().NotEmpty(draft.choices[i].OptionID)
			draft.choices[i].EquipmentSelection = nil
		}
	}

	_, err := draft.ToCharacter(s.ctx, "no-items", s.bus)

	s.Require().Error(err)
	s.EqualError(err, "Your class's choice of equipment has nothing chosen")
}

// WAITING (integration sprint): an elf, dwarf, gnome or halfling with no
// subrace is accepted and race-complete today, because the web never sends
// a subrace and requiring one would refuse every web elf. When the web
// sends the subrace, the rulebook requires it and this test turns over.
func (s *LevelOneRowsSuite) TestWaitingARaceWithSubracesIsStillAcceptedWithNone() {
	for _, race := range []races.Race{races.Elf, races.Dwarf, races.Gnome, races.Halfling} {
		var answers RaceChoices
		if race == races.Dwarf {
			answers.Tools = []shared.SelectionID{"smith-tools"}
		}
		draft := s.fighterAs(&SetRaceInput{RaceID: race, Choices: answers})

		s.True(draft.IsRaceComplete(), "%s with no subrace", race)
		_, err := draft.ToCharacter(s.ctx, "no-subrace", s.bus)
		s.NoError(err, "%s with no subrace", race)
	}
}
