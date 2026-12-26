// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// hold_ends_on_relocation_test.go is slice 7d of rpg-project#989
// (rpg-project#1338): a hold written `ends_on: relocated` ends when its
// holder is set down somewhere else, on the saved sheet, through a real
// manager on testdata/held-then-marched-walk.yaml. The three parts (the
// rules' beat, the resolver's boundary, the encounter's announcement) are
// each tested in their own module; these tests prove the three run together
// at the session's door.
//
// The helpers are twins of StatusPiecesSuite's and HoldStatusSuite's, which
// are methods of those suites and so cannot be called from here.

type HeldThenMarchedSuite struct {
	suite.Suite
	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	// mgr is the manager the test last made: the one whose rule says how a
	// member's held statuses are read.
	mgr *session.Manager
}

func TestHeldThenMarchedSuite(t *testing.T) { suite.Run(t, new(HeldThenMarchedSuite)) }

func (s *HeldThenMarchedSuite) manager() *session.Manager {
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	return mgr
}

// host launches the site with the party given, each standing where the site
// puts them near the warden.
func (s *HeldThenMarchedSuite) host(party ...string) *session.Manager {
	raw, err := os.ReadFile("testdata/held-then-marched-walk.yaml")
	s.Require().NoError(err, "the site file is there")
	compiled, err := dungeonspec.Load(raw)
	s.Require().NoError(err, "the site compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters, s.sessions, s.encounters = newFakeCharacters(sheets...), newFakeSessions(), newFakeEncounters()
	mgr := s.manager()
	_, err = hostLaunch(mgr, context.Background(), &session.LaunchInput{Session: "sess", Dungeon: withWorld(&compiled, worldFile("testdata/held-then-marched-walk.yaml")), Party: party})
	s.Require().NoError(err, "the site launches")
	return mgr
}

// TestOneWorldStatusLandsWhereEachGivingSays: the world's
// marched-to-the-cells writes a bare relocate, so where it sets its holder
// down is the giving's (rpg-project#1932). The site's `march` row names the
// cells and its `march-to-the-closet` row names the closet: the same status
// sets alice down in the cells from one and bob in the closet from the
// other.
func (s *HeldThenMarchedSuite) TestOneWorldStatusLandsWhereEachGivingSays() {
	words := worldFile("testdata/held-then-marched-walk.yaml")
	s.Require().Contains(string(words["marched-to-the-cells"]), `"relocate"`, "positive first: the world's status names no place")
	s.Require().NotContains(string(words["marched-to-the-cells"]), "region-", "and no region")
	mgr := s.host("alice", "bob")

	s.say(mgr, "alice", "march")
	s.say(mgr, "bob", "march-to-the-closet")

	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "the march row's giving names the cells")
	s.Equal(encounter.RegionID("region-closet"), s.regionOf(mgr, "bob"), "the second row's giving names the closet")
}

func (s *HeldThenMarchedSuite) say(mgr *session.Manager, member, option string) {
	_, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: member, Target: "warden", OptionID: option})
	s.Require().NoError(err)
}

// told is one member's acts as host reads them, reduced to the words
// theMarchTold gives them.
func (s *HeldThenMarchedSuite) told(mgr *session.Manager, who string) []string {
	s.T().Helper()
	twin := &StatusPiecesSuite{}
	twin.SetT(s.T())
	return twin.told(mgr, who)
}

func (s *HeldThenMarchedSuite) regionOf(mgr *session.Manager, member string) encounter.RegionID {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	region, ok := enc.RegionAt(memberOf(s.T(), enc, encounter.MemberID(member)).Position)
	s.Require().True(ok)
	return region
}

func (s *HeldThenMarchedSuite) where(mgr *session.Manager, member string) spatial.Position {
	out, err := mgr.Where(context.Background(), &session.WhereInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out.Position
}

// rows counts name among the conditions a member's saved sheet shows, as the
// host reads it.
func (s *HeldThenMarchedSuite) rows(member, name string) int {
	held := heldOf(s.T(), s.mgr, "sess", member)
	return titled(held.Rows, name)
}

// requireHeld is a refused own move: the session's CannotMoveError naming
// what holds the member, the plain sentence.
func (s *HeldThenMarchedSuite) requireHeld(err error, member, sentence string) {
	s.T().Helper()
	s.Require().ErrorIs(err, session.ErrCannotMove)
	var held *session.CannotMoveError
	s.Require().ErrorAs(err, &held)
	s.Equal(member, held.Member)
	s.Equal(sentence, held.Error())
	s.False(errors.Is(err, encounter.ErrCannotMove), "the composition's error stays behind the seam")
}

// neighbours are the six cells beside at, in a fixed order.
func neighbours(at spatial.Position) []spatial.Position {
	out := make([]spatial.Position, 0, 6)
	for _, d := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, -1}, {-1, 1}} {
		out = append(out, spatial.Position{X: at.X + d[0], Y: at.Y + d[1]})
	}
	return out
}

// stepsInTheCells are the one-cell walks a member could make from where they
// stand to a neighbouring cell of the cells.
func (s *HeldThenMarchedSuite) stepsInTheCells(mgr *session.Manager, member string) [][]spatial.Position {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	var steps [][]spatial.Position
	for _, n := range neighbours(s.where(mgr, member)) {
		if region, ok := enc.RegionAt(n); ok && region == "region-cells" {
			steps = append(steps, []spatial.Position{n})
		}
	}
	s.Require().NotEmpty(steps, "the cells have a cell beside where %s stands", member)
	return steps
}

