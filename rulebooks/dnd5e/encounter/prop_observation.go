// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// PropSighting is one observer's latest prop testimony, not live placement.
// Exactly one shape is present. ObservedEmpty disproves its spatial placement
// without revealing a destination or carrier. CurrentVia is empty for memory.
type PropSighting struct {
	Prop          *AtlasProp
	Placed        *AtlasPlacedProp
	ObservedEmpty bool
	// Presentation is captured with the observation, never refreshed from a
	// newer live pose while returning memory. Absent on observed-empty.
	Presentation *PropPresentation
	CurrentVia   []perception.Channel
	At           uint64
}

// DoorSighting is an observer's latest door state, including remembered locks.
// Its state is never refreshed by a read of the live door.
type DoorSighting struct {
	Door       Door
	CurrentVia []perception.Channel
	At         uint64
}

type propObservation struct {
	Prop          *AtlasProp            `json:"prop,omitempty"`
	Placed        *AtlasPlacedProp      `json:"placed,omitempty"`
	ObservedEmpty bool                  `json:"observed_empty,omitempty"`
	Presentation  *PropPresentationData `json:"presentation,omitempty"`
}

func (p propObservation) id() PropID {
	if p.Prop != nil {
		return p.Prop.ID
	}
	if p.Placed != nil {
		return p.Placed.ID
	}
	return ""
}

func (p propObservation) cells() []spatial.Position {
	if p.ObservedEmpty {
		return nil
	}
	if p.Prop != nil {
		return []spatial.Position{p.Prop.At}
	}
	if p.Placed != nil {
		return p.Placed.Cells
	}
	return nil
}

func decodePropObservation(payload []byte) (propObservation, error) {
	var out propObservation
	if err := json.Unmarshal(payload, &out); err != nil {
		return out, fmt.Errorf("prop testimony: %w", ErrInvalidData)
	}
	if (out.Prop == nil) == (out.Placed == nil) || out.id() == "" {
		return out, fmt.Errorf("prop testimony needs one identified shape: %w", ErrInvalidData)
	}
	if !out.ObservedEmpty && len(out.cells()) == 0 {
		return out, fmt.Errorf("prop testimony has no placement: %w", ErrInvalidData)
	}
	if out.Presentation != nil {
		if out.ObservedEmpty || out.Presentation.ID != out.id() {
			return out, fmt.Errorf("prop testimony has conflicting presentation: %w", ErrInvalidData)
		}
		if _, err := propPresentationFromData(*out.Presentation); err != nil {
			return out, fmt.Errorf("prop testimony has invalid presentation: %w", ErrInvalidData)
		}
	}
	return out, nil
}

// PropSightings returns only the caller's stored observations of holdable
// props and lootable placements, sorted by ID. A room reveal does not create
// a prop sighting. ErrNotMember rejects strangers.
func (e *Encounter) PropSightings(in *ViewInput) ([]PropSighting, error) {
	held, err := e.observerHoldings(in)
	if err != nil {
		return nil, err
	}
	out := make([]PropSighting, 0)
	for _, h := range held {
		if _, ok := subjectID(h.Subject, propSubjectKind); !ok || h.Channel != perception.Sight {
			continue
		}
		p, err := decodePropObservation(h.Payload)
		if err != nil {
			return nil, err
		}
		var presentation *PropPresentation
		if p.Presentation != nil {
			value, err := propPresentationFromData(*p.Presentation)
			if err != nil {
				return nil, fmt.Errorf("prop testimony: %w: %w", ErrInvalidData, err)
			}
			presentation = &value
		}
		out = append(out, PropSighting{Prop: p.Prop, Placed: p.Placed, ObservedEmpty: p.ObservedEmpty, Presentation: presentation, CurrentVia: h.CurrentVia, At: h.Observed})
	}
	return out, nil
}

