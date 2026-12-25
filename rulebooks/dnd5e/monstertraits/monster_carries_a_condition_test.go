// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monstertraits

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// carriedOA is the blob a seated opportunity attack leaves on a monster's
// sheet, written by the condition itself rather than by hand so the test cannot
// drift from the shape ToData actually produces.
func carriedOA(t *testing.T, id string) json.RawMessage {
	t.Helper()
	raw, err := conditions.NewOpportunityAttackCondition(id).ToJSON()
	require.NoError(t, err)

	return raw
}

// A monster's sheet has always been documented as carrying "runtime state:
// poisoned, hidden, etc.", and this loader knew four TRAITS and errored on
// everything else — so a monster that ever persisted an ordinary condition
// could not be loaded again.
//
// Nothing had put one there, which is why the gap was invisible. Seating the
// universal opportunity attack puts one there, and without this the first
// interaction writes an OA blob onto a wolf and the second refuses to load it,
// breaking every monster in the game.
func TestAMonsterCanCarryAnOrdinaryCondition(t *testing.T) {
	data := &monster.Data{
		ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
		Conditions: []json.RawMessage{carriedOA(t, "wolf-1")},
	}

	m, err := monster.Load(context.Background(), data)
	require.NoError(t, err, "a sheet carrying a condition must load")

	bus := events.NewEventBus()
	require.NoError(t, AttachMonster(context.Background(), m, bus, dice.NewRoller()),
		"and must attach without the trait loader refusing its ref")

	require.NotEmpty(t, m.GetConditions(), "the condition is on the sheet, not merely loadable")
	for _, condition := range m.GetConditions() {
		require.Equal(t, refs.Conditions.OpportunityAttack().String(), condition.Ref().String())
	}
}

// The substitution this package now depends on: a loaded entry names itself
// with the SAME ref its persisted blob routes on.
//
// Attribution used to be taken by peeking the ref back out of the JSON, and is
// now taken from ConditionBehavior.Ref (rpg-toolkit#971). Those are only
// interchangeable if every routed entry agrees with its own blob — a trait whose
// Ref returned something else would silently file its subscriptions under the
// wrong effect, which no behavioural test would notice because the subscriptions
// still work.
func TestEveryLoadedEntryNamesItselfWithItsPersistedRef(t *testing.T) {
	built := []dnd5eEvents.ConditionBehavior{
		conditions.Immunity("wolf-1", damage.Fire),
		conditions.Vulnerability("wolf-1", damage.Cold),
		conditions.PackTactics("wolf-1"),
		conditions.UndeadFortitude("wolf-1", 3, dice.NewRoller()),
		conditions.NewOpportunityAttackCondition("wolf-1"),
	}
	for _, entry := range built {
		require.Contains(t, conditions.RegisteredRefs(), entry.Ref().String(),
			"every trait is a registered condition, so the one loader routes it")
	}

	for _, entry := range built {
		blob, err := entry.ToJSON()
		require.NoError(t, err)

		var peek struct {
			Ref core.Ref `json:"ref"`
		}
		require.NoError(t, json.Unmarshal(blob, &peek))

		loaded, err := conditions.LoadJSON(blob)
		require.NoError(t, err, "%s must round-trip through the loader", peek.Ref)

		require.NotNil(t, loaded.Ref(), "%s: Ref must never return nil", peek.Ref)
		require.Equal(t, peek.Ref.String(), loaded.Ref().String(),
			"%s names itself differently than its blob routes on — attribution would be filed wrong",
			peek.Ref)
	}
}

// A monster carries the REACTOR on its sheet when its record stores one, and
// nothing else.
//
// The blob used to carry the meter too, back when the condition's own
// UsedThisTurn was the only thing metering a monster. Since 2026-09-11 the
// meter is monster.Data.ReactionSpent, kept by the monster's keeper, and what
// is stored is the condition that does the swinging.
func TestAnAttachedMonsterHoldsTheFreeReactionItsRecordStores(t *testing.T) {
	ctx := context.Background()
	data := &monster.Data{
		ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13,
		Conditions: []json.RawMessage{carriedOA(t, "wolf-1")},
	}

	m, err := monster.Load(ctx, data)
	require.NoError(t, err)
	require.NoError(t, AttachMonster(ctx, m, events.NewEventBus(), dice.NewRoller()))

	opportunity := 0
	for _, condition := range m.GetConditions() {
		if condition.Ref().String() == refs.Conditions.OpportunityAttack().String() {
			opportunity++
		}
	}
	require.Equal(t, 1, opportunity, "the stored reaction is held once, with no second copy carried on top")
	require.Equal(t, data.Conditions, m.ToData().Conditions, "and written back exactly as stored")
	require.NotContains(t, string(m.ToData().Conditions[0]), "used_this_turn",
		"it carries no meter of its own any more")
	require.Equal(t, 1, m.ToData().SlotsLeft(coreCombat.ActionReaction), "the meter it does have starts full")
	require.False(t, m.IsDirty(), "attaching a stored reactor is not a change worth saving")
}

// A monster whose record does not store the reaction gains none at attach: the
// mint writes it, the attach applies what is stored.
func TestAnAttachedMonsterGainsNoReactionItsRecordLacks(t *testing.T) {
	ctx := context.Background()
	data := &monster.Data{ID: "wolf-1", Name: "Wolf", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 13}

	m, err := monster.Load(ctx, data)
	require.NoError(t, err)
	require.NoError(t, AttachMonster(ctx, m, events.NewEventBus(), dice.NewRoller()))

	for _, condition := range m.GetConditions() {
		require.NotEqual(t, refs.Conditions.OpportunityAttack().String(), condition.Ref().String())
	}
	require.Empty(t, m.ToData().Conditions)
	require.False(t, m.IsDirty())
}
