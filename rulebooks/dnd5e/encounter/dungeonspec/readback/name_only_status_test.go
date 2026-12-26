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

// A status a guard reads is named by the site (rpg-project#1653,
// rpg-project#1932): read back once, by its id, as the world's, and the guard
// reads it as holding it. "drunk" is OUR placeholder, not the operator's
// content.
func TestANameOnlyStatusIsReadBackAndAGuardReadsIt(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), patrolRow,
		patrolRow+"        - { when: [{ status: drunk }], hold: {} }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var declared, guard []string
	for _, st := range rb.Statements() {
		switch {
		case st.Kind == readback.KindStatus:
			declared = append(declared, st.Sentence)
		case st.Kind == readback.KindRoutineRow && strings.Contains(st.Sentence, "the status"):
			guard = append(guard, st.Sentence)
		}
	}
	require.Len(t, declared, 1, "the status is said once")
	require.Contains(t, declared[0], "The status `drunk` is named by this site at")
	require.Contains(t, declared[0], "the world's list holds its words")
	require.Len(t, guard, 1, "the guard that reads it is said: %v", guard)
	require.Contains(t, guard[0], "holds the status `drunk`")
}
