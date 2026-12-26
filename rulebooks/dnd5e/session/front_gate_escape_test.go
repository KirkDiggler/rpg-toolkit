// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// front_gate_escape_test.go is slice 7n of rpg-project#989 (rpg-project#1347):
// part two of the front gate measurement, the escape from the cells, played on
// the same site (testdata/the-front-gate-walk.yaml, the lead's file with the
// escape, copied as it stood) with the same helpers as front_gate_walk_test.go.
// A test that does not pass is kept, skipped, with the link to the finding that
// says what the pieces did instead; nothing a routine, a line, a status, a post,
// the table or the faction says was changed to make a test pass.
//
// The cells (axial q,r as spatial X,Y): a member marched to the cells is set
// down at (-11,14); the cells' wall lies between row 13 and the road's row 12;
// its gap leads from (-9,13) to (-9,12), the road's start cell, where the gate
// guards' line of sight is cut by the road wall.

const alarmWords = "The prisoners are out! To arms!"

var (
	// from the cell she is set down in, to the gap, through it, onto the road.
	gateCellsToRoad = []spatial.Position{{X: -10, Y: 13}, {X: -9, Y: 13}, {X: -9, Y: 12}}
	gateRoadOut     = spatial.Position{X: -9, Y: 12}
)

// Each test is a top-level test of its own so CI's budget sees short ones.

// FrontGateOutOfTheCellsSuite plays Test 1 of the escape.
type FrontGateOutOfTheCellsSuite struct{ FrontGateWalkSuite }

func TestFrontGateOutOfTheCells(t *testing.T) { suite.Run(t, new(FrontGateOutOfTheCellsSuite)) }

// FrontGateSeenSuite plays Test 2 of the escape.
type FrontGateSeenSuite struct{ FrontGateWalkSuite }

func TestFrontGateSeenAndTheAlarm(t *testing.T) { suite.Run(t, new(FrontGateSeenSuite)) }

// FrontGateAnswerStopsSuite plays Test 1b of the escape (slice 7q), a top-level
// test of its own to keep each one inside the CI budget's target.
type FrontGateAnswerStopsSuite struct{ FrontGateWalkSuite }

func TestFrontGateAnswerStops(t *testing.T) { suite.Run(t, new(FrontGateAnswerStopsSuite)) }

// FrontGateGarrisonTurnsSuite plays Test 3 of the escape.
type FrontGateGarrisonTurnsSuite struct{ FrontGateWalkSuite }

func TestFrontGateGarrisonTurns(t *testing.T) { suite.Run(t, new(FrontGateGarrisonTurnsSuite)) }

// FrontGateMindHearsSuite plays Test 4 of the escape.
type FrontGateMindHearsSuite struct{ FrontGateWalkSuite }

func TestFrontGateMindHears(t *testing.T) { suite.Run(t, new(FrontGateMindHearsSuite)) }

// FrontGateSeizedAgainSuite plays Test 5 of the escape.
type FrontGateSeizedAgainSuite struct{ FrontGateWalkSuite }

func TestFrontGateSeizedAgain(t *testing.T) { suite.Run(t, new(FrontGateSeizedAgainSuite)) }

// FrontGateNeverJailedSuite plays Test 6 of the escape.
type FrontGateNeverJailedSuite struct{ FrontGateWalkSuite }

func TestFrontGateNeverJailed(t *testing.T) { suite.Run(t, new(FrontGateNeverJailedSuite)) }

// launchVariant starts the site fresh after replacing text of the site file
// before it is compiled; the replacement must change the file (n times).
func (s *FrontGateWalkSuite) launchVariant(n int, old, replacement string, party ...string) *session.Manager {
	raw, err := os.ReadFile("testdata/the-front-gate-walk.yaml")
	s.Require().NoError(err, "the site file is there")
	s.Require().Equal(n, strings.Count(string(raw), old), "the variant's text is in the site %d times", n)
	return s.launchRaw([]byte(strings.ReplaceAll(string(raw), old, replacement)), worldFile("testdata/the-front-gate-walk.yaml"), party...)
}

