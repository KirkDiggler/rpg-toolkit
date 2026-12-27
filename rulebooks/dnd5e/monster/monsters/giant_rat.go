// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// NewGiantRat creates a CR 1/8 giant rat with bite attack and Pack Tactics
func NewGiantRat(id string) *monster.Monster {
	m := monster.New(monster.Config{
		ID:         id,
		Name:       "Giant Rat",
		Ref:        refs.Monsters.GiantRat(),
		HP:         7,  // 2d6
		AC:         12, // Natural armor
		Experience: 25, // CR 1/8
		AbilityScores: shared.AbilityScores{
			abilities.STR: 7,  // -2
			abilities.DEX: 15, // +2
			abilities.CON: 11, // +0
			abilities.INT: 2,  // -4
			abilities.WIS: 10, // +0
			abilities.CHA: 4,  // -3
		},
		// SRD 5.1: passive Perception 10 (WIS 10).
		Senses: monster.SensesData{PassivePerception: 10},
	})

	// Bite attack
	mustAddAction(m, combatActions.Definition{
		Ref:  *refs.MonsterActions.GiantRatBite(),
		Name: "bite",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1d4", Type: damage.Piercing, FlatBonus: 2}},
		},
	})

	// Set movement speed
	m.SetSpeed(monster.SpeedData{Walk: 30})

	// Note: Pack Tactics trait (advantage when ally adjacent to target)
	// is applied when the monster is loaded into combat via LoadFromData with an event bus.

	// SRD 5.1: darkvision 60 ft.
	m.AddStatus(darkvision(60))

	return m
}
