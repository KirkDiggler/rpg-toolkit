// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func TestALineWithNoIdAddsNoConnection(t *testing.T) {
	require.Equal(t, []Connection{{Kind: ConnOption, ID: "pour", Role: RoleOf}}, lineOfConnections(encounter.Option{ID: "pour"}),
		"positive first: a line with an id names it")
	require.Empty(t, lineOfConnections(encounter.Option{}))
}
