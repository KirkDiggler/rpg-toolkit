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
// and holding held in the off hand ("" for nothing).
func (s *CheckImposedSuite) wearing(worn, held armor.ArmorID) *Character {
	data := &Data{
		ID: "wearer", PlayerID: "player-1", Name: "Wearer", Level: 1,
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

// Door: Character.SkillChecks. The sheet's skill rows show each skill's
// modifier and, beside it, what the worn gear imposes: Stealth in plate
// says Plate Armor; every other row says nothing; the modifier is the check's.
func (s *CheckImposedSuite) TestTheSkillRowsShowTheDisadvantageBesideTheModifier() {
	char := s.wearing(armor.Plate, "")

	rows := char.SkillChecks()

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
