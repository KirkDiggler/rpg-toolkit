// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// answernow_numbers_internal_test.go: the numbers handed through the table
// door do not outlive their ask (rpg-project#1569).

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Positive first: handed `pot: 500`, the creature's `table` row on a pot of 200
// or more is picked. Then the SAME creature picks on a `time` row carrying the
// same condition, and the number row is false there: nothing the ask handed is
// kept for a later pick.
func TestHandedNumbersDoNotOutliveTheirAsk(t *testing.T) {
	small := nWhen(nInt(200), nil)
	in, _ := ssSetup(Table{
		AnswerTime: {{Weight: 1, Hold: true}},
		AnswerTable: {
			{Weight: 1, Play: "reckless", When: []When{small}},
			{Weight: 1, Play: "careful"},
		},
	})
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	out, err := enc.AnswerNow(&AnswerNowInput{
		Creature: ssTipsy, Key: AnswerTable, Die: lowestDie{}, Numbers: map[string]int{"pot": 500},
	})
	require.NoError(t, err)
	require.Equal(t, "reckless", out.Value, "positive first: handed, the number row is picked")

	facts := ssFacts(t, enc, ssTipsy)
	require.Nil(t, facts.Numbers, "the creature's facts for a later pick carry no number")
	require.Equal(t, 1, ssPick(t, facts, small), "a time pick after the ask: the number row is false, the hold is picked")

	again, err := enc.AnswerNow(&AnswerNowInput{Creature: ssTipsy, Key: AnswerTable, Die: lowestDie{}})
	require.NoError(t, err)
	require.Equal(t, "careful", again.Value, "and the next ask without numbers does not read them either")
}
