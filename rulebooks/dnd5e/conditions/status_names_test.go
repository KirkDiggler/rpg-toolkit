// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The rulebook's conditions are readable as statuses (ruling 37 on
// rpg-project#851, rpg-project#1654): the names are a read of the registry,
// not a second list.
func TestStatusNamesListsEveryRegisteredConditionButTheCarrier(t *testing.T) {
	names := StatusNames()
	byID := map[string]string{}
	for _, n := range names {
		byID[n.ID] = n.Name
	}
	// positive first
	require.Equal(t, "Blessed", byID["blessed"])
	require.Equal(t, "Prone", byID["prone"])
	// then the absence
	require.NotContains(t, byID, "linked-effects", "the carrier every site status lands as")
	require.Len(t, names, len(RegisteredRefs())-1)
	for i := 1; i < len(names); i++ {
		require.Less(t, names[i-1].ID, names[i].ID, "sorted by id")
	}
	for _, n := range names {
		require.NotEmpty(t, n.Name, n.ID)
	}
}
