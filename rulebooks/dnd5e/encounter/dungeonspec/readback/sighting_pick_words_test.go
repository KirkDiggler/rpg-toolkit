// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// sighting_pick_words_test.go is THE READ-BACK SAYS A CREATURE ACTS ON A
// SIGHTING (rpg-project#989, slice rpg-project#1357): a step on `seen` that
// picks reads back as a hail's step does, from the tables, with no change to
// the read-back's code: when someone comes into its sight, it acts from its
// rows.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func TestSightingPickWords_AStepOnSeenSaysItActsFromItsRows(t *testing.T) {
	raw, err := os.ReadFile("testdata/machine-site.yaml")
	require.NoError(t, err)
	site := strings.Replace(string(raw), "            - on: time\n              do:\n                - pick: post",
		"            - on: seen\n              do:\n                - pick: post", 1)
	require.NotEqual(t, string(raw), site, "precondition: the step was rewritten")
	rb, err := readback.Of([]byte(site))
	require.NoError(t, err, "a creature may act on a sighting")

	var got *readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindRoutineWake && strings.HasSuffix(st.Path, ".recipe.states.posted.transitions[0]") {
			got = &st
		}
	}
	require.NotNil(t, got)
	require.Contains(t, got.Sentence, "when someone comes into Guard (g)'s sight")
	require.Contains(t, got.Sentence, "acts from its own `post` rows")
	require.Equal(t, []string{"post"}, connsOf(*got, readback.ConnTable, readback.RolePicks))
}
