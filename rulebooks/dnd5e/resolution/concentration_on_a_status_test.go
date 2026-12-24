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
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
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
	s.Equal("damage", broke.Reason)
	s.Require().NotNil(broke.Save)
	s.False(broke.Save.Succeeded)
	s.NotContains(links(statusesOf(out, heroID)), "song", "the song ended with its concentration")
}
