// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// RosterStatusLiveSuite is the roster's status activity and visuals with
// statuses live ([session.Config.StatusesLive]) and every creature holding
// statuses and no condition, so the roster reads what a body shows from the
// held statuses ([status.SheetRead.Seen]), never from conditions.
type RosterStatusLiveSuite struct {
	suite.Suite
	s *statusScene
}

func TestRosterStatusLiveSuite(t *testing.T) { suite.Run(t, new(RosterStatusLiveSuite)) }

func (s *RosterStatusLiveSuite) SetupTest() {
	s.s = launchRosterStatusScene(s.T(), true, fighter("alice", 40), fighter("bob", 40))
	for _, sheet := range s.s.chars.byID {
		sheet.Conditions = nil
	}
	for i := range s.s.sess.byID[s.s.run].NPCs {
		s.s.sess.byID[s.s.run].NPCs[i].Conditions = nil
	}
}

// TestAGuardGivenASwayingStatusIsReadSwayingFromHisStatuses: the guard given
// a status that says his body sways holds it as a status, and the player who
// sees him reads it on his row.
func (s *RosterStatusLiveSuite) TestAGuardGivenASwayingStatusIsReadSwayingFromHisStatuses() {
	s.s.say("alice", "guard-1", "sway-guard")
	for _, npc := range s.s.sess.byID[s.s.run].NPCs {
		if npc.ID == "guard-1" {
			s.Require().Empty(npc.Conditions, "precondition: the guard holds no condition")
			s.Require().NotEmpty(npc.Statuses, "the sway is held as a status")
		}
	}

	row := s.s.mustRow("bob", "guard-1")

	s.Equal(swayActivity, row.StatusActivityRef, "bob sees the guard sway, read from the guard's statuses")
	s.Equal("dnd5e:activities:thoughtful", row.DefaultActivityRef, "the authored default is unchanged beside it")
}
