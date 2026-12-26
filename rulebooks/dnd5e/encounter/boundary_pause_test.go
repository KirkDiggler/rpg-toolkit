// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// boundary_pause_test.go is A BOUNDARY'S HEARING THAT ASKS SOMEBODY: the
// Announcer answers [encounter.ErrAnnouncePaused] at one crossing, the
// encounter keeps a [encounter.PauseBoundary], nothing after the crossing
// happens, and [encounter.Encounter.Resume] goes on from there, every
// crossing heard exactly once.

// pausingAnnouncer journals every crossing it is handed and pauses, once,
// on the announcement holding the crossing at ("kind:subject").
type pausingAnnouncer struct {
	j      *journal
	at     string
	paused bool
	calls  [][]string
}

func (a *pausingAnnouncer) Announce(_ context.Context, _ *encounter.Encounter, crossed []encounter.Boundary) error {
	var call []string
	hit := false
	for _, b := range crossed {
		entry := fmt.Sprintf("%s:%s:r%d", b.Kind, b.Subject, b.Round)
		a.j.add(entry)
		call = append(call, entry)
		hit = hit || fmt.Sprintf("%s:%s", b.Kind, b.Subject) == a.at
	}
	a.calls = append(a.calls, call)
	if hit && !a.paused {
		a.paused = true
		return fmt.Errorf("a window is open: %w", encounter.ErrAnnouncePaused)
	}
	return nil
}

// last is the last announcement handed over.
func (a *pausingAnnouncer) last() []string {
	if len(a.calls) == 0 {
		return nil
	}
	return a.calls[len(a.calls)-1]
}

type BoundaryPauseSuite struct {
	BoundaryTestSuite
}

func TestBoundaryPauseSuite(t *testing.T) { suite.Run(t, new(BoundaryPauseSuite)) }

// count is how many times entry was heard.
func count(j *journal, entry string) int {
	n := 0
	for _, e := range j.entries {
		if e == entry {
			n++
		}
	}
	return n
}

// pausedAtBoundary requires enc to hold a boundary pause.
func (s *BoundaryPauseSuite) pausedAtBoundary(enc *encounter.Encounter) {
	kind, ok := enc.PauseKind()
	s.Require().True(ok, "the encounter is paused")
	s.Equal(encounter.PauseBoundary, kind)
}

// TestATurnEndThatAsksStopsTheDrive: alice ends her turn and its hearing
// asks somebody. The verb succeeds, paused; the goblin her turn handed to
// does not swing and nothing more is heard; EndTurn is refused while the
// window is open. Resumed, the goblin is driven (its swing after its turn
// start), and alice's turn end and the goblin's turn start were each heard
// once.
func (s *BoundaryPauseSuite) TestATurnEndThatAsksStopsTheDrive() {
	j := &journal{}
	ann := &pausingAnnouncer{j: j, at: "turn_ended:alice"}
	driver := &scriptedDriver{intents: []encounter.TurnIntent{encounter.Attack{Target: alice, Action: testMeleeAction}}}
	enc, err := s.adjacentFight(driver, journalStriker{j: j, inner: &scriptedStriker{kind: encounter.OutcomeMissed}}, ann)
	s.Require().NoError(err)

	out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.True(out.Paused)
	s.pausedAtBoundary(enc)
	s.Equal(alice, enc.PausedMember())
	s.Equal([]string{"turn_ended:alice:r1", "turn_started:goblin:r1"}, ann.last(), "the paused announcement is the last heard")
	s.Equal(-1, j.indexOf("strike:goblin"), "nobody acts before the answer")
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: goblin})
	s.ErrorIs(err, encounter.ErrTurnPaused)

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.Equal(encounter.PauseBoundary, resumed.Kind)
	s.False(resumed.Paused)
	s.False(enc.Paused())
	s.Equal(alice, resumed.Next, "the drive hands back to alice")
	s.Less(j.indexOf("turn_started:goblin:r1"), j.indexOf("strike:goblin"))
	s.Less(j.indexOf("strike:goblin"), j.indexOf("turn_started:alice:r2"))
	for _, entry := range []string{"turn_ended:alice:r1", "turn_started:goblin:r1", "turn_ended:goblin:r1", "turn_started:alice:r2"} {
		s.Equal(1, count(j, entry), "%s heard once: %v", entry, j.entries)
	}
}

