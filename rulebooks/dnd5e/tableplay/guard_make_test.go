// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S24b. A guard's row names the move and says its own pick and faces. The cup of
// guard-a is [3 3 5 2 6], the 3 is worth 0 and low wins; every list is a
// placeholder of ours.

func (s *GuardTurnSuite) makeRow(row string) *scriptTeller {
	return answering("guard-a", tableplay.MomentRolled, row)
}

func (s *GuardTurnSuite) TestARowsMakePalmsTheDieItPicksToTheFirstListedFaceItIsNotShowing() {
	// lowest by value is the first 3 (worth 0): the first listed face it is not showing is the 1.
	c := s.checker()
	t := s.makeRow(`{"make":{"Palm":{"pick":"lowest","to":[3,1]}},"keep":{"best":5}}`)
	data := newTable(s.T(), s.settings(nil), "ana", "bo")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(c, doorFor(data, map[string]int{"ana": 1000, "bo": 1000}), nil),
		Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}), Teller: t,
	})
	s.Require().NoError(err)
	turned := stepsOf(out.Steps, tableplay.StepTurned)
	s.Require().Len(turned, 1, "positive first: the row made its move")
	s.Equal(1, turned[0].Die, "the first die: the lowest by value, ties to the lower index")
	s.Equal(3, turned[0].From)
	s.Equal(1, turned[0].To, "the first listed face it was not already showing")
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "one roll of his skill, through the Checker")
}

func (s *GuardTurnSuite) TestARowThatPicksTheHighestDieTakesTheSixNotTheFace() {
	c := s.checker()
	t := s.makeRow(`{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":5}}`)
	data := newTable(s.T(), s.settings(nil), "ana", "bo")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(c, doorFor(data, map[string]int{"ana": 1000, "bo": 1000}), nil),
		Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}), Teller: t,
	})
	s.Require().NoError(err)
	turned := stepsOf(out.Steps, tableplay.StepTurned)
	s.Require().Len(turned, 1)
	s.Equal(5, turned[0].Die, "the 6 is the highest value")
	s.Equal(3, turned[0].To)
}

func (s *GuardTurnSuite) TestARowWhoseDiceAllShowAListedFaceMakesNoTurnAndRollsNothing() {
	c := s.checker()
	t := s.makeRow(`{"make":{"Palm":{"pick":"any","to":[3,5,2,6]}},"keep":{"best":5}}`)
	data := newTable(s.T(), s.settings(nil), "ana", "bo")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(c, doorFor(data, map[string]int{"ana": 1000, "bo": 1000}), nil),
		Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil}), Teller: t,
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(stepsOf(out.Steps, tableplay.StepKept), "positive first: he played his go")
	s.Empty(stepsOf(out.Steps, tableplay.StepTurned))
	s.Zero(countSkill(c, "guard-a", "sleight-of-hand"), "nothing rolled")
}
