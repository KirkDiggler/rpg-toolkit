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

// A way that turns is said in words after what it keeps and watches
// (rpg-project#1562).
func TestAWaysTurnIsSaid(t *testing.T) {
	raw, err := os.ReadFile("../testdata/table-games/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	const slots = "    slots: [Wish, Wager, Leap, Favor, Fortune]\n"
	source := strings.Replace(string(raw), slots, slots+"    cheats:\n      - { name: Palm, kind: turn }\n"+
		"    ways:\n      plain: { keep: careful }\n      sly: { keep: reckless, turn: worst }\n      both: { keep: careful, watch: always, turn: worst }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	said := map[string]string{}
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindGameWay {
			said[st.Path] = st.Sentence
		}
	}
	require.Equal(t, "Lady's Favor has a way of playing named `plain`: it keeps the way `careful` does", said["games.ladys-favor.ways.plain"], "no turn, no words about it")
	require.Equal(t, "Lady's Favor has a way of playing named `sly`: it keeps the way `reckless` does, and it turns its worst die", said["games.ladys-favor.ways.sly"])
	require.Equal(t, "Lady's Favor has a way of playing named `both`: it keeps the way `careful` does, and it watches every hand, and it turns its worst die", said["games.ladys-favor.ways.both"])
}
