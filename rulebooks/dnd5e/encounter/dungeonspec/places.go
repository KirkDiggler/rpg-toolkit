// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"reflect"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// places.go reads a site's `places:`: stretches of floor that hold a status
// while they stand (smoke in the chapel, a burning pit), compiled to
// [encounter.PlaceInput]. One list at the root of each dialect, beside
// `exits:`, in the same words; only the spelling of a cell differs, which is
// the dialect's own.
//
//	places:
//	  - id: pit-fire
//	    name: Burning pit
//	    region: pit          # or cells:, never both
//	    holds: burning       # a status id, carried unread
//	    opens: named         # launch | named
//	    until: { rounds: 3 } # optional
//
// THE STATUS IS NOT JUDGED HERE. `holds` is an id the encounter carries
// without reading; whether the game has that status is the host's question.
// What is judged is everything this package can see: the id, the footprint
// (the region exists, every written cell is floor), the opens word, the
// count, and that every `open_place:` and `close_place:` names a listed place
// and every `opens: named` place is opened by something.

// PlaceWords are the words a place is written with in either dialect, every
// one but its cells.
type PlaceWords struct {
	// ID names the place in this site. REQUIRED and unique.
	ID string `yaml:"id" json:"id"`
	// Name is the place's told label, the words an occupant is told on
	// entering and leaving it. Optional.
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
	// Region is the region whose cells are the place's cells. Exactly one of
	// Region and the dialect's cells is written.
	Region string `yaml:"region,omitempty" json:"region,omitempty"`
	// Holds is the id of the status the place holds while it stands.
	// REQUIRED; never judged here.
	Holds string `yaml:"holds" json:"holds"`
	// Opens is `launch` (standing from the start) or `named` (standing only
	// when an `open_place:` names it). REQUIRED.
	Opens string `yaml:"opens" json:"opens"`
	// Until is how long the place stands once open. Optional.
	Until *PlaceUntilSpec `yaml:"until,omitempty" json:"until,omitempty"`
}

// PlaceUntilSpec is a place's `until:`, its count of rounds.
type PlaceUntilSpec struct {
	// Rounds is how many rounds the place stands once open, above zero.
	Rounds int `yaml:"rounds" json:"rounds"`
}

// AuthoredPlaceSpec is one entry of the v2 root's `places:`. Its cells are
// written as a region's are ([RegionSpec.Cells]): rows of [col,row] pairs.
type AuthoredPlaceSpec struct {
	PlaceWords `yaml:",inline"`
	// Cells are the place's cells, in rows of [col,row] pairs.
	Cells [][][2]int `yaml:"cells,omitempty"`
}

// RoomPlaceSpec is one entry of the single-room root's `places:`. Its cells
// are written as a region's are ([RoomRegion.Cells]): row runs.
type RoomPlaceSpec struct {
	PlaceWords `yaml:",inline"`
	// Cells are the place's cells, as row runs.
	Cells []RoomCellRow `yaml:"cells,omitempty" json:"cells,omitempty"`
}

// placeWords judges the words of a site's places that do not depend on the
// dialect, each at places[i]: an id no other has, exactly one footprint, a
// region that exists, a status held, an opens word and a count above zero.
// hasCells says whether each entry wrote cells. It returns the ids declared.
func placeWords(places []PlaceWords, hasCells []bool, regionIDs map[string]bool, add errSink) map[string]bool {
	ids := make(map[string]bool, len(places))
	for i, p := range places {
		at := fmt.Sprintf("places[%d]", i)
		switch {
		case p.ID == "":
			add(at+".id", errRequired)
		case ids[p.ID]:
			add(at+".id", fmt.Sprintf("%s: %q", errDuplicateID, p.ID))
		default:
			ids[p.ID] = true
		}
		switch {
		case p.Region != "" && hasCells[i]:
			add(at, "a place is written by `region` or by `cells`, not both")
		case p.Region == "" && !hasCells[i]:
			add(at, "a place needs its floor: write `region` or `cells`")
		case p.Region != "" && !regionIDs[p.Region]:
			add(at+".region", fmt.Sprintf("%q is not a region of this site", p.Region))
		}
		if p.Holds == "" {
			add(at+".holds", errRequired)
		}
		if p.Opens != string(encounter.PlaceOpensAtLaunch) && p.Opens != string(encounter.PlaceOpensWhenNamed) {
			add(at+".opens", fmt.Sprintf("%q: a place opens at %q or when %q", p.Opens, encounter.PlaceOpensAtLaunch, encounter.PlaceOpensWhenNamed))
		}
		if p.Until != nil && p.Until.Rounds < 1 {
			add(at+".until.rounds", "a place lasts one round or more")
		}
	}
	return ids
}

