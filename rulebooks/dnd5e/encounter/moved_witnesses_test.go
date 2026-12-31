// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/internal/turntest"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// The moved beat is told to who saw the step land (rpg-project#2076): the
// mover, and every member whose sight reaches the mover at the destination,
// on the one sight answer the pass asks. A member who saw it only leave is
// told by its own sighted beat and its ghost; one who saw neither end is told
// nothing.

const (
	movedFog   = "fog"
	movedBilly = encounter.MemberID("billy")
	movedCara  = encounter.MemberID("cara")
)

// movedSight is how far each member sees: the cells listed, unlimited
// otherwise. It answers no veils, so a sight area veils everyone entirely.
type movedSight map[encounter.MemberID]int

func (m movedSight) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
		if cells, ok := m[id]; ok {
			out[id] = cells
		}
	}

	return out, nil
}

type MovedWitnessesSuite struct {
	suite.Suite
	enc *encounter.Encounter
}

func TestMovedWitnessesSuite(t *testing.T) { suite.Run(t, new(MovedWitnessesSuite)) }

// open is alice at (3,2) and bob at (3,3) in room-1, billy alone in room-2
// across opaque void, and cara at (12,2) at the far end of room-1; sight
// gives each member the cells listed, unlimited otherwise.
func (s *MovedWitnessesSuite) open(sight map[encounter.MemberID]int) {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas: encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{
				rectRegion(room1, 0, 0, 14, 10),
				rectRegion(room2, 30, 0, 5, 5),
			},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: cellAt(3, 2)},
			{ID: bob, Kind: encounter.KindPlayer, Position: cellAt(3, 3)},
			{ID: movedCara, Kind: encounter.KindPlayer, Position: cellAt(12, 2)},
			{ID: movedBilly, Kind: encounter.KindPlayer, Position: cellAt(32, 2)},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: turntest.Wrap(encounter.Capabilities{
			Sight:         movedSight(sight),
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        sheetFacts{alice: {SpeedFeet: 30}, bob: {}, movedBilly: {}, movedCara: {}},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        &scriptedDriver{},
			Actors:        encounter.Actors{Mover: quietMover{}, Announcer: quietAnnouncer{}},
		}),
		Retention: encounter.RetentionUnbounded,
	})
	s.Require().NoError(err)
	s.enc = enc
}

// walk steps alice east along row 2 to column to, one cell at a time.
func (s *MovedWitnessesSuite) walk(to int) {
	for x := 4; x <= to; x++ {
		_, err := s.enc.Step(&encounter.StepInput{Member: alice, To: cellAt(x, 2)})
		s.Require().NoError(err, "alice steps to column %d", x)
	}
}

