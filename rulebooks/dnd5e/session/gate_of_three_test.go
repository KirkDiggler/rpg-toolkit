// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// gate_of_three_test.go is slice 8p of rpg-project#989 (rpg-project#1383): the
// castle's gate on a site of its own, testdata/the-gate-of-three-walk.yaml,
// played through a real Manager with the front gate's helpers. The engine's
// rules (who catches a line's words, which routine gives) are tested in the
// encounter on small fixtures; these four scenes say what THIS module adds:
// the launch carries a second routine's outcomes, and this site plays as its
// header says. Every d20 is a 20: the DC 30 claims fail, the DC 1 claims hold.

const (
	threeHailGate1   = "Easy there, friend. What brings you to the gate?"
	threeHailGate2   = "Hold up. State your business at the gate."
	threeHailCaptain = "You there. Nobody passes this gate without my say. Speak."
	threeStraggler   = "straggler"
	threeWithThem    = "with-them"
	threeFriends     = "friends-inside"
	threeVouch       = "vouch"
	threeGuest       = "guest"
	threeWayIn       = "the-way-in"
)

// gateOfThreeBase holds the helpers of the four scenes; it has no test of its
// own, so each top-level suite below plays exactly one.
type gateOfThreeBase struct{ FrontGateWalkSuite }

// launchThree starts the gate of three fresh with the party, each on the road.
func (s *gateOfThreeBase) launchThree(party ...string) *session.Manager {
	raw, err := os.ReadFile("testdata/the-gate-of-three-walk.yaml")
	s.Require().NoError(err, "the site file is there")
	return s.launchRaw(raw, worldFile("testdata/the-gate-of-three-walk.yaml"), party...)
}

// entered says whether the record holds a creature's routine entering a state:
// the body's [encounter.BeatState] when role is "", else the
// [encounter.BeatRoleState] of that role instance (the second routine's).
func (s *gateOfThreeBase) entered(mgr *session.Manager, member, role, to string) bool {
	s.T().Helper()
	read, err := mgr.Record(context.Background(), &session.RecordReadInput{Session: "sess"})
	s.Require().NoError(err)
	beat := encounter.BeatState
	if role != "" {
		beat = encounter.BeatRoleState
	}
	for _, e := range recordOf(read.Events, beat) {
		var f struct {
			Member string `json:"member"`
			Role   string `json:"role"`
			To     string `json:"to"`
		}
		s.Require().NoError(json.Unmarshal(e.Fields, &f))
		if f.Member == member && f.Role == role && f.To == to {
			return true
		}
	}
	return false
}

// toTheYard walks a member from the road to the yard, clicked again at each
// hail, and returns what the walk said.
func (s *gateOfThreeBase) toTheYard(mgr *session.Manager, member string, cell spatial.Position) {
	s.T().Helper()
	path := append(append([]spatial.Position{}, gateRoadToYard[:4]...), cell)
	out := s.walkThrough(mgr, member, path...)
	s.Require().Equal(session.MovementCompleted, out.Status, "%s walks into the yard: %s", member, out.StopReason)
	s.Require().Equal(cell, s.where(mgr, member))
}

// sparringThrough is alice's claim that holds and her walk through the door.
func (s *gateOfThreeBase) sparringThrough(mgr *session.Manager) {
	s.T().Helper()
	s.toTheYard(mgr, "alice", gateAliceAt)
	said := s.say(mgr, "alice", "gate-1", gateSparring)
	s.Require().True(said.Beaten, "the claim holds")
	in := s.walkThrough(mgr, "alice", append(append([]spatial.Position{}, gateToTheDoor...), gateIntoTheHall)...)
	s.Require().Equal(session.MovementCompleted, in.Status, "alice walks past every post: %s", in.StopReason)
	s.Require().Equal(gateIntoTheHall, s.where(mgr, "alice"))
}

// the three speakers' lines a claim is one of, for offered-exactly checks.
var threeLines = []string{gateGuest, gateTroupe, gateSparring, gateQuietly, gateNeverLive, threeVouch, threeStraggler, threeWithThem, threeFriends, threeWayIn}

