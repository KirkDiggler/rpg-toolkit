// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// relocate_announced_test.go is A RELOCATION TOLD TO ITS HOST
// (rpg-project#1336, slice 7c of rpg-project#989): every relocation the
// encounter carries out announces one `relocated` boundary per member moved,
// in the order asked, through the Announcer.

// relRecorder is an Announcer that keeps every call it heard, and fails the
// kind it is told to.
type relRecorder struct {
	calls  [][]encounter.Boundary
	failOn encounter.BoundaryKind
	err    error
}

func (r *relRecorder) Announce(_ context.Context, _ *encounter.Encounter, crossed []encounter.Boundary) error {
	r.calls = append(r.calls, append([]encounter.Boundary(nil), crossed...))
	for _, b := range crossed {
		if r.failOn != "" && b.Kind == r.failOn {
			return r.err
		}
	}

	return nil
}

// relocated is every relocated boundary heard, each call kept apart.
func (r *relRecorder) relocated() [][]encounter.Boundary {
	var out [][]encounter.Boundary
	for _, c := range r.calls {
		var some []encounter.Boundary
		for _, b := range c {
			if b.Kind == encounter.MemberRelocated {
				some = append(some, b)
			}
		}
		if len(some) > 0 {
			out = append(out, some)
		}
	}

	return out
}

type RelocateAnnouncedSuite struct {
	suite.Suite
}

func TestRelocateAnnouncedSuite(t *testing.T) { suite.Run(t, new(RelocateAnnouncedSuite)) }

// party is relocate_test's hall (Alice and Bob in a, Dan in b, Carol in c),
// built from the same setup with the recorder in the quiet announcer's place.
func (s *RelocateAnnouncedSuite) party(rec *relRecorder) *encounter.Encounter {
	members := []encounter.MemberInput{
		at(relAlice, encounter.KindPlayer, 2, 5), at(relBob, encounter.KindPlayer, 4, 5),
		at(relDan, encounter.KindPlayer, 15, 5), at(relCarol, encounter.KindPlayer, 25, 5),
	}
	sheets := sheetFacts{}
	for _, m := range members {
		sheets[m.ID] = encounter.SheetFacts{SpeedFeet: 30}
	}
	setup := noiseHallSetup(encounter.DoorIsClosed(), encounter.DoorIsClosed(), sheets, passDriver{}, members...)
	setup.Announcer = rec
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)

	return enc
}

// TestOneBoundaryPerMemberMovedInTheOrderAsked: Dan is set down on Alice's
// cell while Alice goes to room c, so the engine applies Alice's move first
// (it frees Dan's cell) and the ids sort alice, dan; the moves are written
// dan, alice. The host hears one call, in the order WRITTEN.
func (s *RelocateAnnouncedSuite) TestOneBoundaryPerMemberMovedInTheOrderAsked() {
	rec := &relRecorder{}
	enc := s.party(rec)
	_, err := enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: relDan, To: cellAt(2, 5)}, {Member: relAlice, To: cellAt(26, 5)}},
		Cause: relCause,
	})
	s.Require().NoError(err)

	got := rec.relocated()
	s.Require().Len(got, 1, "one Announce call holds the whole relocation")
	s.Require().Len(got[0], 2)
	s.Equal([]encounter.MemberID{relDan, relAlice}, []encounter.MemberID{got[0][0].Subject, got[0][1].Subject})
	for _, b := range got[0] {
		s.Equal(encounter.MemberRelocated, b.Kind)
		s.Zero(b.Round, "it is not a round boundary")
	}
}

// TestARefusedRelocationAnnouncesNothing: a destination that is not
// standable refuses, and the host hears no relocation.
func (s *RelocateAnnouncedSuite) TestARefusedRelocationAnnouncesNothing() {
	rec := &relRecorder{}
	enc := s.party(rec)
	_, err := enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: relAlice, To: cellAt(-3, 2)}}, Cause: relCause,
	})
	s.Require().ErrorIs(err, encounter.ErrBadPlacement)
	s.Empty(rec.relocated())
}