// movedCells is every cell a member's story tells alice moved to, in order.
func (s *MovedWitnessesSuite) movedCells(audience encounter.MemberID) []spatial.Position {
	story, err := s.enc.Story(&encounter.StoryInput{Audience: audience})
	s.Require().NoError(err)
	var out []spatial.Position
	for _, entry := range story {
		var body struct {
			Beat     string           `json:"beat"`
			Member   string           `json:"member"`
			Position spatial.Position `json:"position"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &body))
		if body.Beat == encounter.BeatMoved && body.Member == string(alice) {
			out = append(out, body.Position)
		}
	}

	return out
}

// rowCells is alice's row-2 cells from column from to column to.
func rowCells(from, to int) []spatial.Position {
	var out []spatial.Position
	for x := from; x <= to; x++ {
		out = append(out, cellAt(x, 2))
	}

	return out
}

// TestEveryoneWhoSeesIsToldEveryStep: with nothing in the way, every member
// who sees alice is told every step she takes, as always; billy, across the
// void, sees none of them and is told none.
func (s *MovedWitnessesSuite) TestEveryoneWhoSeesIsToldEveryStep() {
	s.open(nil)
	s.walk(9)
	s.Equal(rowCells(4, 9), s.movedCells(alice), "the mover hears its own beat")
	s.Equal(rowCells(4, 9), s.movedCells(bob))
	s.Equal(rowCells(4, 9), s.movedCells(movedCara))
	s.Empty(s.movedCells(movedBilly), "a member who sees neither end is told nothing")
}

// TestAMemberWhoLostSightIsNotToldWhereSheWent is the issue's probe: bob,
// inside a fog, loses sight of alice and is told none of the steps that take
// her out of it; his own testimony holds where he last saw her, not where she
// went. Alice hears every step of her own.
func (s *MovedWitnessesSuite) TestAMemberWhoLostSightIsNotToldWhereSheWent() {
	s.open(nil)
	s.Require().NoError(s.enc.AddSightArea(&encounter.SightAreaInput{
		ID: movedFog, SourceID: "caster", Center: cellAt(3, 2), RadiusFeet: 20,
	}))
	s.Require().NoError(s.enc.RefreshPerception())
	s.walk(10)

	s.Equal(rowCells(4, 10), s.movedCells(alice), "the mover hears its own beat, fog or not")
	s.Empty(requireHolding(s.T(), s.enc, bob, alice).CurrentVia, "control: bob cannot see out of the fog")
	s.Empty(s.movedCells(bob), "bob, inside the fog, saw none of her steps and is told none")
	outside := s.movedCells(movedCara)
	s.Require().NotEmpty(outside, "cara, outside the fog, saw her come out of it")
	s.Equal(rowCells(4, 10)[len(rowCells(4, 10))-len(outside):], outside, "and is told each step from there on")
	s.Empty(s.movedCells(movedBilly))
}

// TestABlindedMemberIsToldNothing: a member with no sight at all witnesses
// no step, beside her or not; one who sees is told them all.
func (s *MovedWitnessesSuite) TestABlindedMemberIsToldNothing() {
	s.open(map[encounter.MemberID]int{bob: 0})
	s.walk(6)
	s.Empty(s.movedCells(bob), "bob is blinded: no step is his to witness")
	s.Equal(rowCells(4, 6), s.movedCells(movedCara))
	s.Equal(rowCells(4, 6), s.movedCells(alice))
}

// within is the cells of steps whose destination lies within reach cells of
// a member, in order.
func (s *MovedWitnessesSuite) within(member encounter.MemberID, reach int, steps []spatial.Position) []spatial.Position {
	where := s.where(member)
	var out []spatial.Position
	for _, cell := range steps {
		if s.enc.Distance(where, cell) <= float64(reach) {
			out = append(out, cell)
		}
	}

	return out
}

// where is a member's cell.
func (s *MovedWitnessesSuite) where(member encounter.MemberID) spatial.Position {
	members, err := s.enc.Members()
	s.Require().NoError(err)
	for _, m := range members {
		if m.ID == member {
			return m.Position
		}
	}
	s.FailNow("not a member", "%s", member)

	return spatial.Position{}
}

// TestAWitnessIsTakenAtTheDestination: cara sees four cells. Alice walks
// toward her: cara is told exactly the steps that land within her sight, so
// the first step she is told is the first she saw, not the one before it.
func (s *MovedWitnessesSuite) TestAWitnessIsTakenAtTheDestination() {
	s.open(map[encounter.MemberID]int{movedCara: 4})
	s.walk(10)
	told := s.movedCells(movedCara)
	s.Require().NotEmpty(told)
	s.Equal(s.within(movedCara, 4, rowCells(4, 10)), told)
	s.Less(len(told), len(rowCells(4, 10)), "control: some steps landed out of her sight")
}

// TestAMemberWhoSawHerLeaveIsNotToldWhereSheWent is the issue's case with
// sight's own edge: bob sees three cells. Alice walks away from him: he is
// told the steps that land within his sight and none after; his own
// testimony holds her as somewhere he does not know, so neither his story
// nor his ghost says where she went.
func (s *MovedWitnessesSuite) TestAMemberWhoSawHerLeaveIsNotToldWhereSheWent() {
	s.open(map[encounter.MemberID]int{bob: 3})
	s.walk(10)
	told := s.movedCells(bob)
	s.Require().NotEmpty(told, "control: bob saw her first steps")
	s.Equal(s.within(bob, 3, rowCells(4, 10)), told)
	s.Less(len(told), len(rowCells(4, 10)), "control: she walked out of his sight")

	held := requireHolding(s.T(), s.enc, bob, alice)
	s.Empty(held.CurrentVia, "control: bob holds her as a ghost")
	testimony, ok := encounter.DecodeSightTestimony(held.Payload)
	s.Require().True(ok)
	s.Equal(encounter.LocationUnknown, testimony.State, "his ghost does not know where she went either")
}

// TestABlindedMoverHearsItsOwnSteps: the mover is always told its own beat,
// sight or none (rpg-project#940: the actor hears its own).
func (s *MovedWitnessesSuite) TestABlindedMoverHearsItsOwnSteps() {
	s.open(map[encounter.MemberID]int{alice: 0})
	s.walk(6)
	s.Equal(rowCells(4, 6), s.movedCells(alice), "blind, she is still told where she went")
	s.Equal(rowCells(4, 6), s.movedCells(bob), "control: bob sees her")
}
