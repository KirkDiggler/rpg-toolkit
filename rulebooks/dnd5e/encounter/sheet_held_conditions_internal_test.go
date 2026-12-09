// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// READING IS NOT TELLING, through the real path (rpg-project#1654): the view a
// guard and a row read carries the told statuses and then the held
// conditions, and the host's own told list is not written into by that read.
// The host hands a slice with room to spare, which is what an aliasing merge
// would write the condition into. (Mutant, run: readStatuses without its
// slices.Clone appends into the host's backing array; this test fails on it.)
func TestAReadMergesHeldConditionsWithoutWritingTheToldList(t *testing.T) {
	enc, sheets := ssYard(t)
	told := make([]string, 1, 4)
	told[0] = ssDrunk
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: told, HeldConditions: []string{"blessed"}}

	view, err := enc.buildMonsterView(enc.members[ssTipsy], TurnBudget{}, 0, ClockTurn)
	require.NoError(t, err)
	require.Equal(t, []string{ssDrunk, "blessed"}, view.Statuses, "positive first: the read carries both")
	facts, err := enc.factsFor(ssTipsy)
	require.NoError(t, err)
	require.Equal(t, []string{ssDrunk, "blessed"}, facts.Statuses)

	require.Equal(t, []string{ssDrunk}, sheets[ssTipsy].Statuses, "the told list the host holds is unchanged")
	require.Empty(t, told[:cap(told)][1], "and nothing was written into its backing array")
	require.Equal(t, []string{"blessed"}, sheets[ssTipsy].HeldConditions)
}

func TestABlankHeldConditionIdIsRefusedForItsReason(t *testing.T) {
	require.NoError(t, validateSheetFacts(SheetFacts{HeldConditions: []string{"blessed"}}), "a named id passes")

	err := validateSheetFacts(SheetFacts{HeldConditions: []string{"blessed", "  "}})
	require.EqualError(t, err, "held conditions names a condition with no id")

	enc, sheets := ssYard(t)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, HeldConditions: []string{""}}
	_, err = enc.factsFor(ssTipsy)
	require.ErrorIs(t, err, ErrInvalidData, "the same refusal where a verb asks the sheets")
	require.Contains(t, err.Error(), "held conditions names a condition with no id")
}
