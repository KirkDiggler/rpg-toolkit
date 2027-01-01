// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// world_round_internal_test.go pins THE WORLD'S ROUND TOLD (status_lapse.go):
// every round the world clock's high-water reaches is told once, in order, as
// a [WorldRoundPassed] with that round's lapses just before it, and a place
// holds a count exactly as a member does.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const wrPit = "pit"

// callAnnouncer records each Announce call as it came.
type callAnnouncer struct{ calls [][]Boundary }

func (a *callAnnouncer) Announce(_ context.Context, _ *Encounter, crossed []Boundary) error {
	a.calls = append(a.calls, append([]Boundary(nil), crossed...))
	return nil
}

// all is every boundary announced, in order.
func (a *callAnnouncer) all() []Boundary {
	var out []Boundary
	for _, c := range a.calls {
		out = append(out, c...)
	}
	return out
}

type WorldRoundSuite struct {
	suite.Suite
	rec *callAnnouncer
	in  *SetupInput
}

func TestWorldRoundSuite(t *testing.T) { suite.Run(t, new(WorldRoundSuite)) }

func (s *WorldRoundSuite) SetupTest() {
	s.rec = &callAnnouncer{}
	s.in = &SetupInput{
		Field: FieldInput{
			Canvas:  CanvasInput{Void: VoidIsOpaque(), Orientation: HexesArePointyTop()},
			Regions: []RegionInput{rectRegion("r1", 0, 0, 8, 8)},
			Places: []PlaceInput{{ID: wrPit, Name: "Burning pit", Cells: []spatial.Position{{X: 5, Y: 5}}, Holds: "burning",
				Ref: "dnd5e:conditions:burning", Opens: PlaceOpensWhenNamed, UntilRounds: 2}},
		},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: lapseCapabilities(s.rec),
	}
}

func (s *WorldRoundSuite) open() *Encounter {
	enc, err := NewEncounter(s.in)
	s.Require().NoError(err)
	return enc
}

func (s *WorldRoundSuite) arm(enc *Encounter, in ArmStatusLapseInput) {
	in.Status = "held"
	s.Require().NoError(enc.ArmStatusLapse(&in))
}

func round(r uint64) Boundary { return Boundary{Kind: WorldRoundPassed, WorldRound: r} }

func (s *WorldRoundSuite) TestEachRoundIsToldWithItsLapsesFirst() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "a", Rounds: 1})
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "b", Rounds: 2})

	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Require().NoError(enc.spendWorldAction("alice"))

	s.Equal([][]Boundary{
		{{Kind: StatusLapsed, Subject: "bob", Application: "a", WorldRound: 1}, round(1)},
		{{Kind: StatusLapsed, Subject: "bob", Application: "b", WorldRound: 2}, round(2)},
		{round(3)},
	}, s.rec.calls, "one call per raise: that round's lapses, then the round, and a round with nothing due is still told")
}

func (s *WorldRoundSuite) TestACountArmedThisRoundLapsesNextRound() {
	enc := s.open()
	s.Require().NoError(enc.spendWorldAction("alice")) // round 1
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "marker", Rounds: 1})

	s.Require().NoError(enc.spendWorldAction("alice")) // round 2
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: "marker", WorldRound: 2}, round(2)}, s.rec.calls[1])
}

func (s *WorldRoundSuite) TestARestIsItsRoundsInOneCall() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "early", Rounds: 2})
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "late", Rounds: 600})

	s.Require().NoError(enc.elapseWorld(600))

	s.Require().Len(s.rec.calls, 1, "a jump is one call")
	got := s.rec.calls[0]
	s.Len(got, 602, "six hundred rounds and two lapses")
	s.Equal([]Boundary{round(1), {Kind: StatusLapsed, Subject: "bob", Application: "early", WorldRound: 2}, round(2), round(3)}, got[:4])
	s.Equal([]Boundary{round(599), {Kind: StatusLapsed, Subject: "bob", Application: "late", WorldRound: 600}, round(600)}, got[599:])
	for i := 1; i < len(got); i++ {
		s.LessOrEqual(got[i-1].WorldRound, got[i].WorldRound, "in round order")
	}
}

func (s *WorldRoundSuite) TestNothingRaisedIsNothingTold() {
	enc := s.open()
	s.Require().NoError(enc.worldRoundsDue())
	s.Empty(s.rec.calls)
}

func (s *WorldRoundSuite) TestAPlaceHoldsACount() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Place: wrPit, Application: "pit-fire", Rounds: 2})

	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Require().NoError(enc.spendWorldAction("alice"))

	s.Equal([]Boundary{{Kind: StatusLapsed, Place: wrPit, Application: "pit-fire", WorldRound: 2}, round(2)}, s.rec.calls[1],
		"the place's count lapses as a member's does, naming the place and nobody")
}

func (s *WorldRoundSuite) TestAPlacesCountIsClearedAndScaledAsAMembersIs() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Place: wrPit, Application: "pit-fire", Rounds: 4})
	out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Place: wrPit, Application: "pit-fire", Times: 1, Over: 2})
	s.Require().NoError(err)
	s.Equal(uint64(2), out.RoundsLeft)

	s.Require().NoError(enc.ClearStatusLapse(&ClearStatusLapseInput{Application: "pit-fire"}))
	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Require().NoError(enc.spendWorldAction("alice"))
	for _, b := range s.rec.all() {
		s.NotEqual(StatusLapsed, b.Kind, "a cleared count never lapses")
	}
}

