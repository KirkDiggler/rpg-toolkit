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

// play_test.go: the site check says a table row that names a way of playing
// (rpg-project#1560), under the `table` key beside the policy's `time` table.
func TestAPlayRowIsSaid(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := string(raw)
	require.Equal(t, 1, strings.Count(source, patrolRow), "the fixture still carries gate-patrol's one row")
	source = strings.Replace(source, patrolRow, patrolRow+"      table:\n        - { weight: 3, play: careful }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var row readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindRoutineRow && strings.Contains(st.Sentence, "plays the way") {
			row = st
		}
	}
	require.NotEmpty(t, row.Sentence, "the row is said")
	require.Contains(t, row.Sentence, "plays the way “careful” when a table asks how it plays")

	for _, un := range rb.NotYetSaid {
		require.NotContains(t, un.Path, "play", "%+v", un)
	}
}
