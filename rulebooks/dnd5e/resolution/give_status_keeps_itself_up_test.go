// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// selfSong is a song its holder keeps up by concentrating, kept by
// nobody else: the giving's link is what its concentrating is given
// under.
const selfSong = `{"name":"Song","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"concentration":"charisma"}],"again":"refused"}`

// selfTune is one of a group its holder keeps one at a time.
const selfTune = `{"name":"Tune","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"one_at_a_time":"tune"},{"ends_on":"rest"}],"again":"refused"}`

// TestAStatusThatKeepsItselfUpIsGivenUnderItsLink: a site status whose
// holder keeps it up (concentration, or one at a time) leaves a hole for
// the giving's link, and the giving fills it though nobody else keeps it;
// its holder concentrates, or holds the group, under the same link. A
// status that reads no link is still given without one.
func (s *GiveStatusStatusesTestSuite) TestAStatusThatKeepsItselfUpIsGivenUnderItsLink() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("song", selfSong))
	maps.Copy(site, s.compiled("tune", selfTune))
	maps.Copy(site, s.compiled("fed", fedWords))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	out, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "song", ApplicationID: "song-1"}, s.party(nil)...)
	s.Require().NoError(err)
	held := links(statusesOf(out.Resolved, heroID))
	s.Equal("song-1", held["song"])
	s.Equal("song-1", held[status.ConcentratingID], "she concentrates on it under its link")

	out, err = s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "tune", ApplicationID: "tune-1"}, s.party(nil)...)
	s.Require().NoError(err)
	held = links(statusesOf(out.Resolved, heroID))
	s.Equal("tune-1", held["tune"])
	s.Equal("tune-1", held[status.GroupPrefix+"tune"], "she holds the group under its link")

	out, err = s.give(GiveStatusInput{Member: heroID, StatusID: "fed", ApplicationID: "fed-1"}, s.party(nil)...)
	s.Require().NoError(err, "a status that reads no link is given without one")
	s.Equal("fed-1", links(statusesOf(out.Resolved, heroID))["fed"])
}