// TestADrivenTurnsCrossingThatAsksStopsTheNextMember: alice's end drives
// bob then the goblin. The crossing inside the drive — bob's turn end and
// the goblin's start — asks somebody: bob swung, the goblin does not,
// until the resume, which drives it on.
func (s *BoundaryPauseSuite) TestADrivenTurnsCrossingThatAsksStopsTheNextMember() {
	for _, at := range []string{"turn_ended:bob", "turn_started:goblin"} {
		j := &journal{}
		ann := &pausingAnnouncer{j: j, at: at}
		striker := journalStriker{j: j, inner: &scriptedStriker{kind: encounter.OutcomeMissed}}
		enc, err := s.fightWithMonsters(killEveryoneStandingDriver{action: testMeleeAction}, striker, ann, goblin, bob)
		s.Require().NoError(err)

		out, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
		s.Require().NoError(err, at)
		s.True(out.Paused, at)
		s.pausedAtBoundary(enc)
		s.Equal([]string{"turn_ended:bob:r1", "turn_started:goblin:r1"}, ann.last(), at)
		s.NotEqual(-1, j.indexOf("strike:bob"), "%s: the first driven member swung", at)
		s.Equal(-1, j.indexOf("strike:goblin"), "%s: the next does not before the answer", at)

		resumed, err := enc.Resume(context.Background())
		s.Require().NoError(err, at)
		s.False(resumed.Paused, at)
		s.Less(j.indexOf("turn_started:goblin:r1"), j.indexOf("strike:goblin"), at)
		s.Equal(1, count(j, "turn_started:goblin:r1"), at)
		s.Equal(1, count(j, "turn_started:alice:r2"), at)
	}
}

// TestAFightsStartThatAsksHoldsItsFirstTurn: the fight forms with the
// goblin first; its start's hearing asks somebody, so the first turn is not
// announced and the goblin does not swing until the resume.
func (s *BoundaryPauseSuite) TestAFightsStartThatAsksHoldsItsFirstTurn() {
	j := &journal{}
	ann := &pausingAnnouncer{j: j, at: "combat_started:goblin"}
	striker := journalStriker{j: j, inner: &scriptedStriker{kind: encounter.OutcomeMissed}}
	enc, err := s.goblinFirst(killEveryoneStandingDriver{action: testMeleeAction}, striker, ann)
	s.Require().NoError(err)
	s.pausedAtBoundary(enc)
	s.Equal(-1, j.indexOf("turn_started:goblin:r1"), "the first turn waits: %v", j.entries)
	s.Equal(-1, j.indexOf("strike:goblin"))

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.False(resumed.Paused)
	s.Equal(alice, resumed.Next)
	s.Equal(1, count(j, "turn_started:goblin:r1"), "%v", j.entries)
	s.Less(j.indexOf("turn_started:goblin:r1"), j.indexOf("strike:goblin"))
	s.Equal(1, count(j, "combat_started:goblin:r1"))
}

// orderReversed places the members in the reverse of the order given.
type orderReversed struct{}

func (orderReversed) RollInitiative(members []encounter.MemberID) ([]encounter.InitiativeRoll, error) {
	reversed := make([]encounter.MemberID, len(members))
	for i, m := range members {
		reversed[len(members)-1-i] = m
	}
	return encounter.PlacedInOrder(reversed), nil
}

// goblinFirst is the adjacent fight with the goblin first in the order.
func (s *BoundaryPauseSuite) goblinFirst(
	driver encounter.Driver, striker encounter.Striker, announcer encounter.Announcer,
) (*encounter.Encounter, error) {
	return encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 3, Y: 2}},
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{}, HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{alice: {}, goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}},
			Participation: everyoneStanding{}, Initiative: orderReversed{}, Driver: driver,
			Actors: encounter.Actors{Striker: striker, Mover: quietMover{}, Announcer: announcer},
		},
	})
}

// TestAFightsEndThatAsksIsResumedWithNothingLeft: the fight is called off
// and its ending's hearing asks somebody. Every member's ending was handed
// over in the one announcement; the resume hears nothing again.
func (s *BoundaryPauseSuite) TestAFightsEndThatAsksIsResumedWithNothingLeft() {
	j := &journal{}
	ann := &pausingAnnouncer{j: j, at: "combat_ended:alice"}
	enc, err := s.adjacentFight(passDriver{}, &scriptedStriker{kind: encounter.OutcomeMissed}, ann)
	s.Require().NoError(err)
	_, err = enc.Dissolve(&encounter.DissolveInput{Member: alice})
	s.Require().NoError(err)
	s.pausedAtBoundary(enc)
	heard := len(ann.calls)

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.False(resumed.Paused)
	s.Len(ann.calls, heard, "nothing is announced again")
	s.Equal(1, count(j, "combat_ended:alice:r1"))
	s.Equal(1, count(j, "combat_ended:goblin:r1"))
}

// relocateCause is the hall's cut, paying rounds rounds.
func relocateCause(rounds int) encounter.RelocationCause {
	c := relCause
	c.Rounds = rounds
	return c
}

