// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// The readings of "worst": the worst-scoring die turns to the best-scoring
// face; ties between dice go to the lower index, ties between faces to the
// lower face; a die already as good as the best face is nothing to improve.
func TestWorstToBestReadings(t *testing.T) {
	low := tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
	high := tablegame.Rules{Dice: 3, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6}}
	tie := tablegame.Rules{Dice: 3, Sides: 6, KeepAtLeast: 1, FaceScores: []int{5, 5, 1, 1, 3, 3}, Low: true}
	for name, tc := range map[string]struct {
		rules      tablegame.Rules
		rolled     []int
		index, to  int
		turnsAtAll bool
	}{
		"low: the highest score is the worst, to the face scoring 0": {low, []int{3, 2, 6, 1}, 2, 3, true},
		"two dice tie for worst: the lower index":                    {low, []int{6, 3, 6}, 0, 3, true},
		"high: the lowest score is the worst, to the top face":       {high, []int{4, 1, 5}, 1, 6, true},
		"two faces tie for best: the lower face":                     {tie, []int{1, 2, 5}, 0, 3, true},
		"the worst die is already the best score: nothing":           {low, []int{3, 3, 3}, 0, 0, false},
		"a tie with the best face scores nothing to improve":         {tie, []int{3, 4, 3}, 0, 0, false},
		"no dice: nothing": {low, nil, 0, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			index, face, ok := worstToBest(tc.rules, tc.rolled)
			require.Equal(t, tc.turnsAtAll, ok)
			if ok {
				require.Equal(t, tc.index, index, "the die")
				require.Equal(t, tc.to, face, "the face")
			}
		})
	}
}
