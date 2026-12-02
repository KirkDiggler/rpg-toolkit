// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import "fmt"

// Rules is one dice game: the dice, the round and the score (design: Rules).
// It is configuration: it is re-supplied to LoadTable and does not serialize
// (R8).
type Rules struct {
	Dice        int   // dice in a hand; >= 1
	Sides       int   // faces on each die; >= 2
	KeepAtLeast int   // dice a seat must keep from each roll; 1..Dice
	FaceScores  []int // FaceScores[f-1] is what face f counts; len == Sides
	Low         bool  // true: the lowest total wins; false: the highest
}

// validate tests every bound of the rules, wrapping ErrBadRules.
func (r Rules) validate() error {
	switch {
	case r.Dice < 1:
		return fmt.Errorf("%w: dice %d is below 1", ErrBadRules, r.Dice)
	case r.Sides < 2:
		return fmt.Errorf("%w: sides %d is below 2", ErrBadRules, r.Sides)
	case r.KeepAtLeast < 1 || r.KeepAtLeast > r.Dice:
		return fmt.Errorf("%w: keep at least %d is outside 1..%d", ErrBadRules, r.KeepAtLeast, r.Dice)
	case len(r.FaceScores) != r.Sides:
		return fmt.Errorf("%w: %d face scores for %d sides", ErrBadRules, len(r.FaceScores), r.Sides)
	}
	return nil
}

// clone returns the rules with its own FaceScores.
func (r Rules) clone() Rules {
	r.FaceScores = copyInts(r.FaceScores)
	return r
}

// copyInts returns a copy of s, or nil when s is empty.
func copyInts(s []int) []int {
	if len(s) == 0 {
		return nil
	}
	return append([]int(nil), s...)
}
