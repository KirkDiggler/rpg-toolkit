// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStatusAGivingEndsIsToldWhichGivingEndedIt: the hero is poisoned,
// which ends when lifted is given; lifted is given, and the ending is told
// once, with the reason naming the giving, "given_lifted", as the legacy
// path told it. The row alone carries it: the giving is not otherwise on
// the ending.
func (s *GiveStatusStatusesTestSuite) TestAStatusAGivingEndsIsToldWhichGivingEndedIt() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("site-poison", poisoned))
	maps.Copy(site, s.compiled("lifted", lifted))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	party := s.party(nil)
	party[0].Character.Statuses = []status.Data{{ID: "site-poison", Link: "poison-1", With: map[string]any{status.GiverHole: allyID}}}
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "lifted", ApplicationID: "lift-1"}, party...)
	s.Require().NoError(err)
	s.Require().Len(out.Resolved.Ended, 1, "one status ended, told once")
	ended := out.Resolved.Ended[0]
	s.Equal(encounter.MemberID(heroID), ended.Address.MemberID)
	s.Equal("Poisoned", ended.Name)
	s.Equal("given_lifted", ended.Reason)
}
