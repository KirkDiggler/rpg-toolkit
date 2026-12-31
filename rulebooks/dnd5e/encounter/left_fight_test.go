// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// LeftFightSuite holds what a settlement says about members who left a fight
// that goes on, or joined one already running (rpg-project#2074): typed facts
// read from the transferred beats the encounter already writes, beside
// FightsEnded and Falls.
type LeftFightSuite struct {
	deathScene
}

func TestLeftFightSuite(t *testing.T) {
	suite.Run(t, new(LeftFightSuite))
}

func (s *LeftFightSuite) baseline(enc *encounter.Encounter) uint64 {
	s.T().Helper()
	seq, err := enc.NextStorySeq()
	s.Require().NoError(err)
	return seq
}

func (s *LeftFightSuite) settled(enc *encounter.Encounter, from uint64) *encounter.SettlementOutput {
	s.T().Helper()
	out, err := enc.Settlement(&encounter.SettlementInput{FromSeq: from})
	s.Require().NoError(err)
	return out
}

func leftMembers(out *encounter.SettlementOutput) []encounter.MemberID {
	ids := make([]encounter.MemberID, 0, len(out.LeftFights))
	for _, l := range out.LeftFights {
		ids = append(ids, l.Member)
	}
	return ids
}

func joinedMembers(out *encounter.SettlementOutput) []encounter.MemberID {
	ids := make([]encounter.MemberID, 0, len(out.JoinedFights))
	for _, j := range out.JoinedFights {
		ids = append(ids, j.Member)
	}
	return ids
}

// Door: participation. A goblin the rulebook reports down drops out of a
// fight the wolf keeps going. The settlement says the goblin left a fight;
// no fight ended.
func (s *LeftFightSuite) TestADownedMemberLeavesAFightThatGoesOn() {
	down := &downList{}
	enc := s.trio(down)
	from := s.baseline(enc)

	down.down = []encounter.MemberID{goblin}
	_, err := aRound(enc)
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, s.clockOf(enc, alice), "control: the wolf keeps the fight going")

	out := s.settled(enc, from)
	s.Equal([]encounter.MemberID{goblin}, leftMembers(out))
	s.Empty(out.FightsEnded, "the fight goes on")
	s.Empty(out.JoinedFights)
	s.Require().NotEmpty(out.Falls)
	s.Less(out.Falls[0].Seq, out.LeftFights[0].Seq, "the fall is told before the leaving it caused")
}

// Door: a fight that ends is told as FightsEnded, not as everyone leaving it.
func (s *LeftFightSuite) TestAFightThatEndsIsNotALeaving() {
	enc := s.pair(&downList{})
	from := s.baseline(enc)

	_, err := enc.Dissolve(&encounter.DissolveInput{Member: alice})
	s.Require().NoError(err)

	out := s.settled(enc, from)
	s.Require().NotEmpty(out.FightsEnded)
	s.Empty(out.LeftFights, "its members are named on the ending, not as leavers")
	s.Empty(out.JoinedFights)
}

// Door: the host's own Transfer, out and back in, twice, inside one bound —
// the case session's clock comparison cannot see (it compares the start with
// the end, and the wolf ends where it began). Each move is listed, in the
// order it happened.
func (s *LeftFightSuite) TestOutAndInTwiceIsListedInOrder() {
	enc := s.trio(&downList{})
	from := s.baseline(enc)

	for range 2 {
		_, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
		s.Require().NoError(err)
		_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockTurn})
		s.Require().NoError(err)
	}
	s.Require().Equal(encounter.ClockTurn, s.clockOf(enc, wolf), "control: the wolf ends where it began")

	out := s.settled(enc, from)
	s.Equal([]encounter.MemberID{wolf, wolf}, leftMembers(out))
	s.Equal([]encounter.MemberID{wolf, wolf}, joinedMembers(out))
	s.Less(out.LeftFights[0].Seq, out.JoinedFights[0].Seq)
	s.Less(out.JoinedFights[0].Seq, out.LeftFights[1].Seq)
	s.Less(out.LeftFights[1].Seq, out.JoinedFights[1].Seq)

	joined := out.JoinedFights[1]
	at, err := enc.ClockOf(&encounter.ClockOfInput{Member: alice})
	s.Require().NoError(err)
	s.Equal(at.Round, joined.Round, "joined in the round the fight was on")
	s.GreaterOrEqual(joined.FirstRound, joined.Round, "its first turn is in that round or the next")
	s.Positive(joined.Round)
}

// Door: the host's Transfer, a join seated for the next round. Its first
// turn is in the round after the one it joined in, and the settlement says
// so: FirstRound is read from the beat, not copied from Round.
func (s *LeftFightSuite) TestAJoinSeatedForTheNextRoundHasItsFirstTurnThen() {
	enc := s.trio(&downList{})
	_, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)
	from := s.baseline(enc)

	_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockTurn, NextRound: true})
	s.Require().NoError(err)

	out := s.settled(enc, from)
	s.Require().Equal([]encounter.MemberID{wolf}, joinedMembers(out))
	joined := out.JoinedFights[0]
	s.Positive(joined.Round)
	s.Equal(joined.Round+1, joined.FirstRound, "seated for the next round")
}

// Door: FromSeq bounds the read, the same as FightsEnded and Falls.
func (s *LeftFightSuite) TestABoundPastTheMoveSettlesNothing() {
	enc := s.trio(&downList{})

	_, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)

	s.Equal([]encounter.MemberID{wolf}, leftMembers(s.settled(enc, 0)), "control: the whole record holds the leaving")
	later := s.settled(enc, s.baseline(enc))
	s.Empty(later.LeftFights)
	s.Empty(later.JoinedFights)
}

// Door: save and load. The facts are read from the record, so a loaded
// encounter settles exactly what the live one does.
func (s *LeftFightSuite) TestALoadedEncounterSettlesTheSame() {
	enc := s.trio(&downList{})
	_, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)
	_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockTurn})
	s.Require().NoError(err)
	live := s.settled(enc, 0)

	blob, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(blob, &data))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: &downList{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	s.Require().NotEmpty(live.LeftFights)
	s.Require().NotEmpty(live.JoinedFights)
	s.Equal(live, s.settled(loaded, 0))
}
