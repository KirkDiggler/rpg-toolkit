// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// door.go is A DOOR IS STATE ON THE WALL (rpg-toolkit#1123, world-model S4).
//
// Since #1106 a wall is a boundary edge and a doorway is the ABSENCE of one.
// That is why Kirk's wide open gate — "a large gate that is open and could be 4
// hexes or so where 2 regions touch" — already worked at any width, with no
// doorway concept at all: a step is a step, and what stops one is a wall. What
// did not exist is a doorway that can be SHUT.
//
// So a door is not a new kind of geometry. It is a NAME AND A STATE over edges
// that were already expressible, and its state decides what those edges do.
// Everything mechanical falls out of tools/spatial unchanged: a
// movement-blocking boundary already stops spatial's own MoveEntity on the
// canonical ray, a sight-blocking one is already a hard block on that same ray,
// and registering an edge that already exists already replaces its flags. This
// file adds the noun and the verbs; it adds no geometry.
//
// # One boundary primitive, which is rpg-toolkit#880's framing
//
// #880 asked that movement, pathfinding and line of sight all consult the SAME
// dungeon-owned boundary, that edges be undirected and normalized, that both
// endpoints be in the floor footprint, and that an inner edge never be encoded
// as a blocked CELL. All four hold, and three of them hold because nothing was
// built for them: a door's edges are [spatial.Boundary] registrations on the
// one canvas, so movement and sight already read the same thing and there is no
// cell to block. The two this file enforces are normalization
// (normalizeDoorEdge, so a crossing named backwards is the same crossing) and
// floor (validateDoorInputs — a door hanging in the void is a wall drawn across
// nothing, which is only askable at all because rpg-toolkit#1116 made the
// canvas say what void is).
//
// # One state, N edges — which is the whole point
//
// Kirk's ruling, 2026-08-19: A DOOR IS A SET OF EDGES SHARING ONE STATE. The
// old stack models a door per connection, one per adjacent cell pair, and its
// authored-door identity is DERIVED from that pair — AuthoredDoorID(dungeonKey,
// from, to) in encounter/authored_edges.go, with validation refusing any door
// edge that carries a different id. So a four-hex gate over there is four
// independent doors, and nothing in the model stops two of them disagreeing.
//
// Here the state is the DOOR's. An edge is two cells and nothing else — see
// [DoorEdge], which has no blocking flags of its own precisely so that there is
// nothing for two edges of one gate to disagree ABOUT. That makes "a gate opens
// as one thing" structural rather than something the verbs have to remember to
// do, and it is pinned that way (TestNoEdgeCarriesAStateOfItsOwn).
//
// # And a door that stands in no crossing at all (rpg-project#485)
//
// The paragraphs above say a door is a name and a state over geometry that
// was already expressible. Edges were the only such geometry when they were
// written; a PLACED FOOTPRINT (placed_props.go) is the second, and the
// single-room dialect's doors stand as one because that dialect has no walls
// to put a door in. Nothing above changes: the state machine, the three
// verbs, the lock, the beats and the refusal sentences are the ones this file
// already had, and what a door BLOCKS is still its state's answer and only
// its state's answer. What a footprint door adds is where that answer is
// asked — the placed-footprint queries, per read, instead of a boundary
// registration. [DoorInput] takes one geometry or the other, never both.

// DoorID names one door.
//
// An alias rather than a defined type, following [MemberID] and [RegionID]: it
// exists to say which of two strings a signature means, not to make callers
// convert.
type DoorID = string

// DoorStateKind names what state a door is in, in the form the story and the
// blob carry it. See [DoorState].
type DoorStateKind string

const (
	// DoorOpen blocks neither movement nor sight: the gap that was there
	// before doors existed.
	DoorOpen DoorStateKind = "open"

	// DoorClosed blocks both. A shut door is a wall.
	DoorClosed DoorStateKind = "closed"

	// DoorLocked is closed, and carries what it takes to beat it.
	DoorLocked DoorStateKind = "locked"
)

