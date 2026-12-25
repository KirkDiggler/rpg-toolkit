// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"fmt"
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

// front_gate_walk_test.go is slice 7e of rpg-project#989 (rpg-project#1339): a
// MEASUREMENT. The castle's front gate is written in the new pieces on its own
// site, testdata/the-front-gate-walk.yaml (the lead's file, copied as it
// stood): two gate guards, each running the routine `gate-policy`, each
// remembering in his own notes and giving statuses from his own states. These
// tests play it through a real Manager and say, for each of the seven things
// its header says the gate does, whether it does it. A test that does not pass
// is kept, skipped, with the link to the gap that says what the pieces did
// instead; nothing a guard's routine, a line, a status, a post or the faction
// says was changed to make a test pass.
//
// The cells (axial q,r as spatial X,Y), read from the site's regions and walls:
// the party starts on the road at (-9,12); the road wall's gap is at world x 0,
// between (-5,11)/(-6,11) and (-5,10); the yard holds the guards at (-4,8) and
// (-3,8); the door's two crossings are (-3,7) and (-4,7) outside and (-3,6)
// inside. Every d20 is a 20: the DC 30 claims fail and the DC 1 claim holds.
//
// The helpers are twins of two_strikes_walk_test.go's, guard_hails_walk_test.go's,
// state_status_test.go's and hold_ends_on_relocation_test.go's, which are
// methods of those suites and so cannot be called from here.

// FrontGateWalkSuite holds the helpers every front gate suite shares: it plays
// the site through session.Manager.
type FrontGateWalkSuite struct {
	suite.Suite
	compiled   dungeonspec.Compiled
	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	// mgr is the manager the test last made: the one whose rule says how a
	// member's held statuses are read.
	mgr *session.Manager
}

// The nine tests are split over five top-level suites by what they play, each
// launching the site afresh per test, so that CI's test budget (which counts
// one top-level test) sees five short ones rather than one long one. They share
// FrontGateWalkSuite's helpers.

// FrontGateAtTheGateSuite plays TestTheHail, TestAFirstFalseClaimWarns.
type FrontGateAtTheGateSuite struct{ FrontGateWalkSuite }

func TestFrontGateAtTheGate(t *testing.T) { suite.Run(t, new(FrontGateAtTheGateSuite)) }

// FrontGateArrestedSuite plays TestASecondFalseClaimArrestsWhicheverGuardHearsIt, TestEveryoneOfThePartyHeSeesIsTaken.
type FrontGateArrestedSuite struct{ FrontGateWalkSuite }

func TestFrontGateArrested(t *testing.T) { suite.Run(t, new(FrontGateArrestedSuite)) }

// FrontGateGoingQuietlySuite plays TestGoingQuietlyMarchesThemToTheCells, on its own top-level test.
type FrontGateGoingQuietlySuite struct{ FrontGateWalkSuite }

func TestFrontGateGoingQuietly(t *testing.T) { suite.Run(t, new(FrontGateGoingQuietlySuite)) }

// FrontGateTheMarchSuite plays TestNeverAliveTurnsTheGarrison, TestTheContentCheckTakesTheSite.
type FrontGateTheMarchSuite struct{ FrontGateWalkSuite }

func TestFrontGateTheMarch(t *testing.T) { suite.Run(t, new(FrontGateTheMarchSuite)) }

// FrontGateTheWantedSuite plays TestTheWantedAreSeizedOnSight.
type FrontGateTheWantedSuite struct{ FrontGateWalkSuite }

func TestFrontGateTheWanted(t *testing.T) { suite.Run(t, new(FrontGateTheWantedSuite)) }

// FrontGateAdmittedSuite plays TestAClaimThatHoldsAdmitsOnlyThoseHeSaw.
type FrontGateAdmittedSuite struct{ FrontGateWalkSuite }

func TestFrontGateAdmitted(t *testing.T) { suite.Run(t, new(FrontGateAdmittedSuite)) }

