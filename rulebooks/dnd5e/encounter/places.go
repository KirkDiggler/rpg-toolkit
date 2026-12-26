// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// An authored place is a stretch of floor an author wrote into the site
// (smoke in the chapel, a burning pit) that holds a status while it is open.
// It is the same runtime place a cast opens ([SightArea]): one footprint
// shape, a set of cells, told and veiled the same way.
//
// THE ENCOUNTER NEVER GIVES THE STATUS (C1). It knows a place's cells, its
// name and the id of the status it holds, which it carries without reading.
// A place that opens at launch is standing from the first moment; a place a
// row or a state opens or closes is returned to the host as a [PlaceChange]
// ([SpeakOutput.Places], [InteractOutput.Places], [Encounter.TakeDuePlaces]),
// and the host gives or ends the status with the rules and then opens or
// closes the place here ([Encounter.OpenPlace], [Encounter.ClosePlace]).

// PlaceOpens says when an authored place first stands.
type PlaceOpens string

const (
	// PlaceOpensAtLaunch is a place standing from the start of the run.
	PlaceOpensAtLaunch PlaceOpens = "launch"
	// PlaceOpensWhenNamed is a place that stands only when a row or a
	// state's outcome opens it by its id.
	PlaceOpensWhenNamed PlaceOpens = "named"
)

// PlaceInput is one authored place of a field ([FieldInput.Places]).
type PlaceInput struct {
	// ID is the place's id in its site, unique among its places. The open
	// place's runtime area ([SightArea]) carries the same id, as its id and
	// its source.
	ID string
	// Name is the place's told label ("Burning pit"): the words an occupant
	// is told on entering and leaving it.
	Name string
	// Cells are the place's cells in the AUTHORED offset frame, as
	// [FieldExit.At] is. Every one is floor of this field.
	Cells []spatial.Position
	// Holds is the id of the status the place holds while it stands, as the
	// site writes it. The encounter carries it without reading it; whether
	// the game has that status is the host's question.
	Holds string
	// Ref is the status's ref as the rules name it (`module:type:id`), which
	// the host resolves from Holds before Setup: the open place is told
	// under it, as a cast's area is told under its spell. REQUIRED at
	// Setup; a compiled site leaves it empty for the host to fill.
	Ref string
	// Opens is when the place first stands.
	Opens PlaceOpens
	// UntilRounds is how many rounds the place stands once open, counted by
	// the host; zero for no count of its own.
	UntilRounds int
	// With is what the place's giving fills its status's holes with, by
	// name without the "$" ([StatusGrant.With]): written on the area, since
	// the status's own words are the world's. Carried unread; the host hands
	// it to the rules when it gives the place its status. Nil fills nothing.
	With map[string]any
}

// PlaceData is the persistent representation of a [PlaceInput], with its
// cells in the AUTHORED offset frame.
type PlaceData struct {
	ID          string         `json:"id"`
	Name        string         `json:"name,omitempty"`
	Cells       []PositionData `json:"cells"`
	Holds       string         `json:"holds"`
	Ref         string         `json:"ref"`
	Opens       PlaceOpens     `json:"opens"`
	UntilRounds int            `json:"until_rounds,omitempty"`
	With        map[string]any `json:"with,omitempty"`
}

// PlaceChange is a place a row or a state opens or closes: returned to the
// host, which gives or ends the place's status and then opens or closes the
// place ([Encounter.OpenPlace], [Encounter.ClosePlace]).
type PlaceChange struct {
	// Place is the place's id.
	Place string
	// Open is true for an opening, false for a closing.
	Open bool
}

// DuePlace is a place a creature's machine state opened or closed, held due
// for the host as a [DueStatus] is.
type DuePlace struct {
	By     MemberID    // the creature whose machine entered the state
	State  string      // the state it entered
	Change PlaceChange // the place, and whether it opens or closes
}

// ErrNoPlace is the refusal of a place the field does not have, or of a
// place written wrongly.
var ErrNoPlace = errors.New("no such place")