// DoorSightings returns stored door observations with the same currency as
// creatures. Merely knowing a doorway does not disclose its state.
func (e *Encounter) DoorSightings(in *ViewInput) ([]DoorSighting, error) {
	held, err := e.observerHoldings(in)
	if err != nil {
		return nil, err
	}
	out := make([]DoorSighting, 0)
	for _, h := range held {
		if _, ok := subjectID(h.Subject, doorSubjectKind); !ok || h.Channel != perception.Sight {
			continue
		}
		var data DoorData
		if err := json.Unmarshal(h.Payload, &data); err != nil {
			return nil, fmt.Errorf("door testimony: %w", ErrInvalidData)
		}
		state, err := doorStateFromData(data.ID, data.State, data.Lock)
		if err != nil {
			return nil, err
		}
		door := Door{ID: data.ID, State: state}
		for _, edge := range data.Edges {
			door.Edges = append(door.Edges, DoorEdge{From: spatial.Position{X: edge.From.X, Y: edge.From.Y}, To: spatial.Position{X: edge.To.X, Y: edge.To.Y}})
		}
		if data.Placement != nil {
			p := placementFromData(*data.Placement)
			door.Placement = &p
		}
		out = append(out, DoorSighting{Door: door, CurrentVia: h.CurrentVia, At: h.Observed})
	}
	return out, nil
}

func (e *Encounter) observerHoldings(in *ViewInput) ([]perception.Holding, error) {
	if in == nil {
		return nil, fmt.Errorf("observations: %w", ErrNilInput)
	}
	if _, ok := e.members[in.Member]; !ok {
		return nil, fmt.Errorf("observations: %w", ErrNotMember)
	}
	return e.intelLog.Held(sightMember(in.Member))
}

type observationSupport struct {
	cells []spatial.Position
	prop  PropID
	door  DoorID
}

type observationReach struct {
	sightReach
	supports map[core.EntityID]observationSupport
	hidden   map[MemberID]hiddenView
}

func (r observationReach) Reaches(channel perception.Channel, observer, subject core.EntityID) bool {
	member, ok := subjectID(observer, memberSubjectKind)
	if !ok {
		return false
	}
	if other, ok := subjectID(subject, memberSubjectKind); ok {
		return r.sightReach.Reaches(channel, member, other)
	}
	support, ok := r.supports[subject]
	if !ok {
		return false
	}
	hidden := r.hidden[member]
	if hidden.props[support.prop] || hidden.doors[support.door] {
		return false
	}
	for _, cell := range support.cells {
		if hidden.cells[cell] {
			continue
		}
		// A DOOR IS SEEN WHEN ITS LEAF'S FACE IS: a shut footprint door
		// covering its own hex is sighted the way the cell under it is
		// learned ([sightReach.seesCell]), so the door a member's map
		// presents is the door they have a sighting of.
		if r.reachesCell(member, cell) || (support.door != "" && r.seesCell(member, cell, hidden)) {
			return true
		}
	}
	return false
}

// appendMutablePresences extends the same complete sight pass used by creatures.
// Footprints retain their canonical shape and support; no anchor cell is invented.
func (e *Encounter) appendMutablePresences(presences []perception.Presence, geometry sightReach) ([]perception.Presence, observationReach, error) {
	reach := observationReach{sightReach: geometry, supports: make(map[core.EntityID]observationSupport), hidden: make(map[MemberID]hiddenView)}
	for observer := range geometry.positions {
		reach.hidden[observer] = e.hiddenFrom(observer)
	}
	atlas, err := e.Atlas()
	if err != nil {
		return nil, reach, err
	}
	presentations := make(map[PropID]*PropPresentationData, len(atlas.PropPresentations))
	for _, p := range atlas.PropPresentations {
		data := propPresentationData(p)
		presentations[p.ID] = &data
	}
	for _, prop := range atlas.Props {
		if !prop.Holdable {
			continue
		}
		payload, err := json.Marshal(propObservation{Prop: &prop, Presentation: presentations[prop.ID]})
		if err != nil {
			return nil, reach, err
		}
		id := sightProp(prop.ID)
		presences = append(presences, perception.Presence{ID: id, Payload: payload})
		reach.supports[id] = observationSupport{cells: []spatial.Position{prop.At}, prop: prop.ID}
	}
	for _, prop := range atlas.Placed {
		if !prop.Holdable && !prop.Lootable {
			continue
		}
		payload, err := json.Marshal(propObservation{Placed: &prop, Presentation: presentations[prop.ID]})
		if err != nil {
			return nil, reach, err
		}
		id := sightProp(prop.ID)
		presences = append(presences, perception.Presence{ID: id, Payload: payload})
		reach.supports[id] = observationSupport{cells: prop.Cells, prop: prop.ID}
	}
	for _, door := range e.doors {
		payload, err := json.Marshal(doorDataFrom(door))
		if err != nil {
			return nil, reach, err
		}
		support := observationSupport{door: door.id}
		for _, edge := range door.edges {
			support.cells = append(support.cells, edge.From, edge.To)
		}
		if door.placement != nil {
			cells, supportErr := e.field.footprintObservationCells(*door.placement)
			if supportErr != nil {
				return nil, reach, fmt.Errorf("door %q observation support: %w", door.id, supportErr)
			}
			support.cells = cells
		}
		id := sightDoor(door.id)
		reach.supports[id] = support
		presences = append(presences, perception.Presence{ID: id, Payload: payload})
	}
	return presences, reach, nil
}