// TestAnAnnouncerThatFailsFailsTheRelocation: the host's error comes back
// wrapped.
func (s *RelocateAnnouncedSuite) TestAnAnnouncerThatFailsFailsTheRelocation() {
	boom := errors.New("host says no")
	rec := &relRecorder{failOn: encounter.MemberRelocated, err: boom}
	enc := s.party(rec)
	_, err := enc.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: relAlice, To: cellAt(26, 5)}}, Cause: relCause,
	})
	s.Require().Error(err)
	s.ErrorIs(err, boom)
}

// TestASecretPassageAnnouncesTheWalker: the grate's grant sets Alice down in
// room c, and the host hears her relocation, hers alone. The world is
// secretpassage_test's hall with the recorder in the quiet announcer's place.
func (s *RelocateAnnouncedSuite) TestASecretPassageAnnouncesTheWalker() {
	rec := &relRecorder{}
	enc := s.passageHall(rec)
	_, err := enc.Speak(context.Background(), &encounter.SpeakInput{
		Actor: relAlice, Target: psgScullion, OptionID: "favour", Range: speakReach, Roller: rollsLowest{},
	})
	s.Require().NoError(err)
	s.Empty(rec.relocated(), "being told the way moves nobody")
	_, err = enc.Speak(context.Background(), &encounter.SpeakInput{
		Actor: relAlice, Prop: psgGrate, OptionID: "down", Range: speakReach, Roller: rollsLowest{},
	})
	s.Require().NoError(err)

	got := rec.relocated()
	s.Require().Len(got, 1)
	s.Require().Len(got[0], 1)
	s.Equal(relAlice, got[0][0].Subject)
}

// passageHall is SecretPassageSuite.hall's world, party included.
func (s *RelocateAnnouncedSuite) passageHall(rec *relRecorder) *encounter.Encounter {
	scullion := at(psgScullion, encounter.KindMonster, 5, 2)
	scullion.Options = []encounter.Option{{
		ID: "favour", Say: "A way out?",
		Success: []encounter.Answer{{Weight: 1, Say: "The grate."}},
		Grants:  []encounter.RowGrant{{Consequence: encounter.Consequence{Tells: psgWay}}},
	}}
	members := []encounter.MemberInput{
		at(relAlice, encounter.KindPlayer, 4, 4), at(relBob, encounter.KindPlayer, 6, 4), at(relDan, encounter.KindPlayer, 15, 5), scullion,
	}
	sheets := sheetFacts{}
	for _, m := range members {
		sheets[m.ID] = encounter.SheetFacts{SpeedFeet: 30}
	}
	setup := noiseHallSetup(encounter.DoorIsClosed(), encounter.DoorIsClosed(), sheets, passDriver{}, members...)
	setup.Announcer = rec
	setup.Field.Regions = append(setup.Field.Regions, rectRegion(string(psgNook), 30, 0, 1, 1))
	no := false
	setup.Field.Props = []encounter.PropInput{
		{ID: psgGrate, Ref: "dnd5e:props:test:grate", At: cellAt(5, 4), BlocksMovement: &no, BlocksLineOfSight: &no,
			Options: []encounter.Option{psgDown}},
	}
	setup.Field.Intel = []encounter.IntelRecord{{ID: psgWay, Reveals: encounter.RevealTargets{Concealment: psgPassage}}}
	setup.Field.Concealments = []encounter.ConcealmentInput{{
		ID: psgPassage, Checks: []encounter.CheckApproach{{Ability: "investigation", DC: 30}}, Props: []encounter.PropID{psgGrate},
	}}
	setup.CheckResolver = findsNothing{}
	setup.Witness = nobodyPerceives{}
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)

	return enc
}

// Catches a rename of the relocation kind: a host's resolver looks it up by
// this very string.
func TestTheRelocatedSpellingIsPinned(t *testing.T) {
	require.Equal(t, encounter.BoundaryKind("relocated"), encounter.MemberRelocated)
}
