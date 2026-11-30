// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// front_gate_with_them_test.go is slice 8j of rpg-project#989 (rpg-project#1376):
// the one who comes after is offered "I'm with the ones you just let in."
// because a guard has let SOMEONE through, on the same site
// (testdata/the-front-gate-walk.yaml) with the helpers of
// front_gate_walk_test.go. Each test is a top-level test of its own.

const (
	gateWithThem    = "with-them"
	gateWithThemYes = "Go on, then. Keep up with your own next time."
)

// FrontGateWithThemNobodySuite plays Test 1 of slice 8j.
type FrontGateWithThemNobodySuite struct{ FrontGateWalkSuite }

func TestFrontGateWithThemNobody(t *testing.T) {
	suite.Run(t, new(FrontGateWithThemNobodySuite))
}

// FrontGateWithThemOfferSuite plays Test 2 of slice 8j.
type FrontGateWithThemOfferSuite struct{ FrontGateWalkSuite }

func TestFrontGateWithThemOffer(t *testing.T) {
	suite.Run(t, new(FrontGateWithThemOfferSuite))
}

// FrontGateWithThemSaysItSuite plays Test 3 of slice 8j.
type FrontGateWithThemSaysItSuite struct{ FrontGateWalkSuite }

func TestFrontGateWithThemSaysIt(t *testing.T) {
	suite.Run(t, new(FrontGateWithThemSaysItSuite))
}

// aliceIsLetThrough is the scene of TestAClaimThatHoldsAdmitsOnlyThoseHeSaw up
// to her claim: bob stays on the road, unseen; alice walks into the yard and
// says `sparring` to gate-1, and it holds.
func (s *FrontGateWalkSuite) aliceIsLetThrough() *session.Manager {
	s.T().Helper()
	mgr := s.launch("alice", "bob")
	s.Equal(encounter.RegionID("road"), s.regionOf(mgr, "bob"), "bob stays on the road, out of sight")
	walked := s.walkThrough(mgr, "alice", gateRoadToYard...)
	s.Require().Equal(session.MovementCompleted, walked.Status, "alice walks into the yard: %s", walked.StopReason)
	out := s.say(mgr, "alice", "gate-1", gateSparring)
	s.Require().True(out.Beaten, "the claim holds (total %d)", out.Total)
	return mgr
}

// Test 1 (slice 8j). Catches a line offered when nobody has been let through:
// alice and bob stand beside the guards and neither is offered `with-them` by
// either guard.
func (s *FrontGateWithThemNobodySuite) TestNobodyLetThroughNoLine() {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")
	for _, who := range []string{"alice", "bob"} {
		for _, guard := range []string{"gate-1", "gate-2"} {
			s.False(s.offered(mgr, who, guard)[gateWithThem], "%s is not offered %s by %s: nobody was let through", who, gateWithThem, guard)
		}
	}
}

// Test 2 (slice 8j). Catches the line offered to the one who was let through,
// or not offered to the one who was not: alice is let through; bob walks up
// and is offered `with-them` by both guards (both heard her claim), beside
// the three he could always say; alice is offered it by neither.
func (s *FrontGateWithThemOfferSuite) TestTheOneWhoComesAfterIsOffered() {
	mgr := s.aliceIsLetThrough()

	path := append(append([]spatial.Position{}, gateRoadToYard[:4]...), gateBobAt)
	up := s.walk(mgr, "bob", path...)
	// What happens today: both guards are `posted` by now (`admitting` returns
	// to `posted` on the turn), so bob's walk up IS stopped by the hail.
	s.Require().Equal(session.MovementStopped, up.Status, "bob's walk up is stopped by a hail")
	s.ElementsMatch([]string{"gate-1", "gate-2"}, up.Hailed, "both guards hail him")
	end := s.walkThrough(mgr, "bob", path[len(up.Steps):]...)
	s.Require().Equal(session.MovementCompleted, end.Status, "bob walks up beside the guards: %s", end.StopReason)
	s.Require().Equal(gateBobAt, s.where(mgr, "bob"))

	for _, guard := range []string{"gate-1", "gate-2"} {
		got := s.offered(mgr, "bob", guard)
		for _, id := range []string{gateWithThem, gateGuest, gateTroupe, gateSparring} {
			s.True(got[id], "bob is offered %q by %s", id, guard)
		}
		s.False(s.offered(mgr, "alice", guard)[gateWithThem], "alice, who was let through, is not offered %s by %s", gateWithThem, guard)
	}
}

// Test 3 (slice 8j). Catches a claim that holds but admits no one: with alice
// through the door, bob says `with-them` to gate-1; it holds, the guard
// answers, bob walks into the hall, and the line is no longer offered to him.
func (s *FrontGateWithThemSaysItSuite) TestHeSaysItAndIsLetThrough() {
	mgr := s.aliceIsLetThrough()
	in := s.walkThrough(mgr, "alice", append(append([]spatial.Position{}, gateToTheDoor...), gateIntoTheHall)...)
	s.Require().Equal(session.MovementCompleted, in.Status, "alice walks through the door: %s", in.StopReason)

	up := s.walkThrough(mgr, "bob", gateRoadToYard...)
	s.Require().Equal(session.MovementCompleted, up.Status, "bob walks up: %s", up.StopReason)
	s.Require().True(s.offered(mgr, "bob", "gate-1")[gateWithThem], "bob is offered the line")

	out := s.say(mgr, "bob", "gate-1", gateWithThem)
	s.Equal(1, out.DC)
	s.True(out.Beaten, "the claim holds (total %d)", out.Total)
	s.Contains(s.told(mgr, "bob"), "say:gate-1:"+gateWithThemYes, "the guard answers the claim that held")

	// alice stands one cell on, at gateIntoTheHall, so bob stops inside the door.
	through := s.walkThrough(mgr, "bob", gateToTheDoor...)
	s.Equal(session.MovementCompleted, through.Status, "bob walks through the door into the hall: %s", through.StopReason)
	s.Equal(gateDoorway, s.where(mgr, "bob"))
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "bob"))
	s.False(s.offered(mgr, "bob", "gate-1")[gateWithThem], "he was let through: the line is not offered again")
}