// mutableWitnesses captures the original audience of a factual change. Merely
// remembering an object is not permission to learn its unseen current state.
func (e *Encounter) mutableWitnesses(subject core.EntityID, actor MemberID) ([]MemberID, error) {
	return e.subjectSeers(subject, actor, true)
}

// subjectWitnesses is the actor plus every member who can see the subject
// right now, WHETHER OR NOT THEY SEE THE ACTOR — what a door teaches when it
// opens (rpg-project#569 R12: "the actor and the members who can see the
// door"). A guard who watches the cell door swing learns it is open even when
// the rogue picking it is hidden from him. The beat keeps
// [Encounter.mutableWitnesses]'s narrower audience, because a beat names its
// actor and must not identify one its reader cannot see; a fact names nobody.
func (e *Encounter) subjectWitnesses(subject core.EntityID, actor MemberID) ([]MemberID, error) {
	return e.subjectSeers(subject, actor, false)
}

// subjectSeers is the one sight pass both witness sets share: the actor, and
// every member whose sight reaches the subject — and, when mustSeeActor, who
// can also see the actor.
func (e *Encounter) subjectSeers(subject core.EntityID, actor MemberID, mustSeeActor bool) ([]MemberID, error) {
	ranges, err := e.sightNow()
	if err != nil {
		return nil, err
	}
	positions := make(map[MemberID]spatial.Position)
	for _, member := range e.rosterIDs() {
		if cell, placed := e.canvas.GetEntityPosition(string(member)); placed {
			positions[member] = cell
		}
	}
	veils, err := e.veilsOf(ranges, e.sightAreas)
	if err != nil {
		return nil, err
	}
	geometry := e.newSightReach(positions, ranges, veils)
	_, reach, err := e.appendMutablePresences(nil, geometry)
	if err != nil {
		return nil, err
	}
	out := make([]MemberID, 0)
	for _, member := range e.rosterIDs() {
		if member == actor {
			out = append(out, member)
			continue
		}
		if !reach.Reaches(perception.Sight, sightMember(member), subject) {
			continue
		}
		// A beat naming a carrier must not identify an unseen actor.
		if mustSeeActor && actor != "" && !geometry.Reaches(perception.Sight, member, actor) {
			continue
		}
		out = append(out, member)
	}
	return out, nil
}

