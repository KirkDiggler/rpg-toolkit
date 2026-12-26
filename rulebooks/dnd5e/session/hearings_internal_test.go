// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// HearingsSuite pins how one Announce call is cut into courier boundaries
// ([hearingsOf]): after each world round, with each round's lapses before it,
// a place's ran-out count routed to the place and never heard as a member's
// lapse, and the crossings after the last round a hearing of their own.
type HearingsSuite struct {
	suite.Suite
}

func TestHearingsSuite(t *testing.T) { suite.Run(t, new(HearingsSuite)) }

// Catches a world round handed to the courier as a crossing (refused as an
// unknown kind), a round's lapses heard with the wrong round, or a place's
// count heard as a member's lapse with an empty member.
func (s *HearingsSuite) TestACallIsCutAfterEachWorldRound() {
	turnEnded := encounter.Boundary{Kind: encounter.TurnEnded, Subject: "alice", Round: 1}
	lapse1 := encounter.Boundary{Kind: encounter.StatusLapsed, Subject: "alice", Application: "a1", WorldRound: 1}
	round1 := encounter.Boundary{Kind: encounter.WorldRoundPassed, WorldRound: 1}
	placeLapse := encounter.Boundary{Kind: encounter.StatusLapsed, Place: "cloud", Application: "place:cloud", WorldRound: 2}
	round2 := encounter.Boundary{Kind: encounter.WorldRoundPassed, WorldRound: 2}
	turnStarted := encounter.Boundary{Kind: encounter.TurnStarted, Subject: "bob", Round: 2}

	got := hearingsOf([]encounter.Boundary{turnEnded, lapse1, round1, placeLapse, round2, turnStarted})

	s.Require().Len(got, 3)
	s.Equal([]encounter.Boundary{turnEnded}, got[0].crossings)
	s.Equal([]resolution.Lapse{{Member: "alice", ApplicationID: "a1"}}, got[0].lapses)
	s.True(got[0].worldRound)
	s.Empty(got[1].crossings)
	s.Empty(got[1].lapses, "a place's count is no member's lapse")
	s.Equal([]string{"cloud"}, got[1].places)
	s.True(got[1].worldRound)
	s.Equal([]encounter.Boundary{turnStarted}, got[2].crossings)
	s.False(got[2].worldRound)
	s.Equal([]encounter.Boundary{placeLapse, round2, turnStarted}, restOf(got[1:]), "what a pause in the first keeps")
}

// Catches a call with no world round in it cut at all.
func (s *HearingsSuite) TestACallWithNoWorldRoundIsOneHearing() {
	crossed := []encounter.Boundary{
		{Kind: encounter.TurnEnded, Subject: "alice", Round: 1},
		{Kind: encounter.StatusLapsed, Subject: "alice", Application: "a1"},
		{Kind: encounter.TurnStarted, Subject: "bob", Round: 1},
	}
	got := hearingsOf(crossed)
	s.Require().Len(got, 1)
	s.Len(got[0].crossings, 2)
	s.Len(got[0].lapses, 1)
	s.False(got[0].worldRound)
	s.Equal(crossed, got[0].boundaries)
}

// Catches a fighter's lapse routed by its world round: under the holder's
// clock (rpg-project#1932) a fighter's count lapses with the fight's Round
// and a zero WorldRound. It is heard in the hearing it arrives in, beside
// that turn's crossings, and a zero WorldRound is no round of the world.
func (s *HearingsSuite) TestAFightersLapseIsHeardWhereItArrivesWithNoWorldRound() {
	turnEnded := encounter.Boundary{Kind: encounter.TurnEnded, Subject: "alice", Round: 3}
	fighter := encounter.Boundary{Kind: encounter.StatusLapsed, Subject: "alice", Application: "a1", Round: 4}
	turnStarted := encounter.Boundary{Kind: encounter.TurnStarted, Subject: "alice", Round: 4}
	free := encounter.Boundary{Kind: encounter.StatusLapsed, Subject: "bob", Application: "b1", WorldRound: 2}
	round2 := encounter.Boundary{Kind: encounter.WorldRoundPassed, WorldRound: 2}

	got := hearingsOf([]encounter.Boundary{turnEnded, fighter, turnStarted, free, round2})

	s.Require().Len(got, 1, "only a WorldRoundPassed cuts a call")
	s.Equal([]encounter.Boundary{turnEnded, turnStarted}, got[0].crossings)
	s.Equal([]resolution.Lapse{{Member: "alice", ApplicationID: "a1"}, {Member: "bob", ApplicationID: "b1"}}, got[0].lapses)
	s.True(got[0].worldRound)
}