// launchRaw is launch for a site already read, playing in a world holding
// words ([withWorld]).
func (s *FrontGateWalkSuite) launchRaw(raw []byte, words map[string]json.RawMessage, party ...string) *session.Manager {
	var err error
	s.compiled, err = dungeonspec.Load(raw)
	s.Require().NoError(err, "the variant compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters, s.sessions, s.encounters = newFakeCharacters(sheets...), newFakeSessions(), newFakeEncounters()
	mgr := s.manager()
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{Session: "sess", Dungeon: withWorld(&s.compiled, words), Party: party})
	s.Require().NoError(err, "the variant launches")
	return mgr
}

// jailed is alice, arrested alone and gone quietly: she stands in the cells.
// Any bob stays on the road, unseen.
func (s *FrontGateWalkSuite) jailed(mgr *session.Manager) {
	s.T().Helper()
	s.besideTheGuards(mgr, "alice")
	s.failTwice(mgr)
	s.say(mgr, "alice", "gate-1", gateQuietly)
	s.Require().Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "ground: she is in the cells")
	s.Require().Zero(s.heldRows("alice", "Held"), "ground: she is not held")
}

// out is alice's walk from the cells through the gap onto the road.
func (s *FrontGateWalkSuite) out(mgr *session.Manager) {
	s.T().Helper()
	walked := s.walk(mgr, "alice", gateCellsToRoad...)
	s.Require().Equal(session.MovementCompleted, walked.Status, "alice walks out of the cells: %s", walked.StopReason)
	s.Require().Equal(gateRoadOut, s.where(mgr, "alice"))
	s.Require().Equal(encounter.RegionID("road"), s.regionOf(mgr, "alice"))
}

// alarms is how often the member was told the alarm's words, by who said them
// and how loudly ("gate-1:shout").
func (s *FrontGateWalkSuite) alarms(mgr *session.Manager, who string) []string {
	s.T().Helper()
	read, err := mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: who})
	s.Require().NoError(err)
	var out []string
	for _, a := range read.Acts {
		if b, ok := a.Body.(session.SpeechAct); ok && b.Words != nil && *b.Words == alarmWords {
			out = append(out, b.Speaker.ID+":"+b.Loudness)
		}
	}
	return out
}

// stances is what the member sees of each gate guard's stance to them.
func (s *FrontGateWalkSuite) stances(mgr *session.Manager, who string) map[string]string {
	s.T().Helper()
	view, err := mgr.View(context.Background(), &session.ViewInput{Session: "sess", Member: who})
	s.Require().NoError(err)
	out := map[string]string{}
	for _, sighting := range view.Sightings {
		out[sighting.Subject] = sighting.Stance
	}
	return out
}

// fights is how many fights the member was told formed.
func (s *FrontGateWalkSuite) fights(mgr *session.Manager, who string) int {
	return linesOf(s.told(mgr, who), "fight-formed")
}

// Test 1. Catches a way out that does not exist (the cells' wall shut, the gap
// off the cells) or that makes a noise: alice, jailed alone, walks out through
// the gap onto the road; nothing is shouted and no guard has turned on her.
func (s *FrontGateOutOfTheCellsSuite) TestOutOfTheCells() {
	mgr := s.launch("alice")
	s.jailed(mgr)
	s.out(mgr)
	s.Empty(s.alarms(mgr, "alice"), "nothing is shouted: no guard has seen her")
	s.Zero(s.fights(mgr, "alice"), "no fight formed")
	for guard, stance := range s.stances(mgr, "alice") {
		s.NotEqual("hostile", stance, "%s is not hostile", guard)
	}
}

// gateWalkOn is the one Move that carries alice from the road past the first
// cell the guards see her on: out through the gap, into the yard, and round
// the guards towards the far wall. The walk is asked to go on past the cell she
// is seen on, so a walk that did not stop there would be seen to go on.
var gateWalkOn = []spatial.Position{{X: -6, Y: 11}, {X: -5, Y: 10}, {X: -5, Y: 9}, {X: -5, Y: 8}, {X: -6, Y: 8}}

// gateSeenAt is the first cell of gateWalkOn: where gate-1 sees her.
var gateSeenAt = spatial.Position{X: -6, Y: 11}

