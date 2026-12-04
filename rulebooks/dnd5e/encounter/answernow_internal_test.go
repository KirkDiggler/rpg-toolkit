// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// answernow_internal_test.go: the places an Answer is copied, saved, loaded and
// described field by field each carry `play` (rpg-project#1560).

func playRows() []Answer {
	return []Answer{
		{Weight: 3, Play: "best-two"},
		{Weight: 1, Rows: []Answer{{Weight: 1, Play: "careful"}}},
	}
}

func TestAPlayRowSavedAndLoadedStillPlaysItsWay(t *testing.T) {
	rows := playRows()
	saved := answerDataFrom(rows[0])
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"play":"best-two"`)

	var back AnswerData
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, "best-two", answerFromData(back).Play)

	nested := answerFromData(answerDataFrom(rows[1]))
	require.Equal(t, "careful", nested.Rows[0].Play, "a group's row keeps its way")

	plain, err := json.Marshal(answerDataFrom(Answer{Weight: 1, Hold: true}))
	require.NoError(t, err)
	require.NotContains(t, string(plain), "play", "a row that plays nothing saves as it did")
}

func TestAClonedPlayRowKeepsItsWay(t *testing.T) {
	table := Table{AnswerTable: playRows()}
	cloned := cloneTable(table)
	require.Equal(t, "best-two", cloned[AnswerTable][0].Play)
	require.Equal(t, "careful", cloned[AnswerTable][1].Rows[0].Play)
	cloned[AnswerTable][0].Play = "reckless"
	require.Equal(t, "best-two", table[AnswerTable][0].Play, "and shares nothing with the original")
}

func TestATableDescriptionNamesEachRowsWay(t *testing.T) {
	described := tableRows(playRows())
	require.Equal(t, "play", described[0]["word"])
	require.Equal(t, "best-two", described[0]["play"])
	require.Equal(t, "careful", described[1]["rows"].([]map[string]interface{})[0]["play"])

	other := tableRows([]Answer{{Weight: 1, Hold: true}})
	require.NotContains(t, other[0], "play", "a row that plays nothing describes itself as before")
}
