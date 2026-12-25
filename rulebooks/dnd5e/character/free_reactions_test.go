// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

func plainFighter(id string) *Data {
	return &Data{
		ID: id, PlayerID: "p", Name: "Plain", Level: 1, ClassID: "fighter", RaceID: "human",
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 12, MaxHitPoints: 12, ProficiencyBonus: 2,
	}
}

// inFight is the same sheet with a turn's worth of economy on it, which is what
// a character has once they have acted in a fight.
func inFight(data *Data) *Data {
	data.ActionEconomy = &ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1,
		ReactionsRemaining: 1, MovementRemaining: 30,
	}

	return data
}

func carries(conds []dnd5eEvents.ConditionBehavior, ref string) bool {
	for _, c := range conds {
		if got := c.Ref(); got != nil && got.String() == ref {
			return true
		}
	}

	return false
}

// withFreeReactions writes the free reactions into a hand-built sheet's stored
// conditions, the way a finalized sheet and a minted monster carry them.
func withFreeReactions(t *testing.T, data *Data) *Data {
	t.Helper()
	for _, reaction := range conditions.FreeReactions(data.ID) {
		blob, err := reaction.ToJSON()
		require.NoError(t, err)
		data.Conditions = append(data.Conditions, blob)
	}
	return data
}

// Attach applies what the sheet stores and adds nothing: a sheet whose stored
// conditions name the opportunity attack holds it and fires it, and a sheet
// whose stored conditions do not name it holds none and fires none.
func TestAttachAppliesTheStoredReactionAndAddsNone(t *testing.T) {
	ctx := context.Background()

	stored, err := Load(ctx, inFight(withFreeReactions(t, plainFighter("fighter-1"))))
	require.NoError(t, err)
	storedBus := events.NewEventBus()
	require.NoError(t, Attach(ctx, stored, storedBus))
	require.Equal(t, []string{refs.Conditions.OpportunityAttack().String()}, heldRefs(stored.GetConditions()))
	require.False(t, stored.IsDirty(), "attaching a stored reaction is not a change worth saving")

	bare, err := Load(ctx, inFight(plainFighter("fighter-2")))
	require.NoError(t, err)
	bareBus := events.NewEventBus()
	require.NoError(t, Attach(ctx, bare, bareBus))
	require.Empty(t, heldRefs(bare.GetConditions()), "Attach adds no reaction the record does not name")
	require.Empty(t, mustToData(t, bare).Conditions)
}

// A record that lists the opportunity attack once still lists it once after a
// reload and a second attach, on the sheet and on the bus.
func TestAReloadedSheetHoldsTheStoredReactionOnce(t *testing.T) {
	ctx := context.Background()
	first, err := Load(ctx, inFight(withFreeReactions(t, plainFighter("fighter-1"))))
	require.NoError(t, err)
	require.NoError(t, Attach(ctx, first, events.NewEventBus()))

	reloaded, err := Load(ctx, mustToData(t, first))
	require.NoError(t, err)
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, reloaded, bus))

	require.Equal(t, []string{refs.Conditions.OpportunityAttack().String()}, heldRefs(reloaded.GetConditions()))
}

// heldRefs lists the refs of the given conditions, in order.
func heldRefs(held []dnd5eEvents.ConditionBehavior) []string {
	out := make([]string, 0, len(held))
	for _, condition := range held {
		out = append(out, condition.Ref().String())
	}
	return out
}

// authored is what a test put on the sheet: its conditions without the free
// reactions ([conditions.FreeReactions]) every attached sheet records.
func authored(c *Character) []dnd5eEvents.ConditionBehavior {
	carried := map[string]bool{}
	for _, reaction := range conditions.FreeReactions(c.GetID()) {
		carried[reaction.Ref().String()] = true
	}
	var out []dnd5eEvents.ConditionBehavior
	for _, condition := range c.GetConditions() {
		if !carried[condition.Ref().String()] {
			out = append(out, condition)
		}
	}
	return out
}

// A character who somehow already persisted one — a sheet written by an older
// build, or a monster-shaped fixture — is not given a duplicate.
func TestAnAlreadyCarriedReactionIsNotDuplicated(t *testing.T) {
	ctx := context.Background()
	data := plainFighter("fighter-1")
	blob, err := conditions.NewOpportunityAttackCondition("fighter-1").ToJSON()
	require.NoError(t, err)
	data.Conditions = append(data.Conditions, blob)

	sheet, err := Load(ctx, data)
	require.NoError(t, err)
	require.NoError(t, Attach(ctx, sheet, events.NewEventBus()))

	count := 0
	for _, c := range sheet.GetConditions() {
		if c.Ref() != nil && c.Ref().String() == refs.Conditions.OpportunityAttack().String() {
			count++
		}
	}
	require.Equal(t, 1, count, "the persisted one is kept and no second is carried on top")
	require.True(t, carries(sheet.GetConditions(), refs.Conditions.OpportunityAttack().String()))
}

// heldSources is the source of each condition c authored, in held order.
func heldSources(c *Character) []string {
	var out []string
	for _, condition := range authored(c) {
		out = append(out, conditions.ConditionAddressOf(c.GetID(), condition).SourceID)
	}
	return out
}
