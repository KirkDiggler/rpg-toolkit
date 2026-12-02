// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// row_gives_a_thing_test.go is THE READ-BACK SAYS A THING GIVEN
// (rpg-project#1451, story #1448): a row that gives an item or coins is read
// back with each, in the order written, and says it is once to each character
// in a run; a carried item is said to be carried, not worn.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func rowThingReadBack(t *testing.T) *readback.ReadBack {
	t.Helper()
	raw, err := os.ReadFile("../../castletest/testdata/row-gives-a-thing-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	return rb
}

// Test 9: the row `ask-all` gives a note, an item and coins.
func TestARowGivesAThing_TheReadBackSaysItemAndCoinsOnceToEachCharacter(t *testing.T) {
	var grants []readback.Statement
	for _, st := range rowThingReadBack(t).Statements() {
		if st.Kind == readback.KindLineGrant && strings.Contains(st.Path, "the-gifts.lines[2].success[0]") {
			grants = append(grants, st)
		}
	}

	require.Len(t, grants, 3, "one sentence for each entry the row gives")
	require.Contains(t, grants[0].Sentence, "knows-the-way")
	require.Contains(t, grants[1].Sentence, "Brass key")
	require.Contains(t, grants[1].Sentence, "once to each character in a run")
	require.Contains(t, grants[2].Sentence, "5 gp")
	require.Contains(t, grants[2].Sentence, "once to each character in a run")
	require.True(t, strings.HasSuffix(grants[1].Path, "give[1]"), grants[1].Path)
	require.True(t, strings.HasSuffix(grants[2].Path, "give[2]"), grants[2].Path)
}

func TestARowGivesAThing_ACarriedItemIsSaidToBeCarriedNotWorn(t *testing.T) {
	var carried, worn string
	for _, st := range rowThingReadBack(t).Statements() {
		switch st.Path {
		case "customItems.brass-key":
			carried = st.Sentence
		case "customItems.lieutenants-cloak":
			worn = st.Sentence
		}
	}

	require.Contains(t, carried, "carried")
	require.NotContains(t, carried, "wearer")
	require.Contains(t, worn, "wearer", "a worn item reads as it always did")
}