// CheckApproach is one accepted route through an authored check: an ability
// or skill, maybe a tool, and the DC that route must beat.
//
// A CHECK IS A LIST OF THESE, NOT ONE ABILITY AND ONE DC (ruled on
// rpg-project#350): a locked door is forced with Strength or picked with
// Dexterity and tools; a concealment is spotted with Perception or reasoned
// out with Investigation. Success by any listed approach, and the
// author prices each route separately. Which approach an attempt actually
// used is the caller's business — the resolver on the far side of the seam
// picks it, rolls it, and tells this module only the verdict.
type CheckApproach struct {
	// Ability is the opaque ability or skill identifier this approach rolls
	// (the old stack's canonical values are lowercase refs like "dex"), or
	// empty at this seam — what it means is host/rulebook business.
	//
	// MATCHED BY EQUALITY, NEVER READ AS A RULE. Exactly three places
	// compare it, all as plain string equality: [Encounter.Speak] requires
	// [SpeakInput.Skill] to equal one of the spoken option's approaches,
	// [deedForSkill] maps the word to the deed constant it shares a name with
	// (rpg-project#569 R3), and [forcedBy] reads a beaten lock's `str` route
	// as a door forced, which crashes (R5). Nothing here derives a modifier,
	// a proficiency or a difficulty from it.
	Ability string

	// Tool is the opaque tool proficiency ref that applies (a toolkit item
	// ref like "dnd5e:item:thieves-tools"), or empty. Never inspected here.
	Tool string

	// DC is this route's authored difficulty, reported to whoever does the
	// deciding. Must be at least 1 — a check with nothing to beat is not a
	// check, and zero is what an undeclared one would look like. That check
	// is a well-formedness rule about the DATA, not a judgement about a
	// roll. A KEY WAY (below) has none.
	DC int

	// Key is, when set, the id of a custom item: THIS WAY THROUGH IS A KEY
	// (rpg-project#1476), not a check. Whoever carries the item opens the
	// door with no roll. A key way names no ability, no tool and no DC. What a
	// character carries is on the sheet, which this module never sees (C1): the
	// host reads it and TELLS [Encounter.Unlock] the door was opened by this
	// way, as it tells it a roll's verdict. Only a door's lock may list one.
	Key string `json:"Key,omitzero"`

	// Needs is, when set, the id of a holdable prop the one rolling must HOLD
	// to try this way at all (rpg-project#1812): a lock picked needs the picks.
	// It is a ROLLED way still: it names an ability and a dc. A key way names
	// none. Who holds what is the scene's own holding ([Encounter.heldPropsOf]),
	// so no sheet is read. Nothing is used up. Only a door's lock may list one.
	Needs string `json:"Needs,omitzero"`
}

// Lock is what it takes to beat a locked door: facts this module carries
// from authoring to the caller, and never acts on.
//
// THE DCs ARE CARRIED, NOT INTERPRETED, AND NOT COMPARED. This module cannot
// import the rulebook (law C1), so it does not know what a difficulty class
// IS — and it deliberately does not find out by measuring anything against
// one. [Encounter.Unlock] is TOLD whether the lock was beaten; deciding that
// is 5e's job, and "a total that meets the DC succeeds" is a 5e rule that
// briefly lived here and was taken out (Kirk: "I agree on rules leaking in we
// need to be diligent"). What the DCs are FOR is content: a client shows
// "DC 12", and the rulebook rolling against one knows the number because this
// reports it. The precedent is the save gate's — it is data; content carries
// it, nothing here executes it.
//
// Until the multi-approach ruling (rpg-project#350) a lock was one flat
// dc/ability/tool; the reshape is in place, free under the pin system
// pre-adoption, and mirrors rpg-api-protos' DoorLock.
type Lock struct {
	// Approaches are the accepted ways through, each with its own DC — AT
	// LEAST ONE. An attempt resolves through exactly one of them, chosen by
	// the caller; this module never learns which.
	Approaches []CheckApproach
}

// Keys is the key ids of the lock's key ways, in the order written: the ids of
// the holdable props the scene answers for ([Encounter.HeldKeyFor]; a key is a
// thing held, rpg-project#1492). A copy; nil when the lock lists none.
func (l Lock) Keys() []string {
	var keys []string
	for _, a := range l.Approaches {
		if a.Key != "" {
			keys = append(keys, a.Key)
		}
	}

	return keys
}

// Checks is the lock's ways that are checks, in the order written: what a host
// rolls against, so it never hands a key way to the rules. A copy; nil when
// the lock lists none.
func (l Lock) Checks() []CheckApproach {
	var checks []CheckApproach
	for _, a := range l.Approaches {
		if a.Key == "" {
			checks = append(checks, a)
		}
	}

	return checks
}

// DoorState is what state a door is in: a closed set, sealed the way
// [DissolveCause] and [Void] are and for the same reason.
//
// Three cases, and the third carries data, which is why this is an interface
// rather than a string. Open blocks nothing. Closed blocks movement and sight.
// Locked is closed AND carries the [Lock] that has to be beaten — not a fourth
// blocking behaviour but a second fact about a closed door, which is exactly
// the distinction a bare enum would have flattened.
//
// The unexported method seals the set: a fourth state cannot be declared
// outside this package, so adding one means editing this file, and editing this
// file means having the caller that forces it in hand.
//
// REQUIRED on every authored door, never defaulted (rpg-toolkit#1033's law,
// applied to world data exactly as [Void] applies it): a door with no declared
// state would be this module deciding whether a dungeon's gates start open.
type DoorState interface {
	// Kind names which state this is.
	Kind() DoorStateKind

	// Lock reports the lock this state carries, and whether it carries one.
	// Only [DoorIsLocked] does.
	Lock() (Lock, bool)

	// blocks reports whether this state's edges stop movement and sight.
	//
	// Unexported, which SEALS the set. It is the only question the geometry
	// asks a state, so the sealing method is a real one rather than a marker:
	// a fourth state cannot be added without answering it.
	blocks() bool
}

