// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// referenceReckless is how the way `reckless` kept before ways became answers,
// written out again here so the new reading is held to the old one: only the
// least the game requires, the best faces first, ties to the lower index.
func referenceReckless(rules tablegame.Rules, showing []int) []int {
	if len(showing) == 0 {
		return nil
	}
	need := min(rules.KeepAtLeast, len(showing))
	picked := make([]bool, len(showing))
	for n := 0; n < need; n++ {
		best := -1
		for i, face := range showing {
			if picked[i] {
				continue
			}
			if best < 0 {
				best = i
				continue
			}
			a, b := rules.FaceScores[face-1], rules.FaceScores[showing[best]-1]
			if (rules.Low && a < b) || (!rules.Low && a > b) {
				best = i
			}
		}
		picked[best] = true
	}
	picks := make([]int, 0, need)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}

// referenceFaces is how an authored way's `keep_faces` kept: every die showing
// one of the faces, topped up to the least the game requires with the best
// dice not yet kept.
func referenceFaces(rules tablegame.Rules, showing, faces []int) []int {
	if len(showing) == 0 {
		return nil
	}
	picked := make([]bool, len(showing))
	count := 0
	for i, face := range showing {
		if slices.Contains(faces, face) {
			picked[i] = true
			count++
		}
	}
	for count < min(rules.KeepAtLeast, len(showing)) {
		best := -1
		for i, face := range showing {
			if picked[i] {
				continue
			}
			if best < 0 {
				best = i
				continue
			}
			a, b := rules.FaceScores[face-1], rules.FaceScores[showing[best]-1]
			if (rules.Low && a < b) || (!rules.Low && a > b) {
				best = i
			}
		}
		picked[best] = true
		count++
	}
	picks := make([]int, 0, count)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}

// everyRoll calls fn for every ordered roll of 1..dice dice of this many sides.
func everyRoll(dice, sides int, fn func(showing []int)) {
	for n := 1; n <= dice; n++ {
		showing := make([]int, n)
		for i := range showing {
			showing[i] = 1
		}
		for {
			fn(slices.Clone(showing))
			i := n - 1
			for i >= 0 && showing[i] == sides {
				showing[i] = 1
				i--
			}
			if i < 0 {
				break
			}
			showing[i]++
		}
	}
}

// WHAT THIS TEST PROVES, AND WHAT IT DOES NOT. `best_scores` 2 and 3 are
// compared with [guardPicks] and [keepBest], the very functions the answers call,
// so for those two it checks that the answer reaches them, not what they mean:
// [TestBestScoresMeansTheBestDistinctScoresOnHandsWrittenOut] checks the
// meaning. `best` and `faces` are compared with independent copies of the old
// code, so for those it checks the reading itself.
//
// The answers say what the old ways did, on every hand of two games: `best_scores`
// 2 is best-two, 3 is careful, `best` KeepAtLeast is reckless, and `faces` is
// an authored way's keep faces.
func TestTheAnswersKeepAsTheOldWaysDidOnEveryHand(t *testing.T) {
	games := map[string]tablegame.Rules{
		"won low, one die kept at least":   {Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		"won high, two dice kept at least": {Dice: 4, Sides: 5, KeepAtLeast: 2, FaceScores: []int{1, 3, 3, 0, 5}},
	}
	for name, rules := range games {
		t.Run(name, func(t *testing.T) {
			seen := 0
			everyRoll(rules.Dice, rules.Sides, func(showing []int) {
				seen++
				require.Equal(t, guardPicks(rules, showing),
					keepPicks(rules, showing, &KeepRule{BestScores: 2}), "best-two on %v", showing)
				require.Equal(t, keepBest(rules, showing, 3),
					keepPicks(rules, showing, &KeepRule{BestScores: 3}), "careful on %v", showing)
				require.Equal(t, referenceReckless(rules, showing),
					keepPicks(rules, showing, &KeepRule{Best: rules.KeepAtLeast}), "reckless on %v", showing)
				for _, faces := range [][]int{{1}, {2, 3}, {rules.Sides}} {
					require.Equal(t, referenceFaces(rules, showing, faces),
						keepPicks(rules, showing, &KeepRule{Faces: faces}), "faces %v on %v", faces, showing)
				}
				for _, n := range []int{1, 2, rules.Dice} {
					picks := keepPicks(rules, showing, &KeepRule{Best: n})
					require.GreaterOrEqual(t, len(picks), min(rules.KeepAtLeast, len(showing)),
						"never fewer than the game requires: best %d on %v", n, showing)
				}
			})
			require.Greater(t, seen, 500, "every hand was tried")
		})
	}
}

// TestBestScoresMeansTheBestDistinctScoresOnHandsWrittenOut checks, on hands
// worked out by hand, that "the best K scores" means every die scoring one of
// the K best distinct scores a face of the die can have, whether or not that
// score is showing.
func TestBestScoresMeansTheBestDistinctScoresOnHandsWrittenOut(t *testing.T) {
	// Won low: face 3 scores 0, face 1 scores 1, face 2 scores 2, then 4, 5, 6.
	low := tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
	// Won high: a face scores its number.
	high := tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6}}
	for name, tc := range map[string]struct {
		rules   tablegame.Rules
		showing []int
		k       int
		want    []int
	}{
		"low, the best two are the 0 and the 1: faces 3 and 1": {low, []int{6, 3, 1, 3, 2}, 2, []int{1, 2, 3}},
		"low, the best three add the 2: faces 3, 1 and 2":      {low, []int{6, 3, 1, 3, 2}, 3, []int{1, 2, 3, 4}},
		"low, the best one is only the 0: the 3s":              {low, []int{6, 3, 1, 3, 2}, 1, []int{1, 3}},
		"low, none of the best two showing: the one best die":  {low, []int{6, 5, 4, 4, 2}, 2, []int{4}},
		"high, the best two are the 6 and the 5: faces 6, 5":   {high, []int{2, 6, 5, 6, 1}, 2, []int{1, 2, 3}},
		"high, the best one is only the 6: the 6s":             {high, []int{2, 6, 5, 6, 1}, 1, []int{1, 3}},
		"high, none of the best two showing: the one best die": {high, []int{1, 2, 3, 4, 3}, 1, []int{3}},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, keepPicks(tc.rules, tc.showing, &KeepRule{BestScores: tc.k}))
		})
	}
}
