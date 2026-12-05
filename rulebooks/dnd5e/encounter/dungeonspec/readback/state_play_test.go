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

// state_play_test.go: a state that names the list a game's ask is answered from
// says so, and the rows of that list are said as rows of that list (ruling 20
// on rpg-project#851).
func TestAStatesPlayListIsSaid(t *testing.T) {
	raw, err := os.ReadFile("../testdata/world-builder-v4-patrols.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	plain, err := readback.Of(raw)
	require.NoError(t, err, "the control: the site reads back")
	for _, st := range plain.Statements() {
		require.NotContains(t, st.Sentence, "how it plays", "a state that names no list says nothing of one")
	}

	source := string(raw)
	const state = "      ref: site:behaviors:gate-patrol-policy\n      initial: ready\n      states:\n        ready:\n"
	require.Equal(t, 1, strings.Count(source, state))
	require.Equal(t, 1, strings.Count(source, patrolRow))
	source = strings.Replace(source, state, state+"          play: ways\n", 1)
	source = strings.Replace(source, patrolRow, patrolRow+"      ways: [ { play: careful } ]\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var said, row readback.Statement
	for _, st := range rb.Statements() {
		switch {
		case st.Kind == readback.KindRoutineState && strings.Contains(st.Sentence, "how"):
			said = st
		case st.Kind == readback.KindRoutineRow && strings.Contains(st.Path, ".table.ways[0]"):
			row = st
		}
	}
	require.NotEmpty(t, said.Sentence, "the state says its play list")
	require.Contains(t, said.Sentence, "When a game asks how")
	require.Contains(t, said.Sentence, "it rolls the list `ways`")
	require.Contains(t, said.Connects, readback.Connection{Kind: readback.ConnTable, ID: "ways", Role: readback.RoleAnswersFrom})
	require.NotEmpty(t, row.Sentence, "the list's rows are said as rows of that list")
	require.Contains(t, row.Sentence, "careful")
	for _, un := range rb.NotYetSaid {
		require.NotContains(t, un.Path, "play", "%+v", un)
	}
}