// DoorIsOpen declares a door standing open: its edges block neither movement
// nor sight, which is exactly the doorway this composition already had.
//
// A function rather than a package-level variable so nothing can reassign what
// it means at runtime — [ByDecision]'s reasoning, and [VoidIsOpaque]'s.
func DoorIsOpen() DoorState { return doorOpen{} }

type doorOpen struct{}

func (doorOpen) Kind() DoorStateKind { return DoorOpen }
func (doorOpen) Lock() (Lock, bool)  { return Lock{}, false }
func (doorOpen) blocks() bool        { return false }

// DoorIsClosed declares a door shut but not locked: a wall until somebody opens
// it, and [Encounter.OpenDoor] is all it takes.
func DoorIsClosed() DoorState { return doorClosed{} }

type doorClosed struct{}

func (doorClosed) Kind() DoorStateKind { return DoorClosed }
func (doorClosed) Lock() (Lock, bool)  { return Lock{}, false }
func (doorClosed) blocks() bool        { return true }

// DoorIsLocked declares a door shut and locked: the reference tomb's DC-12
// connector, which blocks sight into the boss chamber until it is beaten.
//
// Blocks exactly as [DoorIsClosed] does — a lock is not a stronger wall, it is
// a fact about who may open one. [Encounter.OpenDoor] refuses it by name and
// [Encounter.Unlock] is the way through, taking the caller's verdict on whether
// the lock was beaten rather than reaching a verdict of its own.
func DoorIsLocked(lock Lock) DoorState { return doorLocked{lock: lock} }

type doorLocked struct{ lock Lock }

func (doorLocked) Kind() DoorStateKind  { return DoorLocked }
func (d doorLocked) Lock() (Lock, bool) { return d.lock, true }
func (doorLocked) blocks() bool         { return true }

// DoorEdge is one crossing a door stands in: two adjacent DUNGEON-ABSOLUTE
// cells, and nothing else.
//
// NO BLOCKING FLAGS, deliberately, and that absence is load-bearing. What an
// edge does is decided by the door's state, so a flag here would be a second
// truth the verbs would have to move in step with — and it is the exact truth
// two edges of one gate could then disagree about. [spatial.Boundary] carries
// its own flags because a wall IS its flags; a door's edge is a pointer at the
// thing that decides.
//
// ABSOLUTE AXIAL, unlike [FieldInput.Walls], whose endpoints are authored
// offset pairs. A door is the one thing in a field whose identity outlives the
// compile — its STATE persists under its ID and its edges are what a step
// reports crossing ([StepOutput.Doors]) — so it is written in the frame every
// verb speaks. The content compiler converts its edges through [HexCellAt]
// once, which is the caller this shape exists for.
type DoorEdge struct {
	// From is one endpoint cell, dungeon-absolute.
	From spatial.Position

	// To is the other, adjacent to From.
	To spatial.Position
}

