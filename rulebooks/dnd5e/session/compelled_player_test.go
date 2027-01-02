// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ANY COMPULSION TAKES A PLAYER'S TURN (call 21y, ruled by Kirk: "a
// compelled player's turn is taken for her, told why"). Whether a player's
// turn is driven is read off her sheet as the driver reads it (the sheet
// read's Compelled), never by one status id, so a player holding turned is
// driven as a commanded one is, and told by the held status's own title.

// turnedScene: the bard, a fighter four cells off holding turned (given by
// the bard), and a rogue holding nothing, in initiative bard, fighter, rogue.
func (s *CommandTurnSuite) turnedScene() {
	s.scene(
		[]*character.Data{commandingBard("bard"), armedFighter("fighter"), armedFighter("rogue")},
		map[string]spatial.Position{"bard": hexCell(0, 0), "fighter": hexCell(4, 0), "rogue": hexCell(0, 3)},
		hexCell(8, 0),
	)
	fighter := s.characters.byID["fighter"]
	fighter.Statuses = append(fighter.Statuses, status.Data{ID: "turned", With: map[string]any{status.GiverHole: "bard"}})
}

// TestAPlayerHoldingTurnedHasHerTurnTakenAndIsToldWhy: the fighter is
// driven: she runs from the bard, her turn passes, and her screen alone is
// shown "You are Turned; your turn is taken for you." under turned's ref.
func (s *CommandTurnSuite) TestAPlayerHoldingTurnedHasHerTurnTakenAndIsToldWhy() {
	s.turnedScene()

	s.Require().NoError(s.endTurn("bard"))

	s.NotEqual(hexCell(4, 0), s.where("fighter"), "the compulsion walked her")
	s.NotEqual("fighter", s.turnOf("bard").Active, "her turn was taken and passed")
	shown := s.shownTo("fighter")
	s.Require().Len(shown, 1, "her screen is told once: %+v", shown)
	s.Equal(session.ShowWords, shown[0].Show)
	s.Equal("You are Turned; your turn is taken for you.", shown[0].Words)
	s.Equal(status.RefOf("turned").String(), shown[0].Cause)
	s.Empty(s.shownTo("rogue"), "a bystander's screen is not hers")
}

// TestAPlayerHoldingNoCompulsionKeepsHerTurn: the rogue, holding nothing,
// gets her own turn after the fighter's is taken: active, not walked, shown
// nothing.
func (s *CommandTurnSuite) TestAPlayerHoldingNoCompulsionKeepsHerTurn() {
	s.turnedScene()

	s.Require().NoError(s.endTurn("bard"))

	s.Equal("rogue", s.turnOf("bard").Active, "the rogue holds her own turn")
	s.Equal(hexCell(0, 3), s.where("rogue"), "nobody walked her")
	s.Empty(s.shownTo("rogue"))
}
