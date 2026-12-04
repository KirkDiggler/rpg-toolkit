// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// table_sight_internal_test.go pins that a public table step follows the
// engine's sight answer for a seat that sneaks (rpg-project#1544): a watcher
// the sneaker beat does not see the sneaker, so is not told the table. White
// box, because the verdict a won stealth roll leaves is set down directly, as
// in ghostHall.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestASneakerUnseenIsNotTold(t *testing.T) {
	step := func(enc *Encounter) uint64 {
		landed, err := recordOne(enc, &RecordInput{Kind: OutcomeTableStep, Actor: "sneaker", Table: &TableStepDetail{
			Table: "t", Step: "rolled", Data: json.RawMessage(`{}`), Seats: []MemberID{"sneaker"},
		}})
		require.NoError(t, err)

		return landed.Seq
	}
	holds := func(enc *Encounter, who MemberID, seq uint64) bool {
		story, err := enc.Story(&StoryInput{Audience: who})
		require.NoError(t, err)
		for _, entry := range story {
			if entry.Seq == seq {
				return true
			}
		}

		return false
	}

	open := ghostHall(t)
	open.members["sneaker"].Sneaking = false
	open.sneakVerdicts = nil
	seen := step(open)
	require.True(t, holds(open, "watcher", seen), "a seat in plain sight is told to the watcher beside it")

	hidden := ghostHall(t)
	hid := step(hidden)
	require.True(t, holds(hidden, "sneaker", hid), "the sneaking seat is told its own table")
	require.False(t, holds(hidden, "watcher", hid), "the watcher the sneaker beat is not")
}