// DoorInput authors one door: a name, the GEOMETRY it stands in, and the
// state that geometry is in.
//
// # Two geometries, one state (rpg-project#485, R1)
//
// A door is a name and a state over something the map already had. Which
// something depends on how the room was drawn, and there are exactly two:
//
//   - EDGES, the v2 dialect's. A door is a position on a wall, and the
//     crossings it opens are edges between adjacent floor cells.
//   - A FOOTPRINT, the single-room dialect's. That dialect has no walls —
//     "walls are currently just props that block los and movement", so
//     placing a door IN one no longer means anything — and a door there is
//     a placed rectangle like every other prop, whose blocking follows the
//     door's state instead of a pair of authored flags.
//
// EXACTLY ONE, never both and never neither: a door with two geometries
// would be two things sharing one state, which is the defect [DoorEdge]'s
// missing flags exist to prevent, one level up.
type DoorInput struct {
	// ID is the door's unique identifier.
	ID DoorID

	// Edges are the crossings this door stands in — at least one, and as many
	// as the gate is wide. They share one state, which is the whole design;
	// see this file's own doc comment. Empty for a footprint door.
	Edges []DoorEdge

	// Placement is the door's FOOTPRINT: the canonical rectangle it stands
	// as, in the same plane and the same units [PlacedPropInput.Placement]
	// is measured in, and refused by the same [validatePlacement]. Nil for
	// an edge door.
	//
	// WHAT IT BLOCKS IS THE STATE'S ANSWER, never a flag: closed and locked
	// block movement and sight, open blocks neither. That is the whole
	// difference between this and a placed prop, and it is why the blocking
	// flags are refused on a door item in the authoring dialect — a flag
	// here would be a second truth the state would have to be kept in step
	// with (rpg-toolkit#1846, ruled: state wins).
	Placement *spatial.FootprintPlacement

	// State is what state the door starts in. REQUIRED — see [DoorState].
	State DoorState

	// Opened is the fact this door TEACHES when it becomes open
	// (rpg-project#569 R12) — a door is a source, the way a record's
	// `reveals` is. Empty means it teaches nothing.
	//
	// WHO LEARNS IT is captured at the change: the actor and every member
	// who can see the door, whether or not they see the actor — wider than
	// the door beat's audience, which must not name an actor its reader
	// cannot see. A hearer is not taught —
	// a forced door's crash already lands as a sound, and whatever a listener
	// makes of it is their own row's business. A host open with no actor that
	// nobody sees teaches nobody: a door nobody saw open is a fact nobody
	// has. Only a transition INTO open teaches (Open, or a beaten lock,
	// picked or forced — one event, so there is no `unlocked`); a close
	// teaches nothing, and a reopen teaches nobody twice because knowing is
	// idempotent.
	//
	// No predicate reads door state. The predicate set stays closed; the
	// door writes a fact, and `when: { fact }` is how anything waits on it.
	Opened FactID

	// A DOOR NO LONGER SAYS WHETHER IT IS HIDDEN (rpg-project#490). It
	// carried `Concealed []CheckApproach` until the concealment primitive
	// landed; a door is hidden now by being named in a
	// [ConcealmentInput.Doors], which is the same fact said once for the
	// door, the cells behind it and the bookcase in front of it. What never
	// changed is the law that field stated: concealment is NOT a fourth
	// [DoorState] and never was — a hidden door blocks exactly what its
	// state blocks, and who has found it is knowledge, not geometry.
}

// Door is a door's public read shape: what it is called, where it stands, and
// what state it is in right now.
type Door struct {
	// ID is the door's identifier.
	ID DoorID

	// Edges are the crossings it stands in, dungeon-absolute. Freshly
	// allocated per call — this is a copy-out read, like [Encounter.Atlas].
	// EMPTY for a footprint door, which stands in no crossing at all.
	Edges []DoorEdge

	// Placement is the footprint it stands as, or nil for an edge door —
	// [DoorInput.Placement], read back. Freshly allocated per call, box
	// included, as the edges are.
	Placement *spatial.FootprintPlacement

	// State is its state RIGHT NOW, not the one it was authored in.
	State DoorState
}

// doorRecord is what the composition stores about a door.
//
// The edges are construction truth and never change; the state is the only
// mutable thing, and it is held ONCE for however many edges the door has.
// Whether the door is hidden is not here at all — that is the field's
// concealment table (concealment.go), asked by id.
type doorRecord struct {
	id        DoorID
	edges     []DoorEdge
	placement *spatial.FootprintPlacement
	// reach is the footprint's bounds relative to its origin, measured once
	// here ([footprintBounds], rpg-toolkit#2049). Zero value traces everything.
	reach footprintBounds
	state DoorState
	// opened is [DoorInput.Opened]: construction truth, never changed.
	opened FactID
}

// blocks is what this door's geometry does right now: its state's answer,
// for the edges and the footprint alike.
//
// One question, one place to ask it. [registerDoor] puts this on the edges
// and the placed-footprint queries ask it per read, so an edge door and a
// footprint door cannot come to disagree about what "closed" means.
func (d *doorRecord) blocks() bool { return d.state.blocks() }

