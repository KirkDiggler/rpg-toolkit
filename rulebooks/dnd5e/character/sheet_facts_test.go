// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SheetFactsTestSuite pins that class-scaled numbers are asked of the sheet
// at the moment they are used: advancing a level rewrites nothing below the
// sheet, and the next use reads the new level.
type SheetFactsTestSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestSheetFactsSuite(t *testing.T) {
	suite.Run(t, new(SheetFactsTestSuite))
}

func (s *SheetFactsTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// finalize finalizes a draft onto the suite's bus with the experience for any
// level these tests take.
func (s *SheetFactsTestSuite) finalize(draft *Draft, id string) *Character {
	char, err := draft.ToCharacter(s.ctx, id, s.bus)
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	return char
}

// advance takes count more levels in class.
func (s *SheetFactsTestSuite) advance(char *Character, class classes.Class, count int) {
	for range count {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: class, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err)
	}
}

// levelThreeRogue is a rogue finalized at level 1, advanced to 2, and given
// its third rogue level in the record. Advance refuses rogue 3 today — it
// requires a subclass choice advancement cannot apply — so the third entry is
// written to the saved record, which is exactly what a sheet advanced by a
// later Advance holds.
func (s *SheetFactsTestSuite) levelThreeRogue() *Character {
	char := s.finalize(newRogueDraft(s.T()), "advancing-rogue")
	s.advance(char, classes.Rogue, 1)
	data := mustToData(s.T(), char)
	data.Levels = append(data.Levels, LevelEntry{Level: 3, ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	data.Level = 3
	s.bus = events.NewEventBus()
	loaded, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)
	s.Require().Equal(3, loaded.ClassLevel(classes.Rogue))
	return loaded
}

// TestAFighterAdvancedToTwoHealsOneD10PlusTwo: Second Wind, granted at level
// 1, asks its owner's fighter level when its description is built, so after
// advancing the description heals 1d10 + 2 with nothing rewritten.
func (s *SheetFactsTestSuite) TestAFighterAdvancedToTwoHealsOneD10PlusTwo() {
	char := s.finalize(newFighterDraft(s.T()), "advancing-fighter")

	s.advance(char, classes.Fighter, 1)
	definition, ok, err := char.AbilityDefinition(*refs.Features.SecondWind())
	s.Require().NoError(err)
	s.Require().True(ok)
	resolved, err := healing.Resolve(s.ctx, *definition.Effect.Healing,
		dnd5eEvents.RollSource{Ref: refs.Features.SecondWind(), Name: "Second Wind", SourceID: char.GetID()},
		&scriptedD10{face: 6})
	s.Require().NoError(err)

	s.Equal(6+2, resolved.Total, "the level-1 grant heals with the level-2 fighter's level")
}

// TestNoWrittenEffectCarriesALevel: no feature JSON or held status's With a
// finalized and advanced sheet writes carries a class level or a number
// derived from one — a dice count, a damage bonus, a stored ability
// modifier. It writes no condition.
func (s *SheetFactsTestSuite) TestNoWrittenEffectCarriesALevel() {
	for name, sheet := range map[string]struct {
		draft *Draft
		class classes.Class
	}{
		"barbarian": {newBarbarianDraft(s.T()), classes.Barbarian},
		"fighter":   {newFighterDraft(s.T()), classes.Fighter},
		"monk":      {newMonkDraft(s.T()), classes.Monk},
		"rogue":     {newRogueDraft(s.T()), classes.Rogue},
	} {
		s.Run(name, func() {
			s.SetupTest()
			char := s.finalize(sheet.draft, name)
			s.advance(char, sheet.class, 1)
			data := mustToData(s.T(), char)
			s.Empty(data.Conditions, "a created sheet writes no condition")
			written := slices.Clone(data.Features)
			for _, held := range data.Statuses {
				with, err := json.Marshal(held.With)
				s.Require().NoError(err)
				written = append(written, with)
			}
			s.Require().NotEmpty(data.Statuses, "the sheet holds statuses to check")
			for _, raw := range written {
				var fields map[string]json.RawMessage
				s.Require().NoError(json.Unmarshal(raw, &fields))
				for key := range fields {
					for _, copied := range []string{"level", "dice", "bonus", "modifier"} {
						s.False(strings.Contains(key, copied), "%s writes %q in %s", name, key, raw)
					}
				}
			}
		})
	}
}

// TestClassLevelsAnswersFromTheLevelRecord: the frame fact a character
// answers is one entry per class taken, counted from the record, and known.
func (s *SheetFactsTestSuite) TestClassLevelsAnswersFromTheLevelRecord() {
	char := s.levelThreeRogue()

	levels, known := char.ClassLevels().Get()

	s.True(known)
	s.Equal([]contributions.ClassLevel{{Class: classes.Rogue, Levels: 3}}, levels)
	s.NoError(char.ClassLevels().Validate())
}

// TestACharacterWithNoStatedRangeSeesTheStatedDefault: no race table states a
// sight range, so a character answers the rulebook's stated 120 feet — even a
// dwarf, whose darkvision is a status it holds that sees through darkness
// (TestADwarfIsBornHoldingItsDarkvision), not a range.
func (s *SheetFactsTestSuite) TestACharacterWithNoStatedRangeSeesTheStatedDefault() {
	draft := newRogueDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID:    races.Dwarf,
		SubraceID: races.HillDwarf,
		Choices:   RaceChoices{Tools: []shared.SelectionID{"smith-tools"}},
	}))
	char := s.finalize(draft, "sighted-dwarf")
	s.Require().Equal(races.HillDwarf, mustToData(s.T(), char).SubraceID, "the fixture is a dwarf with darkvision")

	s.Equal(120, char.SightFeet(), "darkvision does not change the range")
}

