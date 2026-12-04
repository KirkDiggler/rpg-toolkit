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

// number_word_test.go: the authored `number:` word reaches the read-back
// (rpg-project#1569): "the asker's `pot` is at least 200".
func TestAnAuthoredNumberWordIsReadBack(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := string(raw)
	require.Equal(t, 1, strings.Count(source, patrolRow), "the fixture still carries gate-patrol's one row")
	source = strings.Replace(source, patrolRow,
		patrolRow+"        - { when: [{ number: { name: pot, at_least: 200 } }], hold: {} }\n"+
			"        - { when: { not: { number: { name: pot, at_least: 10, at_most: 50 } } }, hold: {} }\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var said []string
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindRoutineRow && strings.Contains(st.Sentence, "the asker's") {
			said = append(said, st.Sentence)
		}
	}
	require.Len(t, said, 2, "both authored rows are said: %v", said)
	require.Contains(t, said[0], "the asker's `pot` is at least 200")
	require.Contains(t, said[1], "NOT (the asker's `pot` is at least 10 and at most 50)")
	for _, un := range rb.NotYetSaid {
		require.NotContains(t, un.Path, "number", "%+v", un)
	}
}