// offeredOnly asserts the member is offered exactly want by the speaker.
func (s *gateOfThreeBase) offeredOnly(mgr *session.Manager, member, speaker string, want ...string) {
	s.T().Helper()
	got := s.offered(mgr, member, speaker)
	wanted := map[string]bool{}
	for _, id := range want {
		wanted[id] = true
	}
	for _, id := range threeLines {
		s.Equal(wanted[id], got[id], "%s from %s: %q offered should be %v (offered %v)", member, speaker, id, wanted[id], got)
	}
}

// GateOfThreeLoadsSuite plays Test 1.
type GateOfThreeLoadsSuite struct{ gateOfThreeBase }

func TestGateOfThreeLoads(t *testing.T) { suite.Run(t, new(GateOfThreeLoadsSuite)) }

// Test 1. Catches a site the compiler or the content check refuses, or one a
// launch refuses (a launch that drops the second routine's outcomes is
// refused: the lines require what nothing gives).
func (s *GateOfThreeLoadsSuite) TestTheSiteLoadsAndTheContentCheckTakesIt() {
	raw, err := os.ReadFile("testdata/the-gate-of-three-walk.yaml")
	s.Require().NoError(err)
	compiled, err := dungeonspec.Load(raw)
	s.Require().NoError(err, "the site compiles")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled, World: worldFile("testdata/the-gate-of-three-walk.yaml")})
	s.Require().NoError(err)
	s.Empty(checked.Refusals, "the site as written passes")
	s.launchThree("alice", "bob")
}

// GateOfThreeFalseClaimsSuite plays Test 2.
type GateOfThreeFalseClaimsSuite struct{ gateOfThreeBase }

func TestGateOfThreeFalseClaims(t *testing.T) { suite.Run(t, new(GateOfThreeFalseClaimsSuite)) }

// Test 2. Catches a gate routine that gives nothing (no warning, no hold), a
// failed claim's note that stays with the one it was said to, and a speaker
// who does not hail in his own words. Three speakers hail in order as alice
// reaches each; she fails `troupe` at gate-1 and it is gone at every speaker
// who caught it; `guest` to the captain holds her; she goes quietly.
func (s *GateOfThreeFalseClaimsSuite) TestTwoFalseClaimsAtTwoSpeakers() {
	mgr := s.launchThree("alice")
	baseline := s.told(mgr, "alice")

	first := s.walk(mgr, "alice", gateRoadToYard...)
	s.Equal(session.MovementStopped, first.Status, "the first hail stops her walk")
	s.Equal(spatial.Position{X: -5, Y: 10}, s.where(mgr, "alice"), "after four steps, the first cell within two of gate-1 and gate-2")
	s.Len(first.Steps, 4)
	s.Equal([]string{"gate-1", "gate-2"}, first.Hailed, "gate-1 and then gate-2 hail her; the captain is three cells off")
	rest := s.walk(mgr, "alice", gateRoadToYard[4:]...)
	s.Equal(session.MovementCompleted, rest.Status, "the captain's hail ends the walk where it was going")
	s.Equal([]string{"captain"}, rest.Hailed)
	s.Equal(gateAliceAt, s.where(mgr, "alice"))
	s.Equal([]string{"say:gate-1:" + threeHailGate1, "say:gate-2:" + threeHailGate2, "say:captain:" + threeHailCaptain},
		since(s.told(mgr, "alice"), baseline), "each speaker's own words, in that order, and nothing else")
	for _, speaker := range []string{"gate-1", "gate-2"} {
		s.offeredOnly(mgr, "alice", speaker, gateTroupe, gateSparring)
	}
	s.offeredOnly(mgr, "alice", "captain", gateGuest, gateTroupe, gateSparring)

	said := s.say(mgr, "alice", "gate-1", gateTroupe)
	s.False(said.Beaten, "troupe fails (total %d against DC %d)", said.Total, said.DC)
	for _, speaker := range []string{"gate-1", "gate-2"} {
		s.True(s.entered(mgr, speaker, "", "alert"), "%s's own routine entered alert", speaker)
		s.True(s.entered(mgr, speaker, "gate", "warning"), "%s's gate routine entered warning", speaker)
		s.offeredOnly(mgr, "alice", speaker, gateSparring)
	}
	s.offeredOnly(mgr, "alice", "captain", gateGuest, gateSparring)

	guest := s.say(mgr, "alice", "captain", threeGuest)
	s.False(guest.Beaten, "guest fails (total %d against DC %d)", guest.Total, guest.DC)
	s.Equal(1, s.heldRows("alice", "Held"), "the second false claim holds her")
	s.requireHeld(mgr, "alice", gateBobAt)

	s.say(mgr, "alice", "gate-1", gateQuietly)
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she is in the cells in that line")
}

