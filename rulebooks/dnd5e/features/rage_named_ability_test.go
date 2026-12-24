// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

func rageItemGiver(t *testing.T) dnd5eEvents.RollSource {
	t.Helper()
	ref, err := core.ParseString("example:items:rage_ring")
	require.NoError(t, err)
	return dnd5eEvents.RollSource{Ref: ref, Name: "Rage ring", Label: "Rage ring", SourceID: "ring-1"}
}

func describeRageFor(t *testing.T, params string, pools map[coreResources.ResourceKey]int) (*actions.Definition, error) {
	t.Helper()
	return DescribeFromRef(&DescribeFromRefInput{
		Ref: *refs.Features.Rage(), Parameters: json.RawMessage(params), Giver: rageItemGiver(t), Pools: pools,
	})
}

// Test 1: the word. Fails before the change (no entry); not a pin.
func TestRageIsFoundByAllFive(t *testing.T) {
	ref, ok := NamedAbility("rage")
	require.True(t, ok)
	assert.Equal(t, *refs.Features.Rage(), ref)
	assert.Equal(t, []string{"action surge", "rage", "second wind"}, NamedAbilities())
	assert.False(t, MustBeCounted(ref))

	var word AbilityWord
	for _, w := range AbilityWords(&AbilityWordsInput{}).Words {
		if w.Name == "rage" {
			word = w
		}
	}
	assert.Equal(t, "Rage", word.Label)
	assert.False(t, word.Counted)
	assert.Equal(t, []AbilityValue{{
		Word: "damage_bonus", Required: true, Min: 1, NoMax: true,
		Label: "adds {value} to the damage of each melee weapon hit made with strength",
	}}, word.Values)
}

// Test 2: described with a number. TestAnNPCRageGivesItsFixedBonus: an item
// or a stat block's rage gives raging its written bonus, which the rulebook
// game takes.
func TestAnNPCRageGivesItsFixedBonus(t *testing.T) {
	pools := map[coreResources.ResourceKey]int{"ring:charges": 1}
	d, err := describeRageFor(t, `{"damage_bonus": 2}`, pools)
	require.NoError(t, err)
	assert.Equal(t, *refs.Features.Rage(), d.Ref)
	assert.Equal(t, "Rage", d.Name)
	assert.Contains(t, d.Description, "add 2 to the damage of melee weapon hits made with Strength")
	assert.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, d.Cost.Slots)
	assert.Equal(t, pools, d.Cost.Pools)
	assert.Empty(t, d.Cost.GrantSlots)
	assert.Equal(t, actions.EffectSelf, d.Effect.To)
	assert.Nil(t, d.Effect.Condition)
	assert.Equal(t, &actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": 2}}, d.Effect.Status)
	require.NoError(t, d.Validate())

	given, err := giveFromDescription(t, d, nil)
	require.NoError(t, err, "the rulebook's raging takes the written bonus")
	assert.Equal(t, map[string]any{"damage_bonus": 2}, given.With)

	five, err := describeRageFor(t, `{"damage_bonus": 5}`, nil)
	require.NoError(t, err, "a stat block may write any bonus of at least 1")
	assert.Equal(t, map[string]any{"damage_bonus": 5}, five.Effect.Status.With)

	none, err := describeRageFor(t, `{"damage_bonus": 2}`, nil)
	require.NoError(t, err, "not counted: no pools is fine")
	assert.Empty(t, none.Cost.Pools)
	assert.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, none.Cost.Slots)
	require.NoError(t, none.Validate())
}

// Test 3: the by-level form is gone. The bonus is worked out where the level
// is known (Rage.Definition, from the rage table), so no giver may write
// "barbarian level" any more.
func TestRageRefusesTheByLevelForm(t *testing.T) {
	_, err := describeRageFor(t, `{"damage_bonus": "barbarian level"}`, nil)
	require.Error(t, err)
	assert.Equal(t, `rage damage_bonus is "barbarian level"; it is a whole number of at least 1`, err.Error())
}

// TestRageDamageBonusIsTheRageTable: 2 from 1st level, 3 from 9th, 4 from
// 16th.
func TestRageDamageBonusIsTheRageTable(t *testing.T) {
	for level, bonus := range map[int]int{1: 2, 2: 2, 8: 2, 9: 3, 10: 3, 15: 3, 16: 4, 17: 4, 20: 4} {
		assert.Equal(t, bonus, rageDamageBonus(level), "level %d", level)
	}
}