var (
	gateRoadStart   = spatial.Position{X: -9, Y: 12}
	gateAliceAt     = spatial.Position{X: -4, Y: 9}   // in the yard, beside gate-1 and gate-2
	gateBobAt       = spatial.Position{X: -5, Y: 9}   // in the yard, one cell further from gate-2
	gateDoorway     = spatial.Position{X: -3, Y: 6}   // inside the door
	gateOutside     = spatial.Position{X: -3, Y: 7}   // outside the door
	gateIntoTheHall = spatial.Position{X: -3, Y: 5}   // one cell on, in the hall
	gateFarRoad     = spatial.Position{X: -10, Y: 12} // six steps from bob's cell, behind the wall
	// from the road, through the gap, into the yard beside the guards.
	gateRoadToYard = []spatial.Position{{X: -8, Y: 11}, {X: -7, Y: 11}, {X: -6, Y: 11}, {X: -5, Y: 10}, {X: -4, Y: 9}}
	// from bob's cell in the yard, out through the gap to the road.
	gateYardToRoad = []spatial.Position{{X: -5, Y: 10}, {X: -6, Y: 11}, {X: -7, Y: 11}, {X: -8, Y: 11}, {X: -9, Y: 12}, {X: -10, Y: 12}}
	// from the far road back through the gap and on into the yard: nine steps.
	gateRoadBack = []spatial.Position{{X: -9, Y: 12}, {X: -8, Y: 11}, {X: -7, Y: 11}, {X: -6, Y: 11}, {X: -5, Y: 10}, {X: -5, Y: 9}, {X: -5, Y: 8}, {X: -6, Y: 8}, {X: -7, Y: 8}}
	// from alice's cell round the guards to the door and through it.
	gateToTheDoor = []spatial.Position{{X: -3, Y: 9}, {X: -2, Y: 8}, {X: -2, Y: 7}, {X: -3, Y: 7}, {X: -3, Y: 6}}
)

const (
	gateHail      = "Halt. State your business at the king’s gate."
	gateHeld      = "You are Held; you cannot move."
	gateGuest     = "guest"
	gateTroupe    = "troupe"
	gateSparring  = "sparring"
	gateQuietly   = "come-quietly"
	gateNeverLive = "never-alive"
)

func (s *FrontGateWalkSuite) manager() *session.Manager {
	faces := make([]int, 64)
	for i := range faces {
		faces[i] = 20
	}
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: &d20Script{faces: faces},
		TurnDriver: session.Driver(), Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	return mgr
}

// launch starts the site fresh with the party, each on the road.
func (s *FrontGateWalkSuite) launch(party ...string) *session.Manager {
	raw, err := os.ReadFile("testdata/the-front-gate-walk.yaml")
	s.Require().NoError(err, "the site file is there")
	s.compiled, err = dungeonspec.Load(raw)
	s.Require().NoError(err, "the site compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters, s.sessions, s.encounters = newFakeCharacters(sheets...), newFakeSessions(), newFakeEncounters()
	mgr := s.manager()
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &s.compiled, Party: party})
	s.Require().NoError(err, "the site launches")
	lookAgainOnStatuses(s.T(), mgr, s.characters, s.sessions, "sess")
	s.Require().True(heldOf(s.T(), mgr, "sess", party[0]).Statuses, "precondition: %s is read from their statuses", party[0])
	return mgr
}

func (s *FrontGateWalkSuite) where(mgr *session.Manager, member string) spatial.Position {
	out, err := mgr.Where(context.Background(), &session.WhereInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out.Position
}

// worldRound is the world's clock, as the engine reads it.
func (s *FrontGateWalkSuite) worldRound(mgr *session.Manager) int {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	return enc.WorldRound()
}

func (s *FrontGateWalkSuite) regionOf(mgr *session.Manager, member string) encounter.RegionID {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	region, ok := enc.RegionAt(memberOf(s.T(), enc, encounter.MemberID(member)).Position)
	s.Require().True(ok)
	return region
}

// distance asks the engine how far a guard is from a cell.
func (s *FrontGateWalkSuite) distance(mgr *session.Manager, guard string, cell spatial.Position) float64 {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	return enc.Distance(memberOf(s.T(), enc, encounter.MemberID(guard)).Position, cell)
}

// walk is a walk by path; a hail that stops it is not walked on.
func (s *FrontGateWalkSuite) walk(mgr *session.Manager, member string, path ...spatial.Position) *session.MoveOutput {
	s.T().Helper()
	out, err := mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: member, Path: path})
	s.Require().NoError(err)
	return out
}