// GateOfThreeLatecomerSuite plays Test 3.
type GateOfThreeLatecomerSuite struct{ gateOfThreeBase }

func TestGateOfThreeLatecomer(t *testing.T) { suite.Run(t, new(GateOfThreeLatecomerSuite)) }

// Test 3. Catches a latecomer weighed as a claim, a line whose note is kept
// by the one it was said to, a post that bars one who was let by, and a
// captain who stays at the gate. Fresh run; bob stays on the road while alice
// is let through; his three lines; `with-them` holds and both guards let him
// by.
func (s *GateOfThreeLatecomerSuite) TestALatecomerIsLetThroughAndTheCaptainNeverHeard() {
	mgr := s.launchThree("alice", "bob")
	s.sparringThrough(mgr)
	s.True(s.entered(mgr, "captain", "", "in-hall"), "the captain's own routine entered in-hall")
	captain := s.where(mgr, "captain")
	s.Equal(spatial.Position{X: 2, Y: 3}, captain, "he left the gate for the hall in the very turn alice was admitted: no walking or waiting by alice was needed")
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "captain"))

	s.toTheYard(mgr, "bob", gateBobAt)
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredOnly(mgr, "bob", guard, threeStraggler, threeWithThem, threeFriends)
	}
	said := s.say(mgr, "bob", "gate-1", threeWithThem)
	s.True(said.Beaten, "with-them holds")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredOnly(mgr, "bob", guard, threeVouch)
	}
	toTheHall := []spatial.Position{{X: -4, Y: 9}, {X: -3, Y: 9}, {X: -2, Y: 8}, {X: -2, Y: 7}, {X: -3, Y: 7}, {X: -3, Y: 6}, {X: -3, Y: 5}, {X: -3, Y: 4}}
	in := s.walkThrough(mgr, "bob", toTheHall...)
	s.Equal(session.MovementCompleted, in.Status, "gate-1 and gate-2, who caught the words, let him by: %s", in.StopReason)
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "bob"))

}

// GateOfThreeCaptainSuite plays Test 3's end.
type GateOfThreeCaptainSuite struct{ gateOfThreeBase }

func TestGateOfThreeTheCaptainNeverHeard(t *testing.T) { suite.Run(t, new(GateOfThreeCaptainSuite)) }

