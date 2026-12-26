// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// true_strike_carried_test.go is True Strike's two clocks across a fight's
// edge, through the session door (rpg-project#1932; status
// rulebook_spellsclocks.go). Cast outside a fight it keeps a one-round
// count on its caster's clock beside its pool of two of her turn ends; when
// she walks into a fight before the round is up, the count is carried onto
// the fight's clock (operator ruling 2026-12-25: a count runs on its
// holder's clock, carried across), and the spell ends at whichever clock
// runs out first.
//
// THE SCENE is the ambush hall (fight_starts_test.go): alice, a bard who
// knows True Strike, stands at its south end beside bob, whom she points it
// at; walking north meets the goblin past the gap and a fight forms.

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type TrueStrikeCarriedSuite struct {
	suite.Suite
	characters *fakeCharacters
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestTrueStrikeCarriedSuite(t *testing.T) { suite.Run(t, new(TrueStrikeCarriedSuite)) }

func (s *TrueStrikeCarriedSuite) SetupTest() {
	s.characters, s.encounters = newFakeCharacters(castingBard("alice", spells.TrueStrike), armedFighter("bob")), newFakeEncounters()
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	sc := ambushWorld()
	sc.Party = append(sc.Party, sceneSeat{ID: "bob", At: spatial.Position{X: 0, Y: 0}})
	sc.Endings = nil
	launchScene(s.T(), s.mgr, sc)
	lookAgainOnStatuses(s.T(), s.mgr, s.characters, sessions, "sess")
}

// strike is alice casting True Strike at bob in free roam.
func (s *TrueStrikeCarriedSuite) strike() {
	s.T().Helper()
	s.Require().Equal(session.ClockWorld, s.turn("alice").Clock, "alice casts in free roam")
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	i := slices.IndexFunc(out.Declarations, func(d session.Declaration) bool {
		return d.Verb == session.VerbCast && d.Spell != nil && d.Spell.Ref == refs.Spells.TrueStrike().String()
	})
	s.Require().GreaterOrEqual(i, 0, "alice is offered True Strike")
	_, err = s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "alice",
		DeclarationID: out.Declarations[i].ID, Target: "bob"})
	s.Require().NoError(err)
	s.Require().True(s.holding(), "alice holds True Strike")
}

// holding says whether alice's stored sheet holds True Strike.
func (s *TrueStrikeCarriedSuite) holding() bool {
	return slices.ContainsFunc(s.characters.byID["alice"].Statuses, func(d status.Data) bool { return d.ID == "true_strike" })
}

func (s *TrueStrikeCarriedSuite) turn(member string) *session.TurnOutput {
	out, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}

// endTurn ends the active member's turn and returns who it was.
func (s *TrueStrikeCarriedSuite) endTurn() string {
	s.T().Helper()
	active := s.turn("alice").Active
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: active,
		DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", active)})
	s.Require().NoError(err)
	return active
}

// Catches the one-round count dropped at the fight's edge, or restarted
// there, or the turn-end pool ignored: alice casts True Strike outside a
// fight and walks into one in the same round. Her first turn end in the
// fight spends one of her two; the fight's next round is the carried
// count's lapse, which comes before her second turn end, so it ends there.
func (s *TrueStrikeCarriedSuite) TestTrueStrikeCarriedIntoAFightEndsAtTheFirstClockToRunOut() {
	s.strike()
	out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: ambushPath()})
	s.Require().NoError(err)
	s.Require().NotNil(out.Formed, "the walk meets the goblin")
	fight := s.turn("alice")
	first := fight.Round
	s.Require().NotEqual("alice", fight.Order[len(fight.Order)-1],
		"control: alice is not last, so the round's wrap, not her turn end, is what is seen")
	s.Require().True(s.holding(), "joining the fight ends nothing")
	aliceEnded := 0
	for i := 0; i < 8 && s.turn("alice").Round == first; i++ {
		s.Require().True(s.holding(), "held through the fight's first round")
		if s.endTurn() == "alice" {
			aliceEnded++
		}
	}
	s.Require().Equal(first+1, s.turn("alice").Round, "the fight's round moved on")
	s.Require().Equal(1, aliceEnded, "control: one of her two turn ends is spent")
	s.False(s.holding(), "the carried one-round count lapsed at the fight's next round")
}
