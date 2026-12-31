// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// keptNextTurnSite is a watch its keeper keeps until the keeper's next
// turn: the record ends on its holder's turn start, next_turn, and as it
// ends it ends everything under its link, passing its reason on
// ([status.WhyAsEnded]); a breaker ends the record outright when doused.
const keptNextTurnSite = `{
  "marker": {"again": "stack"},
  "watch": {"again": "ignore"},
  "watch-kept": {"again": "ignore", "told": "never",
    "ends": [{"on": ["turn_start"], "why": "next_turn"}],
    "effects": [{"on": ["ends"], "do": [{"kind": "end", "link": "w-1", "to": "everyone", "why": "as_ended"}]}]},
  "breaker": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "end", "link": "w-1", "to": "everyone"}]}]}
}`

// TestAKeptRecordsEndingTellsItsReceiversItsReason: the cleric's watch
// record ends at her next turn, next_turn, and the hero's watch it ends
// is told with the same word, as the legacy path told a kept giving's
// receivers. The record itself declares that no player is told of it
// ([status.ToldNever], as the compiler writes every kept record): its
// ending is the keeper's and is not told. Ended by another status's effect (a breaker, not ending)
// they are told "ended", as before.
func (s *BoundaryStatusesTestSuite) TestAKeptRecordsEndingTellsItsReceiversItsReason() {
	s.scenes.game = s.scenes.gameOf(keptNextTurnSite)
	watch := status.Data{ID: "watch", Link: "w-1", With: map[string]any{status.GiverHole: courierClericID}}
	record := status.Data{ID: "watch-kept", Link: "w-1", With: map[string]any{status.GiverHole: courierClericID}}

	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnStarted, courierClericID)}},
		s.scenes.member(heroID, watch), s.scenes.member(courierClericID, record), s.scenes.member(allyID))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("watch"), "next_turn"}}, boundaryEnded(out),
		"the receiver is told; the keeper's record is bookkeeping and is not told")

	out, err = s.scenes.resolve(&courierProbe{at: doused(allyID)},
		s.scenes.member(heroID, watch), s.scenes.member(courierClericID, record), s.scenes.member(allyID, status.Data{ID: "breaker"}))
	s.Require().NoError(err)
	reasons := map[string]string{}
	for _, e := range out.Ended {
		reasons[string(e.Address.MemberID)+" "+e.Address.StatusRef] = e.Reason
	}
	s.Equal("ended", reasons[heroID+" "+ref("watch")], "an effect's End is told ended")
}
