// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

var ruleNames = dungeonspec.ConditionNames{"blessed": "Blessed", "prone": "Prone"}

// A guard reading a rulebook condition is said with the condition's name, and
// the id beside it (rpg-project#1654); a site's own status is said as it was
// (`drunk`, pinned in TestAStatusGuardIsSaidInWords).
func TestAGuardReadingAConditionIsSaidByItsName(t *testing.T) {
	held := leafGuard("status:blessed", machine.OpEq, true)
	// positive first: the site's own status, with the names given, is said as today.
	own, _ := (&builder{conditions: ruleNames}).guardWords(leafGuard("status:drunk", machine.OpEq, true), "X (x)", "time")
	require.Equal(t, "X (x) has the status `drunk`", own)

	said, conns := (&builder{conditions: ruleNames}).guardWords(held, "X (x)", "time")
	require.Equal(t, "X (x) has the status “Blessed” (`blessed`)", said)
	require.Equal(t, []Connection{{Kind: ConnCondition, ID: "status:blessed", Role: "asks", Is: "true", At: "when"}}, conns)

	notHeld, _ := (&builder{conditions: ruleNames}).guardWords(&machine.Guard{Not: held}, "X (x)", "time")
	require.Equal(t, "NOT (X (x) has the status “Blessed” (`blessed`))", notHeld)
}

func TestARowReadingAConditionIsSaidByItsName(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	source := strings.Replace(string(raw), patrolRow, patrolRow+"        - { when: [{ status: prone }], hold: {} }\n", 1)
	require.Contains(t, source, "status: prone")
	rb, err := OfWith(&OfInput{Raw: []byte(source), Conditions: ruleNames})
	require.NoError(t, err)
	var said []string
	for _, st := range rb.Statements() {
		if st.Kind == KindRoutineRow && strings.Contains(st.Sentence, "the status") {
			said = append(said, st.Sentence)
		}
	}
	require.Len(t, said, 1, "the row is said: %v", said)
	require.Contains(t, said[0], "holds the status “Prone” (`prone`)")
}
