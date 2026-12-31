// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// places.go: a place holds statuses (rpg-project#1932). The session keeps
// them beside the sheets ([SessionData.Places]), hands them to the courier
// ([placesOf]) and lands what it hands back ([writeScope.landPlaces]). A
// place is no creature: what ends on it comes back as its own fact
// ([resolution.PlaceEnded]), never in a member-addressed list, and its
// closing is told as its area's end ([endedPlaces], [closePlaceAreas]).

// placesOf is the session's stored places, as the courier takes them
// ([resolution.Input.Places]), in id order; nil when there are none.
func placesOf(data *SessionData) []resolution.Place {
	if data == nil || len(data.Places) == 0 {
		return nil
	}
	out := make([]resolution.Place, 0, len(data.Places))
	for _, id := range slices.Sorted(maps.Keys(data.Places)) {
		out = append(out, resolution.Place{ID: id, Statuses: slices.Clone(data.Places[id])})
	}
	return out
}

// landPlaces stores every place the courier dirtied
// ([resolution.Output.DirtyPlaces]): a place holding statuses is stored
// with them, and a place holding nothing is gone, so it is deleted. Either
// way the session is saved at commit.
func (s *writeScope) landPlaces(dirty []resolution.Place) {
	for _, place := range dirty {
		if len(place.Statuses) == 0 {
			delete(s.data.Places, place.ID)
		} else {
			if s.data.Places == nil {
				s.data.Places = map[string][]status.Data{}
			}
			s.data.Places[place.ID] = slices.Clone(place.Statuses)
		}
		s.touched = true
	}
}

// areaEnd is one source whose sight areas end and the reason its members
// are told: a place's ending's reason ([resolution.PlaceEnded]), or empty
// for an area the legacy path opened under a caster, told "area ended";
// words is that ending in the rules' words ([resolution.PlaceEnded].
// Description), carried as given, empty with no ending.
type areaEnd struct {
	source, reason, words string
}

// endedPlaces is every place whose ending the courier told
// ([resolution.PlaceEnded]) and that came back holding nothing in dirty
// ([resolution.Output.DirtyPlaces]): its area ends, told with that
// ending's reason. A place's ending is its own fact, never in a
// member-addressed list, so this is the only place it is read. Each place
// is named once, with the reason of its first told ending.
func endedPlaces(ended []resolution.PlaceEnded, dirty []resolution.Place) []areaEnd {
	empty := map[string]bool{}
	for _, place := range dirty {
		if len(place.Statuses) == 0 {
			empty[place.ID] = true
		}
	}
	var out []areaEnd
	for _, e := range ended {
		if empty[e.Place] {
			empty[e.Place] = false
			out = append(out, areaEnd{source: e.Place, reason: e.Reason, words: e.Description})
		}
	}
	return out
}

// placeEnding is the area end of place as the first told ending of place
// gives it ([resolution.PlaceEnded]): its reason and its words. Both empty
// when none of ended is the place's.
func placeEnding(ended []resolution.PlaceEnded, place string) areaEnd {
	for _, e := range ended {
		if e.Place == place {
			return areaEnd{source: place, reason: e.Reason, words: e.Description}
		}
	}
	return areaEnd{source: place}
}

// removal is the encounter's verb input that ends a's areas, told with its
// reason and its words.
func (a areaEnd) removal() *encounter.RemoveSightAreaInput {
	return &encounter.RemoveSightAreaInput{SourceID: a.source, Reason: a.reason, Description: a.words}
}

// closePlaceAreas ends the areas of each source in ends, through the
// encounter's own verb, which tells who stood in it with the end's reason,
// and refreshes
// perception over what is left. A place whose area is already closed (a
// cast's [resolution.Output.ClosedAreas] closed it) is an answer, not an
// error. Called once the outcome that emptied the place is recorded.
func closePlaceAreas(scope *writeScope, ends []areaEnd) error {
	closed := false
	for _, end := range ends {
		// AN AUTHOR'S PLACE is the encounter's to close, by its own verb
		// ([endPlace]); a cast's area ends under its caster's id. The
		// encounter's ClosePlace takes no words yet, so an authored place's
		// ending is told by its reason alone.
		if _, authored := scope.enc.Place(end.source); authored {
			if err := endPlace(scope, end.source, end.reason); err != nil {
				return err
			}
			continue
		}
		removed, err := scope.enc.RemoveSightArea(end.removal())
		if err != nil {
			return translate(err)
		}
		closed = closed || removed
	}
	if !closed {
		return nil
	}
	if err := scope.enc.RefreshPerception(); err != nil {
		return translate(err)
	}
	scope.touched = true
	return nil
}

// landPlacesClosing lands dirty ([writeScope.landPlaces]) and ends the
// area of every place whose ending emptied it ([endedPlaces],
// [closePlaceAreas]): a call with no outcome of its own to record first (a
// check, a roll) lands its places at once.
func (s *writeScope) landPlacesClosing(dirty []resolution.Place, ended []resolution.PlaceEnded) error {
	s.landPlaces(dirty)
	return closePlaceAreas(s, endedPlaces(ended, dirty))
}