// walk is a walk by path, as the member's own.
func (s *HeldThenMarchedSuite) walk(mgr *session.Manager, member string, path []spatial.Position) error {
	_, err := mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: member, Path: path})
	return err
}

// stepsFree requires that one of the cells' steps succeeds and moves the
// member.
func (s *HeldThenMarchedSuite) stepsFree(mgr *session.Manager, member string) {
	s.T().Helper()
	before := s.where(mgr, member)
	var last error
	for _, path := range s.stepsInTheCells(mgr, member) {
		if last = s.walk(mgr, member, path); last == nil {
			s.NotEqual(before, s.where(mgr, member), "%s moved", member)
			s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, member), "and still stands in the cells")
			return
		}
		s.NotErrorIs(last, session.ErrCannotMove, "no step is refused for a hold")
	}
	s.Failf("no step succeeded", "last: %v", last)
}

// requireEveryStepRefused requires that every step beside the member is
// refused with the sentence, and that they did not move.
func (s *HeldThenMarchedSuite) requireEveryStepRefused(mgr *session.Manager, member, sentence string) {
	s.T().Helper()
	before := s.where(mgr, member)
	for _, path := range s.stepsInTheCells(mgr, member) {
		s.requireHeld(s.walk(mgr, member, path), member, sentence)
	}
	s.Equal(before, s.where(mgr, member), "%s has not moved", member)
}

func (s *HeldThenMarchedSuite) requireHeldInTheHall(mgr *session.Manager, member string) {
	s.T().Helper()
	at := s.where(mgr, member)
	s.requireHeld(s.walk(mgr, member, []spatial.Position{{X: at.X + 1, Y: at.Y}}), member, "You are Held; you cannot move.")
}

// Catches a hold that outlives its holder's being set down, or an ending not
// saved: alice, held, walks nowhere; marched, she is told the march, stands in
// the cells, holds no Held on her saved sheet, and walks.
func (s *HeldThenMarchedSuite) TestAHoldThatEndsOnRelocationEndsWhenMarched() {
	mgr := s.host("alice")
	s.say(mgr, "alice", "hold")
	s.Equal(1, s.rows("alice", "Held"), "Held is on her saved sheet, once")
	s.requireHeldInTheHall(mgr, "alice")
	baseline := s.told(mgr, "alice")

	s.say(mgr, "alice", "march")

	s.Equal(theMarchTold(), since(s.told(mgr, "alice"), baseline))
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she stands in the cells")
	s.Zero(s.rows("alice", "Held"), "Held is gone from her saved sheet")
	s.stepsFree(mgr, "alice")
}

// Catches the ending living only in memory: after the march a manager built
// again over the same stores shows no Held and still lets her step.
func (s *HeldThenMarchedSuite) TestFreedAcrossAReload() {
	mgr := s.host("alice")
	s.say(mgr, "alice", "hold")
	s.say(mgr, "alice", "march")

	reloaded := s.manager()

	s.Zero(s.rows("alice", "Held"), "still no Held on her saved sheet")
	s.stepsFree(reloaded, "alice")
}

// Catches a relocation ending a hold not written to end on one: Held fast
// ends at a fight or the run only, so marched, alice stands in the cells,
// still holds it once, and her step is refused.
func (s *HeldThenMarchedSuite) TestAHoldNotWrittenToEndOnRelocationStays() {
	mgr := s.host("alice")
	s.say(mgr, "alice", "hold-fast")
	s.Require().Equal(1, s.rows("alice", "Held fast"))

	s.say(mgr, "alice", "march")

	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she stands in the cells")
	s.Equal(1, s.rows("alice", "Held fast"), "Held fast is still on her saved sheet, once")
	s.requireEveryStepRefused(mgr, "alice", "You are Held fast; you cannot move.")
}

// Catches an ending reaching a member who was not set down: alice and bob are
// both held, alice alone is marched; alice is in the cells and free, bob is in
// the hall, still holds Held, and his walk is refused.
func (s *HeldThenMarchedSuite) TestOnlyTheOneSetDownIsFreed() {
	mgr := s.host("alice", "bob")
	s.say(mgr, "alice", "hold-all")
	s.Require().Equal(1, s.rows("alice", "Held"))
	s.Require().Equal(1, s.rows("bob", "Held"))

	s.say(mgr, "alice", "march")

	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
	s.Zero(s.rows("alice", "Held"), "alice is free")
	s.stepsFree(mgr, "alice")
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "bob"), "bob was not set down")
	s.Equal(1, s.rows("bob", "Held"), "bob still holds Held")
	s.requireHeldInTheHall(mgr, "bob")
}

// Catches an ending reaching only the first of those set down: alice and bob
// both held, both marched; both are in the cells and neither holds Held.
func (s *HeldThenMarchedSuite) TestEveryoneSetDownIsFreed() {
	mgr := s.host("alice", "bob")
	s.say(mgr, "alice", "hold-all")
	s.Require().Equal(1, s.rows("bob", "Held"))

	s.say(mgr, "alice", "march-all")

	for _, who := range []string{"alice", "bob"} {
		s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, who), "%s stands in the cells", who)
		s.Zero(s.rows(who, "Held"), "%s holds no Held", who)
	}
}
