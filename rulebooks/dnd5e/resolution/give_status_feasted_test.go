// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStatusThatRaisesTheMaximumHealsIntoItOnTheStatusesPath: the hero
// at her full base hit points is given Feasted (+2 maximum, heals 2). Its
// heal lands against the maximum the status raised: she ends at base + 2,
// and the heal applied is 2, as the legacy path's
// (TestAHealLandsAgainstTheMaximumTheStatusRaised).
func (s *GiveStatusStatusesTestSuite) TestAStatusThatRaisesTheMaximumHealsIntoItOnTheStatusesPath() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("feasted", feastedWords))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game
	party := s.party(nil)
	base := party[0].Character.MaxHitPoints
	party[0].Character.HitPoints = base

	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "feasted", ApplicationID: "feast-1"}, party...)
	s.Require().NoError(err)

	s.Require().Len(out.WhenGiven, 1)
	s.Equal(2, out.WhenGiven[0].Applied, "the heal fills the room the status made")
	s.Equal(base+2, out.WhenGiven[0].HitPointsAfter)
	sheet := dirty(out.Resolved, heroID)
	s.Require().NotNil(sheet)
	loaded, err := character.Load(s.ctx, sheet)
	s.Require().NoError(err)
	loaded.ReadStatusesIn(game)
	s.Equal(base+2, loaded.GetHitPoints(), "base + 2, under the raised maximum")
}
