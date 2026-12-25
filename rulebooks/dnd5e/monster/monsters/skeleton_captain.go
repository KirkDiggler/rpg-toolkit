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

// NewSkeletonCaptain creates a CR 2 skeleton captain that makes two longsword
// attacks, with vulnerability to bludgeoning and immunity to poison.
//
// This is a skeleton-shaped boss, not a wight: a wight's signature Life Drain
// ability needs a max-HP-reducing attack effect that does not exist in the
// toolkit today (the conditions registry's monster traits are only immunity,
// vulnerability, pack_tactics, undead_fortitude, and nimble_escape - and
// undead_fortitude itself is not wired into any HP-clamp path yet). Shipping a wight without Life Drain
// would just be this captain wearing a different name, so the boss stays a
// stat-line upgrade of the existing Skeleton archetype instead.
func NewSkeletonCaptain(id string) *monster.Monster {
	m := monster.New(monster.Config{
		ID:   id,
		Name: "Skeleton Captain",
		Ref:  refs.Monsters.SkeletonCaptain(),
		HP:   45, // 6d8+18
		AC:   16, // Chain shirt + shield
		// 450 is CR 2 off the 2014 table. There is no SRD skeleton captain to
		// check this against — the block is authored here (see the doc above)
		// — so its rating is this file's claim and 450 is what that claim is
		// worth.
		Experience: 450, // CR 2
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, // +3
			abilities.DEX: 14, // +2
			abilities.CON: 16, // +3
			abilities.INT: 6,  // -2
			abilities.WIS: 8,  // -1
			abilities.CHA: 5,  // -3
		},
		// not an SRD block: 10 + WIS mod (-1), no Perception proficiency.
		Senses: monster.SensesData{PassivePerception: 9},
	})

	// Multiattack first, then the component it scripts. This captain is
	// authored rather than SRD — see the type doc above — so its two-swing
	// line is a design decision of this file's, and neither swing is
	// penalised: nothing about a second longsword blow is harder than the
	// first.
	mustAddAction(m, combatActions.Definition{
		Ref:  *refs.MonsterActions.SkeletonCaptainMultiattack(),
		Name: "Multiattack",
		Sequence: &combatActions.SequenceProfile{
			Steps: []combatActions.SequenceStep{
				{Action: *refs.MonsterActions.SkeletonCaptainLongsword()},
				{Action: *refs.MonsterActions.SkeletonCaptainLongsword()},
			},
		},
	})

	mustAddAction(m, combatActions.Definition{
		Ref:  *refs.MonsterActions.SkeletonCaptainLongsword(),
		Name: "longsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 5,
			Damage:      []damage.Damage{{Dice: "1d8", Type: damage.Slashing, FlatBonus: 3}},
		},
	})

	// Set movement speed
	m.SetSpeed(monster.SpeedData{Walk: 30})

	// Add vulnerability to bludgeoning damage (skeleton archetype, D&D 5e SRD)
	m.AddTraitData(conditions.MustVulnerabilityJSON(id, damage.Bludgeoning))
	m.AddStatus(vulnerability(damage.Bludgeoning))

	// Add immunity to poison damage (skeleton archetype, D&D 5e SRD)
	m.AddTraitData(conditions.MustImmunityJSON(id, damage.Poison))
	m.AddStatus(immunity(damage.Poison))

	// Darkvision 60 ft., the Skeleton's, which this block is built from.
	m.AddStatus(darkvision(60))

	return m
}