// Doors reports every door, in stable ID order, with the state each is in now.
//
// Copy-out: the returned edge slices are freshly allocated per call, so a
// caller cannot move a door by editing what it was handed.
//
// # Why this is not on the Atlas
//
// An [Encounter.Atlas] is a CONSTRUCTION-TIME snapshot and says so in its own
// doc, and a door's state is the one thing here a verb changes mid-scene.
// Putting mutable state inside a snapshot that promises to be construction data
// would make the promise false for every other field on it.
//
// Kirk ruled it, and his reasoning is sharper than that, because it says how
// long the two reads can disagree: "atlas keeps what it had when it loads, the
// door opening changes that and los is given back. next load will have the door
// opened so this is only for the turn where the door was opened."
//
// So this is NOT a permanent duality between two views of the field. The Atlas
// is the field as it was authored and loaded; opening a door changes what the
// map does, and the line of sight that comes back is the live answer. The
// divergence lasts exactly as long as the session that caused it — the state
// persists (see doorDataFrom), so the next load builds an Atlas with the door
// already open and the two agree again. Reading door state here rather than
// there is what keeps that window honest instead of hiding it inside a snapshot
// that would then be lying for one turn.
func (e *Encounter) Doors() []Door {
	out := make([]Door, 0, len(e.doors))
	for _, d := range e.doors {
		out = append(out, Door{
			ID:        d.id,
			Edges:     append([]DoorEdge(nil), d.edges...),
			Placement: copyPlacement(d.placement),
			State:     d.state,
		})
	}

	return out
}

// doorOf finds a door by ID, or reports that there is no such door.
func (e *Encounter) doorOf(id DoorID) (*doorRecord, error) {
	if id == "" {
		return nil, fmt.Errorf("door: %w", ErrNoDoor)
	}
	d, ok := e.doorsByID[id]
	if !ok {
		return nil, fmt.Errorf("door %q: %w", id, ErrNoDoor)
	}

	return d, nil
}

// normalizeDoorEdge orders an edge's endpoints so the same crossing named
// either way round compares equal.
//
// Doors are undirected, exactly as [spatial.Boundary] is ("spatial normalizes
// an undirected pair on registration", compileCanvas's own note), so every
// duplicate and collision check in this file has to see the same crossing as
// the same crossing however it was written down.
func normalizeDoorEdge(e DoorEdge) DoorEdge {
	if e.To.X < e.From.X || (e.To.X == e.From.X && e.To.Y < e.From.Y) {
		return DoorEdge{From: e.To, To: e.From}
	}

	return e
}

// validateDoorInputs rejects door defects before construction (R5), at both
// seams, and carries no verb prefix in its errors for compileField's reason:
// each caller wraps its own.
//
// Every check here is about the door as DATA — a name, some edges, a state.
// What the edges DO is spatial's, and this deliberately does not re-decide it.
//
// The floor check is the one worth naming: a door's endpoints must both be
// cells some region owns. A door hanging in the void is not a door, it is a
// wall drawn across nothing — #880's rule ("both endpoints must be in the floor
// footprint"), carried as ErrDoorEdgeOffFloor beside ErrBadDoor. Non-adjacent
// endpoints carry ErrEdgeNotAdjacent the same way, so a wall and a door that
// make the same mistake answer with the same sentinel.
func validateDoorInputs(f *field, doors []DoorInput) error {
	if len(doors) == 0 {
		return nil
	}

	seenIDs := make(map[DoorID]bool, len(doors))
	seenEdges := make(map[DoorEdge]DoorID)
	walls := f.wallEdges()

	for _, d := range doors {
		if d.ID == "" {
			return fmt.Errorf("door with no id: %w", ErrBadDoor)
		}
		if seenIDs[d.ID] {
			return fmt.Errorf("duplicate door %q: %w", d.ID, ErrBadDoor)
		}
		seenIDs[d.ID] = true

		if d.State == nil {
			return fmt.Errorf("door %q does not say what state it is in (DoorInput.State): %w", d.ID, ErrBadDoor)
		}
		if err := validateDoorGeometry(d); err != nil {
			return err
		}
		if lock, locked := d.State.Lock(); locked {
			if err := validateCheck(d.ID, "is locked and lists no way through", lock.Approaches); err != nil {
				return err
			}
			// A KEY IS A HELD THING (rpg-project#1492): a key way names a holdable
			// prop of this field, or no member could ever meet it.
			for _, key := range lock.Keys() {
				id := PropID(key)
				switch {
				case f.propIndexOf(id) < 0 && f.placedIndexOf(id) < 0:
					return fmt.Errorf("door %q lists the key %q, which names no prop of this field: a key is a prop a member holds: %w",
						d.ID, key, ErrBadDoor)
				case !f.holdable[id]:
					return fmt.Errorf("door %q lists the key %q, which nobody can pick up: a key is a prop a member holds: %w",
						d.ID, key, ErrBadDoor)
				}
			}
			// A NEEDED THING IS A HELD THING TOO (rpg-project#1812): a rolled way's
			// Needs names a holdable prop of this field, or the way is shut for ever.
			for _, way := range lock.Checks() {
				if way.Needs == "" {
					continue
				}
				id := PropID(way.Needs)
				switch {
				case f.propIndexOf(id) < 0 && f.placedIndexOf(id) < 0:
					return fmt.Errorf("door %q needs %q, which names no prop of this field: a thing needed is a prop a member holds: %w",
						d.ID, way.Needs, ErrBadDoor)
				case !f.holdable[id]:
					return fmt.Errorf("door %q needs %q, which nobody can pick up: a thing needed is a prop a member holds: %w",
						d.ID, way.Needs, ErrBadDoor)
				}
			}
		}
		for _, raw := range d.Edges {
			edge := normalizeDoorEdge(raw)

			if !isIntegralHexCell(edge.From) || !isIntegralHexCell(edge.To) {
				return fmt.Errorf("door %q edge (%g,%g)-(%g,%g) is not an integral axial crossing: %w",
					d.ID, raw.From.X, raw.From.Y, raw.To.X, raw.To.Y, ErrBadDoor)
			}
			if edge.From == edge.To {
				return fmt.Errorf("door %q edge (%g,%g) has the same cell at both ends: %w",
					d.ID, raw.From.X, raw.From.Y, ErrBadDoor)
			}
			if adjacencyGrid.Distance(edge.From, edge.To) != 1 {
				return fmt.Errorf("door %q edge (%g,%g)-(%g,%g): %w: %w",
					d.ID, raw.From.X, raw.From.Y, raw.To.X, raw.To.Y, ErrBadDoor, ErrEdgeNotAdjacent)
			}
			// FLOOR, NOT A REGION (rpg-project#360): a door may open onto
			// a strip of scenery, the same way a wall may stand on one. What
			// is refused is a door hanging in the VOID, which is what this
			// check has always been about (#880).
			for _, end := range []spatial.Position{edge.From, edge.To} {
				if !f.isFloor(end) {
					return fmt.Errorf("door %q edge endpoint (%g,%g): %w: %w",
						d.ID, end.X, end.Y, ErrBadDoor, ErrDoorEdgeOffFloor)
				}
			}
			if owner, taken := seenEdges[edge]; taken {
				if owner == d.ID {
					return fmt.Errorf("door %q names the crossing (%g,%g)-(%g,%g) twice: %w",
						d.ID, raw.From.X, raw.From.Y, raw.To.X, raw.To.Y, ErrBadDoor)
				}
				return fmt.Errorf("doors %q and %q both stand in the crossing (%g,%g)-(%g,%g), which could not then have one state: %w",
					owner, d.ID, raw.From.X, raw.From.Y, raw.To.X, raw.To.Y, ErrBadDoor)
			}
			seenEdges[edge] = d.ID

			if walls[edge] {
				return fmt.Errorf("door %q stands in the crossing (%g,%g)-(%g,%g), where a wall is already drawn: %w",
					d.ID, raw.From.X, raw.From.Y, raw.To.X, raw.To.Y, ErrBadDoor)
			}
		}
	}

	return nil
}

