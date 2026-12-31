// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Door: the monster catalog, every giving of mustGive (which asks no
// holder: rpg-project#2072). Each status a catalog monster is made holding
// is one its own stat block can answer (status.Holdable over its
// SheetFacts): a monster says no armored, has no levels, and a status
// reading either would refuse every read of its question.
func TestEveryCatalogMonsterCanHoldWhatItHolds(t *testing.T) {
	require.NotEmpty(t, byRef)
	for _, ref := range slices.Sorted(maps.Keys(byRef)) {
		t.Run(ref, func(t *testing.T) {
			m := byRef[ref]("m-1")
			held, err := status.RulebookGame().LoadHeld(m.Statuses())
			require.NoError(t, err)
			for _, st := range held {
				require.NoError(t, status.Holdable(st, m.SheetFacts()), "%s holds %s", ref, st.Name)
			}
		})
	}
}
