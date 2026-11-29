// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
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
	return s.launchRaw([]byte(strings.ReplaceAll(string(raw), old, replacement)), party...)
}

// launchRaw is launch for a site already read.
func (s *FrontGateWalkSuite) launchRaw(raw []byte, party ...string) *session.Manager {
	var err error
	s.compiled, err = dungeonspec.Load(raw)
	s.Require().NoError(err, "the variant compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters, s.sessions, s.encounters = newFakeCharacters(sheets...), newFakeSessions(), newFakeEncounters()
	mgr := s.manager()
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &s.compiled, Party: party})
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

// intoTheYard is alice's walk from the road into the yard, hails walked on.
func (s *FrontGateWalkSuite) intoTheYard(mgr *session.Manager, who string) {
	s.T().Helper()
	walked := s.walkThrough(mgr, who, gateRoadToYard...)
	s.Require().Equal(session.MovementCompleted, walked.Status, "%s walks into the yard: %s", who, walked.StopReason)
	s.Require().Equal(gateAliceAt, s.where(mgr, who))
}

// untilShouted pays Waits (at most two) until the member has been told the
// alarm, and says how many it took.
func (s *FrontGateWalkSuite) untilShouted(mgr *session.Manager, who string) int {
	s.T().Helper()
	waits := 0
	for len(s.alarms(mgr, who)) == 0 && waits < 2 {
		s.wait(mgr, who)
		waits++
	}
	s.T().Logf("%s was told the alarm after %d Waits (on top of the walk): %v", who, waits, s.alarms(mgr, who))
	return waits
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

// Test 2. Catches a guard who sees a jailed member out of the cells and says
// nothing, or says it quietly: alice walks from the road through the gap into
// gate-1's sight and is told gate-1 SHOUT the alarm.
func (s *FrontGateSeenSuite) TestSeenAndTheAlarmIsShouted() {
	mgr := s.launch("alice")
	s.jailed(mgr)
	s.out(mgr)
	s.intoTheYard(mgr, "alice")
	s.untilShouted(mgr, "alice")
	s.Contains(s.alarms(mgr, "alice"), "gate-1:shout", "gate-1 shouts the alarm, told to her")
}

// Test 3. Catches an alarm that does not turn the garrison: as the site stands
// (the garrison's mind is gate-1, the guard who marched her and who shouts),
// after the shout the garrison is hostile to the party and a fight forms.
func (s *FrontGateGarrisonTurnsSuite) TestTheGarrisonTurnsAsTheSiteStands() {
	mgr := s.launch("alice")
	s.jailed(mgr)
	s.out(mgr)
	s.intoTheYard(mgr, "alice")
	s.untilShouted(mgr, "alice")
	s.Require().Contains(s.alarms(mgr, "alice"), "gate-1:shout", "ground: gate-1 shouted")
	took := "the shouting round"
	if s.fights(mgr, "alice") == 0 {
		s.wait(mgr, "alice")
		took = "one more Wait"
	}
	stances := s.stances(mgr, "alice")
	s.T().Logf("after the shout, %s: stances=%v fights=%d", took, stances, s.fights(mgr, "alice"))
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.Equal("hostile", stances[guard], "%s is hostile to the party", guard)
	}
	s.Equal(1, s.fights(mgr, "alice"), "a fight formed")
}

// Test 4. Catches a fact that only reaches the one who shouted: with the
// garrison's mind gate-2, who stands beside gate-1, gate-1's shout teaches it
// to gate-2's side; the garrison is hostile and a fight forms.
func (s *FrontGateMindHearsSuite) TestTheGarrisonTurnsWhenTheMindHearsTheAlarm() {
	mgr := s.launchVariant(1, "mind: gate-1", "mind: gate-2", "alice")
	s.jailed(mgr)
	s.out(mgr)
	s.intoTheYard(mgr, "alice")
	s.untilShouted(mgr, "alice")
	s.Require().Contains(s.alarms(mgr, "alice"), "gate-1:shout", "ground: gate-1 shouted")
	if s.fights(mgr, "alice") == 0 {
		s.wait(mgr, "alice")
	}
	stances := s.stances(mgr, "alice")
	s.T().Logf("mind gate-2: stances=%v fights=%d", stances, s.fights(mgr, "alice"))
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.Equal("hostile", stances[guard], "%s is hostile to the party", guard)
	}
	s.Equal(1, s.fights(mgr, "alice"), "a fight formed")
}

// Test 5. Catches the other choice not being writable: with the five seen
// transitions sent to `seizing`, alice walking into his sight is Held, nothing
// is shouted and the garrison is not hostile; she says come-quietly, is
// marched back inside the line and is free in the cells.
func (s *FrontGateSeizedAgainSuite) TestHeSeizesHerAgain() {
	mgr := s.launchVariant(5, "to: alarmed\n", "to: seizing\n", "alice")
	s.jailed(mgr)
	s.out(mgr)
	walked := s.walkThrough(mgr, "alice", gateRoadToYard...)
	s.T().Logf("her walk: status=%s reason=%q at=%v", walked.Status, walked.StopReason, s.where(mgr, "alice"))
	took := "the walk"
	if s.heldRows("alice", "Held") == 0 {
		s.wait(mgr, "alice")
		took = "one Wait"
	}
	s.T().Logf("held after %s", took)
	s.Equal(1, s.heldRows("alice", "Held"), "alice is Held after %s", took)
	s.Empty(s.alarms(mgr, "alice"), "nothing is shouted")
	s.Zero(s.fights(mgr, "alice"), "no fight formed")
	for guard, stance := range s.stances(mgr, "alice") {
		s.NotEqual("hostile", stance, "%s is not hostile", guard)
	}

	s.say(mgr, "alice", "gate-1", gateQuietly)
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "marched back to the cells, inside the line")
	s.Zero(s.heldRows("alice", "Held"), "free in the cells")
	s.out(mgr)
}

// Test 6. Catches an alarm raised for someone never marched to the cells:
// alice is jailed; bob, who no guard noted, walks into the yard past the
// guards; nothing is shouted, even after two Waits.
func (s *FrontGateNeverJailedSuite) TestOneNeverJailedRaisesNoAlarm() {
	mgr := s.launch("alice", "bob")
	s.jailed(mgr)
	s.Require().Equal(encounter.RegionID("road"), s.regionOf(mgr, "bob"), "ground: bob is on the road")
	walked := s.walkThrough(mgr, "bob", gateRoadToYard...)
	s.T().Logf("bob walked: status=%s reason=%q at=%v held=%d", walked.Status, walked.StopReason, s.where(mgr, "bob"), s.heldRows("bob", "Held"))
	s.wait(mgr, "bob")
	s.wait(mgr, "bob")
	s.Empty(s.alarms(mgr, "bob"), "nothing is shouted for bob")
	s.Empty(s.alarms(mgr, "alice"), "nor told to alice")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "alice is still in the cells")
}
