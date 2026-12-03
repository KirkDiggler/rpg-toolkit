// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// thing_take_test.go is THE READ-BACK SAYS A THING TAKEN (rpg-project#1470,
// story #1448): a row that takes an item or coins is read back with each, and a
// line that takes says it is offered only to one who has the thing BECAUSE a row
// of it takes it, not as if the author wrote a `has`.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func rowTakesReadBack(t *testing.T) *readback.ReadBack {
	t.Helper()
	raw, err := os.ReadFile("../../castletest/testdata/row-takes-a-thing-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	return rb
}

// TEST 11: the row is said, item form and sum form, in the order written.
func TestARowTakes_TheReadBackSaysTheRowItemAndSum(t *testing.T) {
	var item, sum, list []readback.Statement
	for _, st := range rowTakesReadBack(t).Statements() {
		if st.Kind != readback.KindLineGrant {
			continue
		}
		switch {
		case strings.Contains(st.Path, "the-toll.lines[0].success[0]"):
			item = append(item, st)
		case strings.Contains(st.Path, "the-toll.lines[1].success[0]"):
			sum = append(sum, st)
		case strings.Contains(st.Path, "the-toll.lines[3].success[0]"):
			list = append(list, st)
		}
	}

	require.Len(t, item, 1)
	require.Contains(t, item[0].Sentence, "the speaker hands over the item “Toy soldier” (`toy-soldier`)")
	require.Contains(t, item[0].Sentence, "every time the row lands")
	require.Contains(t, item[0].Sentence, "takes it off the speaker's sheet")
	require.Len(t, sum, 1)
	require.Contains(t, sum[0].Sentence, "the speaker hands over `5 gp`")
	require.Len(t, list, 2, "one sentence for each entry, in the order written")
	require.Contains(t, list[0].Sentence, "`5 gp`")
	require.Contains(t, list[1].Sentence, "Toy soldier")
	require.True(t, strings.HasSuffix(list[0].Path, "take[0]"), list[0].Path)
	require.True(t, strings.HasSuffix(list[1].Path, "take[1]"), list[1].Path)
}

// TEST 11 (the line): what a take implies is said as implied; what the author
// wrote is not.
func TestARowTakes_TheReadBackSaysTheImpliedRequirementAsImplied(t *testing.T) {
	var soldier, haggle, both []string
	for _, st := range rowTakesReadBack(t).Statements() {
		if st.Kind != readback.KindLineRequire {
			continue
		}
		switch {
		case strings.Contains(st.Sentence, "hand-over-soldier"):
			soldier = append(soldier, st.Sentence)
		case strings.Contains(st.Sentence, "haggle"):
			haggle = append(haggle, st.Sentence)
		}
		if strings.Contains(st.Sentence, "hand-over-all") {
			both = append(both, st.Sentence)
		}
	}

	require.Len(t, soldier, 1)
	require.Contains(t, soldier[0], "the speaker carries the item `toy-soldier`, because a row of this line takes it")
	require.Len(t, haggle, 1, "a take on the FAILURE row implies it too")
	require.Contains(t, haggle[0], "the speaker has at least 5 gp, because a row of this line takes it")
	require.Len(t, both, 2, "the authored sum, then the implied item")
	require.NotContains(t, both[0], "because a row", "what the author wrote is not said as implied")
	require.Contains(t, both[1], "because a row of this line takes it")
}

// TEST 11 (amended): a row that takes AND grants says both, the take first and
// the grant's own sentence after it; and where a verdict has more than one row
// and any of them takes, the read-back says rows are alternatives.
func TestARowTakes_TheReadBackSaysATradeTakeFirstAndThatRowsAreAlternatives(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/row-takes-a-thing-site.yaml")
	require.NoError(t, err)
	old := "          - say: Thank you. The servants' door is open to you.\n            take: { item: toy-soldier }\n"
	require.Equal(t, 1, strings.Count(string(raw), old))
	source := strings.Replace(string(raw), old,
		"          - say: A fair trade.\n            take: { item: toy-soldier }\n            give: { item: wanted-poster, to: speaker }\n"+
			"          - say: Not today.\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)

	var row []readback.Statement
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineGrant && strings.Contains(st.Path, "the-toll.lines[0].success[0]") {
			row = append(row, st)
		}
	}
	require.Len(t, row, 2, "the take, then the give")
	require.Contains(t, row[0].Sentence, "hands over the item “Toy soldier”")
	require.Contains(t, row[0].Sentence, "then the row's own grant lands")
	require.Contains(t, row[0].Sentence, "Rows are alternatives: this is handed over only when this row is the one picked")
	require.Contains(t, row[1].Sentence, "is given the item “Wanted poster”")
}
