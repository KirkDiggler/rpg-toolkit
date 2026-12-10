// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func (s *GuardTurnSuite) palmSettings() tableplay.Settings {
	return s.settings(func(x *tableplay.Settings) { writePalms(x, tableplay.PalmSpec{Name: "Palm", Uses: 2}) })
}

// A guard's palm is paid through the Door as a player's is: the same move
// through the same door.
func (s *GuardTurnSuite) TestAGuardPaysOneUseFromTheGamesBudgetForHisPalm() {
	c := s.checker()
	out, err := s.deal(s.palmSettings(), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	s.Require().Len(stepsOf(out.Steps, tableplay.StepTurned), 1)

	var palm []doorCall
	for _, call := range s.door.log {
		if call.Op == "pay" && call.Key == "Palm" {
			palm = append(palm, call)
		}
	}
	s.Require().Len(palm, 1, "one use, one payment")
	s.Equal("guard-a", palm[0].Member)
	s.Equal(map[resources.ResourceKey]int{"Palm-uses": 1}, palm[0].Pools)
	s.True(palm[0].BudgetHas)
	s.Equal(2, palm[0].Left)
	s.Equal(1, palm[0].After, "the score went down by exactly one")
}

// A guard the Door will not pay for a palm makes no turn, and the player's
// verb goes on, as when no turn is left.
func (s *GuardTurnSuite) TestAGuardTheDoorRefusesDoesNotPalmAndTheVerbSucceeds() {
	// positive first: the same hand with the Door willing, the guard turns.
	_, err := s.deal(s.palmSettings(), "sly", s.checker(), turnedRoll(), "ana", "bo")
	s.Require().NoError(err)

	data := newTable(s.T(), s.palmSettings(), "ana", "bo")
	s.next = doorFor(data, map[string]int{"ana": 1000, "bo": 1000})
	s.next.cannotKey = map[string]bool{"Palm": true}
	c := s.checker()
	// no turn: he keeps from the faces he rolled, [3 3 5 2 6] -> [3 3 2], then rolls two.
	out, err := s.deal(s.palmSettings(), "sly", c, []rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {2, 6, []int{3, 3}, nil}}, "ana", "bo")
	s.Require().NoError(err)
	s.Empty(stepsOf(out.Steps, tableplay.StepTurned), "no die was turned")
	s.Zero(countSkill(c, "guard-a", "sleight-of-hand"), "no skill roll was drawn")
	for _, call := range s.door.log {
		s.False(call.Op == "pay" && call.Key == "Palm", "no use was paid")
	}
	asked := false
	for _, call := range s.door.log {
		if call.Op == "can" && call.Key == "Palm" {
			asked = true
			s.Equal(2, call.Left, "the use was left unspent")
		}
	}
	s.True(asked, "the Door was asked whether it would pay")
}
