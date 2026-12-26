// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// areas.go reads a site's `areas:`: stretches of floor that hold a status
// while they stand (smoke in the chapel, a burning pit), compiled to
// [encounter.PlaceInput]. The author writes an AREA; the encounter calls what
// it runs a PLACE ("a place holds a status"), so the words here are the
// author's and the types they lower to are the runtime's. One list at the root of each dialect, beside
// `exits:`, in the same words; only the spelling of a cell differs, which is
// the dialect's own.
//
//	areas:
//	  - id: pit-fire
//	    name: Burning pit
//	    region: pit          # or cells:, never both
//	    holds: burning       # a status id, carried unread
//	    with: { dc: 13 }     # optional: what the holding fills the status's holes with
//	    opens: named         # launch | named
//	    until: { rounds: 3 } # optional
//
// THE STATUS IS NOT JUDGED HERE. `holds` is an id the encounter carries
// without reading; whether the game has that status is the host's question,
// asked of the world's list (statuses.go records the id as named). `with` is
// what the area's holding fills the status's holes with, judged only for
// what JSON can write and carried unread ([encounter.PlaceInput].With).
// What is judged is everything this package can see: the id, the footprint
// (the region exists, every written cell is floor), the opens word, the
// count, and that every `open_area:` and `close_area:` names a listed area
// and every `opens: named` area is opened by something.

// AreaWords are the words an area is written with in either dialect, every
// one but its cells.
type AreaWords struct {
	// ID names the area in this site. REQUIRED and unique.
	ID string `yaml:"id" json:"id"`
	// Name is the area's told label, the words an occupant is told on
	// entering and leaving it. Optional.
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
	// Region is the region whose cells are the area's cells. Exactly one of
	// Region and the dialect's cells is written.
	Region string `yaml:"region,omitempty" json:"region,omitempty"`
	// Holds is the id of the status the area holds while it stands.
	// REQUIRED; never judged here.
	Holds string `yaml:"holds" json:"holds"`
	// Opens is `launch` (standing from the start) or `named` (standing only
	// when an `open_area:` names it). REQUIRED.
	Opens string `yaml:"opens" json:"opens"`
	// Until is how long the area stands once open. Optional.
	Until *AreaUntilSpec `yaml:"until,omitempty" json:"until,omitempty"`
	// With is what the area's holding fills its status's holes with, by
	// name without the "$" ([encounter.PlaceInput].With). Optional; nil
	// fills nothing.
	With map[string]any `yaml:"with,omitempty" json:"with,omitempty"`
}

// AreaUntilSpec is an area's `until:`, its count of rounds.
type AreaUntilSpec struct {
	// Rounds is how many rounds the area stands once open, above zero.
	Rounds int `yaml:"rounds" json:"rounds"`
}

// AuthoredAreaSpec is one entry of the v2 root's `areas:`. Its cells are
// written as a region's are ([RegionSpec.Cells]): rows of [col,row] pairs.
type AuthoredAreaSpec struct {
	AreaWords `yaml:",inline"`
	// Cells are the area's cells, in rows of [col,row] pairs.
	Cells [][][2]int `yaml:"cells,omitempty"`
}

// RoomAreaSpec is one entry of the single-room root's `areas:`. Its cells
// are written as a region's are ([RoomRegion.Cells]): row runs.
type RoomAreaSpec struct {
	AreaWords `yaml:",inline"`
	// Cells are the area's cells, as row runs.
	Cells []RoomCellRow `yaml:"cells,omitempty" json:"cells,omitempty"`
}

// areaWords judges the words of a site's areas that do not depend on the
// dialect, each at areas[i]: an id no other has, exactly one footprint, a
// region that exists, a status held, an opens word and a count above zero.
// hasCells says whether each entry wrote cells; named records each status
// held (nil records none). It returns the ids declared.
func areaWords(areas []AreaWords, hasCells []bool, regionIDs map[string]bool, named nameSink, add errSink) map[string]bool {
	ids := make(map[string]bool, len(areas))
	for i, p := range areas {
		at := fmt.Sprintf("areas[%d]", i)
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
			add(at, "an area is written by `region` or by `cells`, not both")
		case p.Region == "" && !hasCells[i]:
			add(at, "an area needs its floor: write `region` or `cells`")
		case p.Region != "" && !regionIDs[p.Region]:
			add(at+".region", fmt.Sprintf("%q is not a region of this site", p.Region))
		}
		if p.Holds == "" {
			add(at+".holds", errRequired)
		}
		named.name(at+".holds", p.Holds)
		withDefects(at+".with", p.With, add)
		if p.Opens != string(encounter.PlaceOpensAtLaunch) && p.Opens != string(encounter.PlaceOpensWhenNamed) {
			add(at+".opens", fmt.Sprintf("%q: an area opens at %q or when %q", p.Opens, encounter.PlaceOpensAtLaunch, encounter.PlaceOpensWhenNamed))
		}
		if p.Until != nil && p.Until.Rounds < 1 {
			add(at+".until.rounds", "an area lasts one round or more")
		}
	}
	return ids
}

