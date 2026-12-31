// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// vigilWords is a status its giver keeps up by concentrating, that starts
// over at a second giving.
const vigilWords = `{"name":"Vigil","kept_by":"giver","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"concentration":"wisdom"}],"again":"starts over"}`

// withVigil is the cast site with vigil and song compiled in.
func (s *GiveStatusStatusesTestSuite) withVigil() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("vigil", vigilWords))
	maps.Copy(site, s.compiled("song", selfSong))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// TestAConcentrationKeptGivingThatStartsOverDoesNotBreakItself is gap
// 11(b): the cleric concentrates on her song; her Vigil, kept by
// concentrating, breaks the song ("replaced": a new concentration took its
// place, the rulebook's leaf reason) as it is given to the hero and
// the ally. Given again to the hero alone, the Vigil starts over: no
// concentration breaks — not its own — the cleric still concentrates under
// its link, the hero keeps it, and the ally, outside the new set, is told
// "restarted".
func (s *GiveStatusStatusesTestSuite) TestAConcentrationKeptGivingThatStartsOverDoesNotBreakItself() {
	s.withVigil()
	sung, err := s.give(GiveStatusInput{Member: courierClericID, SourceID: courierClericID, StatusID: "song", ApplicationID: "song-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Equal("song-1", links(statusesOf(sung.Resolved, courierClericID))[status.ConcentratingID])

	first, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, StatusID: "vigil", ApplicationID: "vigil-1"}, s.party(sung.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(first.Resolved.ConcentrationBreaks, 1, "the song breaks for the vigil")
	s.Equal("replaced", first.Resolved.ConcentrationBreaks[0].Reason)
	s.Equal("a new one took its place", first.Resolved.ConcentrationBreaks[0].Description)
	s.Equal(status.RefOf("song").String(), first.Resolved.ConcentrationBreaks[0].Spell.Ref)
	s.Equal("vigil-1", links(savedAfter(sung.Resolved, first.Resolved, courierClericID))[status.ConcentratingID])

	again, err := s.give(GiveStatusInput{Members: []string{heroID}, StatusID: "vigil", ApplicationID: "vigil-1"}, s.partyAfter(sung.Resolved, first.Resolved)...)
	s.Require().NoError(err)
	s.Empty(again.Resolved.ConcentrationBreaks, "a giving that starts over does not break its own concentration")
	s.Require().Len(again.Receivers, 1)
	s.True(again.Receivers[0].StartedOver)
	cleric := savedAfter(first.Resolved, again.Resolved, courierClericID)
	s.Equal("vigil-1", links(cleric)[status.ConcentratingID], "she still concentrates on the vigil")
	s.Equal("vigil-1", links(savedAfter(first.Resolved, again.Resolved, heroID))["vigil"], "the hero keeps it")
	s.NotContains(links(savedAfter(first.Resolved, again.Resolved, allyID)), "vigil")
	s.Equal([][3]string{{allyID, status.RefOf("vigil").String(), "restarted"}}, endedReasons(again.Resolved))
}
