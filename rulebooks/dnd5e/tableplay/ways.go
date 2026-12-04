// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// Way is what a seat chooses to do for a decision: a named, small rule with no
// opinion about who uses it. The one decision today is how a guard keeps the
// dice it rolled, and there a way reads the dice showing: "best" means the
// lowest score when Rules.Low is set, otherwise the highest; ties go to the
// lower index; picks are indexes into the faces showing, ascending. A later
// decision (whether to watch, whether to turn a die) is asked through the same
// door and answered by a name the same way.
type Way string

const (
	// WayBestTwo is how every guard has kept since the table began: keep every
	// face that scores the best or the second-best distinct score the die can
	// have; if none, the single best face; then top up with the best faces not
	// yet kept until min(KeepAtLeast, showing) are kept.
	WayBestTwo Way = "best-two"
	// WayCareful keeps every face that scores one of the best three distinct
	// scores; if none, the single best face; then tops up the same way. It
	// locks more dice in. The set of ways is the lead's placeholder.
	WayCareful Way = "careful"
	// WayReckless keeps only the min(KeepAtLeast, showing) best faces and rolls
	// the rest again. The set of ways is the lead's placeholder.
	WayReckless Way = "reckless"
)

// Ways lists every way, sorted, for a read-back to name.
func Ways() []Way {
	ways := []Way{WayBestTwo, WayCareful, WayReckless}
	sort.Slice(ways, func(i, j int) bool { return ways[i] < ways[j] })

	return ways
}

// waysPicks is the picks a way makes of the faces showing. An unknown way is
// ErrUnknownWay.
func waysPicks(way Way, rules tablegame.Rules, showing []int) ([]int, error) {
	switch way {
	case WayBestTwo:
		return guardPicks(rules, showing), nil
	case WayCareful:
		return carefulPicks(rules, showing), nil
	case WayReckless:
		return recklessPicks(rules, showing), nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownWay, way)
	}
}

// carefulPicks keeps every face that scores one of the best three distinct
// scores, the single best face when none does, and tops up to the game's least.
func carefulPicks(rules tablegame.Rules, showing []int) []int {
	return keepBest(rules, showing, 3)
}

// recklessPicks keeps only the least the game requires: the min(KeepAtLeast,
// showing) best faces, ties to the lower index, ascending.
func recklessPicks(rules tablegame.Rules, showing []int) []int {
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