// placeWordsOf is the v2 places' words, in order.
func placeWordsOf(places []AuthoredPlaceSpec) []PlaceWords {
	out := make([]PlaceWords, len(places))
	for i, p := range places {
		out[i] = p.PlaceWords
	}
	return out
}

// roomPlaceWords is the single-room places' words, in order.
func roomPlaceWords(places []RoomPlaceSpec) []PlaceWords {
	out := make([]PlaceWords, len(places))
	for i, p := range places {
		out[i] = p.PlaceWords
	}
	return out
}

// roomPlaces validates a single-room document's places: the shared words,
// and every written cell one of the regions' cells.
func roomPlaces(s *SingleRoomSpec, add errSink) {
	hasCells := make([]bool, len(s.Places))
	for i, p := range s.Places {
		hasCells[i] = len(p.Cells) > 0
	}
	placeWords(roomPlaceWords(s.Places), hasCells, regionIDsOf(s), add)
	floor := map[RoomCell]bool{}
	for _, c := range s.Room.Gameplay.floorCells() {
		floor[c] = true
	}
	for i, p := range s.Places {
		at := fmt.Sprintf("places[%d].cells", i)
		for _, c := range ExpandRows(p.Cells, at, add) {
			if !floor[c] {
				add(at, fmt.Sprintf("place %q has {q: %d, r: %d}, which is not floor", p.ID, c.Q, c.R))
			}
		}
	}
}

// placeInputsOf lowers a site's places. cellsOf is the dialect's written
// cells for entry i in the field's frame; a `region:` place takes the cells
// the compiled field gave that region.
func placeInputsOf(places []PlaceWords, cellsOf func(i int) []spatial.Position, regions []encounter.RegionInput) []encounter.PlaceInput {
	if len(places) == 0 {
		return nil
	}
	regionCells := make(map[string][]spatial.Position, len(regions))
	for _, r := range regions {
		regionCells[r.ID] = r.Cells
	}
	out := make([]encounter.PlaceInput, len(places))
	for i, p := range places {
		cells := cellsOf(i)
		if p.Region != "" {
			cells = append([]spatial.Position(nil), regionCells[p.Region]...)
		}
		in := encounter.PlaceInput{ID: p.ID, Name: p.Name, Cells: cells, Holds: p.Holds, Opens: encounter.PlaceOpens(p.Opens)}
		if p.Until != nil {
			in.UntilRounds = p.Until.Rounds
		}
		out[i] = in
	}
	return out
}

// checkPlaceNames is the compile's last word on places: every `open_place:`
// and `close_place:` anywhere in the compiled site names a listed place, and
// every place that opens when named is opened by something. Every
// consequence of the site is found by one walk of the compiled form, so a
// new place a consequence may sit cannot be missed.
func checkPlaceNames(c *Compiled) error {
	listed := make(map[string]int, len(c.Field.Places))
	for i, p := range c.Field.Places {
		listed[p.ID] = i
	}
	opened := map[string]bool{}
	var errs []FieldError
	eachConsequence(reflect.ValueOf(c).Elem(), func(q encounter.Consequence) {
		for _, named := range []struct{ word, id string }{{"open_place", q.OpenPlace}, {"close_place", q.ClosePlace}} {
			if named.id == "" {
				continue
			}
			if _, ok := listed[named.id]; !ok {
				errs = append(errs, FieldError{Path: "places", Message: fmt.Sprintf("`%s: %s` names no place of this site", named.word, named.id)})
			}
		}
		if q.OpenPlace != "" {
			opened[q.OpenPlace] = true
		}
	})
	for i, p := range c.Field.Places {
		if p.Opens == encounter.PlaceOpensWhenNamed && !opened[p.ID] {
			errs = append(errs, FieldError{Path: fmt.Sprintf("places[%d].opens", i),
				Message: fmt.Sprintf("place %q opens when named, and no `open_place:` names it", p.ID)})
		}
	}
	if len(errs) > 0 {
		return &ValidationError{Errors: errs}
	}
	return nil
}

// consequenceType is [encounter.Consequence]'s type, for the walk.
var consequenceType = reflect.TypeOf(encounter.Consequence{})

// eachConsequence visits every [encounter.Consequence] held anywhere in v:
// struct fields, slices, maps and pointers, walked to the bottom.
func eachConsequence(v reflect.Value, visit func(encounter.Consequence)) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			eachConsequence(v.Elem(), visit)
		}
	case reflect.Struct:
		if v.Type() == consequenceType {
			visit(v.Interface().(encounter.Consequence))
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				eachConsequence(v.Field(i), visit)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			eachConsequence(v.Index(i), visit)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			eachConsequence(iter.Value(), visit)
		}
	}
}
