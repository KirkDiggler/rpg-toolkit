// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// NewAnimatedArmor creates a CR 1 animated armor that makes two slam attacks,
// with immunity to poison and psychic damage.
//
// The first monster here carrying TWO damage immunities. That works because
// AddTraitData appends to a slice and the loader builds a fresh condition per
// blob — the two immunity traits share a ref but are separate conditions, each
// subscribing to the bus on its own. TestAnimatedArmorTraitsIncludedInData
// asserts both survive, since one clobbering the other is exactly the failure
// a single-immunity roster could never have caught.
//
// Deliberately NOT represented, each because the mechanism does not exist —
// not because the SRD was skimmed:
//
//   - Condition immunities (blinded, charmed, deafened, exhaustion,
//     frightened, paralyzed, petrified, poisoned). the conditions registry's
//     monster traits are Immunity/Vulnerability/PackTactics/UndeadFortitude/
//     NimbleEscape — damage immunity only. There is no condition-immunity trait to attach, and inventing one
//     for a monster nothing currently charms would be a mechanism without a
//     use case.
//   - Blindsight 60 ft. monster.SensesData has a Blindsight field, but
//     nothing reads it (only Darkvision and PassivePerception have readers).
//     Writing an inert number would claim a sense the engine does not honor.
//   - Antimagic Susceptibility and False Appearance. No antimagic field and
//     no "indistinguishable while motionless" concept exist to hang them on.
func NewAnimatedArmor(id string) *monster.Monster {
	m := monster.New(monster.Config{
		ID:         id,
		Name:       "Animated Armor",
		Ref:        refs.Monsters.AnimatedArmor(),
		HP:         33,  // 6d8+6
		AC:         18,  // Natural armor
		Experience: 200, // CR 1
		AbilityScores: shared.AbilityScores{
			abilities.STR: 14, // +2
			abilities.DEX: 11, // +0
			abilities.CON: 13, // +1
			abilities.INT: 1,  // -5
			abilities.WIS: 3,  // -4
			abilities.CHA: 1,  // -5
		},
		// SRD 5.1: passive Perception 6 (WIS 3).
		Senses: monster.SensesData{PassivePerception: 6},
	})

	// The SRD's "makes two melee attacks" over the one melee attack this
	// armor has, then the component it scripts.
	mustAddAction(m, combatActions.Definition{
		Ref:  *refs.MonsterActions.AnimatedArmorMultiattack(),
		Name: "Multiattack",
		Sequence: &combatActions.SequenceProfile{
			Steps: []combatActions.SequenceStep{
				{Action: *refs.MonsterActions.AnimatedArmorSlam()},
				{Action: *refs.MonsterActions.AnimatedArmorSlam()},
			},
		},
	})

	// Slam melee attack
	mustAddAction(m, combatActions.Definition{
		Ref:  *refs.MonsterActions.AnimatedArmorSlam(),
		Name: "slam",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1d6", Type: damage.Bludgeoning, FlatBonus: 2}},
		},
	})

	// Set movement speed (a suit of armor walks slower than a person)
	m.SetSpeed(monster.SpeedData{Walk: 25})

	// Add immunity to poison and psychic damage (D&D 5e SRD) — an empty suit
	// has nothing to poison and no mind to assail.
	m.AddTraitData(conditions.MustImmunityJSON(id, damage.Poison))
	m.AddTraitData(conditions.MustImmunityJSON(id, damage.Psychic))
	m.AddStatus(immunity(damage.Poison))
	m.AddStatus(immunity(damage.Psychic))

	return m
}