// validateDoorGeometry refuses a door that stands in the wrong number of
// geometries, and measures the footprint of one that stands in a rectangle.
//
// EXACTLY ONE (rpg-project#485, R1). A door with neither is a name and a
// state over nothing; a door with both is one state over two shapes, which
// is the disagreement [DoorEdge]'s missing flags exist to prevent. The
// footprint goes through [validatePlacement] — the same refusals a placed
// prop's geometry earns, because it is the same geometry in the same plane.
//
// Footprint doors may be explicitly concealed. Their geometry supplies support
// for reach/discovery, but adds no cells to concealed-floor membership. The
// member projection withholds the selected identity, not its unselected floor.
func validateDoorGeometry(d DoorInput) error {
	switch {
	case len(d.Edges) == 0 && d.Placement == nil:
		return fmt.Errorf("door %q stands in no edges and has no footprint: %w", d.ID, ErrBadDoor)
	case len(d.Edges) > 0 && d.Placement != nil:
		return fmt.Errorf(
			"door %q stands in edges AND as a footprint, and a door has one geometry: %w", d.ID, ErrBadDoor)
	case d.Placement == nil:
		return nil
	}
	if err := validatePlacement(*d.Placement); err != nil {
		return fmt.Errorf("door %q: %w", d.ID, err)
	}

	return nil
}

// copyPlacement deep-copies a footprint placement, box included, with nil
// staying nil — an edge door must read back as one. [compilePlaced]'s rule:
// the box is the one pointer in a placement, and a caller editing theirs
// must not reach a running field.
func copyPlacement(p *spatial.FootprintPlacement) *spatial.FootprintPlacement {
	if p == nil {
		return nil
	}
	box := *p.Footprint.Box
	out := *p
	out.Footprint.Box = &box

	return &out
}

