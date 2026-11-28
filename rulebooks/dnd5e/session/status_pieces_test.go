// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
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

// status_pieces_test.go is A GIVING CARRIES OUT EACH PIECE OF A STATUS IN THE
// ORDER WRITTEN, and gives a status that holds nothing (rpg-project#1315,
// slice 6d2 of rpg-project#989), through a real manager on
// testdata/marched-to-the-cells-walk.yaml: a warden whose lines give a
// status, a cells region behind a shut gate wall, a closet with one free
// cell, and a room whose one cell a sleeper stands on.
//
// Each test reads the acts a member is told, as a host reads them
// ([session.Manager.Acts]), summed up in the words of told().

const (
	marchWords = "The guards march you to the cells."
	// relocateCause is the ref a relocation names, the one a row's own
	// `relocate:` names (encounter/passage.go relocateCause).
	relocateCause = "dnd5e:consequences:relocate"
	// marchedCause is the status's own ref: the ref a `shown` entry names, and
	// never the one a relocation is told by.
	marchedCause = "site:statuses:marched-to-the-cells"
)

type StatusPiecesSuite struct {
	suite.Suite
	compiled   dungeonspec.Compiled
	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
}

func TestStatusPiecesSuite(t *testing.T) { suite.Run(t, new(StatusPiecesSuite)) }

// host launches the site with the party given; each stands where the site
// puts them, near the warden.
func (s *StatusPiecesSuite) host(party ...string) *session.Manager {
	raw, err := os.ReadFile("testdata/marched-to-the-cells-walk.yaml")
	s.Require().NoError(err, "the site file is there")
	s.compiled, err = dungeonspec.Load(raw)
	s.Require().NoError(err, "the site compiles")
	sheets := make([]*character.Data, 0, len(party))
	for _, p := range party {
		sheets = append(sheets, armedFighter(p))
	}
	s.characters = newFakeCharacters(sheets...)
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{Session: "sess", Dungeon: &s.compiled, Party: party})
	s.Require().NoError(err, "the site launches")
	return mgr
}

func (s *StatusPiecesSuite) say(mgr *session.Manager, member, option string) error {
	_, err := speakAsOffered(context.Background(), mgr, &session.SpeakInput{Session: "sess", Member: member, Target: "warden", OptionID: option})
	return err
}

// told is one member's acts as host reads them, reduced to what this slice
// carries: what they were shown, each relocation they perceived (the end,
// the cause, the region they saw set down in, the words), and each tick.
func (s *StatusPiecesSuite) told(mgr *session.Manager, who string) []string {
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
			if b.Mark == session.ClockTick {
				out = append(out, "tick")
			}
		}
	}
	return out
}

// since is what was told after a baseline.
func since(all, baseline []string) []string { return all[len(baseline):] }

func ticks(n int) []string { return slices.Repeat([]string{"tick"}, n) }

