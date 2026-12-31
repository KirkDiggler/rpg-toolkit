// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character_test

import (
	"context"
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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// ProficiencyMatrixSuite holds every class's real ladder, levels 1 to 3 as
// far as its first options are taken, each level saved, loaded and
// advanced: every level after the first leaves armor, weapons, tools,
// skills, saving throws and languages as level 1 made them
// (rpg-project#2068), except the rows in laterTools. The day another row
// grants one, its class's line here changes, and that is the row's test to
// update.
type ProficiencyMatrixSuite struct {
	suite.Suite
	ctx context.Context
}

func TestProficiencyMatrixSuite(t *testing.T) { suite.Run(t, new(ProficiencyMatrixSuite)) }

func (s *ProficiencyMatrixSuite) SetupSuite() { s.ctx = context.Background() }

// laterTools are the tool proficiencies a real row past level 1 adds, by
// class and level: the Assassin's kits at rogue 3 (rpg-project#2065).
var laterTools = map[classes.Class]map[int][]string{
	classes.Rogue: {3: {"disguise-kit", "poisoner-kit"}},
}

func (s *ProficiencyMatrixSuite) TestNoRealLevelPastTheFirstChangesAProficiency() {
	for _, class := range []classes.Class{
		classes.Barbarian, classes.Bard, classes.Cleric, classes.Druid, classes.Fighter, classes.Monk,
		classes.Paladin, classes.Ranger, classes.Rogue, classes.Sorcerer, classes.Warlock, classes.Wizard,
	} {
		sheets := s.ladder(class)
		first := sheets[0]
		for _, later := range sheets[1:] {
			s.Equal(first.ArmorProficiencies, later.ArmorProficiencies, "%s %d armor", class, later.Level)
			s.Equal(first.WeaponProficiencies, later.WeaponProficiencies, "%s %d weapons", class, later.Level)
			wantTools := append([]proficiencies.Tool(nil), first.ToolProficiencies...)
			for _, tool := range laterTools[class][later.Level] {
				wantTools = append(wantTools, proficiencies.Tool(tool))
			}
			s.ElementsMatch(wantTools, later.ToolProficiencies, "%s %d tools", class, later.Level)
			s.Equal(first.Skills, later.Skills, "%s %d skills", class, later.Level)
			s.Equal(first.SavingThrows, later.SavingThrows, "%s %d saves", class, later.Level)
			s.Equal(first.Languages, later.Languages, "%s %d languages", class, later.Level)
		}
	}
}

// ladder is class at levels 1 to 3, made through the draft with each
// question answered by its first options, as far as those answers are
// taken.
func (s *ProficiencyMatrixSuite) ladder(class classes.Class) []*character.Data {
	draft, err := character.NewDraft(&character.DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Pat"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetClass(s.ladderClassInput(class)), "%s takes its first options", class)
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
			Choices: ladderChoices(class, data.Level+1, data),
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

// ladderChoices answers what class asks at level with the first options
// each question offers that record has not already taken.
func ladderChoices(class classes.Class, level int, record *character.Data) []choices.ChoiceData {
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

// ladderClassInput answers class's level-1 questions with the first options each
// offers.
func (s *ProficiencyMatrixSuite) ladderClassInput(class classes.Class) *character.SetClassInput {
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
