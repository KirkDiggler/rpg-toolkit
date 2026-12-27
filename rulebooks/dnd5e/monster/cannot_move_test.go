// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// hold gives the monster a recipient half holding one cannot-move part.
// hold gives the monster the site's status that says it cannot move.
func (s *monsterHeldRaiseSuite) hold(application string) {
	s.give(application, "held")
}

func (s *monsterHeldRaiseSuite) cannotMove() *status.CannotMoveOutput {
	out, err := s.m.CannotMove()
	s.Require().NoError(err)
	return out
}

// Catches a monster's CannotMove that ignores its held statuses, or keeps
// answering after the hold ends.
func (s *monsterHeldRaiseSuite) TestAHoldTakesMovingFromTheMonster() {
	s.False(s.cannotMove().CannotMove, "a monster holding nothing may move")
	s.hold("application:hold")
	s.raise("application:feast", "2")
	held := s.cannotMove()
	s.True(held.CannotMove)
	s.Equal([]string{"Held"}, held.Sources, "a raise is not a hold")

	s.end("application:hold")
	s.False(s.cannotMove().CannotMove)
	s.Empty(s.cannotMove().Sources)
}
