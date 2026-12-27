// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// state_status_test.go is THE SESSION GIVES WHAT A CREATURE'S STATE MADE DUE,
// AT ONCE, AND A WALK STOPS THERE (rpg-project#1327, slice 6j of
// rpg-project#989), through a real manager on testdata/a-guard-marches-you-walk.yaml:
// a guard whose machine, on seeing someone (or on a barring said to him),
// steps into a state that gives `marched-to-the-cells` to the one it names,
// and a jailer in the cells whose machine gives `a-dose` to whoever he sees.
//
// Each test reads the acts a member is told, as a host reads them
// ([session.Manager.Acts]), summed up in the words of told().

// The site's cells, read from the file and asserted by the first test.
var (
	stateYardStart  = spatial.Position{X: -4, Y: 9}
	stateBobStart   = spatial.Position{X: -5, Y: 9}
	stateYardAside  = spatial.Position{X: -4, Y: 8}
	stateYardBeside = spatial.Position{X: -4, Y: 7}
	stateSeenCell   = spatial.Position{X: -3, Y: 7}
	stateDoorway    = spatial.Position{X: -3, Y: 6}
	stateInHall     = spatial.Position{X: -3, Y: 5}
	stateBesideHim  = spatial.Position{X: -4, Y: 5}
	stateFurtherIn  = spatial.Position{X: -3, Y: 4}
	stateFurthestIn = spatial.Position{X: -3, Y: 3}
)

// StateStatusSuite plays the site through session.Manager.
type stateStatusBase struct {
	suite.Suite
	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	compiled   dungeonspec.Compiled
	// logger, when set, is the host's Logger the next host is made with.
	logger *slog.Logger
	// worldList is the world's list the last site loaded plays in ([stateStatusBase.load]).
	worldList map[string]json.RawMessage
}

// StateStatusSuite holds the tests; the helpers live on stateStatusBase so a
// second top-level suite can share them without running these tests again.
type StateStatusSuite struct{ stateStatusBase }

func TestStateStatusSuite(t *testing.T) { suite.Run(t, new(StateStatusSuite)) }

// StateStatusTogetherSuite holds the tests of slice 7h (a giving to several
// carried out together), a top-level test of its own to keep each one inside
// the CI budget's target.
type StateStatusTogetherSuite struct{ stateStatusBase }

func TestStateStatusTogether(t *testing.T) { suite.Run(t, new(StateStatusTogetherSuite)) }

// edit is one change to the site's text: the first occurrence of old becomes new.
type edit struct{ old, new string }

// the changes a test makes to the one site file; each old text is asserted to be there.
var (
	// guardHasNoSight takes away the guard's sighting, leaving only the note.
	guardHasNoSight = edit{"            - on: seen\n              when: { not: { fact: { name: stance, op: eq, value: allied } } }\n              to: seizing\n              reason: he saw someone who is not on his side\n", ""}
	// guardGivesAll gives the status to the party the guard sees of the one seen.
	guardGivesAll = edit{"apply_status: { status: marched-to-the-cells, to: the_one_named, place: region-cells }", "apply_status: { status: marched-to-the-cells, to: party_in_sight, place: region-cells }"}
	// theCellsAreFull points the march at the room whose one cell is taken.
	theCellsAreFull = edit{"status: marched-to-the-cells, to: the_one_named, place: region-cells }", "status: marched-to-the-cells, to: the_one_named, place: region-full }"}
	// theGuardIsHostile makes the garrison and the party enemies.
	theGuardIsHostile = edit{"stance: neutral", "stance: hostile"}
	// theGuardHolds gives the status that holds something, for a run.
	theGuardHolds = edit{"apply_status: { status: marched-to-the-cells, to: the_one_named, place: region-cells }", "apply_status: { status: marched-and-held, to: the_one_named, until: { rounds: 30 }, place: region-cells }"}
	// theLineMarchesWhoHeSees gives the march to the party the guard sees, from
	// the line `march`.
	theLineMarchesWhoHeSees = edit{"apply_status: { status: marched-to-the-cells, to: speaker, place: region-cells }", "apply_status: { status: marched-to-the-cells, to: party_in_sight, place: region-cells }"}
	// theJailerSendsBack makes each give the other's status come due.
	// theMarchEndsWithARound lets a round pass once she is set down, so whoever
	// now sees her is woken inside the same giving.
	theMarchEndsWithARound = edit{"      - relocate\n      - fade_in\n", "      - relocate\n      - rounds: 1\n      - fade_in\n"}
	theJailerSendsBack     = edit{"apply_status: { status: a-dose, to: the_one_named }", "apply_status: { status: marched-back, to: the_one_named, place: hall }"}
)

