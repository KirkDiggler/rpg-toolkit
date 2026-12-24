// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// FixturesHoldWhatCreationGivesSuite keeps the hand-built fixtures most
// tests go through from drifting from creation: each holds the statuses a
// character of its class built through the real draft holds.
type FixturesHoldWhatCreationGivesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestFixturesHoldWhatCreationGivesSuite(t *testing.T) {
	suite.Run(t, new(FixturesHoldWhatCreationGivesSuite))
}

func (s *FixturesHoldWhatCreationGivesSuite) SetupTest() { s.ctx = context.Background() }

// created is the status ids of a character built from draft, minus the ids
// in unclaimed (a choice the draft must make that the fixture does not
// claim).
func (s *FixturesHoldWhatCreationGivesSuite) created(draft *character.Draft, unclaimed ...string) []string {
	char, err := draft.ToCharacter(s.ctx, "created", nil)
	s.Require().NoError(err)
	skip := map[string]bool{}
	for _, id := range unclaimed {
		skip[id] = true
	}
	ids := make([]string, 0)
	for _, d := range char.Statuses() {
		if !skip[d.ID] {
			ids = append(ids, d.ID)
		}
	}
	return ids
}

func fixtureIDs(held []status.Data) []string {
	ids := make([]string, 0, len(held))
	for _, d := range held {
		ids = append(ids, d.ID)
	}
	return ids
}

// draft is a human hermit of class with choices, at scores.
func (s *FixturesHoldWhatCreationGivesSuite) draft(class classes.Class, cc character.ClassChoices) *character.Draft {
	draft, err := character.NewDraft(&character.DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Made"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetClass(&character.SetClassInput{ClassID: class, Choices: cc}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 15,
			abilities.INT: 8, abilities.WIS: 12, abilities.CHA: 10,
		},
		Method: "standard-array",
	}))
	return draft
}

// TestTheFixturesHoldWhatCreationGives: armedFighter (and talkingFighter on
// it), castingBard (and castingBardWithSpells on it) and ragingBarbarian
// hold the status ids a created character of their class holds, in order. A
// fighter's draft must choose a style; the fixtures claim none, so its
// status is left out. The fighters are level 3: a later level's grant that
// gives a status shows here as a difference, which is the point.
// strikeFixtureFighter is read through session.StrikeFixtureFighterForTest.
func (s *FixturesHoldWhatCreationGivesSuite) TestTheFixturesHoldWhatCreationGives() {
	style, ok := fightingstyles.StatusID(fightingstyles.Defense)
	s.Require().True(ok)
	fighter := s.created(s.draft(classes.Fighter, character.ClassChoices{
		Skills:        []skills.Skill{skills.Athletics, skills.Intimidation},
		FightingStyle: "defense",
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
			{ChoiceID: choices.FighterWeaponsPrimary, OptionID: choices.FighterWeaponMartialShield,
				CategorySelections: []shared.EquipmentID{weapons.Longsword}},
			{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
			{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
		},
	}), style)
	s.NotEmpty(fighter, "a created fighter holds the free reactions")
	s.Equal(fighter, fixtureIDs(armedFighter("f").Statuses), "armedFighter")
	s.Equal(fighter, fixtureIDs(talkingFighter("f").Statuses), "talkingFighter")

	bard := s.created(s.draft(classes.Bard, character.ClassChoices{
		Skills:   []skills.Skill{skills.Performance, skills.Persuasion, skills.Deception},
		Tools:    []shared.SelectionID{"lute", "flute", "drum"},
		Cantrips: []shared.SelectionID{spells.TrueStrike, spells.ViciousMockery},
		Spells:   []spells.Spell{spells.Bane, spells.Thunderwave, spells.DissonantWhispers, spells.Command},
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.BardWeaponsPrimary, OptionID: choices.BardWeaponRapier},
			{ChoiceID: choices.BardPack, OptionID: choices.BardPackDiplomat},
			{ChoiceID: choices.BardInstrument, OptionID: choices.BardInstrumentLute},
		},
	}))
	s.Equal(bard, fixtureIDs(castingBard("b").Statuses), "castingBard")
	s.Equal(bard, fixtureIDs(castingBardWithSpells("b").Statuses), "castingBardWithSpells")

	barbarian := s.created(s.draft(classes.Barbarian, character.ClassChoices{
		Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
			{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
			{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
		},
	}))
	s.Contains(barbarian, "unarmored_defense", "the barbarian's class status is compared too")
	s.Equal(barbarian, fixtureIDs(ragingBarbarian("r", 2).Statuses), "ragingBarbarian")
	s.Equal(fighter, fixtureIDs(session.StrikeFixtureFighterForTest("f").Statuses), "strikeFixtureFighter")
}
