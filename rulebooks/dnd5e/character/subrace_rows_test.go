// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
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

// Dwarven Toughness: a Hill Dwarf's hit point maximum is 1 higher for each
// level she has, the raise read from the level record, so a level taken
// raises it again and the raise is never stored in the base. A Hill Dwarf
// monk from the monk's scores (Con 13 and the Dwarf's +2: 15, +2): 8 + 2
// at level 1, and the toughness 1; Advance takes her to 3 with average hit
// points (5 + 2 a level), the toughness 1 a level; save and load change
// nothing. A Mountain Dwarf has none.
func (s *SubraceRowsSuite) TestAHillDwarfsToughnessRaisesHerMaximumEveryLevel() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.HillDwarf,
		Choices: RaceChoices{Tools: toolSelections([]string{"smith-tools"})}}))
	char, err := draft.ToCharacter(context.Background(), "hill-dwarf-monk", events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(8+2+1, char.GetMaxHitPoints(), "level 1: the toughness's 1")
	s.Equal(char.GetMaxHitPoints(), char.GetHitPoints(), "she is created at her maximum")
	s.Equal(8+2, mustToData(s.T(), char).MaxHitPoints, "the base holds no raise")
	from := ""
	for _, held := range mustToData(s.T(), char).Statuses {
		if held.ID == "dwarven_toughness" {
			from, _ = held.With[status.FromHole].(string)
		}
	}
	s.Equal("ref:dnd5e:races:dwarf", from, "the toughness records the race it came from")

	char.experience = ExperienceThresholdForLevel(3)
	for i, want := range []int{8 + 2 + 7 + 2, 8 + 2 + 7 + 7 + 3} {
		in := &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage}
		if i == 1 {
			in.Choices = []choices.ChoiceData{monasticTradition(classes.OpenHand)}
		}
		_, err = char.Advance(context.Background(), in)
		s.Require().NoError(err)
		s.Equal(want, char.GetMaxHitPoints(), "level %d: the toughness is 1 a level, the earlier levels' included", char.GetLevel())
		s.Equal(want, char.GetHitPoints(), "current hit points follow the maximum")
	}

	reloaded, err := Load(context.Background(), mustToData(s.T(), char))
	s.Require().NoError(err)
	s.Equal(char.GetMaxHitPoints(), reloaded.GetMaxHitPoints(), "save and load change nothing")
	before, after := mustToData(s.T(), char), mustToData(s.T(), reloaded)
	after.UpdatedAt = before.UpdatedAt
	s.Equal(before, after, "the saved sheet is the same, the raise in none of it")

	mountain := newMonkDraft(s.T())
	s.Require().NoError(mountain.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.MountainDwarf,
		Choices: RaceChoices{Tools: toolSelections([]string{"smith-tools"})}}))
	m, err := mountain.ToCharacter(context.Background(), "mountain-dwarf-monk", events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(8+2, m.GetMaxHitPoints(), "a Mountain Dwarf has no toughness")
}

// rockGnome is a Rock Gnome draft named, of background bg, before a class.
func (s *SubraceRowsSuite) rockGnome(bg backgrounds.Background) *Draft {
	draft, err := NewDraft(&DraftConfig{ID: "rock-gnome", PlayerID: "p"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&SetNameInput{Name: "Tock"}))
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Gnome, SubraceID: races.RockGnome}))
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: bg}))
	return draft
}

// Tinker: a Rock Gnome holds tinker's tools from her subrace, read with
// her race's training ([races.Training]); a Forest Gnome does not.
func (s *SubraceRowsSuite) TestARockGnomeHoldsTinkersTools() {
	draft := s.rockGnome(backgrounds.Sage)
	s.Require().NoError(draft.SetClass(classFromOffer(draft, classes.Fighter, "")))
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
	}, Method: "standard-array"}))
	char, err := draft.ToCharacter(context.Background(), "rock-gnome", events.NewEventBus())
	s.Require().NoError(err)
	s.Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolTinker)

	_, _, tools := races.Training(races.Gnome, races.ForestGnome)
	s.Empty(tools, "a Forest Gnome has no tinker's tools")
}

// A Rock Gnome Guild Artisan is still offered tinker's tools, for the item:
// she keeps it, and the proficiency is held once (rpg-project#2077). A
// Rock Gnome monk's tool question leaves them out, for they are hers.
func (s *SubraceRowsSuite) TestARockGnomesTinkersToolsFollowTheRepeatedToolRule() {
	draft := s.rockGnome(backgrounds.GuildArtisan)
	var asked *choices.EquipmentRequirement
	for _, eq := range draft.BackgroundRequirements().Equipment {
		if eq.ID == choices.GuildArtisanTools {
			asked = eq
		}
	}
	s.Require().NotNil(asked)
	s.Equal("Choose your artisan's tools (you already have the Tinker's Tools proficiency)", asked.Label)
	in := backgroundFromOffer(draft, backgrounds.GuildArtisan)
	for i := range in.Choices.Equipment {
		if in.Choices.Equipment[i].ChoiceID == choices.GuildArtisanTools {
			in.Choices.Equipment[i].CategorySelections = []shared.EquipmentID{shared.EquipmentID(proficiencies.ToolTinker)}
		}
	}
	s.Require().NoError(draft.SetBackground(in))
	s.Require().NoError(draft.SetClass(classFromOffer(draft, classes.Fighter, "")))
	s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
	}, Method: "standard-array"}))
	s.Require().NoError(draft.ValidateChoices(), "the repeated tool is not refused: the pick is the item")
	char, err := draft.ToCharacter(context.Background(), "tinker", events.NewEventBus())
	s.Require().NoError(err)
	data := mustToData(s.T(), char)
	carried, held := 0, 0
	for _, item := range data.Inventory {
		if item.ID == string(proficiencies.ToolTinker) {
			carried += item.Quantity
		}
	}
	for _, t := range data.ToolProficiencies {
		if t == proficiencies.ToolTinker {
			held++
		}
	}
	s.Equal(1, carried, "she keeps the item")
	s.Equal(1, held, "the proficiency is held once")

	monk := s.rockGnome(backgrounds.Sage)
	tools := monk.classRequirementsFor(classes.Monk, "").Tools
	s.Require().NotNil(tools)
	s.NotContains(tools.Options, string(proficiencies.ToolTinker), "the monk does not offer what she holds")
	s.Contains(tools.Label, "Tinker's Tools", "and says so")
}
