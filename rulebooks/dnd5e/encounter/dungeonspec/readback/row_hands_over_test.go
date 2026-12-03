// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// row_hands_over_test.go is THE READ-BACK SAYS WHAT A ROW HANDS OVER
// (rpg-project#1496, story #1448): a prop a creature hands the speaker, and a
// prop the speaker hands the creature, each as its own statement in words with
// the prop's own label, and the requirement each implies said as implied.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func handOverReadBack(t *testing.T) []readback.Statement {
	t.Helper()
	raw, err := os.ReadFile("../../castletest/testdata/a-row-hands-a-held-thing-over-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	return rb.Statements()
}

// TEST 10: both statements, in words.
func TestARowHandsOver_TheReadBackSaysTheGiveAndTheTake(t *testing.T) {
	var gave, took []readback.Statement
	for _, st := range handOverReadBack(t) {
		if st.Kind != readback.KindLineGrant {
			continue
		}
		switch {
		case strings.Contains(st.Path, "options[0].success[0]"):
			gave = append(gave, st)
		case strings.Contains(st.Path, "options[1].success[0]"):
			took = append(took, st)
		}
	}

	require.Len(t, gave, 1)
	require.Contains(t, gave[0].Sentence,
		"the one spoken to hands the speaker the thing `brass-key` (Brass key), every time the row lands and only while they hold it")
	require.Contains(t, gave[0].Sentence, "whoever sees it is told who holds it now")
	require.Contains(t, gave[0].Connects, readback.Connection{Kind: "prop", ID: "brass-key", Role: readback.RoleGives})
	require.Len(t, took, 1)
	require.Contains(t, took[0].Sentence,
		"the speaker hands the one spoken to the thing `purse` (Purse), every time the row lands")
	require.Contains(t, took[0].Connects, readback.Connection{Kind: "prop", ID: "purse", Role: readback.RoleTakes})
}

// What each implies is said as implied: the speaker carries the purse because a
// row takes it; the guard carries the key because a row hands it over.
func TestARowHandsOver_TheReadBackSaysTheImpliedRequirements(t *testing.T) {
	var sentences []string
	for _, st := range handOverReadBack(t) {
		if st.Kind == readback.KindLineRequire {
			sentences = append(sentences, st.Sentence)
		}
	}

	joined := strings.Join(sentences, "\n")
	require.Contains(t, joined, "while the speaker carries the prop `purse`, because a row of this line takes it")
	require.Contains(t, joined, "carries the prop `brass-key`, because a row of this line hands it to the speaker")
}