// walkThrough is a walk clicked again each time a hail stops it short (twin of
// walkOn, which walks on only past an address; a hail here is out.Hailed). It
// answers the last Move, with every step taken, and never walks past a stop
// that was not a hail.
func (s *FrontGateWalkSuite) walkThrough(mgr *session.Manager, member string, path ...spatial.Position) *session.MoveOutput {
	s.T().Helper()
	var steps []session.Step
	for {
		out := s.walk(mgr, member, path...)
		steps = append(steps, out.Steps...)
		if out.Status != session.MovementStopped || len(out.Hailed) == 0 || len(out.Steps) == 0 || len(out.Steps) >= len(path) {
			out.Steps = steps
			return out
		}
		path = path[len(out.Steps):]
	}
}

func (s *FrontGateWalkSuite) wait(mgr *session.Manager, member string) {
	s.T().Helper()
	_, err := mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: member})
	s.Require().NoError(err)
}

// say speaks a line to a guard as offered, with the d20 at its best.
func (s *FrontGateWalkSuite) say(mgr *session.Manager, member, guard, option string) *session.SpeakOutput {
	s.T().Helper()
	out, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: member, Target: guard, OptionID: option})
	s.Require().NoError(err, "%s says %s to %s", member, option, guard)
	return out
}

// offered is the ids of one guard's lines the member is offered right now.
func (s *FrontGateWalkSuite) offered(mgr *session.Manager, member, guard string) map[string]bool {
	panel, err := mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	out := map[string]bool{}
	for _, d := range panel.Declarations {
		for _, row := range d.SpeakOptions {
			if row.Target == guard && row.Available {
				out[row.OptionID] = true
			}
		}
	}
	return out
}

// offeredIs asserts the member is offered exactly the named lines of the five.
func (s *FrontGateWalkSuite) offeredIs(mgr *session.Manager, member, guard, when string, want ...string) {
	s.T().Helper()
	got := s.offered(mgr, member, guard)
	wanted := map[string]bool{}
	for _, id := range want {
		wanted[id] = true
	}
	for _, id := range []string{gateGuest, gateTroupe, gateSparring, gateQuietly, gateNeverLive} {
		s.Equal(wanted[id], got[id], "%s %s, from %s: offered %q should be %v", member, when, guard, id, wanted[id])
	}
}

// heldRows counts name among the conditions a member's saved sheet shows.
func (s *FrontGateWalkSuite) heldRows(member, name string) int {
	if held := heldOf(s.T(), s.mgr, "sess", member); held.Statuses {
		return titled(held.Rows, name)
	}
	stored, err := s.characters.GetCharacter(context.Background(), member)
	s.Require().NoError(err)
	loaded, err := character.Load(context.Background(), stored)
	s.Require().NoError(err)
	view, err := loaded.StatusView(&character.StatusViewInput{})
	s.Require().NoError(err)
	n := 0
	for _, condition := range view.View.Conditions {
		if condition.Name == name {
			n++
		}
	}
	return n
}

// requireHeld is a refused own move: the session's CannotMoveError, the plain
// sentence, naming the member.
func (s *FrontGateWalkSuite) requireHeld(mgr *session.Manager, member string, path ...spatial.Position) {
	s.T().Helper()
	_, err := mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: member, Path: path})
	s.Require().ErrorIs(err, session.ErrCannotMove, "%s's walk is refused for a hold", member)
	var held *session.CannotMoveError
	s.Require().ErrorAs(err, &held)
	s.Equal(member, held.Member)
	s.Equal(gateHeld, held.Error())
	s.False(errors.Is(err, encounter.ErrCannotMove), "the composition's error stays behind the seam")
}

