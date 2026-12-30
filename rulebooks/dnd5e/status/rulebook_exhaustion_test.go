// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ExhaustionSuite holds the rulebook's exhaustion: one status that carries
// its level in its own pool, raised by each giving and lowered by a long
// rest (rpg-project#1991).
type ExhaustionSuite struct {
	suite.Suite
	game *status.Game
}

func TestExhaustionSuite(t *testing.T) { suite.Run(t, new(ExhaustionSuite)) }

var exhaustionID = refs.Statuses.Exhaustion().ID

func (s *ExhaustionSuite) SetupTest() {
	s.game = status.RulebookGame()
}

// give is one giving of exhaustion to a creature holding held, in the
// courier's order (resolution's courier.give): the recipient is asked Given
// for a Stop, then hears Given, then takes the status. A held exhaustion
// hears the giving even though its Again ignores the second copy, so the
// giving raises its level.
func (s *ExhaustionSuite) give(held status.Held) status.Held {
	given := event(status.Given, facts{status.FacetStatus: effects.Value(exhaustionID), status.FacetGiver: "the road"})
	s.Require().Empty(status.Of[status.Stop](asked(held, given)), "nothing stops exhaustion")
	_, held, gone := held.Hear(given)
	s.Require().Empty(gone)
	_, held, gone = took(s.T(), held, given_(s.T(), s.game))
	s.Require().Empty(gone)
	return held
}

// given_ is exhaustion given from g with nothing.
func given_(t *testing.T, g *status.Game) status.Status {
	t.Helper()
	return given(t, g, exhaustionID, nil)
}

// at is a creature holding exhaustion given n times.
func (s *ExhaustionSuite) at(n int) status.Held {
	var held status.Held
	for range n {
		held = s.give(held)
	}
	return held
}

// level is the one held exhaustion's level.
func (s *ExhaustionSuite) level(held status.Held) int {
	s.Require().Equal([]string{exhaustionID}, heldNames(held), "exhaustion is held once")
	return held[0].Resources["level"].Have
}

func (s *ExhaustionSuite) mode(held status.Held, subject effects.Subject) effects.Value {
	return rollMode(asked(held, event(subject, nil)))
}

// modes is every Mode held answers on subject: none means it adds nothing.
func (s *ExhaustionSuite) modes(held status.Held, subject effects.Subject) []status.Mode {
	return status.Of[status.Mode](asked(held, event(subject, nil)))
}

func (s *ExhaustionSuite) cannotMove(held status.Held) bool {
	for _, c := range status.Of[status.Cannot](asked(held, event(status.Can, facts{status.FacetWhat: status.CanMove}))) {
		for _, what := range c.What {
			if what == status.CanMove {
				return true
			}
		}
	}
	return false
}

func (s *ExhaustionSuite) TestTheRulebookHasExhaustion() {
	s.True(s.game.Has(exhaustionID))
}

func (s *ExhaustionSuite) TestExhaustionGivenOnceIsLevelOneWithDisadvantageOnChecks() {
	held := s.at(1)
	s.Equal(1, s.level(held))
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "a check")
	s.Empty(s.modes(held, status.Save), "a save")
	s.Empty(s.modes(held, status.Attack), "an attack")
}

// E0: a second giving raises the held one's level with no new word, by
// Again ignore and the held one hearing Given.
func (s *ExhaustionSuite) TestASecondExhaustionAddsALevel() {
	held := s.at(2)
	s.Equal(2, s.level(held))
}

func (s *ExhaustionSuite) TestExhaustionAtThreeGivesDisadvantageOnAttacksAndSaves() {
	held := s.at(3)
	s.Equal(3, s.level(held))
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Attack), "an attack")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Save), "a save")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "a check")
}

// The guard on the "3+" gate: level 2 adds nothing to attacks and saves.
func (s *ExhaustionSuite) TestExhaustionAtTwoDoesNotTouchAttacksOrSaves() {
	held := s.at(2)
	s.Empty(s.modes(held, status.Attack), "an attack")
	s.Empty(s.modes(held, status.Save), "a save")
}

func (s *ExhaustionSuite) TestExhaustionAtFiveCannotMove() {
	s.False(s.cannotMove(s.at(4)), "level 4 still moves")
	held := s.at(5)
	s.Equal(5, s.level(held))
	s.True(s.cannotMove(held), "level 5 cannot move")
}

func (s *ExhaustionSuite) TestExhaustionStopsAtSix() {
	held := s.at(7)
	s.Equal(6, s.level(held))
}

func (s *ExhaustionSuite) TestALongRestLowersExhaustionByOne() {
	held := s.at(3)
	_, held, gone := held.Hear(event(status.LongRest, nil))
	s.Empty(gone)
	s.Equal(2, s.level(held))
	s.Empty(s.modes(held, status.Attack), "attacks lose disadvantage")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "checks keep it")
}

func (s *ExhaustionSuite) TestALongRestAtLevelOneEndsExhaustion() {
	_, held, gone := s.at(1).Hear(event(status.LongRest, nil))
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: exhaustionID, Why: status.ReasonRested}}, gone)
}

func (s *ExhaustionSuite) TestAShortRestLeavesExhaustion() {
	_, held, gone := s.at(3).Hear(event(status.ShortRest, nil))
	s.Empty(gone)
	s.Equal(3, s.level(held))
}

func (s *ExhaustionSuite) TestSaveAndLoadKeepsTheLevel() {
	held := s.at(4)
	data, err := status.ToData(held[0])
	s.Require().NoError(err)
	loaded, err := s.game.Load(&status.LoadInput{Saved: data})
	s.Require().NoError(err)
	s.Equal(held[0], loaded.Status)
	again := status.Held{loaded.Status}
	s.Equal(4, s.level(again))
	s.Equal(status.ModeDisadvantage, s.mode(again, status.Attack), "level 4 still has disadvantage on attacks")
	s.True(s.cannotMove(s.give(again)), "and one more giving reaches level 5")
}
