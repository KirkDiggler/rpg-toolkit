// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"fmt"
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// The read-back says what each built-in way does (encounter/dungeonspec/
// readback, game_ways.go). This pins the rule those sentences describe, against
// the real keep rules, over every roll: the sentence's claims are modelled here
// in the sentence's own words, and a change to a rule that the sentence would
// no longer tell truly fails here. The encounter module cannot import this
// package, so its half is the wording (readback/game_ways_builtin_test.go); the
// numbers that tie them are the best-score counts below (2, 3) and the
// keepAtLeast rule.
//
//   - best-two keeps every die showing one of the two best SCORES, or its one
//     best die if none does, then tops up with its best remaining dice until
//     min(keepAtLeast, dice showing) are kept.
//   - careful is the same with the three best scores.
//   - reckless keeps its best min(keepAtLeast, dice showing) dice.

// sentenceKeeps is what the sentence says a way keeps from a roll, as the
// scores of the dice it keeps, sorted.
func sentenceKeeps(rules tablegame.Rules, showing []int, bestScores int) []int {
	score := func(face int) int { return rules.FaceScores[face-1] }
	better := func(a, b int) bool {
		if rules.Low {
			return a < b
		}

		return a > b
	}
	distinct := slices.Clone(rules.FaceScores)
	sort.Ints(distinct)
	distinct = slices.Compact(distinct)
	if !rules.Low {
		slices.Reverse(distinct)
	}
	best := distinct[:min(bestScores, len(distinct))]

	var kept []int
	var rest []int
	for _, face := range showing {
		if bestScores > 0 && slices.Contains(best, score(face)) {
			kept = append(kept, score(face))
		} else {
			rest = append(rest, score(face))
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return better(rest[i], rest[j]) })
	want := min(rules.KeepAtLeast, len(showing))
	if len(kept) == 0 {
		want = max(want, 1)
	}
	for len(kept) < want {
		kept = append(kept, rest[0])
		rest = rest[1:]
	}
	sort.Ints(kept)

	return kept
}

func scoresKept(rules tablegame.Rules, showing, picks []int) []int {
	out := make([]int, 0, len(picks))
	for _, i := range picks {
		out = append(out, rules.FaceScores[showing[i]-1])
	}
	sort.Ints(out)

	return out
}

// everyRoll is every roll of n six-sided dice.
func everyRoll(n int) [][]int {
	rolls := [][]int{nil}
	for d := 0; d < n; d++ {
		var next [][]int
		for _, r := range rolls {
			for face := 1; face <= 6; face++ {
				next = append(next, append(slices.Clone(r), face))
			}
		}
		rolls = next
	}

	return rolls
}

func TestTheBuiltInWaysKeepWhatTheirSentencesSay(t *testing.T) {
	boards := map[string]tablegame.Rules{
		"low, one zero":  {Sides: 6, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		"high":           {Sides: 6, FaceScores: []int{1, 2, 0, 4, 5, 6}},
		"ties":           {Sides: 6, FaceScores: []int{1, 1, 0, 4, 5, 6}, Low: true},
		"few scores":     {Sides: 6, FaceScores: []int{1, 1, 1, 2, 2, 2}},
		"all one score":  {Sides: 6, FaceScores: []int{1, 1, 1, 1, 1, 1}, Low: true},
		"high with ties": {Sides: 6, FaceScores: []int{3, 3, 1, 2, 2, 5}},
	}
	for name, base := range boards {
		for keepAtLeast := 1; keepAtLeast <= 3; keepAtLeast++ {
			rules := base
			rules.Dice, rules.KeepAtLeast = 4, keepAtLeast
			for n := 1; n <= 4; n++ {
				for _, showing := range everyRoll(n) {
					for way, bestScores := range map[Way]int{WayBestTwo: 2, WayCareful: 3} {
						picks, err := waysPicks(way, rules, showing)
						require.NoError(t, err)
						require.Equal(t, sentenceKeeps(rules, showing, bestScores), scoresKept(rules, showing, picks),
							fmt.Sprintf("%s %s keepAtLeast %d showing %v", name, way, keepAtLeast, showing))
					}
					picks, err := waysPicks(WayReckless, rules, showing)
					require.NoError(t, err)
					require.Equal(t, sentenceKeeps(rules, showing, 0), scoresKept(rules, showing, picks),
						fmt.Sprintf("%s reckless keepAtLeast %d showing %v", name, keepAtLeast, showing))
				}
			}
		}
	}
}