// validateCheck rejects a malformed approach list: empty, or any approach
// with nothing to beat. The empty-list sentence is the caller's, because two
// defects on one door are different things to the author fixing them.
// Abilities are NOT checked at this seam —
// they are opaque host refs a check may legally leave empty here; requiring
// one is the content compiler's rule ([CheckApproach]).
func validateCheck(id DoorID, empty string, approaches []CheckApproach) error {
	if len(approaches) == 0 {
		return fmt.Errorf("door %q %s: %w", id, empty, ErrBadDoor)
	}
	keys := map[string]bool{}
	for _, a := range approaches {
		// A KEY WAY (rpg-project#1476) is a way through with no roll: it names
		// the item and nothing a roll needs, and an item once.
		if a.Key != "" {
			if a.Ability != "" || a.Tool != "" || a.DC != 0 {
				return fmt.Errorf("door %q lists the key %q with an ability, a tool or a DC: a key way names no ability, tool or DC: %w",
					id, a.Key, ErrBadDoor)
			}
			if keys[a.Key] {
				return fmt.Errorf("door %q lists the key %q twice: a key is one way through: %w", id, a.Key, ErrBadDoor)
			}
			if a.Needs != "" {
				return fmt.Errorf("door %q lists the key %q with a thing needed: a key way is the thing held, and needs nothing more: %w",
					id, a.Key, ErrBadDoor)
			}
			keys[a.Key] = true
			continue
		}
		if a.DC < 1 {
			return fmt.Errorf("door %q lists an approach at DC %d, which nothing has to beat: %w", id, a.DC, ErrBadDoor)
		}
	}

	return nil
}

// copyApproaches is a check's deep copy, with nil staying nil — an absent
// check must read back as absent, not as an empty one.
func copyApproaches(approaches []CheckApproach) []CheckApproach {
	if approaches == nil {
		return nil
	}

	return append([]CheckApproach(nil), approaches...)
}

// shutDoorRefusal is what a walker is told by a door that will not let them
// through: the door's name, what it is doing, and — when it is locked — what
// beating it would take.
//
// ONE SENTENCE PAIR FOR BOTH GEOMETRIES (rpg-project#485, R1). An edge door
// is found along the travel ray and a footprint door is found by the
// crossing and standing traces, but what they say is identical, because
// which shape a door stands in is not something the refused walker can act
// on and its STATE is. Three cases, three sentinels (rpg-toolkit#1135): a
// locked door names its stakes as [Encounter.OpenDoor]'s refusal does, a
// merely-shut door is its own answer, and ErrBadPlacement stays what its
// name says — the position itself is not usable.
func shutDoorRefusal(door *doorRecord) error {
	if _, locked := door.state.Lock(); locked {
		return fmt.Errorf("%s: %w", lockedDoorPhrase(door), ErrLocked)
	}

	return fmt.Errorf("door %q is %s: %w", door.id, door.state.Kind(), ErrDoorShut)
}

// lockedDoorPhrase is a locked door's refusal without its sentinel —
// "door \"cells\" is locked, DC 13 (dex, thieves-tools)" — the ONE sentence
// a locked door says, whether a step is refused by it ([shutDoorRefusal]) or
// a creature's march stops at it (the stayed beat's `why`,
// [Encounter.routedRoute]). A door that is not locked says nothing here.
func lockedDoorPhrase(door *doorRecord) string {
	lock, locked := door.state.Lock()
	if !locked {
		return ""
	}

	return fmt.Sprintf("door %q is locked, %s", door.id, lockLabel(lock))
}

// lockLabel renders a lock for a refusal — "DC 12 (dex)", or the routes
// joined by "or" when the author priced several. RENDERING, NOT
// INTERPRETATION: every word is the author's, and nothing is compared; the
// label exists so a refused walker is told the stakes, exactly as the
// single-approach refusal told them. Every route is named by whatever it
// carries — Ability is legally empty at this seam (validateCheck says why),
// and a tool-only route is still a route the walker deserves to hear about.
func lockLabel(lock Lock) string {
	parts := make([]string, 0, len(lock.Approaches))
	for _, a := range lock.Approaches {
		if a.Key != "" {
			parts = append(parts, fmt.Sprintf("the key %q", a.Key))
			continue
		}
		label := fmt.Sprintf("DC %d", a.DC)
		switch {
		case a.Ability != "" && a.Tool != "":
			label += fmt.Sprintf(" (%s, %s)", a.Ability, a.Tool)
		case a.Ability != "":
			label += fmt.Sprintf(" (%s)", a.Ability)
		case a.Tool != "":
			label += fmt.Sprintf(" (%s)", a.Tool)
		}
		parts = append(parts, label)
	}

	return strings.Join(parts, " or ")
}