// theSentryComes is a hostile creature at the far east of a longer hall who
// walks toward the doorway, eleven cells off: it does not see the yard, and in
// the second round it stands where it sees (-3,7). Each edit is an addition.
var theSentryComes = []edit{
	{"          - { r: 3, q: [[-5, 2]] }\n", "          - { r: 3, q: [[-5, 8]] }\n"},
	{"factions:\n  - id: garrison\n", "factions:\n  - id: garrison\n  - id: wardens\n"},
	{"  - { between: [garrison, party], stance: neutral }\n", "  - { between: [garrison, party], stance: neutral }\n  - { between: [wardens, garrison], stance: allied }\n  - { between: [wardens, party], stance: hostile }\n"},
	{"behaviorDefinitions:\n", `behaviorDefinitions:
  sentry-policy:
    recipe:
      ref: site:behaviors:sentry-policy
      initial: at-the-door
      states:
        at-the-door:
          transitions:
            - on: time
              do:
                - pick: at-the-door
            - on: turn
              do:
                - pick: at-the-door
    table:
      at-the-door:
        - when: { enemy: none }
          toward: { at: { q: -3, r: 6 } }
`},
	{"      - id: sleeper\n", "      - id: sentry\n        ref: dnd5e:monsters:guard-captain\n        startingCell: { location: { q: 8, r: 3 }, facing: w }\n      - id: sleeper\n"},
	{"      sleeper:\n        faction: garrison\n", "      sleeper:\n        faction: garrison\n      sentry:\n        faction: wardens\n        behaviors:\n          - id: policy\n            use: sentry-policy\n        behaviorState: policy\n"},
}

// guardMarchesSitePath is the guard-marches site; its world's words are
// beside it ([worldFile]).
const guardMarchesSitePath = "testdata/a-guard-marches-you-walk.yaml"

// load reads the site and compiles it with the edits made, each where its
// old text is written, the site or its world's list ([editSiteAndWorld]),
// keeping that world as the suite's.
func (s *stateStatusBase) load(edits ...edit) (dungeonspec.Compiled, error) {
	pairs := make([]string, 0, 2*len(edits))
	for _, e := range edits {
		pairs = append(pairs, e.old, e.new)
	}
	text, world := editSiteAndWorld(s.T(), guardMarchesSitePath, pairs)
	s.worldList = world
	return dungeonspec.Load([]byte(text))
}

// host launches the site, with the edits, for the party given.
func (s *stateStatusBase) host(party []string, edits ...edit) *session.Manager {
	return s.hostWith(party, edits)
}

func (s *stateStatusBase) hostWith(party []string, edits []edit) *session.Manager {
	var err error
	s.compiled, err = s.load(edits...)
	s.Require().NoError(err, "the site compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters = newFakeCharacters(sheets...)
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Driver(),
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters, Logger: s.logger,
	})
	s.Require().NoError(err)
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{Session: "sess", Dungeon: withWorld(&s.compiled, s.worldList), Party: party})
	s.Require().NoError(err, "the site launches")
	allOnStatuses(s.characters, s.sessions, "sess")
	return mgr
}

func (s *stateStatusBase) world() *encounter.EncounterData { return s.encounters.byID["sess"] }

// stand sets a member down on a cell in the stored world, as the jail's tests do.
func (s *stateStatusBase) stand(member encounter.MemberID, cell spatial.Position) {
	for i, m := range s.world().Members {
		if m.ID == member {
			s.world().Members[i].Cell = &encounter.PositionData{X: cell.X, Y: cell.Y}
			return
		}
	}
	s.FailNow("no such member", string(member))
}