// escapedToTheEdge is the ground of the escape's tests: alice is jailed, walks
// out of the cells and along the road, behind the wall where no guard sees her,
// and nothing has been told: no shout, no fight. It stops one Move short of
// his sight.
func (s *FrontGateWalkSuite) escapedToTheEdge(mgr *session.Manager) {
	s.T().Helper()
	s.jailed(mgr)
	s.out(mgr)
	along := s.walk(mgr, "alice", gateRoadToYard[:2]...)
	s.Require().Equal(session.MovementCompleted, along.Status, "alice walks along the road: %s", along.StopReason)
	s.Require().Equal(gateRoadToYard[1], s.where(mgr, "alice"))
	s.Require().Equal(encounter.RegionID("road"), s.regionOf(mgr, "alice"))
	s.Require().Empty(s.alarms(mgr, "alice"), "ground: nothing is shouted while no guard sees her")
	s.Require().Zero(s.fights(mgr, "alice"), "ground: no fight yet")
}

// clockOf is the clock the member's own turn runs on.
func (s *FrontGateWalkSuite) clockOf(mgr *session.Manager, who string) session.ClockKind {
	s.T().Helper()
	turn, err := mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: who})
	s.Require().NoError(err)
	return turn.Clock
}

// Test 1. Catches an alarm said at the next round and not in the step: alice,
// out on the road, makes ONE Move whose path goes on past the cell gate-1 sees
// her on. In that Move, with no other verb, she is told gate-1 SHOUT the alarm;
// the answer has fewer steps than the path and its last step is that cell, so
// she stands where he saw her; and the world's clock did not rise for the shout.
func (s *FrontGateSeenSuite) TestSeenAndTheAlarmIsShouted() {
	mgr := s.launch("alice")
	s.escapedToTheEdge(mgr)
	round := s.worldRound(mgr)

	out := s.walk(mgr, "alice", gateWalkOn...)

	s.Equal([]string{"gate-1:shout"}, s.alarms(mgr, "alice"), "in that Move she is told gate-1 shouted the alarm, once")
	s.Equal(session.MovementStopped, out.Status, "her walk stopped: %s", out.StopReason)
	s.Less(len(out.Steps), len(gateWalkOn), "fewer steps than the path asked for")
	s.Require().NotEmpty(out.Steps)
	s.Equal(gateSeenAt, out.Steps[len(out.Steps)-1].Position, "the last step is the cell where he saw her")
	s.Equal(gateSeenAt, s.where(mgr, "alice"), "and she stands there, having taken no step after it")
	s.Equal(round, s.worldRound(mgr), "the world's clock did not rise for the shout")
}

// Test 1b. Catches a walk that goes on past a guard who answered it: with no
// disposition that turns on the shout (the line `prisoners-escaped, then:
// hostile` taken out), no fight can form, so what stops alice is only that a
// creature answered her in that step. She is told the shout, her walk stops on
// the cell where he saw her with fewer steps than the path, and no fight is
// told her.
func (s *FrontGateAnswerStopsSuite) TestAnAnswerStopsTheWalkWithNoFight() {
	mgr := s.launchVariant(1, "      - { fact: prisoners-escaped, then: hostile }\n", "", "alice")
	s.escapedToTheEdge(mgr)

	out := s.walk(mgr, "alice", gateWalkOn...)

	s.Equal([]string{"gate-1:shout"}, s.alarms(mgr, "alice"), "in that Move she is told gate-1 shouted the alarm")
	s.Nil(out.Formed, "no fight formed, so the fight did not stop her")
	s.Zero(s.fights(mgr, "alice"), "none was told her")
	s.Equal(session.MovementStopped, out.Status, "her walk stopped: %s", out.StopReason)
	s.Less(len(out.Steps), len(gateWalkOn), "fewer steps than the path asked for")
	s.Equal(gateSeenAt, s.where(mgr, "alice"), "she stands where he saw her")
}

// Test 2. Catches a garrison that turns at the next round: as the site stands
// (the garrison's mind is gate-1, who shouts), in the SAME Move the garrison is
// hostile to the party and a fight has formed with alice in it: the Move says
// so, her clock is a turn clock, and she has taken no step after it. No Wait.
func (s *FrontGateGarrisonTurnsSuite) TestTheGarrisonTurnsAsTheSiteStands() {
	mgr := s.launch("alice")
	s.escapedToTheEdge(mgr)

	out := s.walk(mgr, "alice", gateWalkOn...)

	s.Require().NotNil(out.Formed, "the Move says a fight formed")
	s.Equal(1, s.fights(mgr, "alice"), "she was told a fight formed, once")
	s.Equal(session.ClockTurn, s.clockOf(mgr, "alice"), "her clock is a turn clock")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.Equal("hostile", s.stances(mgr, "alice")[guard], "%s is hostile to the party", guard)
	}
	s.Equal(gateSeenAt, s.where(mgr, "alice"), "she took no step after the fight formed")
}

