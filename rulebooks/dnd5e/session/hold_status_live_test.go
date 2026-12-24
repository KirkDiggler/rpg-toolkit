// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// HoldStatusLiveSuite is the Keep's hold ([HoldStatusSuite]) with statuses
// live ([session.Config.StatusesLive]) and every creature holding statuses
// and no condition: the hold is held as a status, and the walk it refuses is
// refused in the session's word, naming what holds her.
type HoldStatusLiveSuite struct {
	suite.Suite
	characters *fakeCharacters
	sessions   *fakeSessions
	mgr        *session.Manager
}

func TestHoldStatusLiveSuite(t *testing.T) { suite.Run(t, new(HoldStatusLiveSuite)) }

func (s *HoldStatusLiveSuite) SetupTest() {
	s.characters, s.sessions = newFakeCharacters(armedFighter("alice")), newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{},
		Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: newFakeEncounters(), Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	cook := monsterAt("cook", refs.Monsters.BrownBear().String(), 0, 0)
	cook.Faction = "kitchen"
	cook.Options = []encounter.Option{cookLine("hold", "held", heldStatus)}
	sc := ambushWorld(cook)
	sc.Monsters[0].ID, sc.Monsters[0].MemberID = "a-goblin", "a-goblin"
	sc.Field.Factions = []encounter.FactionInput{{ID: "kitchen", Mind: "cook"}}
	sc.Field.Dispositions = []encounter.DispositionInput{{
		Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
	}}
	launchScene(s.T(), s.mgr, sc)
	for _, sheet := range s.characters.byID {
		sheet.Conditions = nil
	}
	for i := range s.sessions.byID["sess"].NPCs {
		s.sessions.byID["sess"].NPCs[i].Conditions = nil
	}
}

// TestAPlayerHeldByAStatusIsRefusedHerWalkNamingIt: the cook's line gives
// alice the hold as a status, and her walk is refused as [session.CannotMoveError]
// naming it, the same refusal the legacy path gives.
func (s *HoldStatusLiveSuite) TestAPlayerHeldByAStatusIsRefusedHerWalkNamingIt() {
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "hold"})
	s.Require().NoError(err)
	s.Require().Empty(s.characters.byID["alice"].Conditions, "precondition: the hold is not a condition")
	s.Require().NotEmpty(s.characters.byID["alice"].Statuses, "the hold is held as a status")

	_, err = s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: ambushPath()})

	s.Require().ErrorIs(err, session.ErrCannotMove)
	var held *session.CannotMoveError
	s.Require().ErrorAs(err, &held)
	s.Equal("alice", held.Member)
	s.Equal("You are Held; you cannot move.", held.Error())
}
