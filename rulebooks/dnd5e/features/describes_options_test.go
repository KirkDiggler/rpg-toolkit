// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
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

// TestNoDescriptionTheRulebookHandsOutWaitsOnATestYet holds every option,
// every described feature's definition and every status a feature or a
// combat ability gives to effects with no test. Resolution's effect machine
// does not read an effect's test yet and would land the effect unchecked
// (rpg-project#2025): a description that waits on one may be handed out only
// once it does. rpg-project#2027, the first user, deletes this test after
// #2025's tag.
func TestNoDescriptionTheRulebookHandsOutWaitsOnATestYet(t *testing.T) {
	untested := func(where string, effect *actions.EffectProfile) {
		t.Helper()
		if effect == nil {
			return
		}
		require.NotContains(t, effect.Parts(), actions.EffectPartTest,
			"%s waits on a test, and resolution's effect machine does not read one until rpg-project#2025: "+
				"it would land unchecked. rpg-project#2027 deletes this assertion after #2025's tag", where)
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
				untested(ref.ID+" option "+option.Key, option.Definition.Effect)
				seen++
			}
		}
		if described, ok := out.Feature.(Described); ok {
			definition, err := described.Definition(owner)
			require.NoError(t, err, "%s is described for an owner of every class at level 3", ref.ID)
			untested(ref.ID, definition.Effect)
			seen++
		}
		if gives, ok := out.Feature.(actions.GivesStatus); ok {
			given := gives.StatusGiven()
			untested(ref.ID+"'s status given", &given)
			seen++
		}
	}
	for _, ability := range []any{
		combatabilities.NewAttack("a"), combatabilities.NewDash("a"), combatabilities.NewDisengage("a"),
		combatabilities.NewDodge("a"), combatabilities.NewHelp("a"), combatabilities.NewHide("a"),
	} {
		if gives, ok := ability.(actions.GivesStatus); ok {
			given := gives.StatusGiven()
			untested("a combat ability's status given", &given)
			seen++
		}
	}
	require.NotZero(t, seen, "the sweep reached descriptions")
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
