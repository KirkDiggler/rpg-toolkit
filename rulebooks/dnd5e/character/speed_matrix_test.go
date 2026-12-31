// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SpeedMatrixSuite holds every class at levels 1 to 3 (as far as its
// first options are taken), made through the
// draft and advanced with first options, read the way a host reads a
// sheet's speed ([status.RulebookSheet] over the sheet's statuses and
// [character.Character.SheetFacts]): as made, with armor and hands
// emptied, and each of those exhausted to level 2. A human's speed is 30;
// only a monk of level 2 or more with no armor and no shield adds 10, and
// only exhaustion halves (rpg-project#2072).
type SpeedMatrixSuite struct {
	suite.Suite
	ctx context.Context
}

func TestSpeedMatrixSuite(t *testing.T) { suite.Run(t, new(SpeedMatrixSuite)) }

func (s *SpeedMatrixSuite) SetupSuite() { s.ctx = context.Background() }

var matrixClasses = []classes.Class{
	classes.Barbarian, classes.Bard, classes.Cleric, classes.Druid, classes.Fighter, classes.Monk,
	classes.Paladin, classes.Ranger, classes.Rogue, classes.Sorcerer, classes.Warlock, classes.Wizard,
}

func (s *SpeedMatrixSuite) TestOnlyAnUnarmoredMonkTwoAndExhaustionMoveSpeed() {
	var table []string
	reached := map[classes.Class]int{}
	for _, class := range matrixClasses {
		sheets := s.sheets(class)
		reached[class] = len(sheets)
		for _, data := range sheets {
			for _, stripped := range []bool{false, true} {
				for _, tired := range []bool{false, true} {
					c := s.load(data, stripped, tired)
					read, _, err := status.RulebookSheet(c.Statuses(), c.SheetFacts())
					s.Require().NoError(err, "%s %d", class, data.Level)
					facts := c.SheetFacts()
					want := 30
					if class == classes.Monk && data.Level >= 2 && facts.Armored == status.SaysNo && facts.Shield == status.SaysNo {
						want += 10
					}
					if tired {
						want /= 2
					}
					s.Equal(want, read.Speed.Feet, "%s %d stripped=%v exhausted=%v", class, data.Level, stripped, tired)
					table = append(table, fmt.Sprintf("%s %d armored=%v shield=%v exhausted=%v: %d",
						class, data.Level, facts.Armored == status.SaysYes, facts.Shield == status.SaysYes, tired, read.Speed.Feet))
				}
			}
		}
	}
	s.T().Log("\n" + strings.Join(table, "\n"))
	// A level whose spell row asks for spells the catalogue does not hold
	// is refused ("this build has none"); those sheets stop below 3.
	s.Equal(map[classes.Class]int{
		classes.Barbarian: 3, classes.Bard: 2, classes.Cleric: 3, classes.Druid: 3, classes.Fighter: 3, classes.Monk: 3,
		classes.Paladin: 3, classes.Ranger: 1, classes.Rogue: 3, classes.Sorcerer: 2, classes.Warlock: 3, classes.Wizard: 2,
	}, reached)
}

// load is data as a live sheet: its armor and both hands emptied when
// stripped, and exhaustion at level 2 held when tired.
func (s *SpeedMatrixSuite) load(data *character.Data, stripped, tired bool) *character.Character {
	next := *data
	next.Statuses = append([]status.Data(nil), data.Statuses...)
	if tired {
		next.Statuses = append(next.Statuses, status.Data{
			ID: refs.Statuses.Exhaustion().ID, Have: map[string]int{status.ExhaustionLevel: 2},
		})
	}
	c, err := character.LoadFromData(s.ctx, &next, events.NewEventBus())
	s.Require().NoError(err)
	if stripped {
		for _, slot := range []character.InventorySlot{character.SlotArmor, character.SlotMainHand, character.SlotOffHand} {
			c.UnequipItem(slot)
		}
	}
	return c
}

// sheets is class at levels 1 to 3, made through the draft with each
// question answered by its first options, as far as those answers are
// taken.
func (s *SpeedMatrixSuite) sheets(class classes.Class) []*character.Data {
	draft, err := character.NewDraft(&character.DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Pat"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetClass(s.classInput(class)), "%s takes its first options", class)
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 12, abilities.WIS: 10, abilities.CHA: 8,
		},
		Method: "standard-array",
	}))
	char, err := draft.ToCharacter(s.ctx, "hero", events.NewEventBus())
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)
	out := []*character.Data{data}
	for data.Level < 3 {
		next := *data
		next.Experience = character.ExperienceThresholdForLevel(data.Level + 1)
		loaded, err := character.LoadFromData(s.ctx, &next, events.NewEventBus())
		s.Require().NoError(err)
		if _, err := loaded.Advance(s.ctx, &character.AdvanceInput{
			ClassID: class, HitPointMethod: character.HitPointMethodAverage,
			Choices: levelChoices(class, data.Level+1, data),
		}); err != nil {
			s.T().Logf("%s stops at %d: %v", class, data.Level, err)
			break
		}
		data, err = loaded.ToData()
		s.Require().NoError(err)
		out = append(out, data)
	}
	return out
}