// doorRecordsFrom turns validated inputs into the records the encounter keeps,
// sorted by ID (C8 determinism — order is observable in Doors and ToData), with
// every edge normalized and deep-copied so a caller cannot move a door after
// construction.
func doorRecordsFrom(doors []DoorInput) ([]*doorRecord, map[DoorID]*doorRecord) {
	records := make([]*doorRecord, 0, len(doors))
	byID := make(map[DoorID]*doorRecord, len(doors))

	for _, d := range doors {
		edges := make([]DoorEdge, 0, len(d.Edges))
		for _, e := range d.Edges {
			edges = append(edges, normalizeDoorEdge(e))
		}
		rec := &doorRecord{
			id:        d.ID,
			edges:     edges,
			placement: copyPlacement(d.Placement),
			state:     d.State,
			opened:    d.Opened,
		}
		if rec.placement != nil {
			rec.reach = boundsOf(*rec.placement)
		}
		records = append(records, rec)
		byID[d.ID] = rec
	}
	sort.Slice(records, func(i, j int) bool { return records[i].id < records[j].id })

	// byID holds the SAME pointers, so it is an index rather than a second
	// copy — a door's state has one home however it is reached.
	return records, byID
}

// registerDoor puts a door's state onto its edges: one call per edge, all with
// the same flags, because the state is the door's.
//
// Registering an edge that already exists REPLACES its flags (tools/spatial's
// RegisterBoundary says so in its own doc), which is what makes opening and
// closing symmetric without this having to remember what it did last time. An
// open door's edges are registered as blocking nothing rather than removed,
// so a door always owns its crossings and a later close cannot miss one.
func registerDoor(canvas *spatial.BasicRoom, d *doorRecord) error {
	blocks := d.state.blocks()
	for _, e := range d.edges {
		if err := canvas.RegisterBoundary(spatial.Boundary{
			From:              e.From,
			To:                e.To,
			BlocksMovement:    blocks,
			BlocksLineOfSight: blocks,
		}); err != nil {
			return fmt.Errorf("door %q edge (%g,%g)-(%g,%g): %w: %w", d.id, e.From.X, e.From.Y, e.To.X, e.To.Y, ErrBadPlacement, err)
		}
	}

	return nil
}

// doorOnEdge reports the door standing in the crossing between two ADJACENT
// cells, or nil. One edge, one door — validateDoorInputs refuses a crossing
// claimed by two, which is what makes the singular answer sound.
func (e *Encounter) doorOnEdge(from, to spatial.Position) *doorRecord {
	want := normalizeDoorEdge(DoorEdge{From: from, To: to})
	for _, d := range e.doors {
		for _, edge := range d.edges {
			if edge == want {
				return d
			}
		}
	}

	return nil
}

// doorsAlong reports every door a move from one cell to another passes
// through, IN TRAVEL ORDER.
//
// A STEP IS NOT NECESSARILY ONE CELL, which is the whole reason this walks a
// ray instead of looking at the two ends. [Encounter.Step] deliberately does
// not check adjacency — that is a rule about WALKING and it lives with the walk
// (Step's own doc, and rpg-toolkit#1059: a decider's IntentMoveTo never carried
// an adjacency contract) — so a caller can legitimately name a destination
// several cells away. tools/spatial refuses such a move on ANY
// movement-blocking crossing along the way, so a door in the middle of the path
// is as real as one at the end. Looking only at the endpoints was the first
// version of this and it was wrong twice over: a long step through an open door
// reported no door at all, and a long step into a shut one got spatial's
// generic "cannot cross movement-blocking boundary" instead of the door's name
// and state — which is the answer this slice exists to give. Found by Copilot
// on PR #1125.
//
// THE SAME RAY SPATIAL USES, deliberately: [spatial.CanonicalBoundaryRay] is
// what MoveEntity walks to decide the refusal
// (isDirectMovementBoundaryBlockedUnsafe), so asking a different one would be a
// second answer to "what is crossable" — the defect the BlocksMovement mutant
// already made this file delete once. The canonical ray is also ORDERED from
// `from` to `to` whichever way round the endpoints sort, so "travel order" here
// is the mover's order rather than an artifact of the rasterization.
//
// Returns them ALL rather than the first, so a multi-door move has a defined
// answer instead of one a singular field would have picked by accident. In
// practice the seam that walks a path visits each cell in turn, and this is
// empty or one long.
func (e *Encounter) doorsAlong(from, to spatial.Position) []*doorRecord {
	ray := spatial.CanonicalBoundaryRay(e.canvas.GetGrid(), from, to)

	var out []*doorRecord
	for i := 1; i < len(ray); i++ {
		if d := e.doorOnEdge(ray[i-1], ray[i]); d != nil {
			out = append(out, d)
		}
	}

	return out
}
