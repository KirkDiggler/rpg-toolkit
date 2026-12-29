// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// UnarmoredDefenseACTestSuite tests that a finalized character's armour class
// is its fold, with Unarmored Defense contributing for Barbarians and Monks,
// and that the finalized blob stores no armour class at all.
type UnarmoredDefenseACTestSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func (s *UnarmoredDefenseACTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// SetupSubTest creates a fresh event bus for each subtest in table-driven tests
func (s *UnarmoredDefenseACTestSuite) SetupSubTest() {
	s.bus = events.NewEventBus()
}

func TestUnarmoredDefenseACTestSuite(t *testing.T) {
	suite.Run(t, new(UnarmoredDefenseACTestSuite))
}

// TestUnarmoredDefenseAC tests AC calculation for classes with and without Unarmored Defense
func (s *UnarmoredDefenseACTestSuite) TestUnarmoredDefenseAC() {
	testCases := []struct {
		name          string
		class         classes.Class
		classChoices  ClassChoices
		background    backgrounds.Background
		scores        shared.AbilityScores
		expectedAC    int
		acExplanation string
	}{
		{
			name:  "Barbarian gets CON bonus to AC",
			class: classes.Barbarian,
			classChoices: ClassChoices{
				Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
				Equipment: []EquipmentChoiceSelection{
					{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
					{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
					{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
				},
			},
			background: backgrounds.Hermit,
			scores: shared.AbilityScores{
				abilities.STR: 15,
				abilities.DEX: 14, // +2 modifier
				abilities.CON: 16, // +3 modifier
				abilities.INT: 8,
				abilities.WIS: 10,
				abilities.CHA: 10,
			},
			expectedAC:    15,
			acExplanation: "10 + DEX (+2) + CON (+3) = 15",
		},
		{
			name:  "Monk gets WIS bonus to AC",
			class: classes.Monk,
			classChoices: ClassChoices{
				Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
				Equipment: []EquipmentChoiceSelection{
					{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
					{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
				},
				Tools: []shared.SelectionID{"brewer-supplies"},
			},
			background: backgrounds.Hermit,
			scores: shared.AbilityScores{
				abilities.STR: 10,
				abilities.DEX: 16, // +3 modifier
				abilities.CON: 12,
				abilities.INT: 10,
				abilities.WIS: 14, // +2 modifier
				abilities.CHA: 8,
			},
			expectedAC:    15,
			acExplanation: "10 + DEX (+3) + WIS (+2) = 15",
		},
		{
			name:  "Fighter uses base AC (no Unarmored Defense)",
			class: classes.Fighter,
			classChoices: ClassChoices{
				Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
				Equipment: []EquipmentChoiceSelection{
					{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
					{
						ChoiceID:           choices.FighterWeaponsPrimary,
						OptionID:           choices.FighterWeaponMartialShield,
						CategorySelections: []shared.EquipmentID{weapons.Longsword},
					},
					{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
					{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
				},
				FightingStyle: fightingstyles.Defense,
			},
			background: backgrounds.Hermit,
			scores: shared.AbilityScores{
				abilities.STR: 16,
				abilities.DEX: 14, // +2 modifier
				abilities.CON: 14, // +2 modifier (not used for AC)
				abilities.INT: 10,
				abilities.WIS: 10,
				abilities.CHA: 10,
			},
			expectedAC:    12,
			acExplanation: "10 + DEX (+2) = 12",
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			// Arrange
			draft := LoadDraftFromData(&DraftData{
				ID:       "test-char",
				PlayerID: "player1",
			})

			s.Require().NoError(draft.SetName(&SetNameInput{Name: "Test Character"}))
			s.Require().NoError(draft.SetRace(&SetRaceInput{
				RaceID: races.Human,
				Choices: RaceChoices{
					Languages: []languages.Language{languages.Elvish},
				},
			}))
			s.Require().NoError(draft.SetClass(&SetClassInput{
				ClassID: tc.class,
				Choices: tc.classChoices,
			}))
			s.Require().NoError(draft.SetBackground(&SetBackgroundInput{
				BackgroundID: tc.background,
			}))
			s.Require().NoError(draft.SetAbilityScores(&SetAbilityScoresInput{
				Scores: tc.scores,
			}))

			// Act
			char, err := draft.ToCharacter(s.ctx, "char-test", s.bus)
			s.Require().NoError(err)
			s.Require().NotNil(char)

			// Assert: the blob carries no armour class — there is no copy
			// to go stale — and the fold under an installed cast answers it.
			raw, err := json.Marshal(mustToData(s.T(), char))
			s.Require().NoError(err)
			s.NotContains(string(raw), "armor_class", "the finalized blob stores no armour class")

			held, err := char.HeldStatusView(&HeldStatusViewInput{})
			s.Require().NoError(err)
			s.Equal(tc.expectedAC, held.Sheet.ArmorClass,
				"AC should be %s, but got %d", tc.acExplanation, held.Sheet.ArmorClass)
		})
	}
}
