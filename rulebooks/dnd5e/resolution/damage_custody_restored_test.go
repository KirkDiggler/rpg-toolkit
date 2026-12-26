// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 damage_custody_test.go. The bus subscribers that
// stood in for vulnerability, immunity and Great Weapon Fighting are the
// statuses; the folded event's custody halves are the bus's own subject
// and are not carried.

// custodyCapabilities is the encounter the custody strikes run in.
func custodyCapabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
		Driver: passDriver{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
		Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
	}
}

// ADR-0041's explicit boundary guard: multiple declared pools still produce
// one call through Strike's application seam.
func (s *DamageCustodyTestSuite) TestTwoPoolsUseOneFoldAndOneApplication() {
	definition := oozeProfile(
		damage.Damage{Dice: "1d8", Type: damage.Bludgeoning, FlatBonus: 2},
		damage.Damage{Dice: "1d6", Type: damage.Acid},
	)
	target := monsters.NewWolf(secondWolfID).ToData()
	startingHitPoints := target.HitPoints
	machine := NewStrike(&StrikeInput{
		AttackerID: wolfID,
		TargetID:   target.ID,
		Definition: definition,
		Roller:     &sequenceRoller{singles: []int{15}, pair: []int{4, 5}},
	}).(*strikeMachine)
	applyDamageCalls := 0
	machine.applyDamage = func(
		ctx context.Context, combatant combat.Combatant, input *combat.ApplyDamageInput,
	) *combat.ApplyDamageResult {
		applyDamageCalls++
		return combatant.ApplyDamage(ctx, input)
	}

	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: s.roomWith(encounter.MemberID(target.ID)),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Monster: target},
		},
		Machine:      machine,
		Capabilities: custodyCapabilities(),
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)

	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(11, struck.Damage)
	s.Len(struck.DamageInstances, 2)
	s.Len(struck.DamageComponents, 2)
	s.Equal(1, applyDamageCalls, "all typed instances enter one ApplyDamage call")
	s.Require().Len(out.DirtyMonsters, 1)
	s.Equal(startingHitPoints-struck.Damage, out.DirtyMonsters[0].HitPoints,
		"the folded instances land together in one application")
}

func (s *DamageCustodyTestSuite) TestTypedOutcomePreservesMixedVulnerabilityAndImmunity() {
	profile := oozeProfile(
		damage.Damage{Dice: "1d8", Type: damage.Bludgeoning, FlatBonus: 2},
		damage.Damage{Dice: "1d6", Type: damage.Acid},
	)
	target := monsters.NewWolf(secondWolfID).ToData()
	target.Statuses = []status.Data{
		{ID: "vulnerability", With: map[string]any{"type": string(damage.Bludgeoning)}},
		{ID: "immunity", With: map[string]any{"type": string(damage.Acid)}},
	}
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        s.roomWith(encounter.MemberID(target.ID)),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Monster: target}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID,
			TargetID:   target.ID,
			Definition: profile,
			Roller:     &sequenceRoller{singles: []int{15}, pair: []int{4, 5}},
		}),
		Capabilities: custodyCapabilities(),
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)

	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(12, struck.Damage, "bludgeoning 6 doubles while acid 5 is immune")
	s.Equal([]damage.Instance{{Amount: 12, Type: damage.Bludgeoning}}, struck.DamageInstances)
	s.Require().Len(struck.DamageComponents, 4,
		"the outcome retains both rolled pools and both typed defense components")
}

