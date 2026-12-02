// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// row_gives_a_list_test.go is THE READ-BACK SAYS EVERY NOTE A ROW GIVES
// (rpg-project#1417, story #1408): a row whose `give:` is a list is read back
// as one sentence per note, in the order written, each at its own path.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// Test 8: the failure row of `miss` gives `tried`, then `refused`.
func TestRowGivesAList_TheReadBackSaysBothNotesInOrder(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/row-gives-a-list-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	var grants []readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineGrant && strings.Contains(st.Path, "the-notes.lines[0].failure[0]") {
			grants = append(grants, st)
		}
	}

	require.Len(t, grants, 2, "one sentence for each note the row gives")
	require.Contains(t, grants[0].Sentence, "tried")
	require.Contains(t, grants[1].Sentence, "refused")
	require.NotEqual(t, grants[0].Path, grants[1].Path, "each says where it is written")
	require.True(t, strings.HasSuffix(grants[0].Path, "give[0]"), grants[0].Path)
	require.True(t, strings.HasSuffix(grants[1].Path, "give[1]"), grants[1].Path)
}

// A single give is read back where it always was, with no index.
func TestRowGivesAList_ASingleGiveIsReadBackAtGive(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/row-gives-a-list-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	var paths []string
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineGrant && strings.Contains(st.Path, "the-notes.lines[2].success[0]") {
			paths = append(paths, st.Path)
		}
	}

	require.Len(t, paths, 1)
	require.True(t, strings.HasSuffix(paths[0], ".success[0].give"), paths[0])
}