// Test 4: the check refuses.
func TestRageCheckRefuses(t *testing.T) {
	for name, raw := range map[string]json.RawMessage{
		"no parameters": nil,
		"empty object":  json.RawMessage(`{}`),
		"null":          json.RawMessage(`null`),
		"unknown":       json.RawMessage(`{"damage_bonus": 2, "level": 1}`),
		"zero":          json.RawMessage(`{"damage_bonus": 0}`),
		"negative":      json.RawMessage(`{"damage_bonus": -1}`),
		"fraction":      json.RawMessage(`{"damage_bonus": 2.5}`),
		"other string":  json.RawMessage(`{"damage_bonus": "fighter level"}`),
		"by level":      json.RawMessage(`{"damage_bonus": "barbarian level"}`),
		"object":        json.RawMessage(`{"damage_bonus": {"fixed": 2}}`),
		"null value":    json.RawMessage(`{"damage_bonus": null}`),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := describeRageFor(t, string(raw), nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "rage")
			assert.Contains(t, err.Error(), "damage_bonus")
			assert.Error(t, ValidateParameters(&ValidateParametersInput{Ref: *refs.Features.Rage(), Parameters: raw}))
		})
	}
}

// Test 5: the shared judgments.
func TestRageGiverAndPoolsAreJudgedAsForEveryEntry(t *testing.T) {
	_, err := DescribeFromRef(&DescribeFromRefInput{
		Ref: *refs.Features.Rage(), Parameters: json.RawMessage(`{"damage_bonus":2}`),
		Giver: dnd5eEvents.RollSource{Label: "x", SourceID: "x"},
	})
	require.Error(t, err)
	assert.Equal(t, "rage giver requires a Ref", err.Error())

	_, err = describeRageFor(t, `{"damage_bonus":2}`, map[coreResources.ResourceKey]int{"ring:charges": 0})
	require.Error(t, err)
	assert.Equal(t, `rage pool "ring:charges" amount 0 must be at least 1`, err.Error())
}

// Test 6 (part): content writes a number, never a word.
func TestContentWritesANumberForRage(t *testing.T) {
	rage := *refs.Features.Rage()
	require.NoError(t, ValidateParameters(&ValidateParametersInput{Ref: rage, Parameters: json.RawMessage(`{"damage_bonus": 2}`)}))

	err := ValidateParameters(&ValidateParametersInput{Ref: rage, Parameters: json.RawMessage(`{"damage_bonus": "barbarian level"}`)})
	require.Error(t, err)
	assert.Equal(t, `rage damage_bonus is "barbarian level"; it is a whole number of at least 1`, err.Error())

	// Second Wind and Action Surge refuse with the sentences they always did.
	err = ValidateParameters(&ValidateParametersInput{
		Ref: *refs.Features.SecondWind(), Parameters: json.RawMessage(`{"level": 0}`)})
	require.Error(t, err)
	assert.Equal(t, "second wind level 0 must be at least 1", err.Error())
	err = ValidateParameters(&ValidateParametersInput{
		Ref: *refs.Features.ActionSurge(), Parameters: json.RawMessage(`{"level": 1}`)})
	require.Error(t, err)
	assert.Equal(t, "action surge takes no values", err.Error())
}

// Test 7a: the barbarian's own Rage, pinned to a literal: a bonus action and a
// charge (none at 20), giving raging with her level's bonus.
func TestBarbariansRageDefinitionIsWhatItWas(t *testing.T) {
	for level, bonus := range map[int]int{1: 2, 20: 4} {
		rage := newRageForTest("rage-feature")
		d, err := rage.Definition(newStubEntityWithRage("barbarian-1", level))
		require.NoError(t, err)

		want := &actions.Definition{
			Ref:         *refs.Features.Rage(),
			Name:        "Rage",
			Description: rage.Description(),
			Cost:        costOf(level),
			Effect: &actions.EffectProfile{
				To:     actions.EffectSelf,
				Status: &actions.StatusGiving{ID: "raging", With: map[string]any{"damage_bonus": bonus}},
			},
		}
		assert.Equal(t, want, d, "level %d", level)
	}
}

// Test 7b: and it equals what the entry gives for her level's number.
func TestBarbariansRageIsTheEntrysDescription(t *testing.T) {
	rage := newRageForTest("rage-feature")
	owner := newStubEntityWithRage("barbarian-1", 3)
	d, err := rage.Definition(owner)
	require.NoError(t, err)

	want, err := DescribeFromRef(&DescribeFromRefInput{
		Ref:        *refs.Features.Rage(),
		Parameters: json.RawMessage(`{"damage_bonus": 2}`),
		Giver: dnd5eEvents.RollSource{
			Ref: refs.Classes.Barbarian(), Name: "Barbarian", Label: "Barbarian", SourceID: owner.GetID(),
		},
		Pools: map[coreResources.ResourceKey]int{resources.RageCharges: 1},
	})
	require.NoError(t, err)
	want.Description = rage.Description()
	assert.Equal(t, want, d)
}

func costOf(level int) *dnd5eCombat.SpendProfile {
	cost := &dnd5eCombat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}}
	if level < 20 {
		cost.Pools = map[coreResources.ResourceKey]int{resources.RageCharges: 1}
	}
	return cost
}
