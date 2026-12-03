// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

type GuardSuite struct{ suite.Suite }

func TestGuardSuite(t *testing.T) { suite.Run(t, new(GuardSuite)) }

func (s *GuardSuite) TestGuardPicks() {
	lady := tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
	high := tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 2, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}}
	cases := []struct {
		name    string
		rules   tablegame.Rules
		showing []int
		picks   []int
	}{
		{"both threes", lady, []int{3, 3, 5, 2, 6}, []int{0, 1}},
		{"a one", lady, []int{1, 4, 6}, []int{0}},
		{"best showing is the lower four", lady, []int{6, 6, 5, 4, 4}, []int{3}},
		{"best showing is the two", lady, []int{2, 5, 6}, []int{0}},
		{"a three and a one", lady, []int{5, 2, 3, 1, 2}, []int{2, 3}},
		{"all fours", lady, []int{4, 4, 4, 4, 4}, []int{0}},
		{"all threes and ones", lady, []int{3, 1, 3, 1, 3}, []int{0, 1, 2, 3, 4}},
		{"two faces, best is the five", lady, []int{6, 5}, []int{1}},
		{"high: top-up with the five", high, []int{8, 2, 5}, []int{0, 2}},
		{"high: top-up with the other three", high, []int{3, 3, 1}, []int{0, 1}},
		{"high: eight and sevens", high, []int{7, 8, 8}, []int{0, 1, 2}},
		{"high: sixes", high, []int{1, 6, 6}, []int{1, 2}},
		{"high: one face", high, []int{2}, []int{0}},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			s.Equal(c.picks, guardPicks(c.rules, c.showing))
		})
	}
}
