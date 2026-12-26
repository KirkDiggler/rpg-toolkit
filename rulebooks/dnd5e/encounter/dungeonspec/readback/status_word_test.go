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

// status_word_test.go: the word an author writes, `status: <id>`, reaches the
// read-back and the studio's shorthand as "holds the status" (rpg-project#1561).
// The words were said already from mind/behavior's own condition; this is the
// proof that a COMPILED SITE carrying the authored word arrives at them.
func TestAnAuthoredStatusWordIsReadBackAsHoldingIt(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := string(raw)
	require.Equal(t, 1, strings.Count(source, patrolRow), "the fixture still carries gate-patrol's one row")
	source = strings.Replace(source, patrolRow,
		patrolRow+"        - { when: [{ status: drunk }], hold: {} }\n"+
			"        - { when: { not: { status: drunk } }, hold: {} }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var said []string
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindRoutineRow && strings.Contains(st.Sentence, "the status") {
			said = append(said, st.Sentence)
		}
	}
	require.Len(t, said, 2, "both authored rows are said: %v", said)
	require.Contains(t, said[0], "holds the status `drunk`")
	require.Contains(t, said[1], "NOT (")
	require.Contains(t, said[1], "holds the status `drunk`")

	for _, un := range rb.NotYetSaid {
		require.NotContains(t, un.Path, "status", "%+v", un)
	}
	var named []string
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindStatus {
			named = append(named, st.Sentence)
		}
	}
	require.Len(t, named, 1, "drunk is said once, as a status the site names: %v", named)
	require.Contains(t, named[0], "The status `drunk` is named by this site at ")
}
