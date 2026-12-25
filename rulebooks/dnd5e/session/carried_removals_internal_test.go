// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// ONE PLACE DECIDES WHICH CARRIED REMOVALS ARE ENDINGS: a removal whose reason
// is the resolution's ConditionReplacedReason is a restart, for an ability's
// effect and for an imposed effect alike.

func address(source string) dnd5eEvents.ConditionAddress {
	return dnd5eEvents.ConditionAddress{MemberID: "goblin", ConditionRef: "dnd5e:conditions:disengaging", SourceID: source}
}

func TestAnAbilitysReplacedRemovalIsNotToldAsAnEnding(t *testing.T) {
	ended := removalsOf([]resolution.ActivationEffect{
		{Kind: resolution.EffectConditionRemoved, Name: "Elusive", Reason: "given_disengaging", Address: address("a")},
		{Kind: resolution.EffectConditionRemoved, Name: "Disengaging", Reason: resolution.ConditionReplacedReason, Address: address("b")},
	})

	require.Len(t, ended, 1, "the ending is told and the restart is not")
	require.Equal(t, encounter.ResultConditionRemoved, ended[0].Kind)
	require.Equal(t, "Elusive", ended[0].Name)
	require.Equal(t, "given_disengaging", ended[0].Reason)
}

func TestAnImposedReplacedRemovalIsNotToldAsAnEnding(t *testing.T) {
	ended := removalsImposed([]resolution.ImposedEffect{
		{Kind: resolution.ImposedConditionRemoved, Name: "Warded", Reason: "given_blade_ward", Address: address("a")},
		{Kind: resolution.ImposedConditionRemoved, Name: "Blade Ward", Reason: resolution.ConditionReplacedReason, Address: address("b")},
	})

	require.Len(t, ended, 1, "the ending is told and the restart is not")
	require.Equal(t, "Warded", ended[0].Name)
	require.Equal(t, "given_blade_ward", ended[0].Reason)
}

// WHO GAVE A CONDITION AND WHAT WITH travel beside its address, as the rules
// report them, on every condition result the session converts: an ability's
// applied and removed effects, an imposed removal, and an imposed
// application. An application the rules report with no Given (an ignored
// repeat) is told with none.
func TestTheGiverAndGivenTravelBesideTheAddress(t *testing.T) {
	results := activationResults([]resolution.ActivationEffect{
		{Kind: resolution.EffectConditionApplied, Name: "Elusive", Address: address("a"), GiverID: "cook", Given: `{"giver":"cook"}`},
		{Kind: resolution.EffectConditionRemoved, Name: "Elusive", Reason: "rested", Address: address("a"), GiverID: "cook", Given: `{"giver":"cook"}`},
	})
	require.Len(t, results, 2)
	for _, result := range results {
		require.Equal(t, "cook", result.Giver, result.Kind)
		require.Equal(t, `{"giver":"cook"}`, result.Given, result.Kind)
	}

	ended := removalsImposed([]resolution.ImposedEffect{
		{Kind: resolution.ImposedConditionRemoved, Name: "Warded", Reason: "damaged", Address: address("a"), GiverID: "cook", Given: `{"giver":"cook"}`},
		{Kind: resolution.ImposedConditionRemoved, Name: "Warded", Reason: "damaged", Address: address("a"), GiverID: "maid", Given: `{"giver":"maid"}`},
	})
	require.Len(t, ended, 2)
	require.Equal(t, []string{"cook", "maid"}, []string{ended[0].Giver, ended[1].Giver})
	require.NotEqual(t, ended[0].Given, ended[1].Given, "two copies' endings are told apart")

	applied, err := imposedResult(resolution.ImposedEffect{
		Kind: resolution.ImposedCondition, RecipientID: "goblin", Ref: refs.Conditions.Disengaging(), Address: address("a"), GiverID: "cook",
	}, SpellRef{})
	require.NoError(t, err)
	require.Equal(t, "cook", applied.Giver)
	require.Empty(t, applied.Given, "an ignored repeat's Given is not invented")
}

// immunityRecord is a stored immunity to kind on the armor, as its stat
// block gives it (no source).
func immunityRecord(t *testing.T, kind damage.Type) json.RawMessage {
	raw, err := json.Marshal(conditions.ImmunityData{Ref: refs.MonsterTraits.Immunity(), OwnerID: "armor", DamageType: kind})
	require.NoError(t, err)
	return raw
}

// AN ADDRESS HELD TWICE ON THE CONDITION PATH IS TOLD APART: each row at a
// repeated address carries its record as its Given, so the frame sees two
// rows, not one row twice (the animated armor's poison and psychic
// immunity); an address held once carries no Given.
func TestAConditionAddressHeldTwiceIsToldApartBySighting(t *testing.T) {
	once := seenConditions("armor", []json.RawMessage{immunityRecord(t, damage.Poison)})
	require.NotNil(t, once)
	require.Len(t, once.Conditions, 1)
	require.Empty(t, once.Conditions[0].Given, "an address held once carries none")

	twice := seenConditions("armor", []json.RawMessage{immunityRecord(t, damage.Poison), immunityRecord(t, damage.Psychic)})
	require.NotNil(t, twice)
	require.Len(t, twice.Conditions, 2)
	require.Equal(t, twice.Conditions[0].ConditionKey, twice.Conditions[1].ConditionKey, "precondition: one address")
	require.NotEmpty(t, twice.Conditions[0].Given)
	require.NotEqual(t, twice.Conditions[0].Given, twice.Conditions[1].Given, "each row is told apart")
}
