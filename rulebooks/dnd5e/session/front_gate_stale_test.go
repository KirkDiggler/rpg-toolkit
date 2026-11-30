// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// front_gate_stale_test.go is slice 8b of rpg-project#989 (rpg-project#1366):
// the stale reply at the front gate, played on the same site
// (testdata/the-front-gate-walk.yaml, used as it is) with the helpers of
// front_gate_walk_test.go. Each test is a top-level test of its own.

const staleWords = "They see you differently than when you looked; look again."

// FrontGateStaleReplySuite plays Test 1 of slice 8b.
type FrontGateStaleReplySuite struct{ FrontGateWalkSuite }

func TestFrontGateStaleReply(t *testing.T) { suite.Run(t, new(FrontGateStaleReplySuite)) }

// FrontGateLookAgainSuite plays Test 2 of slice 8b.
type FrontGateLookAgainSuite struct{ FrontGateWalkSuite }

func TestFrontGateLookAgain(t *testing.T) { suite.Run(t, new(FrontGateLookAgainSuite)) }

// read is the row a member is offered now for one line said to one guard: what
// a client reads off its menu and keeps.
func (s *FrontGateWalkSuite) read(mgr *session.Manager, member, guard, option string) session.SpeakOptionRow {
	s.T().Helper()
	panel, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	for _, d := range panel.Declarations {
		for _, row := range d.SpeakOptions {
			if row.Target == guard && row.OptionID == option && row.Available {
				return row
			}
		}
	}
	s.FailNow("the line is not offered", "%s is not offered %s from %s", member, option, guard)
	return session.SpeakOptionRow{}
}

// bobWarnsTheParty is bob's one false claim, which the guards answer by warning
// the party: what each guard has noted about alice changes with it.
func (s *FrontGateWalkSuite) bobWarnsTheParty(mgr *session.Manager) {
	s.T().Helper()
	out := s.say(mgr, "bob", "gate-1", gateGuest)
	s.Require().False(out.Beaten, "bob's claim fails (total %d against DC %d)", out.Total, out.DC)
}

// Test 1 (slice 8b). Catches a reply admitted although they see her
// differently than when she looked: alice reads `troupe` at gate-1 and keeps
// the row; bob fails `guest` and the guards warn the party; alice sends her
// kept reply at the revision she read. It is ErrStaleOption with the words a
// player is shown, and nothing happened: no Held, no clock tick, nothing new
// told to her.
func (s *FrontGateStaleReplySuite) TestAReplyIsRefusedWhenTheyNowSeeHerDifferently() {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")
	kept := s.read(mgr, "alice", "gate-1", gateTroupe)
	s.NotZero(kept.Revision, "a line said to a creature always has a revision")

	s.bobWarnsTheParty(mgr)
	roundBefore, toldBefore := s.worldRound(mgr), s.told(mgr, "alice")

	out, err := mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "gate-1", OptionID: gateTroupe, Revision: kept.Revision,
	})
	s.Require().ErrorIs(err, session.ErrStaleOption, "her reply is refused: they see her differently now")
	s.Contains(err.Error(), staleWords)
	s.Equal(staleWords, session.ErrStaleOption.Error())
	s.Nil(out)

	s.Zero(s.heldRows("alice", "Held"), "nothing was rolled, so she is not held")
	s.Equal(roundBefore, s.worldRound(mgr), "the world's clock did not move")
	s.Equal(toldBefore, s.told(mgr, "alice"), "she was told nothing new")
}

// Test 2 (slice 8b). Catches a refused reply that is never offered again, or
// offered at the old revision: after the refusal alice reads her lines again,
// `troupe` is offered at another revision, she sends it, it fails, and she is
// held (the second false claim the guards heard from a party they warned).
func (s *FrontGateLookAgainSuite) TestSheLooksAgainAndItIsAsThingsAreNow() {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")
	kept := s.read(mgr, "alice", "gate-1", gateTroupe)
	s.bobWarnsTheParty(mgr)

	_, err := mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "gate-1", OptionID: gateTroupe, Revision: kept.Revision,
	})
	s.Require().ErrorIs(err, session.ErrStaleOption)

	again := s.read(mgr, "alice", "gate-1", gateTroupe)
	s.NotEqual(kept.Revision, again.Revision, "it is offered at what is true now")
	out, err := mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "gate-1", OptionID: gateTroupe, Revision: again.Revision,
	})
	s.Require().NoError(err)
	s.False(out.Beaten, "the claim fails (total %d against DC %d)", out.Total, out.DC)
	s.Equal(1, s.heldRows("alice", "Held"), "the second false claim the guards heard from a party they warned")
}
