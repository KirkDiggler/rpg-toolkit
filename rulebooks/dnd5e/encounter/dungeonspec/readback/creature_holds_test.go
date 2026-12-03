// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// creature_holds_test.go is THE READ-BACK SAYS WHAT A CREATURE STARTS HOLDING
// (rpg-project#1494, story #1448): a record it holds is said as ever, and a
// holdable prop it holds is said as a thing it carries, in its hands and on no
// map, with the prop's own label, not as intel.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func TestACreatureHolds_TheReadBackSaysARecordAndAThingApart(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/a-creature-starts-holding-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	var said []readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindHolds && strings.Contains(st.Path, "monsterBindings.guard-1.holds") {
			said = append(said, st)
		}
	}

	require.Len(t, said, 2, "the records, and the thing")
	require.Contains(t, said[0].Sentence, "holds the records `gate-rumour` from the start")
	require.Contains(t, said[1].Sentence, "holds the thing `brass-key` (Brass key) from the start: it is in its hands and on no map")
	require.NotContains(t, said[1].Sentence, "records", "a thing is not intel")
	require.Contains(t, said[1].Connects, readback.Connection{Kind: "prop", ID: "brass-key", Role: "holds"})
}
