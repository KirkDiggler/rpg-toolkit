// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CheckImposedSuite: the sheet says what the character's own worn gear
// imposes on a check (rpg-project#2043): the armour's own data decides.
type CheckImposedSuite struct {
	suite.Suite
}

func TestCheckImposedSuite(t *testing.T) {
	suite.Run(t, new(CheckImposedSuite))
}

// wearing is a loaded fighter wearing worn in the armor slot ("" for none)
// and holding held in the off hand ("" for nothing), trained in no skill.
func (s *CheckImposedSuite) wearing(worn, held armor.ArmorID) *Character {
	return s.trainedWearing(nil, worn, held)
}

// trainedWearing is wearing with the skills the fighter is trained in.
func (s *CheckImposedSuite) trainedWearing(
	trained map[skills.Skill]shared.ProficiencyLevel, worn, held armor.ArmorID,
) *Character {
	data := &Data{
		Skills: trained,
		ID:     "wearer", PlayerID: "player-1", Name: "Wearer", Level: 1,
		ClassID: classes.Fighter, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 12, MaxHitPoints: 12, ProficiencyBonus: 2,
		EquipmentSlots: EquipmentSlots{},
	}
	for slot, id := range map[InventorySlot]armor.ArmorID{SlotArmor: worn, SlotOffHand: held} {
		if id == "" {
			continue
		}
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeArmor, ID: id, Quantity: 1})
		data.EquipmentSlots[slot] = id
	}
	char, err := Load(context.Background(), data)
	s.Require().NoError(err)
	return char
}

func skillCheck(skill skills.Skill) checks.Check {
	return checks.Check{Ability: skills.Ability(skill), Skill: skill}
}

// Door: Character.CheckImposed. Over every armour and every skill, worn
// armour imposes on a check exactly when its own StealthDisadvantage is
// set and the check is Stealth; it is named as the source.
func (s *CheckImposedSuite) TestWornArmourImposesOnlyItsStealthDisadvantage() {
	for id, worn := range armor.All {
		if worn.Category == armor.CategoryShield {
			continue
		}
		char := s.wearing(id, "")
		for _, skill := range skills.List() {
			imposed := char.CheckImposed(skillCheck(skill))
			if worn.StealthDisadvantage && skill == skills.Stealth {
				s.Equal([]dnd5eEvents.RollSource{{
					Ref:  &core.Ref{Module: refs.Module, Type: refs.TypeArmor, ID: id},
					Name: worn.Name, Label: "armor", SourceID: "wearer",
				}}, imposed, "%s, %s", id, skill)
				continue
			}
			s.Empty(imposed, "%s, %s", id, skill)
		}
	}
}

// Door: Character.CheckImposed. No armour, a shield alone, and a plain
// Dexterity check in heavy armour impose nothing.
func (s *CheckImposedSuite) TestNothingElseImposes() {
	for _, skill := range skills.List() {
		s.Empty(s.wearing("", "").CheckImposed(skillCheck(skill)), "unarmoured, %s", skill)
		s.Empty(s.wearing("", armor.Shield).CheckImposed(skillCheck(skill)), "a shield, %s", skill)
	}
	s.Empty(s.wearing(armor.Plate, "").CheckImposed(checks.Check{Ability: abilities.DEX}),
		"a Dexterity check that is not Stealth")
}

// Door: Character.CheckImposed. The skill decides, not the ability: a
// Stealth check made with another ability still imposes in plate.
func (s *CheckImposedSuite) TestAStealthCheckWithAnotherAbilityStillImposes() {
	imposed := s.wearing(armor.Plate, "").CheckImposed(checks.Check{Ability: abilities.INT, Skill: skills.Stealth})

	s.Require().Len(imposed, 1)
	s.Equal("Plate Armor", imposed[0].Name)
}

// Door: Character.SkillChecks. A row's modifier carries the training: Str
// 16 (+3) trained in Athletics is +5, Dex 14 (+2) expert in Stealth is +6
// (twice the +2 bonus), Int 10 untrained in Arcana is +0.
func (s *CheckImposedSuite) TestASkillRowsModifierCarriesItsTraining() {
	char := s.trainedWearing(map[skills.Skill]shared.ProficiencyLevel{
		skills.Athletics: shared.Proficient,
		skills.Stealth:   shared.Expert,
	}, armor.Plate, "")

	modifiers := map[skills.Skill]int{}
	rows, err := char.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		modifiers[row.Skill] = row.Modifier
	}

	s.Equal(5, modifiers[skills.Athletics], "trained")
	s.Equal(6, modifiers[skills.Stealth], "expert")
	s.Equal(0, modifiers[skills.Arcana], "untrained")
}

// Door: Character.SkillChecks. The sheet's skill rows show each skill's
// modifier and, beside it, what the worn gear imposes: Stealth in plate
// says Plate Armor; every other row says nothing; the modifier is the check's.
func (s *CheckImposedSuite) TestTheSkillRowsShowTheDisadvantageBesideTheModifier() {
	char := s.wearing(armor.Plate, "")

	rows, err := char.SkillChecks()
	s.Require().NoError(err)

	s.Len(rows, len(skills.List()))
	for _, row := range rows {
		s.Equal(char.GetSkillModifier(row.Skill), row.Modifier, row.Skill)
		s.Equal(char.SkillProficiency(row.Skill), row.Proficiency, row.Skill)
		s.Equal(char.CheckImposed(skillCheck(row.Skill)), row.Imposed, row.Skill)
		if row.Skill == skills.Stealth {
			s.Require().Len(row.Imposed, 1)
			s.Equal("Plate Armor", row.Imposed[0].Name)
		} else {
			s.Empty(row.Imposed, row.Skill)
		}
	}
}