// THE HEADLINE FOR DAMAGE: the strike preserves the complete trace —
// original faces, the ordered sourced reroll, final faces, subtotal, and
// the Strength modifier — instead of summing the pool into a scalar. Great
// Weapon Fighting rerolls inside the fold; resolution carries the history
// it settled and rebuilds nothing.
func TestGreatWeaponFightingTraceSurvivesTheStrike(t *testing.T) {
	// A fresh copy: the custody section below mutates the caller's weapon ref
	// after Resolve, which must never corrupt the refs package's singleton.
	greatsword := *refs.Weapons.Greatsword()
	definition := combatActions.Definition{
		Ref:  greatsword,
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Ability:     &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3},
			Weapon:      &combatActions.WeaponContext{Ref: &greatsword, Slot: "main_hand", TwoHanded: true},
			Damage: []damage.Damage{{
				Dice:       "2d6",
				Type:       damage.Slashing,
				Properties: []damage.Property{damage.AddsAttackAbilityModifier},
			}},
		},
	}

	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "fighting_style_great_weapon_fighting"}}
	// The strike input is RETAINED: after Resolve the caller can still mutate
	// through it.
	in := &StrikeInput{
		AttackerID: heroID,
		TargetID:   wolfID,
		Definition: definition,
		Roller:     &sequenceRoller{singles: []int{hitRoll, 4}, pair: []int{1, 5}},
	}
	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: hero}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine:      NewStrike(in),
		Capabilities: custodyCapabilities(),
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.True(t, outcome.Hit)
	require.False(t, outcome.Critical)
	require.Equal(t, 12, outcome.Damage, "final [4,5] subtotal 9 plus Strength 3")

	require.Len(t, outcome.DamageComponents, 2)
	weapon := outcome.DamageComponents[0]
	require.Equal(t, dnd5eEvents.DamageSourceWeapon, weapon.Source)
	require.Equal(t, refs.Weapons.Greatsword(), weapon.Roll.Source.Ref)
	require.Equal(t, "Greatsword", weapon.Roll.Source.Name,
		"the weapon component's provider name comes from the compiled definition")
	require.Equal(t, damage.Slashing, weapon.DamageType)
	require.Equal(t, []damage.Property{damage.AddsAttackAbilityModifier}, weapon.Properties)
	require.False(t, weapon.IsCritical)
	require.Nil(t, weapon.Roll.Modifier, "the pool declares no flat bonus of its own")
	require.NotNil(t, weapon.Roll.Dice)
	trace := weapon.Roll.Dice
	require.Equal(t, "2d6", trace.Notation)
	require.Equal(t, 6, trace.DieSize)
	require.Equal(t, []int{1, 5}, trace.OriginalRolls, "originals are never rewritten")
	require.Len(t, trace.Rerolls, 1, "one reroll: the 1")
	require.Equal(t, 0, trace.Rerolls[0].DieIndex)
	require.Equal(t, 1, trace.Rerolls[0].Before)
	require.Equal(t, 4, trace.Rerolls[0].After)
	require.Equal(t, status.RefOf("fighting_style_great_weapon_fighting").String(), trace.Rerolls[0].Source.Ref.String(),
		"the reroll is sourced to the status")
	require.Equal(t, "Great Weapon Fighting", trace.Rerolls[0].Source.Name)
	require.Equal(t, []int{4, 5}, trace.FinalRolls)
	require.Equal(t, 9, trace.Subtotal)
	require.Empty(t, trace.KeptIndices)

	ability := outcome.DamageComponents[1]
	require.Equal(t, dnd5eEvents.DamageSourceAbility, ability.Source)
	require.Equal(t, refs.Abilities.Strength(), ability.Roll.Source.Ref,
		"the ability component's identity comes from the canonical ref")
	require.Equal(t, "Strength", ability.Roll.Source.Name,
		"the ability component's name comes from the ability's display authority")
	require.Nil(t, ability.Roll.Dice)
	require.NotNil(t, ability.Roll.Modifier)
	require.Equal(t, 3, *ability.Roll.Modifier)
	require.Equal(t, damage.Slashing, ability.DamageType)

	require.Equal(t, []damage.Instance{{Amount: 12, Type: damage.Slashing}}, outcome.DamageInstances)

	// The caller still owns the strike input after Resolve; mutating its
	// definition value and the shared weapon ref must not rewrite the report.
	in.Definition.Ref.ID = "caller-tampered"
	in.Definition.Attack.Weapon.Ref.ID = "caller-tampered"
	require.Equal(t, refs.Weapons.Greatsword().String(), outcome.DamageComponents[0].Roll.Source.Ref.String())
	require.Equal(t, "Great Weapon Fighting", outcome.DamageComponents[0].Roll.Dice.Rerolls[0].Source.Name)
}

