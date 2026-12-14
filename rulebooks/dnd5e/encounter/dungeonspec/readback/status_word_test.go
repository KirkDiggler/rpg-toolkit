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
	source = strings.Replace(source, "room:\n  version: 3",
		"statuses:\n  drunk:\n    name: Drunk\n    changes:\n      - armor_class: -1\n"+
			"    maintenance: [ { ends_on: rest } ]\n    again: ignored\nroom:\n  version: 3", 1)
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
}

func TestTheSiteReadBackDoesNotSayWhoKeepsAStatus(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	const room = "room:\n  version: 3"
	const status = "statuses:\n  rested:\n    name: Rested\n    changes: [ { advantage: saves } ]\n" +
		"    maintenance: [ { ends_on: rest } ]\n    again: ignored\n"
	require.Equal(t, 1, strings.Count(string(raw), room))
	said := func(keptBy string) string {
		t.Helper()
		source := strings.Replace(string(raw), room, status+keptBy+room, 1)
		rb, err := readback.Of([]byte(source))
		require.NoError(t, err)
		var sentences []string
		for _, st := range rb.Statements() {
			if st.Kind == readback.KindStatus && st.Path == "statuses.rested" {
				sentences = append(sentences, st.Sentence)
			}
		}
		require.Len(t, sentences, 1)
		return sentences[0]
	}
	without := said("")
	with := said("    kept_by: giver\n")
	require.Equal(t, without, with, "a status's own rules wording is not part of site read-back")
	t.Log(with)
}
