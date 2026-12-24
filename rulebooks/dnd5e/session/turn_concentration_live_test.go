// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TurnConcentrationLiveSuite is R11's flag with statuses live
// ([session.Config.StatusesLive]) and every character holding no condition:
// a member holding the rulebook's concentrating status is read as
// concentrating from that status, through the same reader the conditions
// path asks.
type TurnConcentrationLiveSuite struct {
	TurnConcentrationSuite
}

func TestTurnConcentrationLiveSuite(t *testing.T) {
	suite.Run(t, new(TurnConcentrationLiveSuite))
}

func (s *TurnConcentrationLiveSuite) SetupTest() {
	s.launch(true)
}

// launch is the ambush scene with statuses live or not, every character
// stripped to statuses.
func (s *TurnConcentrationLiveSuite) launch(live bool) {
	s.characters = testCharacters()
	for _, sheet := range s.characters.byID {
		sheet.Conditions = nil
	}
	mgr, err := session.NewManager(&session.Config{StatusesLive: live,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: session.Pass{}, Sessions: newFakeSessions(), Encounters: newFakeEncounters(),
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, ambushWorld())
}

// holdTogether gives member the rulebook's concentrating status on True
// Strike, as a cast gives it.
func (s *TurnConcentrationLiveSuite) holdTogether(member string) {
	s.T().Helper()
	link := "cast:true-strike/application/0"
	stored, ok := s.characters.byID[member]
	s.Require().True(ok, "the fixture holds a character called %q", member)
	stored.Statuses = append(stored.Statuses, status.Data{ID: status.ConcentratingID, Link: link,
		With: map[string]any{"giver": member, "link": link, "ability": "con",
			"spell_ref": refs.Spells.TrueStrike().String(), "spell_name": "True Strike"}})
}

// TestTheTurnLaneReadsAHeldConcentratingStatus: switched on, the held status
// answers; switched off, the same sheet is read from its conditions, which
// hold nothing, so the status is not read and the flag is false.
func (s *TurnConcentrationLiveSuite) TestTheTurnLaneReadsAHeldConcentratingStatus() {
	s.holdTogether("alice")
	s.fight()
	s.True(s.rows("ogre")["alice"].Concentrating, "on statuses the held concentrating status answers")
	s.False(s.rows("alice")["ogre"].Concentrating, "a monster is false by construction")

	s.launch(false)
	s.holdTogether("alice")
	s.fight()
	s.False(s.rows("alice")["alice"].Concentrating, "switched off, the sheet's conditions answer, never the status")
}
