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

// TestAHighElfIsRaceCompleteOnlyWithOneValidPick: the progress check asks
// what creation checks, the race's requirements and the subrace's, so the
// draft never says "race done" for a race choice creation would refuse.
func (s *LevelOneRowsSuite) TestAHighElfIsRaceCompleteOnlyWithOneValidPick() {
	for name, tc := range map[string]struct {
		picks    []languages.Language
		complete bool
	}{
		"no pick":           {nil, false},
		"one valid pick":    {[]languages.Language{languages.Draconic}, true},
		"two picks":         {[]languages.Language{languages.Draconic, languages.Dwarvish}, false},
		"an unknown pick":   {[]languages.Language{"not-a-language"}, false},
		"a secret pick":     {[]languages.Language{languages.ThievesCant}, false},
		"a language it has": {[]languages.Language{languages.Elvish}, false},
	} {
		s.Run(name, func() {
			draft := levelOneDraftOf(s.T(), classes.Fighter)
			s.Require().NoError(draft.SetRace(&SetRaceInput{
				RaceID: races.Elf, SubraceID: races.HighElf, Choices: RaceChoices{Languages: tc.picks},
			}))

			s.Equal(tc.complete, draft.IsRaceComplete(), "race complete")
			_, err := draft.ToCharacter(s.ctx, "high-elf-1", s.bus)
			s.Equal(tc.complete, err == nil, "creation agrees with the progress check: %v", err)
		})
	}
}

// TestTheSubracesThatAskNothingAreUnchanged: a subrace with no choices of
// its own is race-complete exactly when its parent race is. The Dark Elf
// is not offered (TestEveryOfferedRaceIsSurveyed).
func (s *LevelOneRowsSuite) TestTheSubracesThatAskNothingAreUnchanged() {
	for _, sub := range []races.Race{
		races.WoodElf, races.MountainDwarf, races.HillDwarf,
		races.LightfootHalfling, races.StoutHalfling, races.ForestGnome, races.RockGnome,
	} {
		s.Run(string(sub), func() {
			bare := levelOneDraftOf(s.T(), classes.Fighter)
			s.Require().NoError(bare.SetRace(&SetRaceInput{RaceID: sub.ParentRace()}))
			with := levelOneDraftOf(s.T(), classes.Fighter)
			s.Require().NoError(with.SetRace(&SetRaceInput{RaceID: sub.ParentRace(), SubraceID: sub}))

			s.Equal(bare.IsRaceComplete(), with.IsRaceComplete())
		})
	}
}

// TestAPickOfALanguageTheRaceGivesIsRefused: a pick of a language the race
// already speaks is refused, as a Knowledge Domain pick of a known language
// is, rather than listed twice or silently dropped.
func (s *LevelOneRowsSuite) TestAPickOfALanguageTheRaceGivesIsRefused() {
	for race, given := range map[races.Race]languages.Language{
		races.HighElf: languages.Elvish,
		races.HalfElf: languages.Common,
	} {
		s.Run(string(race), func() {
			draft := openPickDraft(s, race, given)

			s.False(draft.IsRaceComplete())
			_, err := draft.ToCharacter(s.ctx, "open-pick-1", s.bus)
			s.Require().Error(err)
			speaker := race
			if race.IsSubrace() {
				speaker = race.ParentRace()
			}
			s.EqualError(err, languages.Display(given)+" is already yours from "+speaker.Name()+"; choose another",
				"the one judge of a pick already held speaks first (rpg-project#2077)")
		})
	}
}

// TestADoubledAnswerIsRefusedAtCreation: a draft whose record answers one
// choice twice (a stale or hand-edited save; the Draft's own setters keep
// one answer per choice) is refused by creation, naming the choice, as the
// validator refuses it (rpg-toolkit#3157).
func (s *LevelOneRowsSuite) TestADoubledAnswerIsRefusedAtCreation() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	var skillsAnswer *choices.ChoiceData
	for i := range draft.choices {
		if draft.choices[i].Category == shared.ChoiceSkills && draft.choices[i].Source == shared.SourceClass {
			skillsAnswer = &draft.choices[i]
		}
	}
	s.Require().NotNil(skillsAnswer, "the fighter answered its skills")
	second := *skillsAnswer
	draft.choices = append(draft.choices, second)

	_, err := draft.ToCharacter(s.ctx, "doubled-1", s.bus)

	s.Require().Error(err)
	s.Contains(err.Error(), "more than once")
	s.Contains(err.Error(), string(skillsAnswer.ChoiceID))
}
