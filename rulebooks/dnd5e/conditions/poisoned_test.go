// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// The rulebook's Poisoned is registered (rpg-project#1693): it has a display,
// it is a readable condition by its id, and the registry holds it once.
func TestPoisonedIsRegisteredAndReadableByItsId(t *testing.T) {
	display, ok := DisplayFor(*refs.Conditions.Poisoned())
	require.True(t, ok, "positive first: the ref is registered")
	require.Equal(t, Display{Name: "Poisoned", Detail: "Disadvantage on attack rolls and ability checks."}, display)

	var found []StatusName
	for _, name := range StatusNames() {
		if name.ID == "poisoned" {
			found = append(found, name)
		}
	}
	require.Equal(t, []StatusName{{ID: "poisoned", Name: "Poisoned"}}, found)
	require.Contains(t, RegisteredRefs(), refs.Conditions.Poisoned().String())
}