func (s *WorldRoundSuite) TestAPlacesCountSurvivesTheSavedForm() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Place: wrPit, Application: "pit-fire", Rounds: 2})
	s.Require().NoError(enc.spendWorldAction("alice"))

	data := enc.ToData()
	s.Equal([]StatusLapseData{{Place: wrPit, Status: "held", Application: "pit-fire", At: 2}}, data.Lapses)
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var decoded EncounterData
	s.Require().NoError(json.Unmarshal(raw, &decoded))
	rec := &callAnnouncer{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: lapseCapabilities(rec)})
	s.Require().NoError(err)

	s.Require().NoError(loaded.spendWorldAction("alice"))
	s.Equal([][]Boundary{{{Kind: StatusLapsed, Place: wrPit, Application: "pit-fire", WorldRound: 2}, round(2)}}, rec.calls,
		"after a load the next round told is the next round raised, not every round again")
}

func (s *WorldRoundSuite) TestAHolderIsAMemberOrAPlaceExactlyOne() {
	enc := s.open()
	for name, c := range map[string]struct {
		in   ArmStatusLapseInput
		want error
	}{
		"both":          {ArmStatusLapseInput{Member: "bob", Place: wrPit, Application: "x", Rounds: 1}, ErrInvalidData},
		"neither":       {ArmStatusLapseInput{Application: "x", Rounds: 1}, ErrInvalidData},
		"no such place": {ArmStatusLapseInput{Place: "nowhere", Application: "x", Rounds: 1}, ErrNoPlace},
		"no member":     {ArmStatusLapseInput{Member: "carol", Application: "x", Rounds: 1}, ErrNotMember},
	} {
		s.Run(name, func() {
			c.in.Status = "held"
			s.ErrorIs(enc.ArmStatusLapse(&c.in), c.want)
		})
	}
}

func (s *WorldRoundSuite) TestASavedCountOfNoHolderOrAnUnknownPlaceIsRefused() {
	enc := s.open()
	for name, lapse := range map[string]StatusLapseData{
		"both":          {Member: "bob", Place: wrPit, Status: "held", Application: "x", At: 3},
		"neither":       {Status: "held", Application: "x", At: 3},
		"no such place": {Place: "nowhere", Status: "held", Application: "x", At: 3},
	} {
		s.Run(name, func() {
			data := enc.ToData()
			data.Lapses = []StatusLapseData{lapse}
			_, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: lapseCapabilities(&callAnnouncer{})})
			s.ErrorIs(err, ErrInvalidData)
		})
	}
}

// A held announcement may carry a world round, or a place's lapse, neither of
// which names a member: a saved pause holding one is a pause this build wrote.
func (s *WorldRoundSuite) TestAHeldWorldRoundAndAPlacesLapseAreAPauseThisBuildWrote() {
	members := map[core.EntityID]struct{}{"alice": {}}
	pause := func(c CrossingData) *PauseData {
		return &PauseData{Member: "alice", Boundary: &BoundaryPauseData{Rest: [][]CrossingData{{c}}}}
	}
	s.NoError(validateBoundaryPause(pause(CrossingData{Kind: WorldRoundPassed, WorldRound: 3}), members))
	s.NoError(validateBoundaryPause(pause(CrossingData{Kind: StatusLapsed, Place: wrPit, Application: "pit-fire", WorldRound: 3}), members))
	s.ErrorIs(validateBoundaryPause(pause(CrossingData{Kind: TurnStarted}), members), ErrInvalidData, "a turn is still about somebody")
	s.ErrorIs(validateBoundaryPause(pause(CrossingData{Kind: StatusLapsed, Application: "x"}), members), ErrInvalidData,
		"a lapse names its member or its place")
}

// A place and a member holding one application and count are two holders
// (ruling 23a): each lapses, and scaling one leaves the other.
func (s *WorldRoundSuite) TestAPlaceAndAMemberAreTwoHolders() {
	enc := s.open()
	s.arm(enc, ArmStatusLapseInput{Place: wrPit, Application: "pit-fire", Count: "touched", Rounds: 2})
	s.arm(enc, ArmStatusLapseInput{Member: "bob", Application: "pit-fire", Count: "touched", Rounds: 2})
	out, err := enc.ScaleStatusLapse(&ScaleStatusLapseInput{Place: wrPit, Application: "pit-fire", Count: "touched", Times: 1, Over: 2})
	s.Require().NoError(err)
	s.Equal(uint64(1), out.RoundsLeft)

	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Require().NoError(enc.spendWorldAction("alice"))
	s.Equal([]Boundary{{Kind: StatusLapsed, Place: wrPit, Application: "pit-fire", Count: "touched", WorldRound: 1}, round(1)}, s.rec.calls[0])
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: "pit-fire", Count: "touched", WorldRound: 2}, round(2)}, s.rec.calls[1])
}
