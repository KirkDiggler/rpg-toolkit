// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

var unknownAbilityRef = core.Ref{Module: "test", Type: "features", ID: "nobody_knows_this"}

// Test 1: who needs a turn.
func TestWhoNeedsATurn(t *testing.T) {
	assert.True(t, features.NeedsATurn(*refs.Features.Rage()), "rage ends on its holder's turn end")
	assert.True(t, features.NeedsATurn(*refs.Features.ActionSurge()), "action surge gives one of a turn's slots")
	assert.False(t, features.NeedsATurn(*refs.Features.SecondWind()), "second wind heals anywhere")
	assert.False(t, features.NeedsATurn(unknownAbilityRef), "a ref no entry knows")
}

// Test 2: the words a player reads.
func TestOffATurnIsRefusedInThePlayersWords(t *testing.T) {
	for name, ref := range map[string]core.Ref{
		"rage":         *refs.Features.Rage(),
		"action surge": *refs.Features.ActionSurge(),
	} {
		err := features.RefuseOffATurn(ref)
		require.Error(t, err, name)
		assert.Equal(t, "only in a fight", err.Error(), name)
		assert.Equal(t, rpgerr.CodeTimingRestriction, rpgerr.GetCode(err), name)
	}
	assert.NoError(t, features.RefuseOffATurn(*refs.Features.SecondWind()))
	assert.NoError(t, features.RefuseOffATurn(unknownAbilityRef))
}