// told is one member's acts as host reads them: what they were shown, each
// relocation they perceived, each tick of the world, each fight forming, and
// what was said aloud (twin of StateStatusSuite.told with StatusPiecesSuite's
// ticks).
func (s *FrontGateWalkSuite) told(mgr *session.Manager, who string) []string {
	s.T().Helper()
	read, err := mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: who})
	s.Require().NoError(err)
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	var out []string
	for _, a := range read.Acts {
		switch b := a.Body.(type) {
		case session.ShowAct:
			if b.Show == session.ShowWords {
				out = append(out, "show:words:"+b.Words+":"+b.Cause)
			} else {
				out = append(out, "show:"+string(b.Show)+":"+b.Cause)
			}
		case session.RelocateAct:
			to := "none"
			if b.To != nil {
				region, _ := enc.RegionAt(*b.To)
				to = string(region)
			}
			out = append(out, fmt.Sprintf("relocate:%s:%s:%s:to=%s:words=%q", b.Mover.ID, b.End, b.Cause, to, b.Words))
		case session.ClockEntry:
			switch b.Mark {
			case session.ClockTick:
				out = append(out, "tick")
			case session.ClockFightFormed:
				out = append(out, "fight-formed")
			}
		case session.SpeechAct:
			if b.Words != nil {
				out = append(out, "say:"+b.Speaker.ID+":"+*b.Words)
			}
		}
	}
	return out
}

// linesOf is how many entries of all are exactly line.
func linesOf(all []string, line string) int {
	n := 0
	for _, l := range all {
		if l == line {
			n++
		}
	}
	return n
}