// cat joins pieces of an expected story.
func cat(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func (s *StatusPiecesSuite) world() *encounter.EncounterData { return s.encounters.byID["sess"] }

func (s *StatusPiecesSuite) clock() int { return s.world().Clock.HighWater }

// stand sets a member down on a cell in the stored world, as the jail's
// tests do, so a line can be said again from the hall.
func (s *StatusPiecesSuite) stand(member encounter.MemberID, cell spatial.Position) {
	for i, m := range s.world().Members {
		if m.ID == member {
			s.world().Members[i].Cell = &encounter.PositionData{X: cell.X, Y: cell.Y}
			return
		}
	}
	s.FailNow("no such member", string(member))
}

func (s *StatusPiecesSuite) regionOf(mgr *session.Manager, member encounter.MemberID) encounter.RegionID {
	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	region, ok := enc.RegionAt(memberOf(s.T(), enc, member).Position)
	s.Require().True(ok)
	return region
}

func (s *StatusPiecesSuite) sheet(who string) string {
	stored, err := s.characters.GetCharacter(context.Background(), who)
	s.Require().NoError(err)
	raw, err := json.Marshal(stored)
	s.Require().NoError(err)
	return string(raw)
}

// the four pieces of the march, as alice is told them when five rounds pass
// between the words and the set down.
func theMarchTold() []string {
	return cat(
		[]string{"show:fade_out:" + marchedCause, "show:words:" + marchWords + ":" + marchedCause},
		ticks(5),
		[]string{fmt.Sprintf("relocate:alice:both:%s:to=region-cells:words=\"\"", relocateCause), "show:fade_in:" + marchedCause},
	)
}

// Catches a piece skipped, doubled, shown the wrong way, or run out of order:
// alice is shown the fade and the words, the world's clock rises by five
// between the words and the set down, she is set down in the cells with the
// fixed cause and no words of the move's own, and then shown the fade in. Her
// sheet holds nothing new, because the status holds nothing.
func (s *StatusPiecesSuite) TestTheMarch() {
	mgr := s.host("alice")
	baseline := s.told(mgr, "alice")
	sheetBefore, clockBefore := s.sheet("alice"), s.clock()

	s.Require().NoError(s.say(mgr, "alice", "march"))

	s.Equal(theMarchTold(), since(s.told(mgr, "alice"), baseline))
	s.Equal(clockBefore+5, s.clock(), "five rounds of the world passed")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"), "she stands in the cells")
	s.Equal(sheetBefore, s.sheet("alice"), "no condition and no application: the status holds nothing")
}

// Catches a status that holds nothing being remembered as given: the line
// said again does all of it again.
func (s *StatusPiecesSuite) TestGivenAgain() {
	mgr := s.host("alice")
	baseline := s.told(mgr, "alice")
	s.Require().NoError(s.say(mgr, "alice", "march"))
	s.stand("alice", spatial.Position{X: -3, Y: 4})
	clockBefore := s.clock()
	s.Require().NoError(s.say(mgr, "alice", "march"))

	s.Equal(append(theMarchTold(), theMarchTold()...), since(s.told(mgr, "alice"), baseline))
	s.Equal(clockBefore+5, s.clock(), "the second giving passed five more rounds")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
}

// Catches the pieces sorted by kind or carried out in a fixed order: the
// status writes the set down before the words and the rounds after it, and
// that is the order alice is told.
func (s *StatusPiecesSuite) TestTheOrderWrittenIsTheOrderRun() {
	mgr := s.host("alice")
	baseline := s.told(mgr, "alice")
	clockBefore := s.clock()

	s.Require().NoError(s.say(mgr, "alice", "march-late"))

	const late = "site:statuses:marched-late"
	s.Equal(cat(
		[]string{"show:fade_out:" + late, fmt.Sprintf("relocate:alice:both:%s:to=region-cells:words=\"\"", relocateCause)},
		ticks(2),
		[]string{"show:words:Hours later, you wake.:" + late, "show:fade_in:" + late},
	), since(s.told(mgr, "alice"), baseline))
	s.Equal(clockBefore+2, s.clock())
}

// Catches pieces carried out for a status already held, or not carried out
// for a first giving of a status that holds something: the first giving
// carries them out and she holds the status; the second answers already held
// and carries nothing out.
func (s *StatusPiecesSuite) TestAStatusThatHoldsSomethingCarriesItsPiecesOnce() {
	mgr := s.host("alice")
	baseline := s.told(mgr, "alice")
	s.Require().NoError(s.say(mgr, "alice", "march-held"))

	const held = "site:statuses:marched-and-held"
	first := cat(
		[]string{"show:fade_out:" + held, "show:words:" + marchWords + ":" + held},
		ticks(5),
		[]string{fmt.Sprintf("relocate:alice:both:%s:to=region-cells:words=\"\"", relocateCause), "show:fade_in:" + held},
	)
	s.Equal(first, since(s.told(mgr, "alice"), baseline))
	s.Contains(s.sheet("alice"), "Marched and held", "she holds the status")

	s.stand("alice", spatial.Position{X: -3, Y: 4})
	afterFirst, sheetAfter, clockAfter := s.told(mgr, "alice"), s.sheet("alice"), s.clock()
	s.Require().NoError(s.say(mgr, "alice", "march-held"))

	s.Equal(afterFirst, s.told(mgr, "alice"), "nothing was shown, moved or passed by the second giving")
	s.Equal(clockAfter, s.clock(), "the clock is unchanged by it")
	s.Equal(sheetAfter, s.sheet("alice"), "her sheet is as it was")
	s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, "alice"), "she was not moved")
}

// Catches a receiver dropped, pieces carried out for one only, or pieces
// shared: each of alice and bob is told their own three shows, each is told
// their own set down, they stand on two different cells of the region, and at
// shared view bob is not shown alice's pieces (nor she his).
func (s *StatusPiecesSuite) TestTwoReceivers() {
	mgr := s.host("alice", "bob")
	s.world().Sharing = encounter.SharingView
	aliceBase, bobBase := s.told(mgr, "alice"), s.told(mgr, "bob")
	clockBefore := s.clock()

	s.Require().NoError(s.say(mgr, "alice", "march-all"))

	own := []string{"show:fade_out:" + marchedCause, "show:words:" + marchWords + ":" + marchedCause, "show:fade_in:" + marchedCause}
	for _, who := range []string{"alice", "bob"} {
		told := since(s.told(mgr, who), map[string][]string{"alice": aliceBase, "bob": bobBase}[who])
		s.Equal(own, startingWith(told, "show:"), "%s is shown their own three, once each, and none of the other's", who)
		s.Equal([]string{fmt.Sprintf("relocate:%s:both:%s:to=region-cells:words=\"\"", who, relocateCause)},
			startingWith(told, "relocate:"+who+":"), "%s is told their own set down", who)
	}
	s.GreaterOrEqual(s.clock(), clockBefore+5, "the rounds of the world passed")

	enc, err := mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.NotEqual(memberOf(s.T(), enc, "alice").Position, memberOf(s.T(), enc, "bob").Position, "two different cells")
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "alice"))
	s.Equal(encounter.RegionID("region-cells"), s.regionOf(mgr, "bob"))
}