// comesInto stands a member on a cell he does not see and walks her one step
// into one he does, the way a client would: the sighting lands, and his
// machine hears it in that step, without raising a round for the sighting.
func (s *stateStatusBase) comesInto(mgr *session.Manager, member encounter.MemberID, from, to spatial.Position) {
	s.T().Helper()
	s.stand(member, from)
	out := s.walk(mgr, string(member), to)
	s.Require().Equal(session.MovementCompleted, out.Status)
}

func (s *stateStatusBase) where(mgr *session.Manager, member string) spatial.Position {
	out, err := mgr.Where(context.Background(), &session.WhereInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out.Position
}

func (s *stateStatusBase) regionOf(mgr *session.Manager, member encounter.MemberID) encounter.RegionID {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	region, ok := enc.RegionAt(memberOf(s.T(), enc, member).Position)
	s.Require().True(ok)
	return region
}

func (s *stateStatusBase) walk(mgr *session.Manager, member string, path ...spatial.Position) *session.MoveOutput {
	s.T().Helper()
	out, err := mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: member, Path: path})
	s.Require().NoError(err)
	return out
}

func (s *stateStatusBase) wait(mgr *session.Manager, member string) {
	s.T().Helper()
	_, err := mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: member})
	s.Require().NoError(err)
}

