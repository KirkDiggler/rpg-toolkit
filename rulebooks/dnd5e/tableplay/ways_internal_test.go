// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

type WaysSuite struct{ suite.Suite }

func TestWaysSuite(t *testing.T) { suite.Run(t, new(WaysSuite)) }

var (
	ladys = tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
	// a high-wins game of three eight-sided dice, keep one.
	eights = tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}}
	// a low-wins game of three eight-sided dice, keep one.
	lowEights = tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}, Low: true}
)

func withKeep(r tablegame.Rules, n int) tablegame.Rules {
	r.KeepAtLeast = n
	return r
}

type wayCase struct {
	name    string
	rules   tablegame.Rules
	showing []int
	picks   []int
}

func (s *WaysSuite) run(way Way, cases []wayCase) {
	for _, c := range cases {
		s.Run(c.name, func() {
			got, err := waysPicks(way, c.rules, c.showing)
			s.Require().NoError(err)
			s.Equal(c.picks, got)
		})
	}
}

// Best-two is today's rule on every showing, not on a list of cases: every
// combination of faces on three games.
func (s *WaysSuite) TestBestTwoIsTodaysRule() {
	for name, rules := range map[string]tablegame.Rules{"ladys": ladys, "ladys keep 3": withKeep(ladys, 3), "eights": eights, "low eights": lowEights} {
		var walk func(showing []int)
		walk = func(showing []int) {
			if len(showing) > 0 {
				got, err := waysPicks(WayBestTwo, rules, showing)
				s.Require().NoError(err)
				s.Equal(guardPicks(rules, showing), got, "%s %v", name, showing)
			}
			if len(showing) == rules.Dice {
				return
			}
			for face := 1; face <= rules.Sides; face++ {
				walk(append(append([]int{}, showing...), face))
			}
		}
		walk(nil)
	}
}

func (s *WaysSuite) TestCarefulKeepsTheBestThreeScores() {
	s.run(WayCareful, []wayCase{
		{"lady's: scores 0, 1 and 2", ladys, []int{3, 1, 2, 6, 6}, []int{0, 1, 2}},
		{"lady's: a four is the fourth best score", ladys, []int{4, 1, 4, 3, 2}, []int{1, 3, 4}},
		{"high eights: sevens and eights and sixes", eights, []int{7, 6, 5}, []int{0, 1}},
		{"high eights: only an eight", eights, []int{8, 3, 1}, []int{0}},
		{"low eights: ones, twos and threes", lowEights, []int{3, 2, 8}, []int{0, 1}},
	})
}

func (s *WaysSuite) TestCarefulTopsUpWhenNoneScoresInTheBestThree() {
	s.run(WayCareful, []wayCase{
		{"none: the single best face", ladys, []int{4, 5, 6, 6, 5}, []int{0}},
		{"none, keep 3: the three best, ties to the lower index", withKeep(ladys, 3), []int{4, 5, 6, 6, 5}, []int{0, 1, 4}},
		{"one in the three, keep 3: topped up", withKeep(ladys, 3), []int{3, 6, 5, 6, 4}, []int{0, 2, 4}},
		{"high eights keep 2: none in the best three", withKeep(eights, 2), []int{3, 5, 1}, []int{0, 1}},
	})
}

func (s *WaysSuite) TestRecklessKeepsOnlyTheLeastItMust() {
	s.run(WayReckless, []wayCase{
		{"lady's keep 1", ladys, []int{3, 1, 2, 6, 6}, []int{0}},
		{"lady's keep 1, a tie goes to the lower index", ladys, []int{6, 4, 4, 4, 5}, []int{1}},
		{"high eights keep 1", eights, []int{2, 8, 8}, []int{1}},
		{"low eights keep 1", lowEights, []int{2, 1, 8}, []int{1}},
		{"one face showing", ladys, []int{5}, []int{0}},
	})
}

func (s *WaysSuite) TestRecklessKeepsAtLeastWhatTheGameRequires() {
	s.run(WayReckless, []wayCase{
		{"keep 2", withKeep(ladys, 2), []int{3, 1, 2, 6, 6}, []int{0, 1}},
		{"keep 3, ascending by index", withKeep(ladys, 3), []int{2, 3, 6, 1, 6}, []int{0, 1, 3}},
		{"keep 3 of two showing keeps both", withKeep(ladys, 3), []int{6, 5}, []int{0, 1}},
		{"high eights keep 2", withKeep(eights, 2), []int{1, 7, 8}, []int{1, 2}},
	})
}

func (s *WaysSuite) TestEachWayWorksOnAHighGame() {
	showing := []int{7, 6, 5}
	s.run(WayBestTwo, []wayCase{{"best-two", eights, showing, []int{0}}})
	s.run(WayCareful, []wayCase{{"careful", eights, showing, []int{0, 1}}})
	s.run(WayReckless, []wayCase{{"reckless", eights, showing, []int{0}}})
}

func (s *WaysSuite) TestEachWayWorksOnALowGameWithOtherDice() {
	showing := []int{2, 1, 8}
	s.run(WayBestTwo, []wayCase{{"best-two", lowEights, showing, []int{0, 1}}})
	s.run(WayCareful, []wayCase{{"careful", lowEights, showing, []int{0, 1}}})
	s.run(WayReckless, []wayCase{{"reckless", lowEights, showing, []int{1}}})
}

func (s *WaysSuite) TestAnUnknownWayHasNoPicks() {
	got, err := waysPicks(Way("wild"), ladys, []int{3, 3})
	s.Require().ErrorIs(err, ErrUnknownWay)
	s.Nil(got)
	s.Contains(err.Error(), "wild")
}

func (s *WaysSuite) TestWaysListsEveryWay() {
	s.Equal([]Way{WayBestTwo, WayCareful, WayReckless}, Ways())
	s.Equal([]Way{"best-two", "careful", "reckless"}, Ways(), "sorted by name")
	for _, way := range Ways() {
		_, err := waysPicks(way, ladys, []int{3, 1})
		s.Require().NoError(err, way)
	}
}

// TestTheTopUpBreaksATieToTheLowerIndex: an authored way keeping the face 3,
// two dice showing 4 and 4, the game needing one kept: no die shows a 3, so
// the guard tops up with the best die, and with two alike it keeps index 0.
// Internal, because two equal faces tell the two dice apart only by index.
func (s *WaysSuite) TestTheTopUpBreaksATieToTheLowerIndex() {
	for name, low := range map[string]bool{"low wins": true, "high wins": false} {
		rules := tablegame.Rules{Dice: 2, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6}, Low: low}
		game := Game{Rules: rules, Ways: map[Way]WayDef{"threes": {KeepFaces: []int{3}}}}

		got, err := game.picksFor("threes", []int{4, 3})
		s.Require().NoError(err, name)
		s.Equal([]int{1}, got, "%s: the control, a 3 showing is kept by face", name)

		got, err = game.picksFor("threes", []int{4, 4})
		s.Require().NoError(err, name)
		s.Equal([]int{0}, got, "%s: two 4s and no 3, the tie goes to the lower index", name)
	}
}