// ownMarch is the march a member is told as the pieces are written: the fade
// out, the words, five rounds, their own set down, the fade in.
func ownMarch(who string) []string {
	return cat(
		[]string{"show:fade_out:" + marchedCause, "show:words:" + marchWords + ":" + marchedCause},
		ticks(5),
		[]string{fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", who, relocateCause), "show:fade_in:" + marchedCause},
	)
}

// shownAndSetDown is told() reduced to the shown acts and a member's own set
// downs and ticks, so the order of a march can be read.
func shownAndSetDown(all []string, who string) []string {
	var out []string
	for _, line := range all {
		if strings.HasPrefix(line, "show:") || line == "tick" || strings.HasPrefix(line, "relocate:"+who+":") {
			out = append(out, line)
		}
	}
	return out
}

// besideTheGuards walks each member in from the road, through the gap, to
// their cell in the yard, as a player does (a sighting lands on a step, never
// on a member set down): alice to (-4,9), bob to (-5,9). It says each is
// within two of both guards, where a line can be said to them.
func (s *FrontGateWalkSuite) besideTheGuards(mgr *session.Manager, party ...string) {
	s.T().Helper()
	cells := []spatial.Position{gateAliceAt, gateBobAt}
	for i, who := range party {
		path := gateRoadToYard
		if cells[i] == gateBobAt {
			path = append(append([]spatial.Position{}, gateRoadToYard[:4]...), gateBobAt)
		}
		out := s.walkThrough(mgr, who, path...)
		s.Require().Equal(session.MovementCompleted, out.Status, "%s walks in: %s", who, out.StopReason)
		s.Require().Equal(cells[i], s.where(mgr, who))
		for _, guard := range []string{"gate-1", "gate-2"} {
			s.LessOrEqual(s.distance(mgr, guard, cells[i]), 2.0, "%s is within two of %s", who, guard)
		}
	}
}

// failTwice is alice's two false claims: guest to gate-1, troupe to gate-2.
func (s *FrontGateWalkSuite) failTwice(mgr *session.Manager) {
	s.T().Helper()
	first := s.say(mgr, "alice", "gate-1", gateGuest)
	s.Require().False(first.Beaten, "the first claim fails (total %d against DC %d)", first.Total, first.DC)
	second := s.say(mgr, "alice", "gate-2", gateTroupe)
	s.Require().False(second.Beaten, "the second claim fails (total %d against DC %d)", second.Total, second.DC)
}

// Test 1. Catches a hail that never lands or lands on the wrong cell, or twice:
// alice walks from the road toward the guards; her walk stops on the first
// cell within two of a guard, and she is told the hail once.
func (s *FrontGateAtTheGateSuite) TestTheHail() {
	mgr := s.launch("alice")
	s.Equal(gateRoadStart, s.where(mgr, "alice"), "she starts on the road")
	s.Equal(encounter.RegionID("road"), s.regionOf(mgr, "alice"))
	baseline := s.told(mgr, "alice")

	out := s.walk(mgr, "alice", gateRoadToYard...)
	s.T().Logf("hail walk: status=%s reason=%q hailed=%v steps=%d at=%v", out.Status, out.StopReason, out.Hailed, len(out.Steps), s.where(mgr, "alice"))
	at := s.where(mgr, "alice")
	s.Equal(session.MovementStopped, out.Status, "the hail stops her walk: %s", out.StopReason)
	s.LessOrEqual(minDistance(&s.FrontGateWalkSuite, mgr, at), 2.0, "she stands within two of a guard")
	for i, step := range out.Steps[:len(out.Steps)-1] {
		s.Greater(minDistance(&s.FrontGateWalkSuite, mgr, step.Position), 2.0, "step %d (%v) is not yet within two of a guard", i, step.Position)
	}
	said := since(s.told(mgr, "alice"), baseline)
	s.ElementsMatch([]string{"gate-1", "gate-2"}, out.Hailed, "both guards are within two of the cell she stopped on")
	s.Equal(1, linesOf(said, "say:gate-1:"+gateHail), "gate-1's hail is told once: %v", said)
	s.Equal(1, linesOf(said, "say:gate-2:"+gateHail), "gate-2's hail is told once: %v", said)
	s.Len(said, 2, "and nothing else is said")
}

// minDistance is the least distance from a guard to a cell.
func minDistance(s *FrontGateWalkSuite, mgr *session.Manager, cell spatial.Position) float64 {
	a, b := s.distance(mgr, "gate-1", cell), s.distance(mgr, "gate-2", cell)
	if a < b {
		return a
	}
	return b
}

// Test 2. Catches a first false claim that does more or less than warn: alice
// says `guest` to gate-1 and fails. gate-1 no longer offers her `guest` but
// still offers `troupe`; gate-2 still offers her `guest` (he heard it, it was
// not said to him); she is not held; the door's post refuses her walk.
//
// A note cannot be read directly by any test in this module: each is read by
// what a line that requires it offers. `standing` as `warned` is required by
// no line, so it is proven here by what follows from it (nothing yet) and by
// Test 3, where a second false claim seizes only because the first warned.
func (s *FrontGateAtTheGateSuite) TestAFirstFalseClaimWarns() {
	mgr := s.launch("alice")
	s.besideTheGuards(mgr, "alice")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredIs(mgr, "alice", guard, "at the start", gateGuest, gateTroupe, gateSparring)
	}

	out := s.say(mgr, "alice", "gate-1", gateGuest)
	s.Equal(30, out.DC)
	s.False(out.Beaten, "the claim fails (total %d)", out.Total)

	s.offeredIs(mgr, "alice", "gate-1", "after her first false claim", gateTroupe, gateSparring)
	s.offeredIs(mgr, "alice", "gate-2", "after her first false claim, from the guard it was not said to", gateGuest, gateTroupe, gateSparring)
	s.Zero(s.heldRows("alice", "Held"), "she is not held")
	s.wait(mgr, "alice")
	s.Zero(s.heldRows("alice", "Held"), "nor after a round")

	before := s.where(mgr, "alice")
	door := s.walkThrough(mgr, "alice", gateToTheDoor...)
	s.Equal(session.MovementStopped, door.Status, "the post refuses her at the door: %s", door.StopReason)
	s.Equal(gateOutside, s.where(mgr, "alice"), "she walked round to the door and no further")
	s.NotEqual(before, s.where(mgr, "alice"))
	s.NotEqual(gateDoorway, s.where(mgr, "alice"), "she did not go through")
}

// Test 3. Catches a second false claim that does not arrest, or arrests only
// the guard it was said to: after `guest` to gate-1, alice says `troupe` to
// gate-2 and fails. Held is on her saved sheet once, her walk is refused with
// her sentence, neither guard offers her a claim, both offer the two lines of
// the arrested.
func (s *FrontGateArrestedSuite) TestASecondFalseClaimArrestsWhicheverGuardHearsIt() {
	mgr := s.launch("alice")
	s.besideTheGuards(mgr, "alice")
	s.failTwice(mgr)

	s.Equal(1, s.heldRows("alice", "Held"), "Held is on her saved sheet, once")
	s.requireHeld(mgr, "alice", gateToTheDoor[0])
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredIs(mgr, "alice", guard, "arrested", gateQuietly, gateNeverLive)
	}
}