// told is one member's acts as host reads them, reduced to what this slice
// carries: what they were shown, each relocation they perceived, and what was
// said aloud. The world's ticks are left out (the clock is read on its own).
func (s *stateStatusBase) told(mgr *session.Manager, who string) []string {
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
			if b.Mark == session.ClockFightFormed {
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

// shown is told() left with the words a member was shown and the set downs
// of the member's own: nothing perceived of anyone else.
func shown(all []string, who string) []string {
	var out []string
	for _, line := range all {
		if strings.HasPrefix(line, "show:") || strings.HasPrefix(line, "relocate:"+who+":") {
			out = append(out, line)
		}
	}
	return out
}

func (s *stateStatusBase) hitPoints(who string) int {
	stored, err := s.characters.GetCharacter(context.Background(), who)
	s.Require().NoError(err)
	return stored.HitPoints
}

// the march as a member is told it: the pieces of marched-to-the-cells in the
// order written, the fixed cause on the set down.
func theMarch(who string) []string {
	return []string{
		"show:fade_out:" + marchedCause,
		"show:words:" + marchWords + ":" + marchedCause,
		fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", who, relocateCause),
		"show:fade_in:" + marchedCause,
	}
}

// the walk into his sight, the steps in order: aside, beside the door, the
// cell outside the doorway where he sees her (the third), and four more past
// it. The sighting is heard in the third step: a status given then stops the
// walk before its unwalked suffix, without waiting for the sixth-step round.
func intoHisSight() []spatial.Position {
	return []spatial.Position{stateYardAside, stateYardBeside, stateSeenCell, stateDoorway, stateInHall, stateFurtherIn, stateFurthestIn}
}

// Test 1, THE REGRESSION. Catches a walk that runs on to its end and gives
// nothing: alice is told to walk seven cells, and the third puts her in the
// guard's sight. The walk stops on that step (the path is shorter than asked),
// her acts, in order, are the fade out, the words, her own set down with the
// fixed cause and no words, and the fade in, and she stands in the cells.
func (s *StateStatusSuite) TestAWalkIntoHisSight() {
	mgr := s.host([]string{"alice", "bob"})
	s.Equal(stateYardStart, s.where(mgr, "alice"), "alice starts in the yard, where he does not see her")
	before := s.world().Clock.HighWater

	out := s.walk(mgr, "alice", intoHisSight()...)

	s.Equal([]session.Step{{Position: stateYardAside}, {Position: stateYardBeside}, {Position: stateSeenCell}}, out.Steps,
		"the walk stops on first sight, leaving the four unwalked cells")
	s.Equal(session.MovementStopped, out.Status)
	s.Equal(theMarch("alice"), shown(s.told(mgr, "alice"), "alice"), "the status's pieces, in the order written")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she stands in the cells")
	s.Equal(before+5, s.world().Clock.HighWater, "only the status's five rounds pass; the sighting raises none")
	s.Equal(1, s.entered("guard", "seizing"), "the sighting makes the giving due once")
	s.Equal(stateBobStart, s.where(mgr, "bob"), "bob was not named, and stands where he did")
}

// entered is how many times a creature's machine entered a state, read from
// the saved record: the proof that its machine stepped, so a status that was
// not given was refused and not simply never due.
func (s *stateStatusBase) entered(member, state string) int {
	n := 0
	for _, e := range s.world().Log.Entries {
		var p struct {
			Beat   string `json:"beat"`
			Member string `json:"member"`
			To     string `json:"to"`
		}
		if json.Unmarshal(e.Payload, &p) == nil && p.Beat == "state" && p.Member == member && p.To == state {
			n++
		}
	}
	return n
}

func (s *stateStatusBase) sheet(who string) string {
	stored, err := s.characters.GetCharacter(context.Background(), who)
	s.Require().NoError(err)
	return fmt.Sprintf("%+v", *stored)
}

// aloud is what a member was told the speaker said, in order.
func aloud(all []string, speaker string) []string {
	var out []string
	for _, line := range all {
		if strings.HasPrefix(line, "say:"+speaker+":") {
			out = append(out, line)
		}
	}
	return out
}

// Test 2. Catches a status left due until a later verb: alice walks one step
// into sight, without paying a movement round. The giving finishes in that
// Move, before it saves; no Wait is needed and no due work rides the save.
func (s *StateStatusSuite) TestAVerbWithOneStep() {
	mgr := s.host([]string{"alice"})
	before := s.world().Clock.HighWater

	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)

	s.Equal(theMarch("alice"), shown(s.told(mgr, "alice"), "alice"), "marched inside the triggering Move")
	s.Equal(before+5, s.world().Clock.HighWater, "only the status's five rounds pass")
	s.Equal(1, s.entered("guard", "seizing"), "the giving comes due once")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.False(enc.HasDueStatuses(), "nothing due rides the saved world")
}

// Test 3. Catches a state's status that is given outside the verb that made
// the machine step: a line that gives the guard the barring note wakes him
// (`on: topic`), and she is marched inside that Speak, after his own answer.
func (s *StateStatusSuite) TestInsideALine() {
	mgr := s.host([]string{"alice"}, guardHasNoSight)
	s.stand("alice", stateBesideHim)

	_, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: "alice", Target: "guard", OptionID: "insult"})
	s.Require().NoError(err)

	got := s.told(mgr, "alice")
	s.Equal(append([]string{"say:guard:Out. Out of my hall."}, theMarch("alice")...),
		append(aloud(got, "guard"), shown(got, "alice")...), "his answer, and then the march")
	s.Less(indexOfLine(got, "say:guard:Out. Out of my hall."), indexOfLine(got, "show:fade_out:"+marchedCause), "after the line's own answer")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
}

func indexOfLine(all []string, line string) int {
	for i, l := range all {
		if l == line {
			return i
		}
	}
	return -1
}

// Test 4. Catches a group given to one receiver only: `to: party_in_sight`,
// alice seen and bob beside her in his sight: both are marched, to two cells,
// each shown their own acts.
func (s *StateStatusSuite) TestTwoReceivers() {
	mgr := s.host([]string{"alice", "bob"}, guardGivesAll)
	// Both must be in sight when the one triggering step names the group.
	s.stand("bob", stateDoorway)
	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)
	s.Equal(1, s.entered("guard", "seizing"), "one giving names both receivers")

	for _, who := range []string{"alice", "bob"} {
		s.Equal(theMarch(who), shown(s.told(mgr, who), who), "%s is shown their own march", who)
		s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, encounter.MemberID(who)), "%s stands in the cells", who)
	}
	s.NotEqual(s.where(mgr, "alice"), s.where(mgr, "bob"), "two cells")
}