// compilePlaces checks and keeps the field's authored places: each with an
// id no other has, a non-empty holds, an opens word, a count that is not
// negative, and at least one cell, every cell a representable integral cell
// that is floor. The absolute cells are kept beside the authored list.
func (f *field) compilePlaces(places []PlaceInput) error {
	f.places = make([]PlaceInput, 0, len(places))
	f.placeCells = make(map[string][]spatial.Position, len(places))
	for i, p := range places {
		switch {
		case p.ID == "":
			return fmt.Errorf("places[%d] has no id: %w", i, ErrNoPlace)
		case f.placeCells[p.ID] != nil:
			return fmt.Errorf("duplicate place %q: %w", p.ID, ErrNoPlace)
		case p.Holds == "":
			return fmt.Errorf("place %q holds no status: %w", p.ID, ErrNoPlace)
		case p.Ref == "":
			return fmt.Errorf("place %q has no ref for the status it holds; the host fills it from %q: %w", p.ID, p.Holds, ErrNoPlace)
		case p.Opens != PlaceOpensAtLaunch && p.Opens != PlaceOpensWhenNamed:
			return fmt.Errorf("place %q opens %q: it opens at %q or when %q: %w", p.ID, p.Opens, PlaceOpensAtLaunch, PlaceOpensWhenNamed, ErrNoPlace)
		case p.UntilRounds < 0:
			return fmt.Errorf("place %q lasts %d rounds: %w", p.ID, p.UntilRounds, ErrNoPlace)
		case len(p.Cells) == 0:
			return fmt.Errorf("place %q has no cells: %w", p.ID, ErrNoPlace)
		}
		if why := StatusWithRefusal(p.With); why != "" {
			return fmt.Errorf("place %q: %s: %w", p.ID, why, ErrNoPlace)
		}
		if _, err := core.ParseString(p.Ref); err != nil {
			return fmt.Errorf("place %q ref %q: %v: %w", p.ID, p.Ref, err, ErrNoPlace)
		}
		cells := make([]spatial.Position, 0, len(p.Cells))
		for _, at := range p.Cells {
			if !isAuthoredCell(at) {
				return fmt.Errorf("place %q cell (%g,%g) is not a representable integral cell: %w", p.ID, at.X, at.Y, ErrNoPlace)
			}
			cell := f.cellAt(at)
			if !f.isFloor(cell) {
				return fmt.Errorf("place %q cell [%g,%g] is not floor: %w", p.ID, at.X, at.Y, ErrNoPlace)
			}
			cells = append(cells, cell)
		}
		kept := p
		kept.Cells = slices.Clone(p.Cells)
		kept.With = cloneWith(p.With)
		f.places = append(f.places, kept)
		f.placeCells[p.ID] = canonicalCells(cells)
	}
	return nil
}

// place is the authored place with this id.
func (f *field) place(id string) (PlaceInput, bool) {
	for _, p := range f.places {
		if p.ID == id {
			return p, true
		}
	}
	return PlaceInput{}, false
}

// placeArea is the runtime area an open place stands as: its id and source
// the place's id, told by its name under the status it holds.
func (f *field) placeArea(p PlaceInput) SightArea {
	return SightArea{ID: p.ID, SourceKind: AreaSourcePlace, SourceID: p.ID, Name: p.Name, Ref: p.Ref, Told: p.Name, Cells: slices.Clone(f.placeCells[p.ID])}
}

// launchAreas is the runtime areas of the places that stand from the start,
// keyed by id; nil when none does.
func (f *field) launchAreas() map[string]SightArea {
	var out map[string]SightArea
	for _, p := range f.places {
		if p.Opens != PlaceOpensAtLaunch {
			continue
		}
		if out == nil {
			out = map[string]SightArea{}
		}
		out[p.ID] = f.placeArea(p)
	}
	return out
}

// placesData is the field's places as they are saved; nil when none.
func placesData(places []PlaceInput) []PlaceData {
	if len(places) == 0 {
		return nil
	}
	out := make([]PlaceData, len(places))
	for i, p := range places {
		cells := make([]PositionData, len(p.Cells))
		for j, c := range p.Cells {
			cells[j] = PositionData{X: c.X, Y: c.Y}
		}
		out[i] = PlaceData{ID: p.ID, Name: p.Name, Cells: cells, Holds: p.Holds, Ref: p.Ref, Opens: p.Opens, UntilRounds: p.UntilRounds, With: cloneWith(p.With)}
	}
	return out
}

// placesFromData is saved places read back as inputs; nil when none.
func placesFromData(data []PlaceData) []PlaceInput {
	if len(data) == 0 {
		return nil
	}
	out := make([]PlaceInput, len(data))
	for i, d := range data {
		cells := make([]spatial.Position, len(d.Cells))
		for j, c := range d.Cells {
			cells[j] = spatial.Position{X: c.X, Y: c.Y}
		}
		out[i] = PlaceInput{ID: d.ID, Name: d.Name, Cells: cells, Holds: d.Holds, Ref: d.Ref, Opens: d.Opens, UntilRounds: d.UntilRounds, With: cloneWith(d.With)}
	}
	return out
}

