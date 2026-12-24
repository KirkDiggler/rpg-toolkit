// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAGivingOfItsGroupEndsTheOldStatusRecast: Tune and Hymn are one at a
// time in the group music. The hero holds Tune; given Hymn, her group's
// record is replaced and ends Tune with it. Tune is told ended "recast"
// (another status of its group took its place; it did not start over),
// and the group's record, bookkeeping no sheet shows, is not told at all.
func (s *GiveStatusStatusesTestSuite) TestAGivingOfItsGroupEndsTheOldStatusRecast() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("tune", `{"name":"Song","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"},{"one_at_a_time":"music"}],"again":"ignored"}`))
	maps.Copy(site, s.compiled("hymn", `{"name":"Hymn","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"},{"one_at_a_time":"music"}],"again":"ignored"}`))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	tune, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "tune", ApplicationID: "t-1"}, s.party(nil)...)
	s.Require().NoError(err)
	hymn, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "hymn", ApplicationID: "h-1"}, s.party(tune.Resolved)...)
	s.Require().NoError(err)

	held := links(statusesOf(hymn.Resolved, heroID))
	s.Contains(held, "hymn")
	s.NotContains(held, "tune")
	s.Equal([][3]string{{heroID, status.RefOf("tune").String(), string(status.ReasonRecast)}}, endedReasons(hymn.Resolved),
		"Tune is told ended once, recast; the group's record is not told")
}
