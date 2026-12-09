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

// A status that is only a name and an end (rpg-project#1653) is read back in
// words, and a guard reads it as holding it. "drunk" is OUR placeholder, not
// the operator's content.
func TestANameOnlyStatusIsReadBackAndAGuardReadsIt(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), patrolRow,
		patrolRow+"        - { when: [{ status: drunk }], hold: {} }\n", 1)
	source = strings.Replace(source, "room:\n  version: 3",
		"statuses:\n  drunk:\n    name: Drunk (placeholder)\n    maintenance: [ { ends_on: rest } ]\nroom:\n  version: 3", 1)
	require.Contains(t, source, "name: Drunk (placeholder)", "precondition: the status is in the site")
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
	require.Contains(t, declared[0], "`drunk`, named “Drunk (placeholder)”")
	require.Len(t, guard, 1, "the guard that reads it is said: %v", guard)
	require.Contains(t, guard[0], "holds the status `drunk`")
}