// Test 3, the captain. Catches a captain who caught a latecomer's words from
// the hall. The captain stands at (2,3), farther in than the voice carries
// from the yard through the open door. alice walks to (1,3) and bob to (2,4),
// each beside him: he offers `the-way-in` to alice, who he noted admitted,
// and to bob not, and the record holds no `admitted` he recognized about bob.
func (s *GateOfThreeCaptainSuite) TestTheCaptainNeverHeardTheLatecomer() {
	mgr := s.launchThree("alice", "bob")
	s.sparringThrough(mgr)
	s.toTheYard(mgr, "bob", gateBobAt)
	s.True(s.say(mgr, "bob", "gate-1", threeWithThem).Beaten)
	toTheHall := []spatial.Position{{X: -4, Y: 9}, {X: -3, Y: 9}, {X: -2, Y: 8}, {X: -2, Y: 7}, {X: -3, Y: 7}, {X: -3, Y: 6}, {X: -3, Y: 5}, {X: -3, Y: 4}}
	s.Require().Equal(session.MovementCompleted, s.walkThrough(mgr, "bob", toTheHall...).Status)
	alice := s.walkThrough(mgr, "alice", []spatial.Position{{X: -2, Y: 5}, {X: -1, Y: 5}, {X: 0, Y: 4}, {X: 1, Y: 3}}...)
	s.Require().Equal(session.MovementCompleted, alice.Status, alice.StopReason)
	bob := s.walkThrough(mgr, "bob", []spatial.Position{{X: -2, Y: 4}, {X: -1, Y: 4}, {X: 0, Y: 4}, {X: 1, Y: 4}, {X: 2, Y: 4}}...)
	s.Require().Equal(session.MovementCompleted, bob.Status, bob.StopReason)
	s.Equal(spatial.Position{X: 2, Y: 3}, s.where(mgr, "captain"))
	s.offeredOnly(mgr, "alice", "captain", threeWayIn)
	s.offeredOnly(mgr, "bob", "captain")
	read, err := mgr.Record(context.Background(), &session.RecordReadInput{Session: "sess"})
	s.Require().NoError(err)
	aboutBob := map[string]bool{}
	for _, e := range recordOf(read.Events, "recognized") {
		var f struct {
			Holder   string   `json:"holder"`
			Topic    string   `json:"topic"`
			Subjects []string `json:"subjects"`
		}
		s.Require().NoError(json.Unmarshal(e.Fields, &f))
		if f.Topic == "admitted" && slices.Contains(f.Subjects, "bob") {
			aboutBob[f.Holder] = true
		}
	}
	s.True(aboutBob["gate-1"] && aboutBob["gate-2"], "the guards who caught his words noted him: %v", aboutBob)
	s.False(aboutBob["captain"], "the captain holds no admitted about bob")
}

// GateOfThreeOneTryThenAFriendSuite plays Test 4.
type GateOfThreeOneTryThenAFriendSuite struct{ gateOfThreeBase }

func TestGateOfThreeOneTryThenAFriend(t *testing.T) {
	suite.Run(t, new(GateOfThreeOneTryThenAFriendSuite))
}

// Test 4. Catches a failed `straggler` that is not noted by the other guard
// (the line offered again), a failure that holds the latecomer, and a vouch
// that does not admit one in the voucher's sight. bob fails once at gate-1 and
// is barred, not held; alice comes back to the doorway and vouches for him.
func (s *GateOfThreeOneTryThenAFriendSuite) TestOneTryThenAFriendSpeaks() {
	mgr := s.launchThree("alice", "bob")
	s.sparringThrough(mgr)
	s.toTheYard(mgr, "bob", gateBobAt)

	said := s.say(mgr, "bob", "gate-1", threeStraggler)
	s.False(said.Beaten, "straggler fails (total %d against DC %d)", said.Total, said.DC)
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredOnly(mgr, "bob", guard, threeFriends)
	}
	s.Zero(s.heldRows("bob", "Held"), "he is turned away, not held")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.False(s.entered(mgr, guard, "gate", "warning"), "%s does not warn him: the gate no longer weighs a claim", guard)
		s.False(s.entered(mgr, guard, "gate", "seizing"), "%s does not seize him", guard)
	}
	toTheDoor := []spatial.Position{{X: -4, Y: 9}, {X: -3, Y: 9}, {X: -2, Y: 8}, {X: -2, Y: 7}, {X: -3, Y: 7}, {X: -3, Y: 6}}
	barred := s.walkThrough(mgr, "bob", toTheDoor...)
	s.Equal(session.MovementStopped, barred.Status, "the door bars him: %s", barred.StopReason)
	s.Equal(gateOutside, s.where(mgr, "bob"))

	back := s.walkThrough(mgr, "alice", gateDoorway)
	s.Equal(session.MovementCompleted, back.Status, "alice is back at the door: %s", back.StopReason)
	vouch := s.say(mgr, "alice", "gate-1", threeVouch)
	s.True(vouch.Beaten)
	in := s.walkThrough(mgr, "bob", gateDoorway, gateIntoTheHall)
	s.Equal(session.MovementCompleted, in.Status, "bob walks through the door: %s", in.StopReason)
	s.Equal(gateIntoTheHall, s.where(mgr, "bob"))
}
