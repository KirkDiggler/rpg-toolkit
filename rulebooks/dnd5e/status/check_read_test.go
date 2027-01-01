// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CheckReadSuite is the ability check as a question ([status.Check],
// rpg-project#1949): the facts it is asked with ([status.CheckFacts]) and
// what held statuses add to it ([status.ReadCheck]), read here the way the
// sheet reads it and the roll's check door will.
type CheckReadSuite struct {
	suite.Suite
	held    []status.Data
	numbers map[string]int
}

func TestCheckReadSuite(t *testing.T) { suite.Run(t, new(CheckReadSuite)) }

func (s *CheckReadSuite) SetupTest() {
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: "jack_of_all_trades"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	s.held = []status.Data{data}
	s.numbers = map[string]int{"proficiency": 3, status.NumberHalfProficiency: 1}
}

// A check without proficiency gets half the proficiency bonus, named; one
// with it gets nothing.
func (s *CheckReadSuite) TestJackAddsOnlyWithoutProficiency() {
	out, err := status.RulebookCheck(s.held, s.numbers, status.CheckFacts(status.Dex, false))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}, out)

	out, err = status.RulebookCheck(s.held, s.numbers, status.CheckFacts(status.Dex, true))
	s.Require().NoError(err)
	s.Empty(out, "never stacked with proficiency")
}

// An asker that cannot say whether the check adds the proficiency bonus
// gets no bonus: the read refuses, naming the fact, rather than guessing.
func (s *CheckReadSuite) TestAnUnsaidProficiencyFailsClosed() {
	out, err := status.RulebookCheck(s.held, s.numbers, effects.Facts{status.FacetAbility: status.Dex})
	s.Require().Error(err)
	s.Contains(err.Error(), "proficient")
	s.Nil(out)

	held, err := status.RulebookGame().LoadHeld(s.held)
	s.Require().NoError(err)
	said := held.Ask(effects.Event{Subject: status.Check,
		Facts: effects.Facts{status.FacetAbility: status.Dex}, Numbers: s.numbers})
	s.Require().Len(said, 1)
	s.Equal(effects.Depends, said[0].State, "the roll's courier refuses a Depends (law 9): never a wrong bonus")
}

// Initiative reads the same number: half the proficiency bonus.
func (s *CheckReadSuite) TestJackAddsToInitiative() {
	limits, err := status.RulebookLimits(s.held, s.numbers)
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}, limits.Initiative)
}
