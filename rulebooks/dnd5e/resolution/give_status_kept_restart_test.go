// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// heldWords is a status its giver keeps for two rounds (the host's until)
// that starts over at a second giving.
const heldWords = `{"name":"Held","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"damaged"}],"again":"starts over"}`

// withHeld is the cast site with heldWords compiled in, kept for two rounds.
func (s *GiveStatusStatusesTestSuite) withHeld() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	out, err := status.CompileStatus(&status.CompileInput{ID: "held", Status: json.RawMessage(heldWords), Until: &status.Until{Rounds: 2}})
	s.Require().NoError(err)
	maps.Copy(site, out.Statuses)
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// TestAKeptGivingThatStartsOverRemakesItsCountAndItsSet: the cleric keeps
// Held on the hero and the ally, counted two rounds on her record. Given
// again to the hero alone, the giving starts over as a whole, as the
// legacy path's restart remade it: her record is remade, so its count is
// begun again (the host clears the old one at a giving that starts over
// and has nothing else to arm); and its receivers are exactly the new
// set, so the ally, outside it, loses Held, told once, "restarted". The
// hero's Held starts over and is no ending. Given then to the ally alone,
// whom it no longer holds, it starts over all the same: it is the giving
// that is judged, not the requested set.
func (s *GiveStatusStatusesTestSuite) TestAKeptGivingThatStartsOverRemakesItsCountAndItsSet() {
	s.withHeld()
	counted := StatusRoundCountChange{Member: courierClericID, ApplicationID: "h-1", CountName: "rounds", Rounds: 2}

	first, err := s.give(GiveStatusInput{Members: []string{heroID, allyID}, SourceID: courierClericID, StatusID: "held", ApplicationID: "h-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Contains(first.Resolved.StatusRoundCountChanges, counted, "the first giving counts on the keeper's record")

	again, err := s.give(GiveStatusInput{Members: []string{heroID}, SourceID: courierClericID, StatusID: "held", ApplicationID: "h-1"}, s.party(first.Resolved)...)
	s.Require().NoError(err)
	s.Require().Len(again.Receivers, 1)
	s.True(again.Receivers[0].StartedOver)
	s.Contains(again.Resolved.StatusRoundCountChanges, counted, "the giving that starts over counts again")

	s.NotContains(links(savedAfter(first.Resolved, again.Resolved, allyID)), "held", "the ally, outside the new set, holds Held no more")
	s.Equal([][3]string{{allyID, status.RefOf("held").String(), "restarted"}}, endedReasons(again.Resolved),
		"the ally's Held is told ended once; the hero's started over and the keeper's record was remade")
	s.Equal([]string{allyID + " Held: its giving was made again, leaving its holder out"}, endingWords(again.Resolved.Ended),
		"and in the rulebook's words for a giving remade without it")
	moved, err := s.give(GiveStatusInput{Members: []string{allyID}, SourceID: courierClericID, StatusID: "held", ApplicationID: "h-1"},
		s.partyAfter(first.Resolved, again.Resolved)...)
	s.Require().NoError(err)
	s.False(moved.Receivers[0].AlreadyHeld, "a newcomer to the giving")
	s.Contains(moved.Resolved.StatusRoundCountChanges, counted, "a giving with no receiver held over still starts over")
	s.Contains(endedReasons(moved.Resolved), [3]string{heroID, status.RefOf("held").String(), "restarted"},
		"the hero, outside the newest set, loses Held")

	kept := 0
	for _, d := range savedAfter(first.Resolved, again.Resolved, courierClericID) {
		if d.ID == "held"+status.KeptSuffix {
			kept++
		}
	}
	s.Equal(1, kept, "the keeper keeps one record of the giving")
}

// savedAfter is what id holds after then, which wrote back only the sheets
// it changed: then's write, or else before's.
func savedAfter(before, then *Output, id string) []status.Data {
	for _, ch := range then.DirtyCharacters {
		if ch.ID == id {
			return ch.Statuses
		}
	}
	return statusesOf(before, id)
}

// partyAfter is the party holding what each of outs wrote back, in turn:
// a sheet a later call left clean keeps an earlier call's write.
func (s *GiveStatusStatusesTestSuite) partyAfter(outs ...*Output) []Participant {
	party := s.party(nil)
	for _, out := range outs {
		for i := range party {
			for _, ch := range out.DirtyCharacters {
				if ch.ID == party[i].Character.ID {
					party[i].Character = ch
				}
			}
		}
	}
	return party
}
