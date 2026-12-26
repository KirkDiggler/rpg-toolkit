// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_places.go is the place as a holder (rpg-project#1932): a stretch
// of the map that holds statuses as a creature does and has no sheet. Where
// it is, and who stands in it, is the encounter's ([encounter.SightArea],
// [encounter.Encounter.PlacesAt]) and is never stored here; what it holds is
// the host's, handed in beside the sheets ([Input.Places]) and handed back
// when it changed ([Output.DirtyPlaces]). In the courier a place is one more
// holder: it hears events, carries steps, and hears a link end with the
// creatures. Nothing asked of a place reads a sheet: its numbers are only
// what its statuses were given with.

// Place is one place's held statuses, as the host saves them beside the
// sheets: its id (the encounter's area id, a cast place's the cast's link)
// and what it holds.
type Place struct {
	// ID is the place's id: the id of the encounter's area it stands as.
	ID string
	// Statuses is what the place holds, saved as a creature's are.
	Statuses []status.Data
}

// placeHolders is the places a courier holds for, in order: the places the
// call was handed, sorted, then the places it opened, in the order opened,
// with what each held when the call began (nil for one opened here).
type placeHolders struct {
	order []string
	saved map[string][]status.Data
}

// isPlace is whether id is a place the courier holds for. A nil courier
// holds none.
func (c *courier) isPlace(id string) bool {
	if c == nil {
		return false
	}
	_, ok := c.places.saved[id]
	return ok
}

// holders is every holder the courier holds for: the participants in cast
// order, then the places. A link ending is told to all of them, and an End
// aimed at everyone reaches them all.
func (c *courier) holders() []string {
	return append(slices.Clone(c.cast.order), c.places.order...)
}

// loadPlaces loads places into the courier as holders, each one's saved
// statuses through [status.Game.Load] as a sheet's are.
//
// Errors: [ErrBadParticipant] for a place with no id, one named twice, or
// one whose id is a participant's; a saved status the game refuses, naming
// the place.
func (c *courier) loadPlaces(places []Place) error {
	sorted := slices.Clone(places)
	slices.SortFunc(sorted, func(a, b Place) int {
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	})
	for _, p := range sorted {
		if err := c.addPlace(p.ID, p.Statuses); err != nil {
			return err
		}
		held := make(status.Held, 0, len(p.Statuses))
		for _, d := range p.Statuses {
			loaded, err := c.game.Load(&status.LoadInput{Saved: d})
			if err != nil {
				return fmt.Errorf("%w: place %q holds status %q: %w", ErrBadParticipant, p.ID, d.ID, err)
			}
			held = append(held, loaded.Status)
		}
		if len(held) > 0 {
			c.held[p.ID] = held
		}
	}
	return nil
}

// openPlace makes id a new place the courier holds for, holding nothing
// yet: a cast's place, opened under the cast's link.
//
// Errors: [ErrBadAction] for an id already a place or a participant.
func (c *courier) openPlace(id string) error {
	if err := c.addPlace(id, nil); err != nil {
		return fmt.Errorf("%w: %w", ErrBadAction, err)
	}
	return nil
}

// addPlace adds id to the places, with what it held as saved.
//
// Errors: [ErrBadParticipant] for an empty id, one already a place, or a
// participant's.
func (c *courier) addPlace(id string, saved []status.Data) error {
	switch {
	case id == "":
		return fmt.Errorf("%w: a place has no id", ErrBadParticipant)
	case c.isPlace(id):
		return fmt.Errorf("%w: place %q is named twice", ErrBadParticipant, id)
	case slices.Contains(c.cast.order, id):
		return fmt.Errorf("%w: place %q has a participant's id", ErrBadParticipant, id)
	}
	if c.places.saved == nil {
		c.places.saved = map[string][]status.Data{}
	}
	c.places.saved[id] = saved
	c.places.order = append(c.places.order, id)
	return nil
}

// dirtyPlaces is what an entry with no closed areas of its own did to the
// places: [courier.placesBack]'s changed places, a place now holding
// nothing among them with no statuses. A cast with no courier changed none.
//
// Errors: [courier.placesBack]'s.
func dirtyPlaces(cast *Participants) ([]Place, error) {
	dirty, _, err := cast.courier.placesBack()
	return dirty, err
}

// placesBack is what the call did to the places: each place whose statuses
// changed, with what it holds now, in order; and each place that held
// something and now holds nothing, which closes (its area ends,
// [Output.ClosedAreas]). A nil courier changed no place.
//
// Errors: a status [status.ToData] cannot save, naming the place.
func (c *courier) placesBack() (dirty []Place, closed []string, err error) {
	if c == nil {
		return nil, nil, nil
	}
	for _, id := range c.places.order {
		var now []status.Data
		for _, st := range c.held[id] {
			d, err := status.ToData(st)
			if err != nil {
				return nil, nil, fmt.Errorf("resolution: write place %q's status %q: %w", id, st.Name, err)
			}
			now = append(now, d)
		}
		if reflect.DeepEqual(now, c.places.saved[id]) {
			continue
		}
		dirty = append(dirty, Place{ID: id, Statuses: now})
		if len(now) == 0 {
			closed = append(closed, id)
		}
	}
	return dirty, closed, nil
}

// madeBy is who made the place whose status src is, when src is a place's
// (its holder a place) or a place gave it (its origin [status.OriginPlace]),
// and whether it is: the damage that status deals, and the save it asks,
// name the maker rather than the burned creature or the place
// (rpg-project#1932). The maker is read off the place's own status under
// src's link (a place gives under its own link): its origin's member
// ([status.OriginMember]); for a spell ([status.OriginRef]), its giver,
// the caster whose cast opened the place. Nothing made a place an author
// put in the room (its status's origin is the place, or none), and then
// the place itself is named; so is it when the place's status is not
// found (the place closed) or names no creature (a prop's, a table's).
func (c *courier) madeBy(src heldSource) (string, bool) {
	place := src.Holder
	if !c.isPlace(place) {
		st, ok := c.heldStatus(src)
		if !ok {
			return "", false
		}
		from, _, _ := status.FromOf(status.Data{With: st.Given})
		if from.Kind != status.OriginPlace {
			return "", false
		}
		place = from.ID
	}
	for _, st := range c.heldBy(place) {
		if st.Link != src.Link {
			continue
		}
		from, _, _ := status.FromOf(status.Data{With: st.Given})
		switch from.Kind {
		case status.OriginMember:
			return from.ID, true
		case status.OriginRef:
			if giver, _ := st.Given[status.GiverHole].(string); giver != "" {
				return giver, true
			}
		}
		break
	}
	return place, true
}

// heldStatus is the status src names, as its holder holds it.
func (c *courier) heldStatus(src heldSource) (status.Status, bool) {
	for _, st := range c.heldBy(src.Holder) {
		if st.Name == src.Status && st.Link == src.Link {
			return st, true
		}
	}
	return status.Status{}, false
}
