// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// The words of a keep are the keeps the built-in ways make, on every hand of
// dice a game can show: the encounter carries the words and learns no dice rule,
// so this is where they are held to the old ways.
func TestAKeepByWordsIsTheBuiltInKeepOnEveryHand(t *testing.T) {
	games := map[string]tablegame.Rules{
		"lady": {Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		"high": {Dice: 3, Sides: 8, KeepAtLeast: 2, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}},
	}
	for name, rules := range games {
		seen := 0
		var walk func(showing []int)
		walk = func(showing []int) {
			if len(showing) > 0 {
				seen++
				require.Equal(t, guardPicks(rules, showing), movePicks(rules, showing, &KeepRule{BestScores: 2}), "%s best-two %v", name, showing)
				require.Equal(t, carefulPicks(rules, showing), movePicks(rules, showing, &KeepRule{BestScores: 3}), "%s careful %v", name, showing)
				require.Equal(t, recklessPicks(rules, showing), movePicks(rules, showing, &KeepRule{Best: rules.KeepAtLeast}), "%s reckless %v", name, showing)
				require.Equal(t, keepFacesPicks(rules, showing, []int{1, 3}), movePicks(rules, showing, &KeepRule{Faces: []int{1, 3}}), "%s faces %v", name, showing)
			}
			if len(showing) == rules.Dice {
				return
			}
			for face := 1; face <= rules.Sides; face++ {
				walk(append(append([]int{}, showing...), face))
			}
		}
		walk(nil)
		require.Greater(t, seen, 500, "positive first: %s walked every hand", name)
	}
}

func TestBestDiceNeverKeepsFewerThanTheGameRequiresNorMoreThanShowing(t *testing.T) {
	high := tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 2, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}}
	require.Equal(t, []int{0, 2}, bestDicePicks(high, []int{8, 2, 5}, 1), "one asked, two required: the two best")
	require.Equal(t, []int{0, 1, 2}, bestDicePicks(high, []int{8, 2, 5}, 9), "more asked than showing: all")
	require.Nil(t, bestDicePicks(high, nil, 2))
}