// withTicks is one member's acts, as told() reads them, with the world's
// ticks kept in their place (told() leaves them out).
func (s *stateStatusBase) withTicks(mgr *session.Manager, who string) []string {
	s.T().Helper()
	read, err := mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: who})
	s.Require().NoError(err)
	rest := s.told(mgr, who)
	var out []string
	for _, a := range read.Acts {
		if c, ok := a.Body.(session.ClockEntry); ok && c.Mark == session.ClockTick {
			out = append(out, "tick")
			continue
		}
		if len(rest) > 0 {
			// told() keeps the acts it reads in order, so the next of them is
			// this one when this one is read at all.
			switch a.Body.(type) {
			case session.ShowAct, session.RelocateAct, session.SpeechAct:
				out = append(out, rest[0])
				rest = rest[1:]
			case session.ClockEntry:
				if a.Body.(session.ClockEntry).Mark == session.ClockFightFormed {
					out = append(out, rest[0])
					rest = rest[1:]
				}
			}
		}
	}
	return out
}

// Slice 7h, Test 2. Catches a state's status given to several carried out one
// receiver after another: the guard gives `marched-to-the-cells` to
// `party_in_sight`, alice seen and bob beside her. In alice's story and in
// bob's: their own fade out and words come before the first tick; the five
// ticks of the status; their own set down after the fifth; their own fade in
// after their own set down and after the other's. The rounds passed once.
func (s *StateStatusTogetherSuite) TestTwoReceiversAreCarriedOutTogether() {
	mgr := s.host([]string{"alice", "bob"}, guardGivesAll)
	// Sequential moves would now trigger separate givings. Put both receivers
	// in sight before the one step that makes this group's giving due.
	s.stand("bob", stateDoorway)
	before := s.world().Clock.HighWater

	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)
	s.Equal(1, s.entered("guard", "seizing"), "one giving names both receivers")

	for _, who := range []string{"alice", "bob"} {
		other := map[string]string{"alice": "bob", "bob": "alice"}[who]
		// Read the march from its first fade out; no setup Wait is involved.
		told := s.withTicks(mgr, who)
		s.Require().GreaterOrEqual(slices.Index(told, "show:fade_out:"+marchedCause), 0, "%s: %v", who, told)
		told = told[slices.Index(told, "show:fade_out:"+marchedCause):]
		at := func(line string) int { return slices.Index(told, line) }
		own := fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", who, relocateCause)
		first, last, n := slices.Index(told, "tick"), -1, 0
		for i, a := range told {
			if a == "tick" {
				last = i
				n++
			}
		}
		s.Require().GreaterOrEqual(at("show:fade_out:"+marchedCause), 0, "%s: %v", who, told)
		s.Require().GreaterOrEqual(at(own), 0, "%s: %v", who, told)
		s.Less(at("show:fade_out:"+marchedCause), first, "%s: their fade out comes before the first tick: %v", who, told)
		s.Less(at("show:words:"+marchWords+":"+marchedCause), first, "%s: their words come before the first tick: %v", who, told)
		s.Equal(5, n, "%s: the status's five ticks, once: %v", who, told)
		s.Greater(at(own), last, "%s: their set down comes after the last tick: %v", who, told)
		s.Greater(at("show:fade_in:"+marchedCause), at(own), "%s: their fade in comes after their own set down: %v", who, told)
		otherSetDown := fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", other, relocateCause)
		s.Require().GreaterOrEqual(at(otherSetDown), 0, "%s observes the other receiver's set down: %v", who, told)
		s.Greater(at("show:fade_in:"+marchedCause), at(otherSetDown), "%s: their fade in comes after %s's set down: %v", who, other, told)
	}
	s.Equal(before+5, s.world().Clock.HighWater, "the status's five rounds pass once for the whole group")
}