// hall is the relocation hall (Alice and Bob in room a) with ann announcing.
func (s *BoundaryPauseSuite) hall(ann encounter.Announcer) (*encounter.Encounter, *encounter.SetupInput) {
	members := []encounter.MemberInput{at(relAlice, encounter.KindPlayer, 2, 5), at(relBob, encounter.KindPlayer, 4, 5)}
	setup := noiseHallSetup(encounter.DoorIsClosed(), encounter.DoorIsClosed(),
		sheetFacts{relAlice: {SpeedFeet: 30}, relBob: {SpeedFeet: 30}}, passDriver{}, members...)
	setup.Announcer = ann
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)
	return enc, setup
}

// reload is enc saved and loaded back over setup's capabilities.
func (s *BoundaryPauseSuite) reload(enc *encounter.Encounter, setup *encounter.SetupInput) *encounter.Encounter {
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: enc.ToData(), Capabilities: setup.Capabilities})
	s.Require().NoError(err)
	return loaded
}

// TestARelocationThatAsksOwesItsRounds: Alice is cut to room c at a cost of
// two rounds, and her relocation's hearing asks somebody: no round is paid
// before the answer. Saved and loaded while it waits, the resume pays both.
func (s *BoundaryPauseSuite) TestARelocationThatAsksOwesItsRounds() {
	ann := &pausingAnnouncer{j: &journal{}, at: "relocated:alice"}
	enc, setup := s.hall(ann)
	before := enc.ToData().Clock.HighWater
	_, err := enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: relAlice, To: cellAt(26, 5)}}, Cause: relocateCause(2),
	})
	s.Require().NoError(err)
	s.pausedAtBoundary(enc)
	s.Equal(before, enc.ToData().Clock.HighWater, "no round is paid before the answer")

	loaded := s.reload(enc, setup)
	s.pausedAtBoundary(loaded)
	resumed, err := loaded.Resume(context.Background())
	s.Require().NoError(err)
	s.False(resumed.Paused)
	s.Equal(before+2, loaded.ToData().Clock.HighWater, "the rounds owed are paid")
}

// TestALapseThatAsksStopsTheRounds: three rounds pass for Alice; her
// status lapses at the first, and its hearing asks somebody. The rounds
// stop there, Bob's lapse at the second is not heard; saved and loaded,
// the resume pays the two rounds left and hears Bob's lapse once.
func (s *BoundaryPauseSuite) TestALapseThatAsksStopsTheRounds() {
	j := &journal{}
	ann := &pausingAnnouncer{j: j, at: "status_lapsed:alice"}
	enc, setup := s.hall(ann)
	before := enc.ToData().Clock.HighWater
	s.Require().NoError(enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{Member: relAlice, Status: "bless", Application: "a1", Rounds: 1}))
	s.Require().NoError(enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{Member: relBob, Status: "bless", Application: "b1", Rounds: 2}))

	_, err := enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{relAlice}, Rounds: 3})
	s.Require().NoError(err)
	s.pausedAtBoundary(enc)
	s.Equal(before+1, enc.ToData().Clock.HighWater, "the rounds stop at the lapse")
	s.Equal(0, count(j, "status_lapsed:bob:r0"), "the next lapse waits: %v", j.entries)

	loaded := s.reload(enc, setup)
	resumed, err := loaded.Resume(context.Background())
	s.Require().NoError(err)
	s.False(resumed.Paused)
	s.Equal(before+3, loaded.ToData().Clock.HighWater, "the rounds left are paid")
	s.Equal(1, count(j, "status_lapsed:alice:r0"))
	s.Equal(1, count(j, "status_lapsed:bob:r0"))
}

// TestABoundaryPauseCarryingAWalkIsRefusedOnLoad: a stored boundary pause
// with a walk's remainder was not written by this build.
func (s *BoundaryPauseSuite) TestABoundaryPauseCarryingAWalkIsRefusedOnLoad() {
	ann := &pausingAnnouncer{j: &journal{}, at: "relocated:alice"}
	enc, setup := s.hall(ann)
	_, err := enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: relAlice, To: cellAt(26, 5)}}, Cause: relocateCause(1),
	})
	s.Require().NoError(err)
	for name, spoil := range map[string]func(*encounter.PauseData){
		"a walk":        func(p *encounter.PauseData) { p.Remaining = []encounter.PositionData{{X: 1, Y: 1}} },
		"no boundary":   func(p *encounter.PauseData) { p.Boundary = nil },
		"no rounds":     func(p *encounter.PauseData) { p.Boundary.Rounds.Left = 0 },
		"owed a ghost":  func(p *encounter.PauseData) { p.Boundary.Rounds.Members = []encounter.MemberID{"ghost"} },
		"an empty call": func(p *encounter.PauseData) { p.Boundary.Rest = [][]encounter.CrossingData{{}} },
	} {
		data := enc.ToData()
		s.Require().NotNil(data.Pause)
		s.Require().NotNil(data.Pause.Boundary)
		s.Require().NotNil(data.Pause.Boundary.Rounds)
		spoil(data.Pause)
		_, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: setup.Capabilities})
		s.ErrorIs(err, encounter.ErrInvalidData, name)
	}
}
