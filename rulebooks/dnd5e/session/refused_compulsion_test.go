// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A compulsion resolution cannot carry out (ObeyOutput.Refused,
// rpg-toolkit#3328) stands the creature, told why in the world's words; the
// rules' own sentence (Diagnostic) goes to the host's log and nowhere a player
// reads. Before, the refusal failed the verb, and every verb that reached the
// creature's turn failed the same way: the fight wedged.

// stuck is a hand-built compulsion a giving never filled: its direction is
// still the hole "$direction" on the copy the creature holds.
func stuck() map[string]json.RawMessage {
	return map[string]json.RawMessage{"stuck": json.RawMessage(`{"title":"Stuck","again":"replace","effects":[
		{"on":["sheet"],"do":[{"kind":"compelled","by":"$giver","direction":"$direction","pace":"dash","cornered":"dodge"}]}]}`)}
}

// TestACompulsionThatCannotBeCarriedOutStandsToldWhyAndTheFightGoesOn: the
// skeleton holds stuck. Ending the bard's turn reaches the skeleton's and does
// not fail; the skeleton stands under stuck, the table reads the Told sentence
// with no hole in it, the host's log carries the diagnostic, and the bard's
// turn comes round again.
func (s *CommandTurnSuite) TestACompulsionThatCannotBeCarriedOutStandsToldWhyAndTheFightGoesOn() {
	session.WithRuleShapesForTest(s.T(), stuck())
	s.duel()
	before := s.where("skeleton")
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if npcs[i].ID == "skeleton" {
			npcs[i].Statuses = append(npcs[i].Statuses, status.Data{ID: "stuck", With: map[string]any{
				status.GiverHole: "bard", "direction": "$direction",
			}})
		}
	}

	s.Require().NoError(s.endTurn("bard"), "the verb that reached the skeleton's turn does not fail")

	s.Equal(before, s.where("skeleton"), "it stands")
	s.Empty(s.viewsOf("skeleton"), "its brain is not asked: the compulsion holds the turn")
	stayed := s.stayedBeats("skeleton")
	s.Require().Len(stayed, 1)
	s.Equal(status.RefOf("stuck").String(), stayed[0].Fields["cause"], "told under what holds it")
	s.Equal("it stands, held by a compulsion it cannot follow", stayed[0].Fields["why"])
	for _, beat := range storyBeats(s.T(), s.mgr, "sess", "bard") {
		s.NotContains(string(beat.Payload), "$", "no hole reaches the table")
	}
	stays := s.staysTold("skeleton")
	s.Require().Len(stays, 1)
	s.Equal("it stands, held by a compulsion it cannot follow", stays[0].Why)

	log := s.logged.String()
	s.Contains(log, "compulsion refused", "the host is told")
	s.Contains(log, `its direction is still the hole \"$direction\"`, "in the rules' own words")
	s.Contains(log, `"member":"skeleton"`)
	for _, a := range s.stream.published {
		raw, err := json.Marshal(a.Body)
		s.Require().NoError(err)
		s.False(strings.Contains(string(raw), "$direction"), "no act carries the diagnostic: %s", raw)
	}

	turn := s.turnOf("bard")
	s.Equal("bard", turn.Active, "the fight went on to the bard's next turn")
}

// turnOf is whose turn it is, asked as member.
func (s *CommandTurnSuite) turnOf(member string) *session.TurnOutput {
	s.T().Helper()
	out, err := s.mgr.Turn(s.T().Context(), &session.TurnInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}