// Slice 7h, Test 4. Catches a refused group call that ends the giving for the
// WHOLE party (or one that sets down the member the encounter refuses): alice
// and bob are both marched by a line; the hostile sentry's fight forms around
// bob alone while the five rounds pass, so the encounter refuses the set down
// of the two together (bob is in a fight) and it is tried again one at a
// time. Bob is not set down and his fade out is closed; alice is set down in
// the cells and shown her fade in.
func (s *StateStatusTogetherSuite) TestOneOfTwoCannotBeSetDownTheOtherIs() {
	mgr := s.host([]string{"alice", "bob"}, append(slices.Clone(theSentryComes), guardHasNoSight, theLineMarchesWhoHeSees)...)
	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)
	s.stand("bob", stateDoorway)

	_, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: "alice", Target: "guard", OptionID: "march"})

	s.Require().NoError(err, "the line lands")
	alice, bob := s.withTicks(mgr, "alice"), s.withTicks(mgr, "bob")
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "alice is set down in the cells")
	s.Equal(encounter.ClockWorld, memberClock(s.T(), enc, "alice"), "alice is not in the fight")
	s.Contains(alice, "show:fade_in:"+marchedCause, "alice is shown her fade in")
	s.Contains(alice, fmt.Sprintf("relocate:alice:both:%s:to=region-cells:words=\"\"", relocateCause))
	s.Equal(encounter.ClockTurn, memberClock(s.T(), enc, "bob"), "bob is in the fight")
	s.NotEqual(encounter.RegionID("region-cells"), s.regionOf(mgr, "bob"), "bob is not set down")
	s.Equal([]string{"show:fade_out:" + marchedCause, "show:words:" + marchWords + ":" + marchedCause, "show:fade_in:" + marchedCause},
		startingWith(bob, "show:"), "bob is shown the fade out and the words, and the fade out is closed")
}

// Test 5(a). Catches a creature's machine refusing a player's verb: the room
// the status sets her down in is full, so it is NOT GIVEN: her walk goes on to
// its end, she is shown nothing, is not moved, no sheet is written, and the
// verb succeeds.
func (s *StateStatusSuite) TestNotGivenWhenTheRoomIsFull() {
	mgr := s.host([]string{"alice"}, theCellsAreFull)
	sheetBefore := s.sheet("alice")

	out := s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(1, s.entered("guard", "seizing"), "his machine stepped, and its status came due")
	s.Equal(session.MovementCompleted, out.Status, "the walk went on")
	s.Len(out.Steps, 7, "to its end")
	s.Equal(stateFurthestIn, s.where(mgr, "alice"))
	s.Empty(shown(s.told(mgr, "alice"), "alice"), "shown nothing")
	s.Equal(sheetBefore, s.sheet("alice"), "no sheet written")
}

// Test 5(b). Catches a status given to someone in a fight: the garrison is
// hostile, so seeing her forms a fight on the step he sees her, and when her
// turn ends and his turn is played inside that EndTurn his machine steps into
// the state: a status that passes rounds and sets her down is NOT GIVEN (the
// encounter refuses both in a fight): the verb succeeds, the fight goes on,
// and she stands where she stood.
func (s *StateStatusSuite) TestNotGivenToSomeoneInAFight() {
	mgr := s.host([]string{"alice"}, theGuardIsHostile)
	out := s.walk(mgr, "alice", intoHisSight()...)
	s.Require().NotNil(out.Formed, "the step formed a fight")
	s.Require().Zero(s.entered("guard", "seizing"), "his machine has not stepped yet")
	at := s.where(mgr, "alice")

	_, err := mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "alice", DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "alice"),
	})

	s.Require().NoError(err, "a creature's machine never refuses a player's verb")
	s.Equal(1, s.entered("guard", "seizing"), "his machine stepped inside her EndTurn, and its status came due")
	s.Empty(shown(s.told(mgr, "alice"), "alice"), "shown nothing")
	s.Equal(at, s.where(mgr, "alice"), "she stands where she stood")
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.Equal(encounter.ClockTurn, memberClock(s.T(), enc, "alice"), "the fight goes on")
}

func memberClock(t *testing.T, enc *encounter.Encounter, id encounter.MemberID) encounter.ClockKind {
	t.Helper()
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: id})
	if err != nil {
		t.Fatal(err)
	}
	return clock.Kind
}