// areaWordsOf is the v2 areas' words, in order.
func areaWordsOf(areas []AuthoredAreaSpec) []AreaWords {
	out := make([]AreaWords, len(areas))
	for i, p := range areas {
		out[i] = p.AreaWords
	}
	return out
}

// roomAreaWords is the single-room areas' words, in order.
func roomAreaWords(areas []RoomAreaSpec) []AreaWords {
	out := make([]AreaWords, len(areas))
	for i, p := range areas {
		out[i] = p.AreaWords
	}
	return out
}

// roomAreas validates a single-room document's areas: the shared words,
// and every written cell one of the regions' cells.
func roomAreas(s *SingleRoomSpec, add errSink) {
	hasCells := make([]bool, len(s.Areas))
	for i, p := range s.Areas {
		hasCells[i] = len(p.Cells) > 0
	}
	areaWords(roomAreaWords(s.Areas), hasCells, regionIDsOf(s), s.named, add)
	floor := map[RoomCell]bool{}
	for _, c := range s.Room.Gameplay.floorCells() {
		floor[c] = true
	}
	for i, p := range s.Areas {
		at := fmt.Sprintf("areas[%d].cells", i)
		for _, c := range ExpandRows(p.Cells, at, add) {
			if !floor[c] {
				add(at, fmt.Sprintf("area %q has {q: %d, r: %d}, which is not floor", p.ID, c.Q, c.R))
			}
		}
	}
}

// placeInputsOf lowers a site's areas. cellsOf is the dialect's written
// cells for entry i in the field's frame; a `region:` area takes the cells
// the compiled field gave that region.
func placeInputsOf(areas []AreaWords, cellsOf func(i int) []spatial.Position, regions []encounter.RegionInput) []encounter.PlaceInput {
	if len(areas) == 0 {
		return nil
	}
	regionCells := make(map[string][]spatial.Position, len(regions))
	for _, r := range regions {
		regionCells[r.ID] = r.Cells
	}
	out := make([]encounter.PlaceInput, len(areas))
	for i, p := range areas {
		cells := cellsOf(i)
		if p.Region != "" {
			cells = append([]spatial.Position(nil), regionCells[p.Region]...)
		}
		in := encounter.PlaceInput{ID: p.ID, Name: p.Name, Cells: cells, Holds: p.Holds, Opens: encounter.PlaceOpens(p.Opens), With: plainWith(p.With)}
		if p.Until != nil {
			in.UntilRounds = p.Until.Rounds
		}
		out[i] = in
	}
	return out
}

// areaNamed judges one `open_area:` or `close_area:` at the path that
// writes it: the area is one of the site's. An opening is remembered for
// [grammar.areasOpenedCheck]. An empty name is no word written.
func (g *grammar) areaNamed(at, area string, opens bool) {
	if area == "" {
		return
	}
	if !g.areaIDs[area] {
		g.fail(at, "%q is not an area of this site's `areas:`", area)
		return
	}
	if opens {
		if g.areasOpened == nil {
			g.areasOpened = map[string]bool{}
		}
		g.areasOpened[area] = true
	}
}

// areasOpenedCheck refuses, at areas[i].opens, an area that opens when
// named and that no row or state opens: an area nothing can ever stand.
// Run after every line and state has been judged.
func (g *grammar) areasOpenedCheck(areas []AreaWords) {
	for i, p := range areas {
		if p.ID != "" && p.Opens == string(encounter.PlaceOpensWhenNamed) && !g.areasOpened[p.ID] {
			g.fail(fmt.Sprintf("areas[%d].opens", i), "area %q opens when named, and no `open_area:` names it", p.ID)
		}
	}
}

// stateAreas judges every state outcome's `open_area:` and `close_area:`
// at its own path, behaviorDefinitions.<id>.outcomes.<state>[i].
func (g *grammar) stateAreas(defs map[string]BehaviorDefinitionSpec) {
	for _, id := range sortedKeys(defs) {
		for _, state := range sortedKeys(defs[id].Outcomes) {
			for i, c := range defs[id].Outcomes[state] {
				at := fmt.Sprintf("behaviorDefinitions.%s.outcomes.%s[%d]", id, state, i)
				g.areaNamed(at+".open_area", c.OpenArea, true)
				g.areaNamed(at+".close_area", c.CloseArea, false)
			}
		}
	}
}

// areaIDsIn is the ids the areas declare.
func areaIDsIn(areas []AreaWords) map[string]bool {
	out := make(map[string]bool, len(areas))
	for _, p := range areas {
		if p.ID != "" {
			out[p.ID] = true
		}
	}
	return out
}
