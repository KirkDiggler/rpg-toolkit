// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// optionKey is what an option's key is: a lower-case id, never prose.
var optionKey = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// TestNoFeatureBothDescribesAndHasOptions holds every loadable feature to one
// way of being described: one description, or options, never both.
func TestNoFeatureBothDescribesAndHasOptions(t *testing.T) {
	for _, ref := range loadableFeatureRefs(t) {
		out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "owner"})
		require.NoError(t, err)
		_, described := out.Feature.(Described)
		_, hasOptions := out.Feature.(DescribesOptions)
		require.False(t, described && hasOptions, "%s is described both ways", ref.ID)
	}
}

// TestEveryOptionIsAValidDescriptionWithAnIDKey holds every feature with
// options to options that are each a whole description, keyed by a stable id,
// with no key twice.
func TestEveryOptionIsAValidDescriptionWithAnIDKey(t *testing.T) {
	seen := 0
	for _, ref := range loadableFeatureRefs(t) {
		out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "owner"})
		require.NoError(t, err)
		describes, ok := out.Feature.(DescribesOptions)
		if !ok {
			continue
		}
		seen++
		options, err := describes.Options(walker{speed: 30})
		require.NoError(t, err, ref.ID)
		require.NotEmpty(t, options, ref.ID)
		keys := map[string]bool{}
		for _, option := range options {
			require.Regexp(t, optionKey, option.Key, ref.ID)
			require.False(t, keys[option.Key], "%s names option %q twice", ref.ID, option.Key)
			keys[option.Key] = true
			require.NotEmpty(t, option.Name, ref.ID)
			require.NotNil(t, option.Definition, ref.ID)
			require.NoError(t, option.Definition.Validate(), ref.ID)
			require.Equal(t, *ref, option.Definition.Ref, "%s's option is under its own ref", ref.ID)
			require.Equal(t, option.Name, option.Definition.Name, ref.ID)
		}
		require.True(t, NeedsATurn(*ref), "%s's options are turn actions", ref.ID)
	}
	require.NotZero(t, seen, "Step of the Wind describes options")
}

// TestEveryTestTheRulebookHandsOutIsHidesCheck holds every option, every
// described feature's or combat ability's definition and every status a
// feature or a combat ability gives: a test on any of them is Hide's check,
// the one definition (combatabilities.HideCheck), on exactly the Hide
// action (its giving and its description, rpg-project#2033) and Cunning
// Action's hide option (rpg-project#2027).
//
// Resolution runs a description's test since its v0.117.11 (rpg-project#2025),
// and refuses, before the charge, an arm, a passive skill or an Of word its
// runner does not read. This module cannot ask resolution what it reads (it
// would import the module that imports it), so this test pins what is handed
// out to the one check resolution was built for: against the passive
// Perception of the watchers. A second test (Medicine against DC 10, a save)
// fails here until it is added to the pin, with resolution's reads in front
// of whoever adds it. That resolution reads every test the rulebook hands
// out is resolution's own sweep to say; the named abilities, whose
// descriptions are built in Go and take no test, are outside this one.
func TestEveryTestTheRulebookHandsOutIsHidesCheck(t *testing.T) {
	var carriers []string
	tested := func(where string, effect *actions.EffectProfile) {
		t.Helper()
		if effect == nil || !slices.Contains(effect.Parts(), actions.EffectPartTest) {
			return
		}
		carriers = append(carriers, where)
		require.NotNil(t, effect.Test.Check, "%s waits on a test with no check arm", where)
		require.NoError(t, effect.Validate(), where)
		require.Equal(t, combatabilities.HideCheck(), *effect.Test.Check,
			"%s waits on a check that is not Hide's: resolution reads the passive Perception of the watchers, "+
				"and a new check is pinned here only once resolution reads it", where)
	}
	owner := sweepOwner{StubEntity: newStubEntityWithRage("owner", 3), speed: 30}
	for _, class := range []classes.Class{classes.Barbarian, classes.Bard, classes.Cleric, classes.Druid,
		classes.Fighter, classes.Monk, classes.Paladin, classes.Ranger, classes.Rogue, classes.Sorcerer,
		classes.Warlock, classes.Wizard} {
		owner.levels[class] = 3
	}
	seen := 0
	for _, ref := range loadableFeatureRefs(t) {
		out, err := CreateFromRef(&CreateFromRefInput{Ref: ref.String(), Config: json.RawMessage(`{}`), CharacterID: "owner"})
		require.NoError(t, err)
		if describes, ok := out.Feature.(DescribesOptions); ok {
			options, err := describes.Options(owner)
			require.NoError(t, err, ref.ID)
			for _, option := range options {
				tested(ref.ID+" option "+option.Key, option.Definition.Effect)
				seen++
			}
		}
		if described, ok := out.Feature.(Described); ok {
			definition, err := described.Definition(owner)
			require.NoError(t, err, "%s is described for an owner of every class at level 3", ref.ID)
			tested(ref.ID, definition.Effect)
			seen++
		}
		if gives, ok := out.Feature.(actions.GivesStatus); ok {
			given := gives.StatusGiven()
			tested(ref.ID+"'s status given", &given)
			seen++
		}
	}
	for _, ability := range loadableCombatAbilities(t) {
		if gives, ok := ability.(actions.GivesStatus); ok {
			given := gives.StatusGiven()
			tested(ability.Ref().ID+"'s status given", &given)
			seen++
		}
		if described, ok := ability.(actions.Described); ok {
			definition, err := described.Definition(owner)
			require.NoError(t, err, ability.Ref().ID)
			tested(ability.Ref().ID, definition.Effect)
			seen++
		}
	}
	require.NotZero(t, seen, "the sweep reached descriptions")
	require.ElementsMatch(t, []string{
		refs.Features.CunningAction().ID + " option hide",
		refs.CombatAbilities.Hide().ID + "'s status given",
		refs.CombatAbilities.Hide().ID,
	}, carriers, "the descriptions that wait on a test are exactly Hide's")
}

// loadableCombatAbilities is every combat ability the namespace names that
// the loader builds, by reflection over refs.CombatAbilities, so a new one
// is swept the day its loader case is written (Ready is named and not built).
func loadableCombatAbilities(t *testing.T) []combatabilities.CombatAbility {
	t.Helper()
	var loaded []combatabilities.CombatAbility
	namespace := reflect.ValueOf(refs.CombatAbilities)
	for i := 0; i < namespace.NumMethod(); i++ {
		ref, ok := namespace.Method(i).Call(nil)[0].Interface().(*core.Ref)
		if !ok || ref == nil {
			continue
		}
		raw, err := json.Marshal(map[string]any{"ref": ref, "id": "a"})
		require.NoError(t, err)
		if ability, err := combatabilities.LoadJSON(raw); err == nil {
			loaded = append(loaded, ability)
		}
	}
	require.NotEmpty(t, loaded)
	return loaded
}

// sweepOwner is a stub owner that also answers its speed, for the options
// that read it.
type sweepOwner struct {
	*StubEntity
	speed int
}

func (o sweepOwner) GetSpeed() int { return o.speed }

// walker is an owner with a speed and nothing else, for the options that
// read it.
type walker struct{ speed int }

func (walker) GetID() string            { return "walker" }
func (walker) GetType() core.EntityType { return "character" }
func (w walker) GetSpeed() int          { return w.speed }

// optionKeyed is the option under key, failing the test without it.
func optionKeyed(t *testing.T, options []Option, key string) Option {
	t.Helper()
	for _, option := range options {
		if option.Key == key {
			return option
		}
	}
	require.Failf(t, "no option", "no option %q in %+v", key, options)
	return Option{}
}
