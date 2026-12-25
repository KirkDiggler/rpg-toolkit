// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// MissingSheetSuite holds the store's one answer (rpg-project#542, "One sheet
// store per verb"): a member the roster names as a player and whose sheet is
// absent is ErrNoCharacter on the attack, move, boundary and standing paths,
// while Exit, End and the reads still work so a broken run can be left and
// closed.
type MissingSheetSuite struct {
	suite.Suite

	characters *fakeCharacters
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestMissingSheetSuite(t *testing.T) { suite.Run(t, new(MissingSheetSuite)) }

// manager wires the suite's manager over fresh fakes.
func (s *MissingSheetSuite) manager() *session.Manager {
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	s.encounters = newFakeEncounters()
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	return mgr
}

// start opens the duel on sc; lose drops a sheet afterwards.
func (s *MissingSheetSuite) start(sc scene) {
	launchScene(s.T(), s.manager(), sc)
}

// startDuel opens the duel with alice's turn already running.
func (s *MissingSheetSuite) startDuel() {
	launchDuel(s.T(), s.manager(), s.encounters)
}

func (s *MissingSheetSuite) lose(id string) { delete(s.characters.byID, id) }

func (s *MissingSheetSuite) TestTheAttackPathRefuses() {
	s.startDuel()
	id := currentAttackID(s.T(), s.mgr, "sess", "alice")
	s.lose("alice")
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: id,
	})
	s.Require().ErrorIs(err, session.ErrNoCharacter, "the attacker's own sheet is gone")
}

func (s *MissingSheetSuite) TestTheMovePathRefuses() {
	s.start(freeRoamDuelWorld())
	s.lose("bob")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "bob", Path: []spatial.Position{{X: 3, Y: 1}},
	})
	s.Require().ErrorIs(err, session.ErrNoCharacter)
}

func (s *MissingSheetSuite) TestTheBoundaryPathRefuses() {
	s.startDuel()
	id := currentEndTurnID(s.T(), s.mgr, "sess", "alice")
	s.lose("bob")
	_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: "alice", DeclarationID: id})
	s.Require().ErrorIs(err, session.ErrNoCharacter, "bob's turn starts, and his boundary has no sheet to land on")
}

func (s *MissingSheetSuite) TestTheStandingPathRefuses() {
	s.start(freeRoamDuelWorld())
	s.lose("bob")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice", Path: []spatial.Position{{X: 1, Y: 2}},
	})
	s.Require().ErrorIs(err, session.ErrNoCharacter, "a walk's sight refresh asks who is standing, bob included")
}

// TestReadsStillWorkWhenAMemberHasNoSheet: a read never stages discovery, so a
// run with a member whose sheet is gone can still be looked at.
//
// Leaving and closing such a run no longer works. Discovery is always on
// (Config.CharacterConfig is required), so every write verb stages each seated
// player's record when it opens, and an absent one is refused by name before
// the verb's own work. Exit and End are write verbs. The refusal is the
// store's one answer, and a host repairs the sheet before it ends the run.
func (s *MissingSheetSuite) TestReadsStillWorkWhenAMemberHasNoSheet() {
	s.start(freeRoamDuelWorld())
	s.lose("bob")

	_, err := s.mgr.Status(context.Background(), &session.StatusInput{Session: "sess"})
	s.Require().NoError(err, "reads still work")
	_, err = s.mgr.View(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err, "reads still work")

	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
	s.Require().ErrorIs(err, session.ErrNoCharacter, "a write verb stages every seated player, and bob has no sheet")
	_, err = s.mgr.End(context.Background(), &session.EndInput{Session: "sess", Ending: "withdrawn"})
	s.Require().ErrorIs(err, session.ErrNoCharacter, "closing is a write verb too")
}
