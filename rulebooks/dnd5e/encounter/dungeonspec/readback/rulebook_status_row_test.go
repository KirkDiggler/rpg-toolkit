// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// A row reading a rulebook status is said by its name (rpg-project#1654).
func TestARowReadingARulebookStatusIsSaidByItsName(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), patrolRow, patrolRow+"        - { when: [{ status: prone }], hold: {} }\n", 1)
	require.Contains(t, source, "status: prone")
	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(source), RulebookStatuses: dungeonspec.RulebookStatusNames{"blessed": "Blessed", "prone": "Prone"}})
	require.NoError(t, err)
	var said []string
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindRoutineRow && strings.Contains(st.Sentence, "the status") {
			said = append(said, st.Sentence)
		}
	}
	require.Len(t, said, 1, "the row is said: %v", said)
	require.Contains(t, said[0], "holds the status “Prone” (`prone`)")
}