// startingWith is what was told that starts with the prefix, in order.
func startingWith(told []string, prefix string) []string {
	return slices.DeleteFunc(slices.Clone(told), func(a string) bool { return !strings.HasPrefix(a, prefix) })
}

// Catches an onlooker told the status's own ref (which would spell the
// place), the destination, or the words: carol, who stays in the hall and
// watches alice go, is told alice left with the fixed cause, and is shown
// nothing.
func (s *StatusPiecesSuite) TestAnOnlooker() {
	mgr := s.host("alice", "carol")
	s.world().Sharing = encounter.SharingOwn
	baseline := s.told(mgr, "carol")

	s.Require().NoError(s.say(mgr, "alice", "march"))

	told := since(s.told(mgr, "carol"), baseline)
	s.Contains(told, fmt.Sprintf("relocate:alice:left:%s:to=none:words=\"\"", relocateCause),
		"carol saw her leave: the end, the fixed cause, no place and no words")
	for _, a := range told {
		s.NotContains(a, "show:", "carol is shown nothing of alice's screen")
		s.NotContains(a, "marched", "the status's id is never told to one who only saw her go")
	}
}

// Catches a line half done: a region with no room for the line's receivers
// refuses the WHOLE line as ErrNoRoom before any sheet is saved, anything is
// shown or moved, or the clock moves. With a room whose cell is taken, and
// with two receivers and room for one.
func (s *StatusPiecesSuite) TestNoRoomRefusesTheWholeLine() {
	for _, tc := range []struct {
		name, option string
		party        []string
	}{
		{"a region with no free cell", "full", []string{"alice"}},
		{"two receivers and room for one", "closet-all", []string{"alice", "bob"}},
	} {
		s.Run(tc.name, func() {
			mgr := s.host(tc.party...)
			baseline := map[string][]string{}
			for _, p := range tc.party {
				baseline[p] = s.told(mgr, p)
			}
			// Hurt, so that a heal given before the refusal would be saved.
			for _, p := range tc.party {
				stored, err := s.characters.GetCharacter(context.Background(), p)
				s.Require().NoError(err)
				stored.HitPoints = 20
				s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))
			}
			before, err := json.Marshal(s.world())
			s.Require().NoError(err)
			saves, clock := s.characters.saves, s.clock()

			err = s.say(mgr, "alice", tc.option)

			s.Require().ErrorIs(err, session.ErrNoRoom)
			after, merr := json.Marshal(s.world())
			s.Require().NoError(merr)
			s.JSONEq(string(before), string(after), "the world is as it was: nobody moved")
			s.Equal(saves, s.characters.saves, "no sheet was saved")
			for _, p := range tc.party {
				stored, err := s.characters.GetCharacter(context.Background(), p)
				s.Require().NoError(err)
				s.Equal(20, stored.HitPoints, "%s was healed by nothing", p)
			}
			s.Equal(clock, s.clock(), "the clock is unchanged")
			for _, p := range tc.party {
				s.Equal(baseline[p], s.told(mgr, p), "%s was shown nothing", p)
				s.Equal(encounter.RegionID("hall"), s.regionOf(mgr, encounter.MemberID(p)))
			}
		})
	}
}

// Catches a status that holds nothing refused, or remembered: a hurt alice
// is healed by 2, and again by 2 when given again.
//
// The healing's own source name ("A dose") is not read here: the session
// tells no event of a status's heal, so the name is not observable at this
// door; the resolution module's own test reads it (reported on rpg-project#1315).
func (s *StatusPiecesSuite) TestADose() {
	mgr := s.host("alice")
	stored, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	stored.HitPoints = 20
	s.Require().NoError(s.characters.SaveCharacter(context.Background(), stored))

	s.Require().NoError(s.say(mgr, "alice", "dose"))
	healed, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	s.Equal(22, healed.HitPoints, "healed by 2")

	s.Require().NoError(s.say(mgr, "alice", "dose"))
	again, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	s.Equal(24, again.HitPoints, "healed by 2 again: nothing says it was given")
}
