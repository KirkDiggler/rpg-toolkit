// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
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
