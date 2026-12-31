// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestABrokenConcentrationOnASiteStatusNamesTheStatus: a site status its
// holder keeps up by concentrating names itself, as the status package
// refs it, as what is concentrated on. A blow that breaks it is told as a
// break naming that status, not refused as a source that is neither a spell
// nor a status (report 2 point 10: "dnd5e:statuses:held").
func (s *GiveStatusStatusesTestSuite) TestABrokenConcentrationOnASiteStatusNamesTheStatus() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("song", selfSong))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game

	given, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "song", ApplicationID: "song-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Equal("song-1", links(statusesOf(given.Resolved, heroID))[status.ConcentratingID])

	roller := &facesRoller{faces: []int{18, 1, 3, 1, 1, 1}}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: allyID, TargetID: heroID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
	}), roller, s.party(given.Resolved)...)
	s.Require().NoError(err)

	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal(encounter.MemberID(heroID), broke.Caster)
	s.Equal(encounter.SpellIdentity{Ref: status.RefOf("song").String(), Name: "Song"}, broke.Spell)
	s.Equal(string(status.ReasonDamaged), broke.Reason)
	s.Require().NotNil(broke.Save)
	s.False(broke.Save.Succeeded)
	s.NotContains(links(statusesOf(out, heroID)), "song", "the song ended with its concentration")
}

// TestATranceEndedByDamageIsToldAsTheTranceEnded: a site status its holder
// keeps up by concentrating that itself ends on damage. A hit ends the
// Trance outright, before any check is asked, and the hold with it. The
// break tells the Trance's ending in the Trance's words, "its holder took
// damage", never "its holder failed to keep concentrating": nobody rolled
// (rpg-toolkit#3254's review, major 2).
func (s *GiveStatusStatusesTestSuite) TestATranceEndedByDamageIsToldAsTheTranceEnded() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("trance", `{"name":"Trance","maintenance":[{"concentration":"constitution"},{"ends_on":"damaged"}],"again":"refused"}`))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game

	given, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "trance", ApplicationID: "t-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Equal("t-1", links(statusesOf(given.Resolved, heroID))[status.ConcentratingID])

	roller := &facesRoller{faces: []int{18, 1, 3, 20, 20, 20}}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: allyID, TargetID: heroID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
	}), roller, s.party(given.Resolved)...)
	s.Require().NoError(err)

	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal("Trance", broke.Spell.Name)
	s.Equal(string(status.ReasonDamaged), broke.Reason)
	s.Equal("its holder took damage", broke.Description, "the Trance's ending, in its words")
	s.NotContains(links(statusesOf(out, heroID)), "trance")
}