// THE TRACE'S SOURCE IS THE PAIR THE COMPILED DEFINITION CARRIES. When the
// profile's weapon context names a different ref than the definition — a
// valid, compilable shape — the roll's provenance is the Definition.Ref and
// Definition.Name PAIR, not a weapon ref wearing the definition's name.
func TestProvenanceKeepsTheTraceSourcePairedToTheDefinition(t *testing.T) {
	weaponRefValue := *refs.Weapons.Greatsword()
	weaponRef := &weaponRefValue
	definition := combatActions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "actions", ID: "longsword-strike"},
		Name: "Longsword Strike",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Weapon:      &combatActions.WeaponContext{Ref: weaponRef},
			Damage:      []damage.Damage{{Dice: "1d8", Type: damage.Slashing, FlatBonus: 2}},
		},
	}
	require.NoError(t, definition.Validate())

	in := &StrikeInput{
		AttackerID: heroID,
		TargetID:   wolfID,
		Definition: definition,
		Roller:     &sequenceRoller{singles: []int{hitRoll}, pair: []int{3}},
	}
	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine:      NewStrike(in),
		Capabilities: custodyCapabilities(),
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.True(t, outcome.Hit)
	require.Len(t, outcome.DamageComponents, 1)
	source := outcome.DamageComponents[0].Roll.Source
	require.Equal(t, definition.Ref, *source.Ref,
		"the trace's provenance ref is the compiled Definition.Ref, not the weapon's")
	require.Equal(t, definition.Name, source.Name,
		"the trace's provenance name is the paired Definition.Name")
	require.Equal(t, 5, outcome.Damage, "3 pool + 2 flat bonus")

	wantDefinition := definition.Ref
	wantSourceName := definition.Name
	in.Definition.Ref.ID = "caller-tampered"
	in.Definition.Attack.Weapon.Ref.ID = "caller-tampered"

	require.Equal(t, wantDefinition, *outcome.DamageComponents[0].Roll.Source.Ref,
		"the trace's provenance ref survives caller mutation of the definition")
	require.Equal(t, wantSourceName, outcome.DamageComponents[0].Roll.Source.Name,
		"the trace's provenance name survives caller mutation of the definition")
}

// THE LONG-RANGE MODIFIER SOURCE IS AN OWNED CLONE. The disadvantage
// attribution rides out of the strike on its calculation; a caller mutating
// the retained strike input's definition afterward must not rewrite it.
func TestLongRangeModifierSourceSurvivesCallerMutation(t *testing.T) {
	definition := combatActions.Definition{
		Ref:  core.Ref{Module: "dnd5e", Type: "actions", ID: "test-shot"},
		Name: "Test Shot",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 40}},
			AttackBonus: 4,
			Damage:      []damage.Damage{{Dice: "1d6", Type: damage.Piercing, FlatBonus: 2}},
		},
	}
	in := &StrikeInput{
		AttackerID: heroID,
		TargetID:   wolfID,
		Definition: definition,
		// Disadvantage rolls two d20s; the damage pool follows in the same queue.
		Roller: &sequenceRoller{singles: []int{hitRoll}, pair: []int{17, 4, 3}},
	}

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 7),
		Participants: []Participant{{Character: actionHero()}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine:      NewStrike(in),
		Capabilities: custodyCapabilities(),
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.NotNil(t, outcome.Calculation)
	keep := outcome.Calculation.Components[0].Dice.Keep
	require.NotNil(t, keep)
	require.Len(t, keep.Imposed, 1, "beyond long range")
	want := definition.Ref
	in.Definition.Ref.ID = "caller-tampered"
	require.Equal(t, want, *keep.Imposed[0].Ref,
		"the long-range modifier source is an owned clone, not the caller's ref")
}
