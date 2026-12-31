// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SubraceRowsSuite holds a subrace's row to the sheet (rpg-project#2089):
// its ability increases are added to its race's, and its speed, when it
// has one, is the sheet's.
type SubraceRowsSuite struct {
	suite.Suite
}

func TestSubraceRowsSuite(t *testing.T) { suite.Run(t, new(SubraceRowsSuite)) }

// A Hill Dwarf monk from the monk's scores: Con +2 from the Dwarf, Wis +1
// from the Hill Dwarf, and what derives from them (the Wisdom modifier).
func (s *SubraceRowsSuite) TestAHillDwarfHasTheRacesAndTheSubracesIncreases() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.HillDwarf,
		Choices: RaceChoices{Tools: toolSelections([]string{"smith-tools"})}}))
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 8, abilities.DEX: 14, abilities.CON: 13, abilities.INT: 10, abilities.WIS: 15, abilities.CHA: 12,
	}, Method: "standard-array"}))
	char, err := draft.ToCharacter(context.Background(), "hill-dwarf-monk", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), char)
	s.Equal(15, data.AbilityScores[abilities.CON], "13 and the Dwarf's +2")
	s.Equal(16, data.AbilityScores[abilities.WIS], "15 and the Hill Dwarf's +1")
	s.Equal(3, shared.AbilityScores(data.AbilityScores).Modifier(abilities.WIS), "what reads Wisdom reads +3")
}

// A Wood Elf walks 35 feet, and a Wood Elf monk's Unarmored Movement adds
// its 10 to that 35 at monk 2.
func (s *SubraceRowsSuite) TestAWoodElfMonkWalksThirtyFiveAndTenMore() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: races.WoodElf}))
	char, err := draft.ToCharacter(context.Background(), "wood-elf-monk", events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(35, char.GetSpeed(), "Fleet of Foot")
	s.Equal(35, char.SheetFacts().Speed, "the sheet's facts read the one speed")

	char.experience = ExperienceThresholdForLevel(2)
	_, err = char.Advance(context.Background(), &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	held, err := status.RulebookGame().LoadHeld(char.Statuses())
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, char.SheetFacts())
	s.Require().NoError(err)
	s.Equal(45, read.Speed.Feet, "35 and Unarmored Movement's 10")
}

// The Dark Elf is not offered: a subrace with no row.
func (s *SubraceRowsSuite) TestADarkElfIsNotAvailable() {
	draft, err := NewDraft(&DraftConfig{ID: "drow", PlayerID: "p"})
	s.Require().NoError(err)
	s.EqualError(draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: races.DarkElf,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}}}), "Dark Elf (Drow) is not available yet")
	s.Empty(draft.race, "nothing is recorded")
}

// A Stout Halfling's Con +1 moves what reads Constitution: a monk's 13
// becomes 14, so her first level's hit points are 8 and +2, not +1.
// Dwarven Toughness is a trait of its own (the Hill Dwarf's +1 hit point
// a level), which hit points do not read yet: the survey says so.
func (s *SubraceRowsSuite) TestAStoutHalflingsConstitutionReachesHerHitPoints() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Halfling, SubraceID: races.StoutHalfling}))
	char, err := draft.ToCharacter(context.Background(), "stout-monk", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), char)
	s.Equal(14, data.AbilityScores[abilities.CON])
	s.Equal(8+2, data.MaxHitPoints)
}

// A saved draft naming the Dark Elf (the subrace was offered until it had
// no row) is refused at every door in the same words: its race is not
// complete, its choices do not validate, and it does not finalize into an
// Elf with none of the subrace's traits under the Dark Elf's name.
func (s *SubraceRowsSuite) TestASavedDarkElfDraftIsRefusedAtEveryDoor() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: races.WoodElf}))
	saved := draft.ToData()
	saved.Subrace = races.DarkElf
	loaded := LoadDraftFromData(saved)

	const words = "Dark Elf (Drow) is not available yet"
	s.False(loaded.IsRaceComplete(), "its race is not complete")
	s.EqualError(loaded.ValidateChoices(), words)
	_, err := loaded.ToCharacter(context.Background(), "drow", events.NewEventBus())
	s.Require().Error(err)
	s.Contains(err.Error(), words)
}
