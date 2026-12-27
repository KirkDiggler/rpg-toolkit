// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// marchedWords is a status that, when given, fades its holder out, sets
// them down in the place its giving names, and fades them back in; held,
// it grants advantage on saves until a rest. relocate is written alone:
// the place is the giving's (status.PlaceHole).
const marchedWords = `{"name":"Marched","changes":[{"advantage":"saves"}],` +
	`"when_given":["fade_out","relocate","fade_in"],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// keptMarchedWords is marched kept by its giver.
const keptMarchedWords = `{"name":"Kept march","kept_by":"giver","changes":[{"advantage":"saves"}],` +
	`"when_given":["fade_out","relocate","fade_in"],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// marching is the suite's site with marched and kept-march beside it.
func (s *GiveStatusStatusesTestSuite) marching() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("marched", marchedWords))
	maps.Copy(site, s.compiled("kept-march", keptMarchedWords))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
}

// relocatedTo is the place each relocate act in acts sets its holder
// down in, in order, each one the caller's to carry out.
func (s *GiveStatusStatusesTestSuite) relocatedTo(acts []WhenGivenDone) []string {
	var places []string
	for _, act := range acts {
		if act.Kind == status.WhenGivenRelocate {
			s.True(act.ForCaller, "a relocate is the caller's to carry out")
			places = append(places, act.Text)
		}
	}
	return places
}

// TestARelocatesPlaceIsTheGivings: one status, given twice with two
// places, sets its holder down in each giving's place, between its fades,
// and is held. Catches: the place read off the status, or the giving's
// place dropped.
func (s *GiveStatusStatusesTestSuite) TestARelocatesPlaceIsTheGivings() {
	s.marching()
	for _, place := range []string{"region-cells", "region-yard"} {
		out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "marched", ApplicationID: "march-1", Place: place}, s.party(nil)...)
		s.Require().NoError(err, place)
		s.Equal([]string{place}, s.relocatedTo(out.WhenGiven), "set down where the giving says")
		kinds := make([]status.WhenGivenKind, 0, len(out.WhenGiven))
		for _, act := range out.WhenGiven {
			kinds = append(kinds, act.Kind)
		}
		s.Equal([]status.WhenGivenKind{status.WhenGivenFadeOut, status.WhenGivenRelocate, status.WhenGivenFadeIn}, kinds, "in the author's order")
		s.Contains(links(statusesOf(out.Resolved, heroID)), "marched", "and the status is held")
	}
}

// TestAKeptRelocatesPlaceIsItsReceiversNotItsRecords: a kept status that
// relocates sets its receiver down in the giving's place, and its giver's
// record, which relocates nobody, is given no place. Catches: the place
// handed to the record too, which refuses the whole giving.
func (s *GiveStatusStatusesTestSuite) TestAKeptRelocatesPlaceIsItsReceiversNotItsRecords() {
	s.marching()
	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "kept-march", ApplicationID: "km-1", Place: "region-cells"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Equal([]string{"region-cells"}, s.relocatedTo(out.WhenGiven))
	s.Equal("km-1", links(statusesOf(out.Resolved, heroID))["kept-march"])
	s.Equal("km-1", links(statusesOf(out.Resolved, courierClericID))["kept-march"+status.KeptSuffix], "the giver keeps the record")
}

// TestARelocateGivenNoPlaceIsRefused: a giving of a status that relocates
// and names no place, or a blank one, is refused with the rules' words
// before anything is given; and a place given to a status that does not
// relocate is refused as a value it has no hole for. Catches: a relocate
// to nowhere landing, or a place slipped onto any status.
func (s *GiveStatusStatusesTestSuite) TestARelocateGivenNoPlaceIsRefused() {
	s.marching()
	for _, place := range []string{"", "  "} {
		party := s.party(nil)
		out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "marched", ApplicationID: "march-1", Place: place}, party...)
		s.Require().ErrorIs(err, ErrBadAction, "%q", place)
		s.Require().ErrorIs(err, status.ErrNothingGiven)
		s.Contains(err.Error(), "marched: sets its holder down where its giving says, and this giving names no place")
		s.Nil(out, "nothing is given, so nothing is handed back to save or record")
		s.Empty(party[0].Character.Statuses, "nothing reached the hero's record")
	}

	out, err := s.give(GiveStatusInput{Member: heroID, StatusID: "marker", ApplicationID: "m-1", Place: "region-cells"}, s.party(nil)...)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), `given "place", which the status has no hole, resource or number for`)
	s.Nil(out)
}
