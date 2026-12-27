// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Veils is what [ReadVeils] answers for a set of observers and places:
// which places obscure sight, and how far each observer sees through each;
// and which places only lightly obscure what is in them ([VeilLight]).
type Veils struct {
	// Veiled is each place whose statuses obscure sight, with the veils
	// they take away, sorted. A place not here obscures nothing and blocks
	// no one's sight. [VeilLight] is never here: it takes nothing away.
	Veiled map[string][]Veil
	// Feet is, for each observer and each veiled place, how many feet of
	// that place the observer sees through: 0 for not at all. The
	// encounter, which owns the grid, turns feet into cells, as it does a
	// sight range.
	Feet map[string]map[string]int
	// Dimmed is each place whose statuses lightly obscure what is in it
	// ([VeilLight]). A place may be both Veiled and Dimmed.
	Dimmed map[string]bool
	// DimFeet is, for each observer and each dimmed place, how far off the
	// observer perceives what is in it without relying on sight (a
	// [SeesThrough] that counters [VeilLight]: blindsight's [VeilAny]):
	// within those feet the place dims nothing for that observer.
	DimFeet map[string]map[string]int
}

// Dims is whether place lightly obscures what is in it, and how many feet
// off the observer perceives what is in it without sight, as [Veils.Through]
// says for a veil. A place not dimmed is (0, false); an observer the answer
// does not name perceives nothing without sight.
func (v Veils) Dims(observer, place string) (feet int, dimmed bool) {
	if !v.Dimmed[place] {
		return 0, false
	}
	return v.DimFeet[observer][place], true
}

// NoticeInput is one notice the encounter is about to make: who notices,
// whether by a passive score or a roll, where what is noticed stands, how far
// off, and whether the check relies on sight.
type NoticeInput struct {
	// Observer is the one noticing.
	Observer string
	// Passive is whether the notice is the observer's passive Perception (a
	// DC a sneak's Stealth must beat) rather than a roll it makes.
	Passive bool
	// In is every place that what is noticed stands in; empty when it
	// stands in none.
	In []string
	// Feet is how far what is noticed is from the observer.
	Feet int
	// BySight is whether the check relies on sight: the caller's to say per
	// approach, since the same Wisdom (Perception) check may be by sight
	// (spotting) or not (listening at a door). The rulebook dims only
	// Wisdom (Perception) checks that rely on sight; it names no other
	// skill (Investigation is deduction from clues, not noticing), so the
	// caller sets BySight only for a Perception notice made by sight.
	BySight bool
}

// PassiveDisadvantage is what disadvantage does to a passive score: the
// rulebook's minus five, added to the passive total.
const PassiveDisadvantage = -5

// NoticeRead is what the places do to one notice: a roll made at
// disadvantage, or a shift to a passive score. At most one is set, by
// [NoticeInput].Passive.
type NoticeRead struct {
	// Disadvantage is whether a rolled notice is made at disadvantage.
	Disadvantage bool
	// PassiveShift is what is added to a passive notice's score: 0, or
	// [PassiveDisadvantage].
	PassiveShift int
}

// Notice is the rulebook's answer for a lightly obscured place
// (rpg-project#1932: thin smoke follows the rulebook): a Wisdom (Perception)
// check that relies on sight, of something standing in a place that lightly
// obscures it, is at disadvantage, unless the observer perceives it without
// sight from where it is (within its [Veils.Dims] feet, its reach included;
// an observer whose Dims is zero perceives nothing without sight, so a
// notice at zero feet is dimmed too). A rolled notice is
// rolled at disadvantage; a passive one is its score plus
// [PassiveDisadvantage]. Something outside every dimmed place, and a check
// that does not rely on sight, are untouched. Whether a heavily obscured
// thing can be seen at all is [Veils.Through]'s, asked first. A nil input is
// untouched.
func (v Veils) Notice(in *NoticeInput) NoticeRead {
	if in == nil || !in.BySight {
		return NoticeRead{}
	}
	for _, place := range in.In {
		if feet, dimmed := v.Dims(in.Observer, place); dimmed && (feet == 0 || in.Feet > feet) {
			if in.Passive {
				return NoticeRead{PassiveShift: PassiveDisadvantage}
			}
			return NoticeRead{Disadvantage: true}
		}
	}
	return NoticeRead{}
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
// A place's [VeilLight] is not a veil: it is in Dimmed, and each observer's
// DimFeet over it is its reach through VeilLight, which only [VeilAny]
// counters.
//
// It fails when a status cannot be read with no facts (an effect on Sight
// that depends on a fact), naming it, so a host fails closed rather than
// letting sight through.
func ReadVeils(observers map[string]Held, places map[string]Held) (Veils, error) {
	out := Veils{Veiled: map[string][]Veil{}, Feet: map[string]map[string]int{},
		Dimmed: map[string]bool{}, DimFeet: map[string]map[string]int{}}
	for _, id := range slices.Sorted(maps.Keys(places)) {
		dos, err := sightSays(places[id])
		if err != nil {
			return Veils{}, err
		}
		set := map[Veil]bool{}
		for _, o := range Of[Obscures](dos) {
			if o.Veil == VeilLight {
				out.Dimmed[id] = true
				continue
			}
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
		dim := map[string]int{}
		for place := range out.Dimmed {
			dim[place] = reachThrough(sees, VeilLight)
		}
		out.DimFeet[id] = dim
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

// placeSubjects are the events only a place hears: a creature entering,
// leaving, or starting a turn or a world round inside it.
var placeSubjects = []effects.Subject{Entered, Left, OccupantTurnStart, OccupantRound}

// ForPlaces is whether the status id is a place's: one that does what only
// a place does, taking sight away ([Obscures] on [Sight]) or hearing an
// occupant event ([Entered], [Left], [OccupantTurnStart], [OccupantRound]).
// A creature never holds a place's status, and a place holds nothing else:
// what a creature is under (changes, a mark) does nothing to a place.
// fog_cloud is a place's, and so is every status an author writes with
// occupants or obscures ([CompileStatus]); one an author writes with
// changes never is. A host checking content asks it of what a place holds
// and of what a row, a state or a thing gives a creature, and refuses the
// wrong holder at the content's own path.
//
// It fails on an id the game does not have ([ErrNotInGame]) and on a world
// entry that does not compile, naming why.
func (g *Game) ForPlaces(id string) (bool, error) {
	t, ok, err := g.lookup(id)
	switch {
	case err != nil:
		return false, err
	case !ok:
		return false, errNotOnTheList{id: id}
	}
	var w written
	if err := json.Unmarshal(t.text, &w); err != nil {
		return false, fmt.Errorf("status %q: %w", id, err)
	}
	for _, effect := range w.Effects {
		for _, on := range effect.On {
			if slices.Contains(placeSubjects, effects.Subject(on)) {
				return true, nil
			}
		}
		for _, do := range effect.Do {
			if do["kind"] == "obscures" {
				return true, nil
			}
		}
	}
	return false, nil
}
