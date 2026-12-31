// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FacetSpends is which banked capacity an attack spends (rpg-project#2060):
// every action-banked capacity, and NoCapacity for an attack that spends
// none. One fact then says "a flurry strike", "a Martial Arts bonus strike"
// or "Frenzy's bonus attack", so a status's when (Open Hand Technique on a
// flurry strike's hit) is data.
func TestFacetSpendsIsEveryActionBankedCapacityAndNone(t *testing.T) {
	values, closed := status.Values(status.FacetSpends)
	require.True(t, closed)

	want := []effects.Value{status.NoCapacity}
	for _, key := range capacity.Types() {
		if capacity.IsActionBanked(key) {
			want = append(want, effects.Value(key))
		}
	}
	require.ElementsMatch(t, want, values)
}

// A when may name a flurry strike; it may not name a capacity that is not
// spent on an attack.
func TestAWhenNamesTheCapacityAnAttackSpends(t *testing.T) {
	_, err := status.Decode("on_a_flurry_hit", []byte(
		`{"again": "ignore", "effects": [{"on": ["attack"], "when": [{"spends": ["flurry_strike"]}], "do": [{"kind": "bonus", "amount": 1}]}]}`))
	require.NoError(t, err)

	_, err = status.Decode("on_a_step", []byte(
		`{"again": "ignore", "effects": [{"on": ["attack"], "when": [{"spends": ["movement"]}], "do": [{"kind": "bonus", "amount": 1}]}]}`))
	require.ErrorContains(t, err, `"spends" cannot be "movement"`)
}