// Place is the authored place with this id, and whether the field has it: the
// host reads what it holds and how long it lasts when it opens it.
func (e *Encounter) Place(id string) (PlaceInput, bool) {
	p, ok := e.field.place(id)
	if !ok {
		return PlaceInput{}, false
	}
	p.Cells = slices.Clone(p.Cells)
	p.With = cloneWith(p.With)
	return p, true
}

// PlaceStands is whether the authored place with this id stands now.
func (e *Encounter) PlaceStands(id string) bool {
	if _, ok := e.field.place(id); !ok {
		return false
	}
	a, open := e.sightAreas[id]
	return open && a.SourceKind == AreaSourcePlace
}

// OpenPlaceInput names the authored place to open.
type OpenPlaceInput struct {
	// Place is the place's id.
	Place string
}

// OpenPlace stands the authored place up and tells its story at once, as
// [Encounter.AddSightArea] does: every member it holds is told it entered,
// by the place's name. The host calls it after it gave the place's status.
// opened is false when the place already stands, which is an answer rather
// than an error: nothing changes and nothing is told, as [Encounter.ClosePlace]
// answers a place that does not stand.
//
// Errors: [ErrNilInput]; [ErrNoPlace] for a place the field does not have;
// whatever [Encounter.AddSightArea] refuses, a member's area already open
// under the place's id among them.
func (e *Encounter) OpenPlace(in *OpenPlaceInput) (opened bool, err error) {
	if in == nil {
		return false, fmt.Errorf("open place: %w", ErrNilInput)
	}
	p, ok := e.field.place(in.Place)
	if !ok {
		return false, fmt.Errorf("open place %q: %w", in.Place, ErrNoPlace)
	}
	if e.PlaceStands(p.ID) {
		return false, nil
	}
	a := e.field.placeArea(p)
	if err := e.AddSightArea(&SightAreaInput{ID: a.ID, SourceKind: AreaSourcePlace, SourceID: a.SourceID, Name: a.Name, Ref: a.Ref, Told: a.Told, Cells: a.Cells}); err != nil {
		return false, err
	}
	return true, nil
}

// ClosePlaceInput names the authored place to close and why.
type ClosePlaceInput struct {
	// Place is the place's id.
	Place string
	// Reason is the word every member it held is told it ended for, as
	// [RemoveSightAreaInput.Reason].
	Reason string
}

// ClosePlace takes the authored place down and tells its story at once, as
// [Encounter.RemoveSightArea] does. closed is false when the place did not
// stand, which is an answer rather than an error.
//
// Errors: [ErrNilInput]; [ErrNoPlace] for a place the field does not have;
// whatever [Encounter.RemoveSightArea] refuses.
func (e *Encounter) ClosePlace(in *ClosePlaceInput) (closed bool, err error) {
	if in == nil {
		return false, fmt.Errorf("close place: %w", ErrNilInput)
	}
	if _, ok := e.field.place(in.Place); !ok {
		return false, fmt.Errorf("close place %q: %w", in.Place, ErrNoPlace)
	}
	return e.RemoveSightArea(&RemoveSightAreaInput{SourceKind: AreaSourcePlace, SourceID: in.Place, Reason: in.Reason})
}

// TakeDuePlaces hands the host every place a machine's state opened or
// closed since the last take, in the order they came due, and forgets them.
// As with [Encounter.TakeDueStatuses], what is due lives on the live
// encounter only and is not saved: a host takes it before it saves.
func (e *Encounter) TakeDuePlaces() []DuePlace {
	due := e.duePlaces
	e.duePlaces = nil
	return due
}

// HasDuePlaces is whether a machine's state opened or closed a place the host
// has not taken yet ([Encounter.TakeDuePlaces]).
func (e *Encounter) HasDuePlaces() bool { return len(e.duePlaces) > 0 }

// placeChangeOf is the change a consequence makes to a place, if it makes one.
func placeChangeOf(c Consequence) (PlaceChange, bool) {
	switch {
	case c.OpenPlace != "":
		return PlaceChange{Place: c.OpenPlace, Open: true}, true
	case c.ClosePlace != "":
		return PlaceChange{Place: c.ClosePlace}, true
	}
	return PlaceChange{}, false
}

// checkPlaceNamed refuses a consequence that opens or closes a place the
// field does not have.
func (f *field) checkPlaceNamed(what string, c Consequence) error {
	change, ok := placeChangeOf(c)
	if !ok {
		return nil
	}
	if _, ok := f.place(change.Place); !ok {
		return fmt.Errorf("%s names place %q, which is not a place of this site: %w", what, change.Place, ErrNoPlace)
	}
	return nil
}