// Test 6. Catches a status that holds something given as a line's is: given
// once, a sheet that holds it and a timer armed; the machine entering the
// state again answers already held and carries nothing out.
func (s *StateStatusSuite) TestAStatusThatHoldsSomething() {
	mgr := s.host([]string{"alice"}, theGuardHolds)
	sheetBefore := s.sheet("alice")

	s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(theMarchOf("marched-and-held", "alice"), shown(s.told(mgr, "alice"), "alice"), "given once")
	s.NotEqual(sheetBefore, s.sheet("alice"), "her sheet holds it")
	s.Require().Len(s.world().Lapses, 1, "its timer is armed")
	s.Equal("status:sess:marched-and-held:alice:guard", s.world().Lapses[0].Application, "the link names its giver (the giver-named link ruling)")

	// The guard is back on watch after the rounds that passed; she is seen again.
	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)
	baseline := len(s.told(mgr, "alice"))
	s.wait(mgr, "alice")

	s.Len(s.told(mgr, "alice"), baseline, "already held: nothing is carried out")
	s.Equal(stateSeenCell, s.where(mgr, "alice"), "she was not marched again")
}

func theMarchOf(status, who string) []string {
	cause := "site:statuses:" + status
	return []string{
		"show:fade_out:" + cause,
		"show:words:" + marchWords + ":" + cause,
		fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", who, relocateCause),
		"show:fade_in:" + cause,
	}
}

// Test 7. Catches what comes due WHILE giving being left for another verb:
// her march sets her down in the cells, in the jailer's sight, his state's
// status (a dose that heals) comes due, and she is healed in the SAME verb.
func (s *StateStatusSuite) TestMoreComesDueWhileGiving() {
	mgr := s.host([]string{"alice"}, theMarchEndsWithARound)
	stored, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	stored.HitPoints = 10
	s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))

	s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
	s.Equal(12, s.hitPoints("alice"), "the jailer's dose healed her in the same verb")
}

// Test 7, the bound. Catches two creatures whose givings keep making each
// other's come due hanging a verb: the guard marches her to the cells where
// the jailer sees her and sends her back to the hall where the guard sees her.
// The verb ends, and what was still due after eight passes is not given.
func (s *StateStatusSuite) TestTheBound() {
	mgr := s.host([]string{"alice"}, theMarchEndsWithARound, theJailerSendsBack)

	out := s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(session.MovementStopped, out.Status)
	marches := 0
	for _, line := range s.told(mgr, "alice") {
		if line == "show:fade_out:"+marchedCause {
			marches++
		}
	}
	s.Equal(4, marches, "four of the eight passes were the guard's")
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "alice"), "the eighth pass sent her back; the ninth was dropped")
}

// Test 9. Catches a state's status the content check never reaches: the site
// as written passes against its world, and a state's giving naming a place
// that is no region of the site is refused by the site's compiler, at the
// giving (rpg-project#1932: the place is the giving's, and the compiler
// checks it; the session asks no region of its own). Every status of this
// site is given by a state, so the check reached it there.
func (s *StateStatusSuite) TestTheContentCheckReachesAStatesStatus() {
	good, err := s.load()
	s.Require().NoError(err)
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &good, World: s.worldList})
	s.Require().NoError(err)
	s.Empty(checked.Refusals, "the site as written passes")

	_, err = s.load(edit{"status: marched-to-the-cells, to: the_one_named, place: region-cells", "status: marched-to-the-cells, to: the_one_named, place: region-cellz"})
	s.Require().Error(err, "the compiler refuses a place that is no region")
	s.Contains(err.Error(), "region-cellz")
}

// a march that a fight interrupts: the fade out and the words, the fight
// forming during the rounds, no set down of hers, and the fade in that closes
// the fade out.
func theMarchInterrupted() []string {
	return []string{
		"show:fade_out:" + marchedCause,
		"show:words:" + marchWords + ":" + marchedCause,
		"fight-formed",
		"show:fade_in:" + marchedCause,
	}
}