// Test 3. Catches a fact that only reaches the one who shouted: with the
// garrison's mind gate-2, who stands beside gate-1, gate-1's shout teaches it
// to gate-2's side; in the same Move the garrison is hostile and a fight has
// formed, as in Test 2.
func (s *FrontGateMindHearsSuite) TestTheGarrisonTurnsWhenTheMindHearsTheAlarm() {
	mgr := s.launchVariant(1, "mind: gate-1", "mind: gate-2", "alice")
	s.escapedToTheEdge(mgr)

	out := s.walk(mgr, "alice", gateWalkOn...)

	s.Require().NotNil(out.Formed, "the Move says a fight formed")
	s.Equal([]string{"gate-1:shout"}, s.alarms(mgr, "alice"), "gate-1 shouted, in that Move")
	s.Equal(1, s.fights(mgr, "alice"), "she was told a fight formed, once")
	s.Equal(session.ClockTurn, s.clockOf(mgr, "alice"), "her clock is a turn clock")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.Equal("hostile", s.stances(mgr, "alice")[guard], "%s is hostile to the party", guard)
	}
	s.Equal(gateSeenAt, s.where(mgr, "alice"), "she took no step after the fight formed")
}

// Test 4. Catches the other choice not being writable: with the five seen
// steps for the jailed written `to: seizing` in place of the shout, alice
// walking into his sight is Held in that one Move, her walk stopped where he
// saw her, nothing is shouted and the garrison is not hostile; she then says
// come-quietly and is marched back inside the line and is free in the cells.
func (s *FrontGateSeizedAgainSuite) TestHeSeizesHerAgain() {
	mgr := s.launchVariant(5, "do:\n                - pick: alarm\n",
		"to: seizing\n              reason: he saw someone he marched to the cells\n", "alice")
	s.escapedToTheEdge(mgr)

	out := s.walk(mgr, "alice", gateWalkOn...)

	s.Equal(1, s.heldRows("alice", "Held"), "alice is Held in that Move")
	s.Equal(session.MovementStopped, out.Status, "her walk stopped: %s", out.StopReason)
	s.Less(len(out.Steps), len(gateWalkOn), "fewer steps than the path asked for")
	s.Equal(gateSeenAt, s.where(mgr, "alice"), "where he saw her")
	s.Empty(s.alarms(mgr, "alice"), "nothing is shouted")
	s.Nil(out.Formed, "no fight formed")
	s.Zero(s.fights(mgr, "alice"), "none was told her")
	for guard, stance := range s.stances(mgr, "alice") {
		s.NotEqual("hostile", stance, "%s is not hostile", guard)
	}

	s.say(mgr, "alice", "gate-1", gateQuietly)
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "marched back to the cells, inside the line")
	s.Zero(s.heldRows("alice", "Held"), "free in the cells")
}

// Test 5. Catches an alarm raised for someone never marched to the cells:
// alice is jailed; bob, whom no guard noted, walks in from the road toward the
// guards. Nothing is shouted to either of them, no fight forms, and what stops
// his walk is the hail, on the first cell within two of the guards, as for any
// walker: no sighting stops it.
func (s *FrontGateNeverJailedSuite) TestOneNeverJailedRaisesNoAlarm() {
	mgr := s.launch("alice", "bob")
	s.jailed(mgr)
	s.Require().Equal(encounter.RegionID("road"), s.regionOf(mgr, "bob"), "ground: bob is on the road")

	walked := s.walk(mgr, "bob", gateRoadToYard...)

	s.Equal(session.MovementStopped, walked.Status, "his walk stopped: %s", walked.StopReason)
	s.ElementsMatch([]string{"gate-1", "gate-2"}, walked.Hailed, "what stopped it was the hail, from both guards")
	s.Nil(walked.Formed, "no fight formed")
	s.Empty(s.alarms(mgr, "bob"), "nothing is shouted for bob")
	s.Empty(s.alarms(mgr, "alice"), "nor told to alice")
	s.Zero(s.fights(mgr, "bob"), "bob was told of no fight")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "alice is still in the cells")
}
