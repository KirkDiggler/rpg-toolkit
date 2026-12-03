// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

type SkillModifierSuite struct{ suite.Suite }

func TestSkillModifierSuite(t *testing.T) { suite.Run(t, new(SkillModifierSuite)) }

// guard is a human base with WIS 14 (+2) and CHA 12 (+1), trained in
// Perception and Deception, at proficiency 2.
func (s *SkillModifierSuite) guard() *monster.Monster {
	m, err := monster.FromTemplate(&monster.FromTemplateInput{
		ID:  "guard-1",
		Ref: &core.Ref{Module: "test", Type: "monsters", ID: "guard"},
		Template: monster.Template{
			Base:      refs.Monsters.Human(),
			Abilities: map[abilities.Ability]int{abilities.WIS: 14, abilities.CHA: 12},
			Skills:    []skills.Skill{skills.Perception, skills.Deception},
			Actions:   []weapons.WeaponID{weapons.Mace},
		},
		Base: monsters.Human,
	})
	s.Require().NoError(err)
	return m
}

func (s *SkillModifierSuite) TestATrainedSkillAddsTheBonus() {
	g := s.guard()
	s.Equal(4, g.GetSkillModifier(skills.Perception), "WIS +2, trained +2")
	s.Equal(3, g.GetSkillModifier(skills.Deception), "CHA +1, trained +2")
}

func (s *SkillModifierSuite) TestAnUntrainedSkillIsTheAbilityAlone() {
	g := s.guard()
	s.Equal(1, g.GetSkillModifier(skills.Persuasion), "CHA +1, no plus, no penalty")
	s.Equal(0, g.GetSkillModifier(skills.Stealth), "DEX 10, no plus, no penalty")
}

func (s *SkillModifierSuite) TestAHandBuiltBlockAnswersItsStatedBonus() {
	m := monster.New(monster.Config{
		ID: "m",
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 10, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		Proficiencies: []monster.ProficiencyData{{Skill: "perception", Bonus: 5}},
	})
	s.Equal(5, m.GetSkillModifier(skills.Perception), "it reads what the block stores")
}

func (s *SkillModifierSuite) TestTheModifierSurvivesARoundTrip() {
	g := s.guard()
	loaded, err := monster.LoadFromData(context.Background(), g.ToData(), events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(g.GetSkillModifier(skills.Perception), loaded.GetSkillModifier(skills.Perception))
	s.Equal(4, loaded.GetSkillModifier(skills.Perception))
}