// TestADwarfIsBornHoldingItsDarkvision: the race's darkvision 60 ft. is a
// status the created character holds, recording the race, and it sees 60
// feet through natural darkness and none through magical darkness, as the
// host reads it (status.ReadVeils). A human lists no sense and holds none.
func (s *SheetFactsTestSuite) TestADwarfIsBornHoldingItsDarkvision() {
	draft := newRogueDraft(s.T())
	s.Require().NoError(draft.SetRace(&SetRaceInput{
		RaceID:    races.Dwarf,
		SubraceID: races.HillDwarf,
		Choices:   RaceChoices{Tools: []shared.SelectionID{"smith-tools"}},
	}))
	dwarf := s.finalize(draft, "dark-dwarf")
	var senses []status.Data
	for _, d := range dwarf.Statuses() {
		if d.ID == status.DarkvisionID {
			senses = append(senses, d)
		}
	}
	s.Equal([]status.Data{{ID: status.DarkvisionID, With: map[string]any{status.NumberFeet: 60, status.FromHole: "ref:dnd5e:races:dwarf"}}}, senses)

	game := status.RulebookGame()
	held, err := game.LoadHeld(dwarf.Statuses())
	s.Require().NoError(err)
	dark := func(veil status.Veil) status.Held {
		return status.Held{{Name: "dark", Again: effects.Replace, Effects: []status.Effect{{Name: "dark",
			On: []effects.Subject{status.Sight}, Do: []status.Do{status.Obscures{Veil: veil}}}}}}
	}
	veils, err := status.ReadVeils(map[string]status.Held{"dwarf": held},
		map[string]status.Held{"dark": dark(status.VeilDarkness), "magical": dark(status.VeilMagicalDarkness)})
	s.Require().NoError(err)
	s.Equal(map[string]int{"dark": 60, "magical": 0}, veils.Feet["dwarf"])

	human := s.finalize(newRogueDraft(s.T()), "plain-human")
	for _, d := range human.Statuses() {
		s.NotEqual(status.DarkvisionID, d.ID, "a human lists no sense")
	}
}

func (s *SheetFactsTestSuite) TestSensesFailClosedWhenHeldConditionsCannotBeRead() {
	char := s.levelThreeRogue()
	s.Require().Equal(120, char.SightFeet(), "control: ordinary sight before the bad condition")
	s.Require().Positive(char.PassivePerception(), "control: ordinary passive Perception before the bad condition")
	markSaved(char)

	// The admission door rejects nameless conditions; inject one to reach the read-side error.
	char.conditions = append(char.conditions, &anonymousConditionStub{})
	_, err := char.CannotNotice()
	s.Require().Error(err)
	s.Zero(char.SightFeet(), "unreadable conditions: sight feet")
	s.Zero(char.PassivePerception(), "unreadable conditions: passive Perception")
	s.False(char.IsDirty(), "the failed read does not mark the sheet")
}