// correctEmptyProps runs after the complete pass has retired current sight.
// Omission alone does nothing: every cell supporting the remembered placement
// must be positively visible before we can disprove that placement.
//
// AND THE SAME FOR A MEMBER (rpg-project#961, [Encounter.correctEmptyMember]):
// a ghost — a held, non-current sighting of a member at a position — whose
// cell the observer now positively sees is held as unknown. One walk over the
// observer's holdings serves both, and an observer holding no non-current
// sighting pays only that walk.
func (e *Encounter) correctEmptyProps(observer MemberID, reach observationReach, at uint64) (bool, error) {
	held, err := e.intelLog.Held(sightMember(observer))
	if err != nil {
		return false, err
	}
	changed := false
	for _, h := range held {
		if h.CurrentOn(perception.Sight) || h.Channel != perception.Sight {
			continue
		}
		if _, member := subjectID(h.Subject, memberSubjectKind); member {
			corrected, err := e.correctEmptyMember(observer, h, reach, at)
			if err != nil {
				return false, err
			}
			changed = changed || corrected
			continue
		}
		if _, prop := subjectID(h.Subject, propSubjectKind); !prop {
			continue
		}
		p, err := decodePropObservation(h.Payload)
		if err != nil {
			return false, err
		}
		if p.ObservedEmpty {
			continue
		}
		complete := len(p.cells()) > 0 && !reach.hidden[observer].props[p.id()]
		for _, cell := range p.cells() {
			if reach.hidden[observer].cells[cell] || !reach.reachesCell(observer, cell) {
				complete = false
				break
			}
		}
		if !complete {
			continue
		}
		p.ObservedEmpty = true
		p.Presentation = nil
		if p.Prop != nil {
			p.Prop.At = spatial.Position{}
		}
		if p.Placed != nil {
			p.Placed.Placement = spatial.FootprintPlacement{}
			p.Placed.Cells = nil
		}
		payload, err := json.Marshal(p)
		if err != nil {
			return false, err
		}
		_, err = e.intelLog.Report(perception.ReportInput{Observer: sightMember(observer), Channel: perception.Sight, At: at, Reports: []perception.Presence{{ID: h.Subject, Payload: payload}}})
		if err != nil {
			return false, err
		}
		changed = true
	}
	return changed, nil
}

// correctEmptyMember is IF YOU CAN SEE THE SPACE AND NOBODY IS THERE, YOU DO
// NOT SEE A GHOST THERE (rpg-project#961; the monster-intel design's §5: "if
// the monster then looks at the place it last saw you, the ghost is corrected
// rather than left standing"). A held, non-current sighting of a member at a
// position whose cell the PLAYER observer positively sees now (in their own
// sight, in no secret they have not found: the prop rule's judgement) is
// landed again as UNKNOWN: the subject is known of and placed nowhere.
//
// IT READS ONLY THE OBSERVER'S OWN LOOK AT THE CELL — never where the subject
// is, never the stealth judgement. A sneaker standing unseen on their own
// ghost's cell is corrected exactly as one who left: the watcher saw the
// cell, and nobody there.
//
// WHAT A PLAYER NOW SEES: someone who walks out of their sight simply stops
// being shown — the cell they left is in view and empty. A ghost remains only
// on a place the player has since lost sight of: they walked away, a door
// shut, the cell is in a secret they have not found. THE RULE IS A PLAYER'S:
// a creature's memory is the one its search reads, and is left alone; a
// relocation is the exception everyone shares ([Encounter.Relocate]: a
// witness of the leaving holds the mover unknown at once).
func (e *Encounter) correctEmptyMember(observer MemberID, h perception.Holding, reach observationReach, at uint64) (bool, error) {
	if m := e.members[observer]; m == nil || m.Kind != KindPlayer {
		return false, nil
	}
	// AN UNKNOWN IS LEFT AS IT IS, read without decoding: a player holding
	// many of them pays a byte compare each, every pass.
	if bytes.Equal(h.Payload, unknownSightPayload) {
		return false, nil
	}
	testimony, ok := DecodeSightTestimony(h.Payload)
	if !ok {
		return false, fmt.Errorf("sighting of %q: %w", h.Subject, ErrInvalidData)
	}
	if testimony.State == LocationUnknown {
		return false, nil
	}
	cell := testimony.Position
	if reach.hidden[observer].cells[cell] || !reach.reachesCell(observer, cell) {
		return false, nil
	}
	if _, err := e.intelLog.Report(perception.ReportInput{
		Observer: sightMember(observer), Channel: perception.Sight, At: at,
		Reports: []perception.Presence{{ID: h.Subject, Payload: unknownSightPayload}},
	}); err != nil {
		return false, fmt.Errorf("sighting of %q: %w", h.Subject, err)
	}
	return true, nil
}

// unknownSightPayload is the one stored form of a sighting held as unknown
// ([EncodeSightTestimony] of [LocationUnknown]): written by the ghost
// correction, and compared against before decoding.
var unknownSightPayload = func() []byte {
	p, err := EncodeSightTestimony(SightTestimony{State: LocationUnknown})
	if err != nil {
		panic(err)
	}
	return p
}()
