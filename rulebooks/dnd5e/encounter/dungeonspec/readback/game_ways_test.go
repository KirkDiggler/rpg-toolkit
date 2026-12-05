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

// game_ways_test.go: a game's authored ways are said in words (rpg-project#1562),
// beside the `plays the way …` a guard's row already says.
func TestAGamesWaysAreSaid(t *testing.T) {
	raw, err := os.ReadFile("../testdata/table-games/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := string(raw)

	plain, err := readback.Of([]byte(source))
	require.NoError(t, err, "the control: the site reads back")
	for _, st := range plain.Statements() {
		if st.Kind == readback.KindGameWay {
			require.Equal(t, readback.RoleIsBuiltInWay, st.Connects[0].Role, "a site that defines no ways says only the built-in ones")
		}
	}

	const slots = "    slots: [Wish, Wager, Leap, Favor, Fortune]\n"
	require.Equal(t, 1, strings.Count(source, slots))
	source = strings.Replace(source, slots, slots+"    ways:\n      threes: { keepFaces: [3, 1] }\n      sloppy: { keep: reckless }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var said []readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindGameWay && st.Connects[0].Role == readback.RoleIsWay {
			said = append(said, st)
		}
	}
	require.Len(t, said, 2)
	require.Equal(t, "games.ladys-favor.ways.sloppy", said[0].Path, "sorted by name")
	require.Equal(t, "Lady's Favor has a way of playing named `sloppy`: it keeps the way `reckless` does", said[0].Sentence)
	require.Equal(t, "Lady's Favor has a way of playing named `threes`: it keeps every die showing 3 or 1, and tops up with the best die only when the game requires more kept", said[1].Sentence)
	require.Equal(t, readback.Subject{Kind: "game", ID: "ladys-favor"}, said[1].About)
}
