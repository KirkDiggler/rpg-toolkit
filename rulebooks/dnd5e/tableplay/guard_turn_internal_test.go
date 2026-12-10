// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Rewritten on purpose (S24b): worstToBest is gone, and a row names its own pick
// and faces. The readings of a row's make on the cup [3 3 5 2 6] of the fixture
// (face scores 1 2 0 4 5 6, so the 3 is worth 0): the die the pick chooses by
// value (ties to the lower index) and the first listed face it is not already
// showing; `any` takes the first die that shows none of the listed faces; and
// nothing when there is nothing to do. Every face list is a placeholder of ours.
func TestARowTargetReadings(t *testing.T) {
	w, _ := cheatInside(t, "ana", 0)
	rolled, err := w.rolledFaces("ana")
	require.NoError(t, err)
	require.Equal(t, []int{3, 3, 5, 2, 6}, rolled, "positive first: the cup is as the fixture says")
	for name, tc := range map[string]struct {
		rule        MakeRule
		rolled      []int
		index, face int
		ok          bool
	}{
		"highest by value is the 6, to the first listed":               {MakeRule{PickHighest, []int{3, 1}}, rolled, 4, 3, true},
		"lowest by value is the first 3 (worth 0), to the next listed": {MakeRule{PickLowest, []int{3, 1}}, rolled, 0, 1, true},
		"lowest to a list that does not start on its face":             {MakeRule{PickLowest, []int{4}}, rolled, 0, 4, true},
		"any takes the first die not showing a listed face":            {MakeRule{PickAny, []int{3}}, rolled, 2, 3, true},
		"any with every die on a listed face does nothing":             {MakeRule{PickAny, []int{3, 5, 2, 6}}, rolled, 0, 0, false},
		"the die already shows the only listed face: nothing":          {MakeRule{PickLowest, []int{3}}, rolled, 0, 0, false},
		"no dice: nothing": {MakeRule{PickLowest, []int{3}}, nil, 0, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			index, face, ok, err := w.rowTarget("ana", "Palm", tc.rolled, tc.rule)
			require.NoError(t, err)
			require.Equal(t, tc.ok, ok)
			if ok {
				require.Equal(t, tc.index, index, "the die")
				require.Equal(t, tc.face, face, "the face")
			}
		})
	}
}
