// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAGivingThatStartsOverTellsNoEndingOfItsOwnStatus: Drunk starts over
// at a second giving. The giving answers that it started over, and the
// Drunk it replaced is not also an ending in Output.Ended: the hero never
// stopped being drunk. A Drunk ended by something else in the same call
// would still be one.
func (s *GiveStatusStatusesTestSuite) TestAGivingThatStartsOverTellsNoEndingOfItsOwnStatus() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("drunk", `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game

	first, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "drunk", ApplicationID: "d-1"}, s.party(nil)...)
	s.Require().NoError(err)
	again, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "drunk", ApplicationID: "d-1"}, s.party(first.Resolved)...)
	s.Require().NoError(err)

	s.True(again.StartedOver, "the second giving started Drunk over")
	s.Empty(endedReasons(again.Resolved), "the Drunk it replaced is told as the giving starting over, not as an ending")
}
