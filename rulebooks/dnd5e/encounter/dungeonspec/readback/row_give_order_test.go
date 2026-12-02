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

// row_give_order_test.go (rpg-project#1418, story rpg-project#1408): the order
// a row's notes are written in changes what happens, so the read-back tells
// the author, and names a note the way the grammar does.

const orderSite = "../../castletest/testdata/row-gives-a-list-site.yaml"

func grantsAt(t *testing.T, source []byte, within string) []readback.Statement {
	t.Helper()
	rb, err := readback.Of(source)
	require.NoError(t, err)
	var out []readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineGrant && strings.Contains(st.Path, within) {
			out = append(out, st)
		}
	}
	return out
}

func TestRowGiveOrder_AListOfTwoNotesSaysTheOrderMatters(t *testing.T) {
	raw, err := os.ReadFile(orderSite)
	require.NoError(t, err)

	grants := grantsAt(t, raw, "the-order.lines[0].success[0]")

	require.Len(t, grants, 2)
	for _, g := range grants {
		require.Contains(t, g.Sentence, "This row gives 2 notes, told in the order written: one who is woken by an earlier note has not yet been told the later ones.")
	}
}

func TestRowGiveOrder_ASingleGiveSaysNothingOfOrder(t *testing.T) {
	raw, err := os.ReadFile(orderSite)
	require.NoError(t, err)

	grants := grantsAt(t, raw, "the-notes.lines[2].success[0]")

	require.Len(t, grants, 1)
	require.NotContains(t, grants[0].Sentence, "in the order written")
}

// A list of one note is named as the grammar names it: `give[0]`, because the
// author wrote a list; a give written bare stays `give`.
func TestRowGiveOrder_AListOfOneNoteIsNamedAsTheGrammarNamesIt(t *testing.T) {
	raw, err := os.ReadFile(orderSite)
	require.NoError(t, err)
	const single = "            give: { topic: lettered, as: held, to: spoken_to, about: speaker }\n"
	require.Contains(t, string(raw), single)
	listed := strings.Replace(string(raw), single,
		"            give:\n              - { topic: lettered, as: held, to: spoken_to, about: speaker }\n", 1)

	grants := grantsAt(t, []byte(listed), "the-notes.lines[2].success[0]")

	require.Len(t, grants, 1)
	require.True(t, strings.HasSuffix(grants[0].Path, ".success[0].give[0]"), grants[0].Path)
	require.NotContains(t, grants[0].Sentence, "in the order written", "one note has no order")
}