// Test 4. Catches a seizure that takes only the one who spoke: alice and bob
// stand in the guards' sight; alice fails two claims; bob holds Held too and is
// offered `come-quietly`.
func (s *FrontGateArrestedSuite) TestEveryoneOfThePartyHeSeesIsTaken() {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")
	s.failTwice(mgr)

	s.Equal(1, s.heldRows("alice", "Held"), "alice holds Held")
	s.Equal(1, s.heldRows("bob", "Held"), "bob holds Held too")
	for _, guard := range []string{"gate-1", "gate-2"} {
		s.offeredIs(mgr, "bob", guard, "arrested with her", gateQuietly, gateNeverLive)
	}
}

// arrestedPair is Test 4's ground, for the tests after it.
func (s *FrontGateWalkSuite) arrestedPair() *session.Manager {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")
	s.failTwice(mgr)
	s.Require().Equal(1, s.heldRows("bob", "Held"), "ground: bob is held")
	return mgr
}

// fromFirst is the lines of all from the first one that is line on.
func fromFirst(all []string, line string) []string {
	for i, l := range all {
		if l == line {
			return all[i:]
		}
	}
	return nil
}

// Test 5. Catches a march that skips a piece, marches only the speaker, or
// leaves the hold on: after Test 4, alice says `come-quietly` to gate-1; each
// of them is told their own march's pieces in order (fade out, the words, five
// rounds, their own set down, fade in), both stand in region-cells, neither
// holds Held, and one step inside the cells moves alice. All of it with the
// line alone and no Wait: the guard's machine steps at once on the note the
// line's row gives, so the march is inside the verb.
func (s *FrontGateGoingQuietlySuite) TestGoingQuietlyMarchesThemToTheCells() {
	mgr := s.arrestedPair()
	baseline := map[string][]string{"alice": s.told(mgr, "alice"), "bob": s.told(mgr, "bob")}

	roundBefore := s.worldRound(mgr)
	s.say(mgr, "alice", "gate-1", gateQuietly)
	s.Equal(roundBefore+5, s.worldRound(mgr), "the march's five rounds are the whole rise across the line: the line itself pays none")

	for _, who := range []string{"alice", "bob"} {
		got := fromFirst(shownAndSetDown(since(s.told(mgr, who), baseline[who]), who), "show:fade_out:"+marchedCause)
		s.Equal(ownMarch(who), got, "%s is told their own march's pieces in order, five rounds included", who)
		s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, who), "%s stands in the cells", who)
		s.Zero(s.heldRows(who, "Held"), "%s holds no Held", who)
	}
	before := s.where(mgr, "alice")
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	var last error
	for _, n := range neighbours(before) {
		if region, ok := enc.RegionAt(n); !ok || region != "region-cells" {
			continue
		}
		if _, last = mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{n}}); last == nil {
			s.NotEqual(before, s.where(mgr, "alice"), "alice moved")
			return
		}
		s.NotErrorIs(last, session.ErrCannotMove, "no step is refused for a hold")
	}
	s.Failf("no step inside the cells succeeded", "last: %v", last)
}

