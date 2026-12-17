// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func TestReadbackSaysTheStatBlockIsArmedWithWeapons(t *testing.T) {
	raw, err := os.ReadFile(hailPath)
	require.NoError(t, err)
	source := strings.Replace(string(raw), "\nroom:\n", `
templates:
  sentry:
    base: dnd5e:monsters:human
    weapons: [dnd5e:weapons:spear, dnd5e:weapons:club]
room:
`, 1)
	require.NotEqual(t, string(raw), source)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)
	require.Contains(t, rb.Text(), "is armed with dnd5e:weapons:spear, dnd5e:weapons:club")
}
