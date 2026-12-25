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
// place is no creature: what ends on it is never told as a creature's
// status removed ([withoutPlaceEndingsIn]); its closing is told as its
// area's end, when the area closes ([writeScope.landAreas]).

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

// placeIDs is every place an output can name: those stored before it lands
// and those it dirtied ([resolution.Output.DirtyPlaces]), a closing one
// included.
func placeIDs(data *SessionData, dirty []resolution.Place) map[string]bool {
	out := map[string]bool{}
	if data != nil {
		for id := range data.Places {
			out[id] = true
		}
	}
	for _, place := range dirty {
		out[place.ID] = true
	}
	return out
}

// placeEnding reports whether r is the ending of a status a place held: a
// removal whose holder is one of places.
func placeEnding(r encounter.ActivationResult, places map[string]bool) bool {
	return r.Kind == encounter.ResultConditionRemoved && r.Address != nil && places[string(r.Address.MemberID)]
}

// withoutPlaceEndings is ended less every place's ending ([placeEnding]);
// ended itself when it holds none.
func withoutPlaceEndings(ended []encounter.ActivationResult, places map[string]bool) []encounter.ActivationResult {
	ends := func(r encounter.ActivationResult) bool { return placeEnding(r, places) }
	if !slices.ContainsFunc(ended, ends) {
		return ended
	}
	return slices.DeleteFunc(slices.Clone(ended), ends)
}

// breaksWithoutPlaces is breaks with each break's removals less every
// place's ending ([placeEnding]); the breaks themselves are kept, as the
// caster's.
func breaksWithoutPlaces(breaks []encounter.ConcentrationBreak, places map[string]bool) []encounter.ConcentrationBreak {
	if len(breaks) == 0 {
		return breaks
	}
	out := slices.Clone(breaks)
	for i := range out {
		out[i].Removed = withoutPlaceEndings(out[i].Removed, places)
	}
	return out
}

// withoutPlaceEndingsIn takes every place's ending ([placeEnding]) out of
// everything out tells an ending on: its endings, its breaks, and those its
// outcome carries (a boundary's endings, a sequence's steps', a walk's
// reactions', each act's). It is applied once, where every interaction
// comes back ([Manager.resolve]), so no landing built over the output
// tells a place's status as a creature's (rpg-project#1932): the encounter
// knows no member by a place's id. What the place's closing tells is its
// area's end ([resolution.Output.ClosedAreas]).
func withoutPlaceEndingsIn(out *resolution.Output, places map[string]bool) {
	if out == nil || len(places) == 0 {
		return
	}
	out.Ended = withoutPlaceEndings(out.Ended, places)
	out.ConcentrationBreaks = breaksWithoutPlaces(out.ConcentrationBreaks, places)
	if len(out.Acts) > 0 {
		out.Acts = slices.Clone(out.Acts)
		for i := range out.Acts {
			out.Acts[i].ConcentrationBreaks = breaksWithoutPlaces(out.Acts[i].ConcentrationBreaks, places)
		}
	}
	switch o := out.Outcome.(type) {
	case resolution.BoundaryOutcome:
		o.Ended = withoutPlaceEndings(o.Ended, places)
		out.Outcome = o
	case resolution.SequenceOutcome:
		o.Steps = slices.Clone(o.Steps)
		for i := range o.Steps {
			o.Steps[i].ConcentrationBreaks = breaksWithoutPlaces(o.Steps[i].ConcentrationBreaks, places)
		}
		out.Outcome = o
	case resolution.MovementOutcome:
		o.Reactions = slices.Clone(o.Reactions)
		for i := range o.Reactions {
			o.Reactions[i].ConcentrationBreaks = breaksWithoutPlaces(o.Reactions[i].ConcentrationBreaks, places)
		}
		out.Outcome = o
	}
}

// emptiedPlaces is the id of every place in dirty that came back holding
// nothing: its area ends ([resolution.Output.DirtyPlaces]).
func emptiedPlaces(dirty []resolution.Place) []string {
	var out []string
	for _, place := range dirty {
		if len(place.Statuses) == 0 {
			out = append(out, place.ID)
		}
	}
	return out
}

// closePlaceAreas ends the area of each place in ids, through the
// encounter's own verb, which tells who stood in it, and refreshes
// perception over what is left. A place whose area is already closed (a
// cast's [resolution.Output.ClosedAreas] closed it) is an answer, not an
// error. Called once the outcome that emptied the place is recorded.
func closePlaceAreas(scope *writeScope, ids []string) error {
	closed := false
	for _, id := range ids {
		removed, err := scope.enc.RemoveSightArea(id)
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
// area of every place it emptied ([closePlaceAreas]): a call with no
// outcome of its own to record first (a check, a roll) lands its places
// at once.
func (s *writeScope) landPlacesClosing(dirty []resolution.Place) error {
	s.landPlaces(dirty)
	return closePlaceAreas(s, emptiedPlaces(dirty))
}