// Test 6. Catches a refusal that turns nobody, or turns them and leaves the
// hold: after Test 3, alice says `never-alive` to gate-1. The garrison is
// hostile to the party, a fight forms, and Held is not on her saved sheet.
func (s *FrontGateTheMarchSuite) TestNeverAliveTurnsTheGarrison() {
	mgr := s.launch("alice")
	s.besideTheGuards(mgr, "alice")
	s.failTwice(mgr)
	s.Require().Equal(1, s.heldRows("alice", "Held"), "ground: she is held")
	baseline := s.told(mgr, "alice")

	s.say(mgr, "alice", "gate-1", gateNeverLive)
	took := "the verb"
	if linesOf(since(s.told(mgr, "alice"), baseline), "fight-formed") == 0 {
		s.wait(mgr, "alice")
		took = "one Wait"
	}
	s.T().Logf("the fight formed after %s", took)

	view, err := mgr.View(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	for _, guard := range []string{"gate-1", "gate-2"} {
		stance := ""
		for _, sighting := range view.Sightings {
			if sighting.Subject == guard {
				stance = sighting.Stance
			}
		}
		s.Equal("hostile", stance, "%s is hostile to the party", guard)
	}
	s.Equal(1, linesOf(since(s.told(mgr, "alice"), baseline), "fight-formed"), "a fight formed")
	turn, err := mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Equal(session.ClockTurn, turn.Clock, "her clock is a turn clock")
	s.Zero(s.heldRows("alice", "Held"), "Held is not on her saved sheet")
}

// Test 7. Catches a wanted member not seized on sight: alice and bob stand in
// the yard in sight; bob walks back to the road behind the wall; alice fails
// two claims, alice holds Held and bob does not; bob walks back through the gap
// toward the guards and holds Held, his walk stopped where it was given.
func (s *FrontGateTheWantedSuite) TestTheWantedAreSeizedOnSight() {
	mgr := s.launch("alice", "bob")
	s.besideTheGuards(mgr, "alice", "bob")

	away := s.walk(mgr, "bob", gateYardToRoad...)
	s.Require().Equal(session.MovementCompleted, away.Status, "bob walks back to the road: %s", away.StopReason)
	s.Require().Equal(gateFarRoad, s.where(mgr, "bob"))
	s.Equal(encounter.RegionID("road"), s.regionOf(mgr, "bob"))

	s.failTwice(mgr)
	s.Equal(1, s.heldRows("alice", "Held"), "alice holds Held")
	s.Zero(s.heldRows("bob", "Held"), "bob, out of sight, does not")

	back := s.walk(mgr, "bob", gateRoadBack...)

	s.Equal(1, s.heldRows("bob", "Held"), "bob holds Held, given in that Move")
	s.Equal(session.MovementStopped, back.Status, "his walk stopped where it was given: %s", back.StopReason)
	s.Less(len(back.Steps), len(gateRoadBack), "it did not go on to the last cell")
	s.Len(back.Steps, 3, "he took three steps: the third is where the guards see him")
	s.Equal(gateRoadBack[2], s.where(mgr, "bob"), "and he stands there, with no Wait")
}

// Test 8. Catches a claim that holds admitting everyone, or no one: alice
// stands in the yard, bob on the road unseen; alice says `sparring` to gate-1
// and it holds. Alice's walk through the door succeeds; bob, walking up
// afterwards, is refused at the door by the post.
func (s *FrontGateAdmittedSuite) TestAClaimThatHoldsAdmitsOnlyThoseHeSaw() {
	mgr := s.launch("alice", "bob")
	s.Equal(encounter.RegionID("road"), s.regionOf(mgr, "bob"), "bob stays on the road, out of sight")
	walked := s.walkThrough(mgr, "alice", gateRoadToYard...)
	s.Require().Equal(session.MovementCompleted, walked.Status, "alice walks into the yard: %s", walked.StopReason)

	out := s.say(mgr, "alice", "gate-1", gateSparring)
	s.Equal(1, out.DC)
	s.True(out.Beaten, "the claim holds (total %d)", out.Total)

	in := s.walkThrough(mgr, "alice", append(append([]spatial.Position{}, gateToTheDoor...), gateIntoTheHall)...)
	s.Equal(session.MovementCompleted, in.Status, "alice walks through the door into the hall: %s", in.StopReason)
	s.Equal(gateIntoTheHall, s.where(mgr, "alice"))
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "alice"))

	up := s.walkThrough(mgr, "bob", append(append([]spatial.Position{}, gateRoadToYard...), gateToTheDoor...)...)
	s.Equal(session.MovementStopped, up.Status, "bob is refused at the door: %s", up.StopReason)
	s.Equal(gateOutside, s.where(mgr, "bob"), "bob walked to the door and no further")
	s.Equal(encounter.RegionID("yard"), s.regionOf(mgr, "bob"), "he stands in the yard")
}

// Test 9. Catches a gate the content check refuses though it plays: the site
// as written returns no refusal.
func (s *FrontGateTheMarchSuite) TestTheContentCheckTakesTheSite() {
	raw, err := os.ReadFile("testdata/the-front-gate-walk.yaml")
	s.Require().NoError(err)
	compiled, err := dungeonspec.Load(raw)
	s.Require().NoError(err)
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	s.Require().NoError(err)
	s.Empty(checked.Refusals, "the site as written passes")
}
