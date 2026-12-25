// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// repeat_giving_two_givers_test.go: A SECOND GIVER'S GIVING IS ITS OWN, and
// what it does is the status's one word, not its link. Two cooks each say a
// line giving alice the same member-ended world status (not kept by its
// giver), raising her maximum hit points by 5; every sheet is on statuses.
// The link names the giver, so the second cook's giving reaches the rules
// and its again decides: "stacks" holds both and counts both, "one applies"
// holds both and counts one, "starts over" replaces every copy by name,
// "refused" is refused. The same cook giving again is the same holding.

// memberEndedMaxHP is a world status, ended on the member's rest, raising
// maximum hit points by 5, under the again word AGAIN.
const memberEndedMaxHP = `{"name":"Held","changes":[{"max_hit_points":5}],"maintenance":[{"ends_on":"rest"}],"again":"AGAIN"}`

// TwoGiversSuite gives a member-ended status from two cooks, once per again.
type TwoGiversSuite struct {
	suite.Suite
}

func TestTwoGiversSuite(t *testing.T) { suite.Run(t, new(TwoGiversSuite)) }

// run launches the two cooks with the status under again, every sheet on
// statuses, and answers alice's maximum hit points before any giving.
func (s *TwoGiversSuite) run(again string) (keptRun, int) {
	definition := strings.Replace(memberEndedMaxHP, "AGAIN", again, 1)
	r := twoGiversRunOf(s.T(), definition)
	return r, r.playedMaxHP(s.T())
}

// givers is the givers of alice's held copies of the status (the line's
// `held`), in order.
func (s *TwoGiversSuite) givers(r keptRun) []string {
	sheet, err := r.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	var out []string
	for _, held := range sheet.Statuses {
		if held.ID == "held" {
			giver, _ := held.With[status.GiverHole].(string)
			out = append(out, giver)
		}
	}
	return out
}

func (s *TwoGiversSuite) TestStacksHoldsBothAndCountsBoth() {
	r, initial := s.run("stacks")
	s.Require().NoError(r.speak())
	s.Require().Equal(initial+5, r.playedMaxHP(s.T()), "positive first: the first giving counts")

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(2, r.held(s.T(), "alice"), "both givings are held")
	s.Equal([]string{"cook", "other-cook"}, s.givers(r), "each under its own giver")
	s.Equal(initial+10, r.playedMaxHP(s.T()), "and both count")
}

func (s *TwoGiversSuite) TestOneAppliesHoldsBothAndCountsOne() {
	r, initial := s.run("one applies")
	s.Require().NoError(r.speak())
	s.Require().Equal(initial+5, r.playedMaxHP(s.T()))

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(2, r.held(s.T(), "alice"), "both givings are held")
	s.Equal(initial+5, r.playedMaxHP(s.T()), "one applies")
}

func (s *TwoGiversSuite) TestStartsOverReplacesEveryCopyByName() {
	r, initial := s.run("starts over")
	s.Require().NoError(r.speak())
	s.Require().Equal([]string{"cook"}, s.givers(r))

	s.Require().NoError(r.speakTo("other-cook"))

	s.Equal(1, r.held(s.T(), "alice"), "the second giving replaced the first")
	s.Equal([]string{"other-cook"}, s.givers(r), "and it is the second giver's")
	s.Equal(initial+5, r.playedMaxHP(s.T()))
}

func (s *TwoGiversSuite) TestRefusedIsRefused() {
	r, initial := s.run("refused")
	s.Require().NoError(r.speak())

	s.Require().NoError(r.speakTo("other-cook"), "the second giver's line is said, its giving answered held")

	s.Equal(1, r.held(s.T(), "alice"), "only the first giving is held")
	s.Equal([]string{"cook"}, s.givers(r))
	s.Equal(initial+5, r.playedMaxHP(s.T()), "and it counts once")
}

func (s *TwoGiversSuite) TestTheSameGiverAgainIsTheSameHolding() {
	r, initial := s.run("stacks")
	s.Require().NoError(r.speak())

	s.Require().NoError(r.speak())

	s.Equal(1, r.held(s.T(), "alice"), "one giver's second giving is the holding it gave")
	s.Equal(initial+5, r.playedMaxHP(s.T()))
}
