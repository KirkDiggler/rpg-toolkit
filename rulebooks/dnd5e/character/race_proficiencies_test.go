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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// RaceProficienciesSuite holds the weapon and armour training a race or
// subrace gives to the sheet (rpg-project#2088): the race's own row and its
// subrace's, read by the one place creation compiles proficiencies.
type RaceProficienciesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestRaceProficienciesSuite(t *testing.T) { suite.Run(t, new(RaceProficienciesSuite)) }

func (s *RaceProficienciesSuite) SetupTest() { s.ctx = context.Background() }

// sheet is race and subrace made a Sage of class, answered from the offers.
func (s *RaceProficienciesSuite) sheet(race races.Race, subrace races.Subrace, class classes.Class) *Character {
	c, _ := s.sheetAnswered(race, subrace, class)
	return c
}

// sheetAnswered is [RaceProficienciesSuite.sheet] and the race's answer
// it was made with, as the race's offer asked it.
func (s *RaceProficienciesSuite) sheetAnswered(race races.Race, subrace races.Subrace, class classes.Class) (*Character, RaceChoices) {
	d, err := NewDraft(&DraftConfig{ID: "race-profs", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(d.SetName(&SetNameInput{Name: "Stone"}))
	s.Require().NoError(d.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace}))
	answer := raceAnswered(answerFirst, d, RaceChoices{})
	s.Require().NoError(d.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: answer}))
	s.Require().NoError(d.SetBackground(backgroundFromOffer(d, backgrounds.Sage)))
	s.Require().NoError(d.SetClass(classFromOffer(d, class, "")))
	s.Require().NoError(d.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 14, abilities.DEX: 10, abilities.CON: 14, abilities.INT: 15, abilities.WIS: 12, abilities.CHA: 8,
	}, Method: "standard-array"}))
	s.Require().NoError(d.ValidateChoices(), "a race's training is a grant, not a pick: nothing is refused")
	c, err := d.ToCharacter(s.ctx, "race-profs", events.NewEventBus())
	s.Require().NoError(err)
	return c, answer
}

// A Dwarf wizard holds Dwarven Combat Training, and attacks with a
// battleaxe adding the proficiency bonus, as the sheet's numbers say.
func (s *RaceProficienciesSuite) TestADwarfWizardAttacksWithABattleaxeAsProficient() {
	c := s.sheet(races.Dwarf, races.HillDwarf, classes.Wizard)
	data := mustToData(s.T(), c)
	s.Subset(data.WeaponProficiencies, []proficiencies.Weapon{
		proficiencies.WeaponBattleaxe, proficiencies.WeaponHandaxe,
		proficiencies.WeaponLightHammer, proficiencies.WeaponWarhammer,
	})

	data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Battleaxe), Quantity: 1})
	data.EquipmentSlots = EquipmentSlots{SlotMainHand: string(weapons.Battleaxe)}
	loaded, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	battleaxe, err := weapons.GetByID(weapons.Battleaxe)
	s.Require().NoError(err)
	s.True(loaded.IsProficientWith(&battleaxe))
	trained, err := AssembleAttack(loaded, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	loaded.weaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponDagger}
	untrained, err := AssembleAttack(loaded, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	s.Equal(2, trained.Attack.AttackBonus-untrained.Attack.AttackBonus, "the proficiency bonus at level 1")
}

// A Dwarf fighter already holds martial weapons: the race's four are held
// beside them, and nothing is refused, for a race's training is a grant,
// not a pick.
func (s *RaceProficienciesSuite) TestADwarfFighterHoldsBothAndIsNotRefused() {
	data := mustToData(s.T(), s.sheet(races.Dwarf, races.MountainDwarf, classes.Fighter))
	s.Subset(data.WeaponProficiencies, []proficiencies.Weapon{proficiencies.WeaponMartial, proficiencies.WeaponWarhammer})
	s.ElementsMatch([]proficiencies.Armor{
		proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorHeavy, proficiencies.ArmorShields,
	}, data.ArmorProficiencies, "the class and the subrace both give light and medium armour: held once")
}

// A subrace's training reaches the sheet as the race's does: the High
// Elf's swords and bows, the Mountain Dwarf's light and medium armour.
func (s *RaceProficienciesSuite) TestASubracesTrainingReachesTheSheet() {
	elf := mustToData(s.T(), s.sheet(races.Elf, races.HighElf, classes.Wizard))
	s.Subset(elf.WeaponProficiencies, []proficiencies.Weapon{
		proficiencies.WeaponLongsword, proficiencies.WeaponShortsword, proficiencies.WeaponLongbow, proficiencies.WeaponShortbow,
	})
	dwarf := mustToData(s.T(), s.sheet(races.Dwarf, races.MountainDwarf, classes.Wizard))
	s.Subset(dwarf.ArmorProficiencies, []proficiencies.Armor{proficiencies.ArmorLight, proficiencies.ArmorMedium})
	hill := mustToData(s.T(), s.sheet(races.Dwarf, races.HillDwarf, classes.Wizard))
	s.NotContains(hill.ArmorProficiencies, proficiencies.ArmorMedium, "the armour is the Mountain Dwarf's, not every Dwarf's")
}
