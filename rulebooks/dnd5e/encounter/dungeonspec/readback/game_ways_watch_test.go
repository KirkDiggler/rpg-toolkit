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

// A way that watches is said in words after what it keeps (rpg-project#1562).
func TestAWaysWatchIsSaid(t *testing.T) {
	raw, err := os.ReadFile("../testdata/table-games/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	const slots = "    slots: [Wish, Wager, Leap, Favor, Fortune]\n"
	source := strings.Replace(string(raw), slots, slots+
		"    ways:\n      plain: { keep: careful }\n      eyes: { keep: careful, watch: always }\n      sharp: { keep: reckless, watch: { potAtLeast: \"4 sp\" } }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	said := map[string]string{}
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindGameWay {
			said[st.Path] = st.Sentence
		}
	}
	require.Equal(t, "Lady's Favor has a way of playing named `plain`: it keeps the way `careful` does", said["games.ladys-favor.ways.plain"], "no watch, no words about it")
	require.Equal(t, "Lady's Favor has a way of playing named `eyes`: it keeps the way `careful` does, and it watches every hand", said["games.ladys-favor.ways.eyes"])
	require.Equal(t, "Lady's Favor has a way of playing named `sharp`: it keeps the way `reckless` does, and it watches when the pot is at least 4 sp", said["games.ladys-favor.ways.sharp"])
}
