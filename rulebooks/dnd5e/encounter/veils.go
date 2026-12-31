// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"maps"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Veils reports how each standing place ([SightArea]) bears on sight, and how
// far each observer sees through it. It is the second half of the [Sight]
// capability: a Sight implementation that also implements Veils is asked it,
// once per sight pass and only while a place stands, beside [Sight.Sight].
//
// The composition asks; the rulebook answers (C1). This module never learns
// what fog is, what blindsight is or what darkvision does against magical
// darkness: it is told, per place, whether the place veils sight at all and,
// per observer, how many FEET of it that observer sees through, and it turns
// feet into cells by its own [FeetPerCell], as a cell is the only distance it
// has. A sight lane that crosses a veiled place is blocked for an observer
// unless the lane's length, in cells, is within what that observer sees
// through it. A place that veils nothing blocks nobody's sight.
//
// A pull, never remembered, for [Sight]'s reasons: what a place holds and
// what an observer holds change by routes this module never sees.
//
// A host may have no say about a place ([PlaceVeil.Unsaid]); a Sight that
// does not implement Veils has no say about any. A place the host has no say
// about is read two ways, because it bears on two questions
// (rpg-project#2050):
//
//   - What an observer is SHOWN (her percepts, her visible cells): it veils
//     every observer entirely, the answer that hides most (fail closed). A
//     sighting is held or not; nothing can be held as unknown.
//   - Whether one creature sees another FOR A RULE ([Encounter.SeesWithin]):
//     unknown, wherever the answer depends on it. "Does not see" is not a
//     safe guess there: it refuses a heal, but it also lets a Hide pass with
//     no watchers and gives an attacker inside the place advantage.
//
// What an implementation owes: an answer about every place asked, and about
// no other; observers only from those asked; no negative feet; no feet for a
// place it has no say about. Each defect is
// refused, aborting the verb as [Sight]'s are.
type Veils interface {
	// Veils reports, for each of places, whether it veils sight and how many
	// feet of it each of members sees through.
	Veils(members []MemberID, places []string) (map[string]PlaceVeil, error)
}

// PlaceVeil is how one place bears on sight this pass.
type PlaceVeil struct {
	// Unsaid is the host's "I have no say about this place" (a place it holds
	// nothing for). It is read as veiling everyone entirely for what an
	// observer is shown, and as unknown for a rule ([Veils]). Veiled and Feet
	// are not read; Feet must be empty.
	Unsaid bool
	// Veiled is whether the place takes sight away at all. A place that is
	// not veiled blocks no one's sight, whatever Feet says.
	Veiled bool
	// Feet is how many feet of the veiled place each observer sees
	// through. An observer it does not name sees nothing through it.
	Feet map[MemberID]int
}

// placeVeils is one pass's answer, keyed by place id. Nil is the answer of a
// host with no say (no [Veils]): every place is unsaid.
type placeVeils map[string]PlaceVeil

// noSay is the answer of a host with no say: nil, every place unsaid.
var noSay placeVeils

// through is how many cells of place observer sees through, and whether the
// place veils sight at all.
//
// An unsaid place veils everyone entirely: the reading that hides most.
func (v placeVeils) through(observer MemberID, place string) (cells int, veiled bool) {
	if v == nil {
		return 0, true
	}
	answer := v[place]
	if answer.Unsaid {
		return 0, true
	}
	if !answer.Veiled {
		return 0, false
	}
	return answer.Feet[observer] / FeetPerCell, true
}

// anyUnsaid is whether any of the standing places is one the host has no say
// about.
func (v placeVeils) anyUnsaid(places map[string]SightArea) bool {
	if len(places) == 0 {
		return false
	}
	if v == nil {
		return true
	}
	for id := range places {
		if v[id].Unsaid {
			return true
		}
	}
	return false
}

// saidOnly is this answer with every unsaid place read as veiling nothing:
// the reading that hides least, which [Encounter.SeesWithin] sets against
// the one that hides most to tell whether an unsaid place decides a rule.
func (v placeVeils) saidOnly(places map[string]SightArea) placeVeils {
	out := make(placeVeils, len(places))
	for id := range places {
		if answer, ok := v[id]; ok && !answer.Unsaid {
			out[id] = answer
			continue
		}
		out[id] = PlaceVeil{}
	}
	return out
}

// blocks is whether a sight lane of length cells, from observer, that crosses
// area is blocked by it.
func (v placeVeils) blocks(observer MemberID, area string, length float64) bool {
	cells, veiled := v.through(observer, area)
	return veiled && length > float64(cells)
}

// veilsOf asks the host how the places in the given area sets bear on the
// sight of the observers ranges names, once, for one pass. Nothing is asked
// while no place stands, or of a host with no say ([Veils]).
//
// Errors: the host's error; a place the answer skipped or one not asked
// (ErrInvalidData); an observer not asked (ErrNotMember); negative feet
// (ErrNoSight).
func (e *Encounter) veilsOf(ranges map[MemberID]int, sets ...map[string]SightArea) (placeVeils, error) {
	asker, ok := e.sight.(Veils)
	if !ok {
		return noSay, nil
	}
	ids := map[string]bool{}
	for _, set := range sets {
		for id := range set {
			ids[id] = true
		}
	}
	if len(ids) == 0 {
		return placeVeils{}, nil
	}
	places := slices.Sorted(maps.Keys(ids))
	members := slices.Sorted(maps.Keys(ranges))
	answer, err := asker.Veils(members, places)
	if err != nil {
		return nil, fmt.Errorf("veils: %w", err)
	}
	asked := map[MemberID]bool{}
	for _, m := range members {
		asked[m] = true
	}
	for place, veil := range answer {
		if !ids[place] {
			return nil, fmt.Errorf("veils: answered for %q, a place not asked: %w", place, ErrInvalidData)
		}
		if veil.Unsaid && len(veil.Feet) > 0 {
			return nil, fmt.Errorf("veils: says it has no say about %q and names feet through it: %w", place, ErrInvalidData)
		}
		for m, feet := range veil.Feet {
			if !asked[m] {
				return nil, fmt.Errorf("veils: answered for %q, who was not asked: %w", m, ErrNotMember)
			}
			if feet < 0 {
				return nil, fmt.Errorf("veils: %d feet for %q through %q is not a distance: %w", feet, m, place, ErrNoSight)
			}
		}
	}
	for _, place := range places {
		if _, ok := answer[place]; !ok {
			return nil, fmt.Errorf("veils: did not say how %q bears on sight: %w", place, ErrInvalidData)
		}
	}
	return placeVeils(answer), nil
}

// PlacesAt is the ids of the standing places ([SightArea]) member stands in,
// sorted: the encounter's answer for the occupant events, asked when it
// matters and never stored (rpg-project#539). Nil for a member not on the
// map or in no place.
func (e *Encounter) PlacesAt(member MemberID) []string {
	if _, ok := e.members[member]; !ok {
		return nil
	}
	pos, ok := e.canvas.GetEntityPosition(string(member))
	if !ok {
		return nil
	}
	return e.placesAtCell(pos)
}

// PlacesAtCell is the ids of the standing places that hold cell, sorted:
// the answer a step asks of the cell it left and the cell it reached.
func (e *Encounter) PlacesAtCell(cell spatial.Position) []string {
	return e.placesAtCell(cell)
}

// placesAtCell is [Encounter.PlacesAtCell].
func (e *Encounter) placesAtCell(cell spatial.Position) []string {
	var out []string
	for id, a := range e.sightAreas {
		if e.inSightArea(a, cell) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
