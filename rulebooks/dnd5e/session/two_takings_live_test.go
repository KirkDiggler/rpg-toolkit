// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// TwoTakingsLiveSuite is one check that takes two offered dice, on statuses.
type TwoTakingsLiveSuite struct{ waitingCheckBase }

func TestTwoTakingsLiveSuite(t *testing.T) {
	suite.Run(t, &TwoTakingsLiveSuite{waitingCheckBase{live: true}})
}

// TestEachTakingIsToldUnderItsOwnName: alice's appeal asks about her
// Guidance die and then her Bardic Inspiration die, and she takes both. Each
// taking is told, to her and to bob who sees her, as its own activation under
// its own status's name: the second is Bardic Inspiration, never the first's
// Guidance carried over from the act's earlier segment.
func (s *TwoTakingsLiveSuite) TestEachTakingIsToldUnderItsOwnName() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().True(out.Paused, "alice is asked about her first die")
	s.answerAs("alice", session.Take(""))
	s.answerAs("alice", session.Take(""))

	for _, reader := range []string{"alice", "bob"} {
		told, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: reader})
		s.Require().NoError(err)
		var taken []string
		for _, act := range told.Acts {
			if activated, ok := act.Body.(session.ActivateAct); ok && act.Verb == "speak" {
				taken = append(taken, activated.Ability.Name)
			}
		}
		s.Equal([]string{"Guidance", "Bardic Inspiration"}, taken, "%s is told each taking by its own name", reader)
	}
}
