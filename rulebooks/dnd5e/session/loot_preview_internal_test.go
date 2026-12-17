// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func TestLootPreviewRowsCoalesceGrantsOfTheSameID(t *testing.T) {
	const arrows = "dnd5e:equipment:arrows-20"
	// A loadable member cannot repeat IDs. Check the projection's contract
	// directly with provider-shaped grants, including an omitted count.
	rows := lootPreviewItems([]encounter.ItemGrant{
		{ID: arrows, Name: "Arrows"},
		{ID: arrows, Name: "Arrows", Count: 2},
	}, nil)
	require.Equal(t, []LootPreviewItem{{ID: arrows, Name: "Arrows", Count: 3}}, rows)
}