// onlyMarchActs is told() reduced to the shown acts, her own set downs and
// the fight forming, so the order of a march and a fight can be read.
func onlyMarchActs(all []string, who string) []string {
	var out []string
	for _, line := range all {
		if strings.HasPrefix(line, "show:") || strings.HasPrefix(line, "relocate:"+who+":") || line == "fight-formed" {
			out = append(out, line)
		}
	}
	return out
}

// Amendment 1, Test 1. Catches a creature's machine failing a player's verb
// from the middle of a status: the march comes due for alice, a hostile
// sentry walks into sight of her while the five rounds pass, the fight forms,
// and the set down is refused ("member is in a fight"). That ends the giving
// there and not the verb: she is shown the fade out and the words, is not
// set down, and the fade in closes the fade out; she stands where she stood,
// in the fight, whose forming is in her acts.
func (s *StateStatusSuite) TestAFightFormsWhileTheRoundsPass() {
	mgr := s.host([]string{"alice"}, theSentryComes...)
	s.Require().Empty(onlyMarchActs(s.told(mgr, "alice"), "alice"), "before the triggering Move, no march or fight has happened")

	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)

	s.Equal(theMarchInterrupted(), onlyMarchActs(s.told(mgr, "alice"), "alice"),
		"the pieces before the fight, no set down, the fade closed, and the fight")
	s.Equal(stateSeenCell, s.where(mgr, "alice"), "she stands where she stood")
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.Equal(encounter.ClockTurn, memberClock(s.T(), enc, "alice"), "in the fight")
}

// Amendment 1, Test 2. The same from a line's status: the line lands (his
// answer is said), the same acts, the same end.
func (s *StateStatusSuite) TestAFightFormsWhileALinesRoundsPass() {
	mgr := s.host([]string{"alice"}, append(slices.Clone(theSentryComes), guardHasNoSight)...)
	s.comesInto(mgr, "alice", stateYardBeside, stateSeenCell)

	_, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: "alice", Target: "guard", OptionID: "march"})

	s.Require().NoError(err, "the line lands")
	got := s.told(mgr, "alice")
	s.Equal([]string{"say:guard:Off you go."}, aloud(got, "guard"), "his answer is said")
	s.Equal(theMarchInterrupted(), onlyMarchActs(got, "alice"))
	s.Equal(stateSeenCell, s.where(mgr, "alice"), "she stands where she stood")
}

// Catches a state's due giving of a broken world entry either failing the
// player's walk or passing silently (rpg-project#1932). The guard's march
// breaks after launch; alice walks into his sight. A creature's machine must
// never refuse a player's verb, so the walk goes on to its end and she is
// not marched; and the fault is told to the host, as an error naming the
// guard, the status and the rules' own words. She is shown nothing.
func (s *StateStatusSuite) TestABrokenWorldStatusIsNotGivenAtAStatesGivingAndIsTold() {
	var logged bytes.Buffer
	s.logger = slog.New(slog.NewJSONHandler(&logged, nil))
	defer func() { s.logger = nil }()
	mgr := s.host([]string{"alice"})
	worldsOf(mgr).put("sess", "marched-to-the-cells", brokenWorldWords)

	out := s.walk(mgr, "alice", intoHisSight()...)

	s.Equal(1, s.entered("guard", "seizing"), "his machine stepped, and its status came due")
	s.Equal(session.MovementCompleted, out.Status, "the walk went on")
	s.Equal(stateFurthestIn, s.where(mgr, "alice"), "to its end")
	s.NotEqual(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she is not marched")
	s.Empty(shown(s.told(mgr, "alice"), "alice"), "shown nothing")
	var told struct {
		Level, Msg, Creature, Status, Cause string
		Broken                              bool
	}
	s.Require().NoError(json.Unmarshal(logged.Bytes(), &told), "one line told to the host: %s", logged.String())
	s.Equal("ERROR", told.Level)
	s.Equal("status not given", told.Msg)
	s.Equal("guard", told.Creature)
	s.Equal("marched-to-the-cells", told.Status)
	s.True(told.Broken, "on the list, and does not compile")
	s.Contains(told.Cause, brokenWorldSays, "in the rules' own words")
}
