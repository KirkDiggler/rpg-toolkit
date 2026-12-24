// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Veils is what [ReadVeils] answers for a set of observers and places:
// which places obscure sight, and how far each observer sees through each.
type Veils struct {
	// Veiled is each place whose statuses obscure sight, with the veils
	// they take away, sorted. A place not here obscures nothing and blocks
	// no one's sight.
	Veiled map[string][]Veil
	// Feet is, for each observer and each veiled place, how many feet of
	// that place the observer sees through: 0 for not at all. The
	// encounter, which owns the grid, turns feet into cells, as it does a
	// sight range.
	Feet map[string]map[string]int
}

// Through is how many feet of place the observer sees through, and whether
// the place obscures sight at all. A place that is veiled and an observer
// the answer does not name is 0: an observer never asked sees nothing
// through it.
func (v Veils) Through(observer, place string) (feet int, veiled bool) {
	if len(v.Veiled[place]) == 0 {
		return 0, false
	}
	return v.Feet[observer][place], true
}

// ReadVeils is the rulebook's answer to the encounter's question "how far
// does each observer see through each place?". Each place is asked
// [Sight]: the [Obscures] answers that apply are its veils. Each observer
// is asked [Sight]: for each veil, its reach is the most Feet of any
// [SeesThrough] that applies whose Veil is that veil or [VeilAny]. An
// observer sees through a place as far as its shortest reach over the
// place's veils, so a place that holds two veils is seen through only as
// far as both are countered. Darkvision ({VeilDarkness}) answers 0 for a
// Darkness spell's [VeilMagicalDarkness], and only [VeilAny] answers
// anything for Fog Cloud's [VeilHeavy]: those are data, not rules here.
//
// It fails when a status cannot be read with no facts (an effect on Sight
// that depends on a fact), naming it, so a host fails closed rather than
// letting sight through.
func ReadVeils(observers map[string]Held, places map[string]Held) (Veils, error) {
	out := Veils{Veiled: map[string][]Veil{}, Feet: map[string]map[string]int{}}
	for _, id := range slices.Sorted(maps.Keys(places)) {
		dos, err := sightSays(places[id])
		if err != nil {
			return Veils{}, err
		}
		set := map[Veil]bool{}
		for _, o := range Of[Obscures](dos) {
			set[o.Veil] = true
		}
		if len(set) > 0 {
			out.Veiled[id] = slices.Sorted(maps.Keys(set))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(observers)) {
		dos, err := sightSays(observers[id])
		if err != nil {
			return Veils{}, err
		}
		sees := Of[SeesThrough](dos)
		feet := map[string]int{}
		for place, veils := range out.Veiled {
			least := -1
			for _, veil := range veils {
				reach := reachThrough(sees, veil)
				if least < 0 || reach < least {
					least = reach
				}
			}
			feet[place] = least
		}
		out.Feet[id] = feet
	}
	return out, nil
}

// reachThrough is the most Feet of any of sees that counters veil.
func reachThrough(sees []SeesThrough, veil Veil) int {
	most := 0
	for _, s := range sees {
		if s.Veil == veil || s.Veil == VeilAny {
			most = max(most, s.Feet)
		}
	}
	return most
}

// sightSays is every do the held statuses answer that applies on [Sight],
// asked with no facts.
func sightSays(held Held) ([]Do, error) {
	answers, err := askSheet(held, effects.Event{Subject: Sight}, nil)
	if err != nil {
		return nil, err
	}
	var said []Do
	for _, a := range answers {
		if a.State == effects.Applies {
			said = append(said, a.Do...)
		}
	}
	return said, nil
}