// levelChoices answers what class asks at level with the first options
// each question offers that record has not already taken.
func levelChoices(class classes.Class, level int, record *character.Data) []choices.ChoiceData {
	reqs := choices.GetClassRequirementsGainedAtLevel(class, level)
	var out []choices.ChoiceData
	if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		sub := reqs.Subclass.Options[0]
		out = append(out, choices.ChoiceData{Category: shared.ChoiceSubclass, Source: shared.SourceClass,
			ChoiceID: reqs.Subclass.ID, SubclassSelection: &sub})
	}
	if reqs.FightingStyle != nil {
		style := reqs.FightingStyle.Options[0]
		out = append(out, choices.ChoiceData{Category: shared.ChoiceFightingStyle, Source: shared.SourceClass,
			ChoiceID: reqs.FightingStyle.ID, FightingStyleSelection: &style})
	}
	if reqs.Expertise != nil {
		var picked []skills.Skill
		for skill, rank := range record.Skills {
			if rank == shared.Proficient && len(picked) < reqs.Expertise.Count {
				picked = append(picked, skill)
			}
		}
		out = append(out, choices.ChoiceData{Category: shared.ChoiceExpertise, Source: shared.SourceClass,
			ChoiceID: reqs.Expertise.ID, ExpertiseSelection: picked})
	}
	known := map[spells.Spell]bool{}
	for _, sp := range append(append([]string(nil), record.KnownCantrips...), record.KnownSpells...) {
		known[spells.Spell(sp[strings.LastIndex(sp, ":")+1:])] = true
	}
	pick := func(options []spells.Spell, count int) []spells.Spell {
		var got []spells.Spell
		for _, sp := range options {
			if !known[sp] && len(got) < count {
				got = append(got, sp)
				known[sp] = true
			}
		}
		return got
	}
	if reqs.Cantrips != nil {
		out = append(out, choices.ChoiceData{Category: shared.ChoiceCantrips, Source: shared.SourceClass,
			ChoiceID: reqs.Cantrips.ID, SpellSelection: pick(reqs.Cantrips.Options, reqs.Cantrips.Count)})
	}
	if reqs.Spellbook != nil {
		out = append(out, choices.ChoiceData{Category: shared.ChoiceSpells, Source: shared.SourceClass,
			ChoiceID: reqs.Spellbook.ID, SpellSelection: pick(reqs.Spellbook.Options, reqs.Spellbook.Count)})
	}
	return out
}

// classInput answers class's level-1 questions with the first options each
// offers.
func (s *SpeedMatrixSuite) classInput(class classes.Class) *character.SetClassInput {
	reqs := choices.GetClassRequirements(class)
	s.Require().NotNil(reqs, "%s has level-1 requirements", class)
	input := &character.SetClassInput{ClassID: class}
	if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		input.SubclassID = reqs.Subclass.Options[0]
		reqs = choices.GetClassRequirementsWithSubclass(class, 1, input.SubclassID)
	}
	answer := &input.Choices
	if reqs.Skills != nil {
		answer.Skills = append(answer.Skills, reqs.Skills.Options[:reqs.Skills.Count]...)
	}
	if reqs.Expertise != nil {
		answer.Expertise = answer.Skills[:reqs.Expertise.Count]
	}
	if reqs.FightingStyle != nil {
		answer.FightingStyle = reqs.FightingStyle.Options[0]
	}
	if reqs.Tools != nil {
		for _, tool := range reqs.Tools.Options[:reqs.Tools.Count] {
			answer.Tools = append(answer.Tools, shared.SelectionID(tool))
		}
	}
	if reqs.Cantrips != nil {
		answer.Cantrips = append([]spells.Spell(nil), reqs.Cantrips.Options[:reqs.Cantrips.Count]...)
	}
	if reqs.Spellbook != nil {
		answer.Spells = append([]spells.Spell(nil), reqs.Spellbook.Options[:reqs.Spellbook.Count]...)
	}
	for _, eq := range reqs.Equipment {
		option := eq.Options[0]
		selection := character.EquipmentChoiceSelection{ChoiceID: eq.ID, OptionID: shared.SelectionID(option.ID)}
		for _, category := range option.CategoryChoices {
			for _, item := range category.Options[:category.Choose] {
				selection.CategorySelections = append(selection.CategorySelections, item.ID)
			}
		}
		answer.Equipment = append(answer.Equipment, selection)
	}
	return input
}
