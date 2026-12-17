// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// projection.go is THE NEVER-AUTHORED PROJECTION (rpg-project#351, review
// findings ratified; boundary rule revised by rpg-toolkit#1419): the field as
// ONE MEMBER knows it. [Encounter.Atlas] and [Encounter.Doors] stay what
// they were — the whole truth, the author's and the test's view — and these
// two reads apply the absence law on top:
//
//   - ABSENT FROM EVERY DOOR-LIST: an unfound hidden door's doorways do not
//     appear in the atlas, nor the door in [Encounter.DoorsFor] — presence
//     in any list, even marked, leaks the secret. A hidden PROP and a hidden
//     FOOTPRINT DOOR are withheld the same way, from [Atlas.Props] and
//     [Atlas.Placed], wherever they stand.
//
//   - EVERY CROSSING INTO HIDDEN SPACE READS AS A WALL: an authored wall
//     with one endpoint in hidden space is presented rather than dropped, a
//     bare visible/hidden adjacency with nothing authored on it gets a
//     synthesized ordinary one, and an unfound hidden door's edge is
//     masked the same way regardless of which side is hidden — the
//     door-between-two-visible-spaces case this always covered, and the
//     door-into-a-hidden-room case that used to drop the wall along with
//     the door. Both masks and synthesized walls stand at the neighbouring
//     authored run's height ([Encounter.maskHeight]) — standard height
//     inside a height-2 run would be a visible notch exactly where the
//     secret is (the Wave 1b pin). Kirk's ruling, hit concretely while
//     authoring: "if there is no wall but I cannot walk through it that is
//     a tell. a wall is a wall is a wall." Every room has walls; floor that
//     ends in nothing and still refuses a step is the anomaly the
//     never-authored yardstick exists to prevent, reintroduced by the
//     yardstick itself. A crossing wholly INSIDE hidden space — both
//     endpoints hidden — stays withheld: nobody standing in visible space
//     borders it, so there is nothing there for it to disguise.
//
//   - A PRESENTED WALL ADDS NO CELL (fog-of-war R9, superseding design
//     C18's presentation footing): presenting a wall teaches nothing about
//     the floor under it. Its footprint hexes enter the recipient's atlas only
//     as sight learns them — the cover rule ([sightReach.seesCell]) that
//     doors and pillars already use: a footing hex is learned by reaching the
//     floor beside the face that screens it. Footing that arrived with the
//     wall was evidence of the wall, not of sight, and a client grading the
//     wall by it drew the wall where nobody had looked (rpg-project#600). The
//     wall's own geometry carries those hexes as
//     [AtlasStructuralWall.FootprintCells]; which of them this recipient
//     knows is [Atlas.Cells].
//
//   - THE ROOM ITSELF STILL HIDES WITH ITS DOOR: the yardstick governs
//     SPACE AND CONTENTS, unmoved by the boundary rule above — a
//     non-knower's cells and props are byte-identical to an atlas in which
//     the hidden floor was never authored. Only the BOUNDARY with visible
//     space now differs from that never-authored twin, because a wall cannot
//     be authored with an off-floor endpoint (the twin has nowhere to hang
//     one), and an honestly authored dungeon would still have walled the
//     room that IS there.
//
//   - A REGION IS TRIMMED, NOT DROPPED (rpg-project#490). A region carried a
//     `concealed` flag until the concealment primitive landed, so hiding one
//     meant withholding its whole entry. A concealment hides CELLS, which
//     may be a region's or a slice of one, so the entry is rebuilt with its
//     hidden cells removed — and withheld entirely only when none survive,
//     which is exactly what the flag used to mean.
//
// One accepted disclosure, named so it is never mistaken for a bug: a FOUND
// door's doorways name one cell of hidden floor per entrance — knowing
// where a door is includes knowing it leads somewhere.

// AtlasFor returns the field as one member has discovered it, BY CELL
// (rpg-project#586 R1, R2): a cell is on the map once that member's sight pass
// reached it, they opened a door on its edge, or an explicit concealment
// reveal taught it — never because another cell of its region was seen. What
// is learned stays after loss of sight. Every wall, door, doorway, fixed prop
// and placement touching only unknown cells is absent; a door on the edge of
// a known cell is presented. Unknown floor synthesizes no wall. Concealment
// separately withholds its undiscovered structure. Start and exits are
// supplied only on known floor. What the member sees NOW is
// [Encounter.VisibleCellsFor], a subset of these cells.
//
// Holdable props and lootable placements are not fixed layout: their current
// and remembered placements are [Encounter.PropSightings]. Door state is
// [Encounter.DoorSightings].
//
// Returns ErrNotMember for an ID this encounter does not hold — a
// member-scoped answer for nobody is a question with no honest answer.
//
// # What is withheld
//
// [Atlas.Placed] IS FILTERED, and it used to be withheld wholesale
// (rpg-project#490, E1). The old rule was right for the shape it had: a
// footprint is a continuous rectangle with no anchor cell, and slicing one at
// a hidden region's edge would have invented geometry the author never drew,
// so the whole list went rather than be approximated. Nothing is sliced now.
// A placement is WITHHELD WHOLE when it belongs to an unfound concealment, or
// stands only on ordinary unexplored space; one with any known cell under it
// is presented whole. Structural wall/door and fixed opaque
// contributor boundaries, like fixed
// wall segments, remain present when their own support also borders known space;
// this does not reveal adjoining floor or override explicit concealment membership.
// Concealed cells alone do not conceal an unlisted placement. Every other placement is presented
// exactly as [Encounter.Atlas] reports it. Withholding the list wholesale
// stopped being honest the moment a footprint DOOR could be a secret: a
// dungeon whose tables all vanished the instant anything anywhere was hidden
// is itself a tell, and a bigger one than the rectangle it was protecting.
func (e *Encounter) AtlasFor(member MemberID) (Atlas, error) {
	if _, ok := e.members[member]; !ok {
		return Atlas{}, fmt.Errorf("atlas for %q: %w", member, ErrNotMember)
	}
	full, err := e.Atlas()
	if err != nil {
		return Atlas{}, err
	}
	hidden := e.undiscoveredFrom(member)
	hiddenCells, unknownDoors := hidden.cells, hidden.doors
	// A structural binding explicitly identifies the drawn representation of
	// one gameplay door. Withholding that door must withhold this identity too,
	// even for a direct FieldInput naming only the canonical DoorID. This is
	// an identity link, never an inference from overlapping geometry.
	withheldDoorPlacements := make(map[PropID]bool)
	structuralBoundaries := make(map[PropID]bool)
	structuralWallIDs := make(map[PropID]bool)
	for _, wall := range e.field.structuralWalls {
		structuralBoundaries[wall.id] = true
		structuralWallIDs[wall.id] = true
		for _, opening := range wall.openings {
			if opening.door != nil {
				structuralBoundaries[opening.door.placedID] = true
				if unknownDoors[opening.door.doorID] {
					withheldDoorPlacements[opening.door.placedID] = true
				}
			}
		}
	}

	// Standalone bound doors share the same known-boundary rule. Their
	// supplied identity link must not disappear with far-side support cells,
	// and a concealed canonical DoorID must still withhold its placed identity.
	for _, p := range e.field.propPresentations {
		if p.DoorID == "" {
			continue
		}
		structuralBoundaries[p.ID] = true
		if unknownDoors[p.DoorID] {
			withheldDoorPlacements[p.ID] = true
		}
	}

	// IDENTITY PERMISSION, ONE RULE: a fixed placement is presented unless
	// it is holdable, lootable, hidden, a withheld door's representation, or
	// stands wholly on unexplored floor — a boundary or opaque blocker
	// counting any known support cell as explored.
	permits := func(p AtlasPlacedProp, unexplored map[spatial.Position]bool) (bool, error) {
		if p.Holdable || p.Lootable || hidden.props[p.ID] || hidden.doors[p.ID] || withheldDoorPlacements[p.ID] {
			return false, nil
		}
		if !e.placedWhollyUnexplored(p, unexplored) {
			return true, nil
		}
		if structuralBoundaries[p.ID] || (p.BlocksMovement && p.BlocksLineOfSight) {
			support, supportErr := e.field.observationCellsOf(p.ID, p.Placement)
			if supportErr != nil {
				return false, fmt.Errorf("structural boundary %q support: %w", p.ID, supportErr)
			}
			for _, cell := range support {
				if !unexplored[cell] {
					return true, nil
				}
			}
		}
		return false, nil
	}
	// Walls answer on the floor as learned, before the masquerade below
	// re-marks any threshold, so masking a threshold never withholds the
	// wall it masks for.
	learnedUnexplored := make(map[spatial.Position]bool, len(hidden.unexploredCells))
	for c := range hidden.unexploredCells {
		learnedUnexplored[c] = true
	}

	// THE MASQUERADE'S FOOTING (fog-of-war R9). An unfound door bound to a
	// structural wall's opening reads as the wall it stands in, and sight
	// learns its threshold through the leaf's face exactly as the solid-wall
	// twin learns the hex behind the wall's ([sightReach.seesCell]) — but only
	// while that wall is presented to this recipient. Where the twin's solid
	// wall would stand on the hex (its presence covers the centre), the twin
	// shows a hex nobody stands on, with nothing on it. So a learned threshold
	// there is presented the same way — on the map, sealed, its contents
	// withheld, in its region only when that region is otherwise on the map
	// (see the region loop) — until the door is found.
	// Where the twin's wall would not cover it, the twin shows plain floor,
	// and so does this map. Only LEARNED thresholds: presenting a wall
	// teaches none.
	masked, err := e.maskedThresholds(full.Placed, withheldDoorPlacements, hiddenCells,
		func(p AtlasPlacedProp) (bool, error) { return permits(p, learnedUnexplored) })
	if err != nil {
		return Atlas{}, err
	}
	// The threshold stays in its region, as the twin's hex under its solid
	// wall does; what stands on it is withheld, as nothing stands under a
	// solid wall.
	for c := range masked {
		hidden.unexploredCells[c] = true
	}

	out := Atlas{
		Orientation:     full.Orientation,
		Cells:           make([]spatial.Position, 0, len(full.Cells)),
		Regions:         make([]AtlasRegion, 0, len(full.Regions)),
		Props:           make([]AtlasProp, 0, len(full.Props)),
		Placed:          make([]AtlasPlacedProp, 0, len(full.Placed)),
		Boundaries:      make([]AtlasBoundary, 0, len(full.Boundaries)),
		Doorways:        make([]AtlasDoorway, 0, len(full.Doorways)),
		Segments:        make([]AtlasSegment, 0, len(full.Segments)),
		StructuralWalls: make([]AtlasStructuralWall, 0, len(full.StructuralWalls)),
		StructuralDoors: make([]AtlasStructuralDoor, 0, len(full.StructuralDoors)),
	}

	for _, exit := range full.Exits {
		if !hiddenCells[exit.At] {
			out.Exits = append(out.Exits, exit)
		}
	}
	if full.Start != nil && !hiddenCells[full.Start.At] {
		out.Start = full.Start
	}

	// Resolve identity permission before floor emission: which walls, doors
	// and fixed placements this recipient is shown.
	for _, p := range full.Placed {
		unexplored := hidden.unexploredCells
		if structuralWallIDs[p.ID] {
			unexplored = learnedUnexplored
		}
		ok, permitErr := permits(p, unexplored)
		if permitErr != nil {
			return Atlas{}, permitErr
		}
		if ok {
			out.Placed = append(out.Placed, p)
		}
	}

	// A wall wholly inside hidden space is withheld with the room, and every
	// other wall is presented. Presenting it adds no cell (R9): its footing
	// is in this atlas only where the recipient's sight learned it.
	for i, seg := range e.field.segments {
		if e.field.segmentHidden(seg, hiddenCells) {
			continue
		}
		out.Segments = append(out.Segments, full.Segments[i])
	}

	survivingPlaced := make(map[PropID]bool, len(out.Placed))
	for _, p := range out.Placed {
		survivingPlaced[p.ID] = true
	}

	// ONE PASS, TWO ANSWERS. Which cells this recipient is shown, and which of
	// those they cannot stand on. Both questions are asked of the same cell in
	// the same visit, because a second walk over the survivors asked the map
	// the same coordinates a second time (measured at a third of AtlasFor on a
	// dungeon ten times the reference tomb, with the two walks between them).
	for _, c := range full.Cells {
		if hiddenCells[c] {
			continue
		}
		out.Cells = append(out.Cells, c)
		if masked[c] || !e.field.isStandable(c) {
			out.Sealed = append(out.Sealed, c)
		}
	}
	// A REGION TRIMMED TO WHAT THIS RECIPIENT CAN SEE, and dropped when
	// nothing of it survives — the never-authored twin of a room that is
	// wholly a secret has no entry for it at all.
	//
	// A MASKED THRESHOLD keeps its region only when its WALL PARTITION is on
	// the map anyway — another cell of the same partition is presented — as
	// the twin's hex stays in the room around it. A threshold whose partition
	// would be on the map ONLY through it (the walls make the hex a closed
	// door encloses its own one-hex space) is not: it is presented ownerless,
	// as the twin's footing hex is, and no region marks the secret door.
	//
	// THE PARTITION, NOT THE AUTHORED REGION (rpg-project#725). Whether the
	// twin's hex is ownerless footing is the walls' answer, and an authored
	// region now spans both sides of a wall: asking the region would leave
	// the threshold inside the room around it, where the twin has none, and
	// tell a non-knower where the door is.
	presented := map[PartitionID]bool{}
	if len(masked) > 0 {
		for _, r := range full.Regions {
			for _, c := range r.Cells {
				p, ok, err := e.field.partitionAt(c)
				if err != nil {
					return Atlas{}, fmt.Errorf("atlas for %q: %w", member, err)
				}
				if ok && !hiddenCells[c] && !masked[c] {
					presented[p] = true
				}
			}
		}
	}
	for _, r := range full.Regions {
		cells := make([]spatial.Position, 0, len(r.Cells))
		open := false
		for _, c := range r.Cells {
			if hiddenCells[c] {
				continue
			}
			if masked[c] {
				p, ok, err := e.field.partitionAt(c)
				if err != nil {
					return Atlas{}, fmt.Errorf("atlas for %q: %w", member, err)
				}
				if !ok || !presented[p] {
					continue
				}
			}
			cells = append(cells, c)
			open = open || !masked[c]
		}
		if !open {
			continue
		}
		entry := r
		entry.Cells = cells
		entry.Ground = groundForCells(r.Ground, cells)
		out.Regions = append(out.Regions, entry)
	}
	for _, p := range full.Props {
		if !p.Holdable && !hidden.unexploredCells[p.At] && !hidden.props[p.ID] {
			out.Props = append(out.Props, p)
		}
	}
	// THE STRUCTURAL LAYOUT, ON THE SAME PRESENCE ANSWER (rpg-project#169).
	// Presence consumes the permitted-identity answer the placed list above
	// just computed — never a fresh visibility policy and never DoorSightings.
	// A wall is projected only when its raw static presence survives; a bound
	// opening is retained, and its independent door record emitted, only when
	// the door's OWN raw static presence survives AND its canonical DoorID is
	// not concealed. A withheld bound opening is omitted whole, so the visible
	// wall carries no tell; a withheld parent never conceals a door that is
	// independently permitted, because the door's own placed identity and
	// DoorID are the only things consulted.
	//
	// UNKNOWN MUTABLE STATE DOES NOT TURN A KNOWN DOORWAY INTO WALL: no state
	// is read here at all, so an absent DoorSighting leaves a known opening
	// present with no state attached, exactly as a fixed identity must.
	// A wall's footprint cells are its geometry, the same for every
	// recipient: the full atlas computed them once, and this read copies them.
	footprints := make(map[PropID][]spatial.Position, len(full.StructuralWalls))
	for _, w := range full.StructuralWalls {
		footprints[w.ID] = w.FootprintCells
	}
	for i := range e.field.structuralWalls {
		w := &e.field.structuralWalls[i]
		wallPresent := survivingPlaced[w.id]
		var wall AtlasStructuralWall
		if wallPresent {
			wall = AtlasStructuralWall{
				ID: w.id, Ref: w.ref, From: w.from, To: w.to,
				MaterialOverrides: cloneMaterialOverrides(w.materialOverrides),
				MaterialChannels:  cloneMaterialChannels(w.materialChannels),
				FaceFinishes:      cloneWallFaceFinishes(w.faceFinishes),
				Sections:          cloneWallSections(w.sections),
				Height:            w.height, Thickness: w.thickness, Elevation: w.elevation,
				FootprintCells: footprints[w.id],
				Openings:       make([]AtlasStructuralOpening, 0, len(w.openings)),
			}
		}
		for j := range w.openings {
			o := &w.openings[j]
			permitted := true
			if o.door != nil {
				// A bound opening is permitted only when the door's OWN placed
				// presence survives AND its canonical DoorID is not concealed.
				// A withheld parent is not part of this answer.
				permitted = survivingPlaced[o.door.placedID] && !unknownDoors[o.door.doorID]
			}
			if wallPresent && permitted {
				wall.Openings = append(wall.Openings, AtlasStructuralOpening{ID: o.id, Position: o.position, Width: o.width, FrameSpan: openingFrameSpan(*o)})
			}
			if o.door != nil && permitted {
				out.StructuralDoors = append(out.StructuralDoors, AtlasStructuralDoor{
					ID: o.door.doorID, Ref: o.door.ref, From: o.door.from, To: o.door.to,
					FramePresentation: cloneDoorFramePresentation(o.door.framePresentation),
					Height:            w.height, Thickness: w.thickness, Elevation: w.elevation,
				})
			}
		}
		if wallPresent {
			out.StructuralWalls = append(out.StructuralWalls, wall)
		}
	}

	sortStructuralLayout(&out)
	e.projectPropPresentations(&out, full, hidden)

	// Boundaries, in three passes, then restored to the atlas's own sort — a
	// mask or a synthesized wall that sorted differently from an authored
	// one would mark itself by position in the list (rpg-toolkit#1419):
	//
	//  1. Every authored wall stands UNLESS it is wholly inside hidden
	//     space (both endpoints hidden) — the never-authored yardstick
	//     still governing a room's interior nobody visible borders.
	//  2. Every unfound hidden door's edge is masked as an ordinary
	//     wall unless it too is wholly inside hidden space, regardless of
	//     which single side is hidden — the fix: this used to mask only
	//     the two-visible-sides case and silently drop the rest.
	//  3. Every crossing the first two passes left untouched — a bare
	//     visible/hidden adjacency with nothing authored on it at all — is
	//     synthesized as an ordinary wall at THE SAME neighbouring run's
	//     height maskHeight gives pass 2's masks: a raised wall on one
	//     row of a seam and a bare gap on the next, both bordering the
	//     same hidden room, must read as one continuous run — a
	//     standard-height patch beside a height-2 neighbour would be the
	//     notch exactly where the secret is, on the very boundary this
	//     rule exists to make ordinary.
	//
	// doorEdge excludes every door's own crossing from pass 3 — found or
	// not, hidden or not — so a real doorway a member already knows about
	// never grows a phantom wall beside it, and a still-unfound hidden
	// door's edge is masked exactly once, by pass 2, never twice.
	for _, b := range full.Boundaries {
		if hiddenCells[b.From] && hiddenCells[b.To] {
			continue
		}
		out.Boundaries = append(out.Boundaries, b)
	}
	// AN EDGE DOOR'S EDGES ONLY: a footprint door's crossing is no edge a
	// wall could stand on, and a hidden one's must stay masked below as the
	// floor beside it is (rpg-project#852).
	doorEdge := make(map[DoorEdge]bool, len(full.Doorways))
	for _, dw := range full.Doorways {
		if dw.Crossing {
			continue
		}
		doorEdge[normalizeDoorEdge(DoorEdge{From: dw.From, To: dw.To})] = true
	}
	for _, id := range sortedDoorIDs(unknownDoors) {
		d, ok := e.doorsByID[id]
		if !ok {
			continue
		}
		for _, edge := range d.edges {
			if hiddenCells[edge.From] && hiddenCells[edge.To] {
				continue
			}
			out.Boundaries = append(out.Boundaries, AtlasBoundary{
				From:              edge.From,
				To:                edge.To,
				BlocksMovement:    true,
				BlocksLineOfSight: true,
				Height:            e.maskHeight(edge),
			})
		}
	}
	authoredEdge := make(map[DoorEdge]bool, len(full.Boundaries))
	for _, b := range full.Boundaries {
		authoredEdge[normalizeDoorEdge(DoorEdge{From: b.From, To: b.To})] = true
	}
	// Only concealed space masquerades as wall. Ordinary unexplored floor is
	// withheld, not turned into a fictional obstacle.
	concealed := e.hiddenFrom(member).cells
	for hidden := range concealed {
		for _, neighbor := range adjacencyGrid.GetNeighbors(hidden) {
			if hiddenCells[neighbor] {
				continue
			}
			if _, floor := e.field.regionOf(neighbor); !floor {
				continue
			}
			edge := normalizeDoorEdge(DoorEdge{From: hidden, To: neighbor})
			if authoredEdge[edge] || doorEdge[edge] {
				continue
			}
			out.Boundaries = append(out.Boundaries, AtlasBoundary{
				From:              edge.From,
				To:                edge.To,
				BlocksMovement:    true,
				BlocksLineOfSight: true,
				Height:            e.maskHeight(edge),
			})
		}
	}
	sort.Slice(out.Boundaries, func(i, j int) bool {
		if out.Boundaries[i].From != out.Boundaries[j].From {
			return cellBefore(out.Boundaries[i].From, out.Boundaries[j].From)
		}
		return cellBefore(out.Boundaries[i].To, out.Boundaries[j].To)
	})

	for _, dw := range full.Doorways {
		if !unknownDoors[dw.Door] {
			out.Doorways = append(out.Doorways, dw)
		}
	}

	return out, nil
}

// DoorsFor preserves the older read shape using stored observations, never
// unseen live state. Prefer DoorSightings to distinguish current from memory.
func (e *Encounter) DoorsFor(member MemberID) ([]Door, error) {
	sightings, err := e.DoorSightings(&ViewInput{Member: member})
	if err != nil {
		return nil, err
	}
	out := make([]Door, 0, len(sightings))
	for _, sighting := range sightings {
		out = append(out, sighting.Door)
	}
	return out, nil
}

// hiddenView is everything one member has not found: the floor, the doors
// and the props. ONE WALK OVER THE CONCEALMENTS produces all three, because
// they are three readings of one fold and a second walk would be a second
// place for them to disagree about which secrets this member holds.
type hiddenView struct {
	cells map[spatial.Position]bool
	doors map[DoorID]bool
	props map[PropID]bool
	// unexploredCells is the ordinary discovery part of the delivery mask,
	// populated only by undiscoveredFrom. Keep it separate from concealed
	// cells: floor secrecy must not imply placement concealment membership.
	unexploredCells map[spatial.Position]bool
}

// facesNone reports whether no door and no prop that could be a face is
// hidden from this view: the sight test then reads no concealment
// ([sightReach.seesCell]), so a sweep under it is the site's raw answer
// ([Encounter.visibleFrom]). A hidden prop that could never be a face — a
// cell prop, or a placed one that blocks no sight and is no door's wall
// ([field.mayFaceSight]) — changes no sweep (rpg-project#958: the castle's
// grate, hidden from everyone, would otherwise cost every sweep the site's
// cache).
func (h hiddenView) facesNone(f *field) bool {
	for _, hid := range h.doors {
		if hid {
			return false
		}
	}
	for id, hid := range h.props {
		if hid && f.mayFaceSight(id) {
			return false
		}
	}
	return true
}

// hiddenFrom folds the member's own knowledge into what their atlas
// withholds. A concealment they have found contributes nothing.
func (e *Encounter) hiddenFrom(member MemberID) hiddenView {
	out := hiddenView{
		cells: make(map[spatial.Position]bool),
		doors: make(map[DoorID]bool),
		props: make(map[PropID]bool),
	}
	for i := range e.field.concealments {
		c := &e.field.concealments[i]
		if e.world.knowsConcealment(member, c.id) {
			continue
		}
		for _, cell := range e.hiddenCellsOf(c) {
			out.cells[cell] = true
		}
		for _, id := range c.doors {
			out.doors[id] = true
		}
		for _, id := range c.props {
			out.props[id] = true
		}
	}

	return out
}

// masqueradeBlocks is THE MASQUERADE AS GEOMETRY (rpg-project#490, E7):
// whether a crossing reads as WALL in this member's own atlas without a wall
// standing there in the field.
//
// "A wall is a wall is a wall" cuts both ways. The rule that made every
// crossing into hidden space read as wall (rpg-toolkit#1419) was written
// against one half of the tell — floor that ends in nothing and still refuses
// a step. The other half is this one: a wall the picture shows and the
// geometry lets through. A client that trusts the atlas never offers the
// step, so the only caller who can take it is one that ignored the picture —
// and the server accepting it is both a tell (walk the perimeter, find the
// wall that is not there) and a cheat.
//
// THE THREE CASES MIRROR [Encounter.AtlasFor]'S OWN PASSES EXACTLY, because
// what this answers is "would that function draw a wall here for this
// member", and two computations of one truth is how a projection and a step
// learn to disagree:
//
//  1. A DOOR STANDS IN THE CROSSING. Masked (pass 2) exactly when the member
//     has not found the concealment holding it — and not masked when they
//     have, whichever side is hidden, because pass 3 excludes every door's
//     own crossing found or not. So a door they know about is the door's own
//     state's business and never this rule's.
//  2. ONE ENDPOINT HIDDEN, ONE NOT, and nothing standing in the crossing.
//     Synthesized as an ordinary wall (pass 3).
//  3. BOTH ENDPOINTS HIDDEN. Withheld, not masked — nobody visible borders
//     it — and the member cannot be standing on a hidden cell without
//     knowing it (presence pierces), so there is no crossing to judge.
//
// An AUTHORED wall on the crossing is real geometry and refuses through the
// canvas before this is ever consulted; answering true for one as well costs
// nothing and says the same thing.
func (e *Encounter) masqueradeBlocks(member MemberID, from, to spatial.Position) bool {
	if member == "" || !e.world.conceals() || !e.field.concealsFloorOrDoors() {
		return false
	}
	hidden := e.hiddenFrom(member)
	if hidden.cells[from] && hidden.cells[to] {
		return false
	}
	if door := e.doorOnEdge(from, to); door != nil {
		return hidden.doors[door.id]
	}

	return hidden.cells[from] != hidden.cells[to]
}

// placedWhollyUnexplored reports whether a placement stands ONLY on the
// ordinary unexplored-cell mask supplied by its caller — the fog law's "a
// placement touching only unknown cells is absent" (rpg-project#586 R2). A
// rectangle with any known cell under it is presented whole: nothing is
// sliced, and discovery by cell would otherwise make every table straddling
// the edge of sight vanish. Explicit concealment of a floor cell is not
// placement membership and must not be included in this mask. Asked of the
// rectangle's own cells — the one derivation reach, the probe law and an
// arrival fact all ask of a footprint, never a second measurement of it.
//
// READ OFF THE SNAPSHOT ([AtlasPlacedProp.Cells]) rather than measured here:
// [Encounter.Atlas] already ran [field.placedCells] for this placement, and
// running it a second time would be the same O(cells) walk for the same
// answer.
//
// A PLACEMENT THAT SAYS IT STANDS NOWHERE IS WITHHELD, not presented. The
// invariant is that [Encounter.Atlas] — the one construction site — always
// fills Cells, and [field.placedCells] is never empty for a compiled field,
// so this is unreachable today. It is guarded anyway because the zero value
// LIES IN THE LEAK DIRECTION: an empty list would otherwise read as "stands
// on nothing unknown", so a second construction site that forgot to fill it
// would present a rectangle on floor this recipient never saw. Fail closed,
// and the forgetful caller loses a rectangle instead of giving one away.
//
// Ordinary undiscovered cells supply hiddenCells here; explicit placement
// concealment is checked separately by identity in AtlasFor. Absence from a
// concealment does not mean the observer has explored the whole field.
func (e *Encounter) placedWhollyUnexplored(p AtlasPlacedProp, hiddenCells map[spatial.Position]bool) bool {
	if len(hiddenCells) == 0 {
		return false
	}
	if len(p.Cells) == 0 {
		return true
	}
	for _, cell := range p.Cells {
		if !hiddenCells[cell] {
			return false
		}
	}

	return true
}

// sortedDoorIDs orders a door-id set, so a mask's position in the boundary
// list cannot depend on Go's map iteration (C8).
func sortedDoorIDs(ids map[DoorID]bool) []DoorID {
	out := make([]DoorID, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)

	return out
}

// maskHeight is the Height a synthetic boundary carries for one crossing
// AtlasFor is not presenting as authored — an unfound hidden door's edge
// (pass 2) or a bare visible/hidden adjacency (pass 3): the height of the WALL
// STANDING THERE, so the synthetic boundary reads as part of it rather than as
// a notch exactly where the secret is (the Wave 1b pin, generalized by
// rpg-toolkit#1419).
//
// # The run is a first-class thing now, so it is not reconstructed
//
// This used to hunt: it collected every authored crossing separating the same
// two regions the edge does, took the nearest by hex distance, and called that
// "the run". It had to, because a run was not something the map held — the file
// listed crossings and the shape had to be inferred back out of them.
//
// The file holds the LINE now (rpg-project#360), so the answer is a lookup:
//
//  1. the segment the door hides in, when a door stands in this crossing
//     (design C19 — the wall a hidden door punctures is the wall it should
//     masquerade as, and the segment names its own doors);
//  2. otherwise the segment standing on either of the crossing's cells;
//  3. otherwise — a field built from crossings alone, with no lines authored at
//     all — the authored wall standing on either of those cells.
//
// Rule 3 is not a second mechanism for the same question: a field compiled from
// a dungeon always carries segments and never reaches it, and a field a host
// assembled by hand has no line to read a height off. Its answer is the same
// shape as the other two — the wall standing HERE, not the nearest wall
// somewhere else.
//
// A crossing with no wall anywhere near it masks at 0 — not authored, standard
// height — which is what an authored wall there would have said too.
func (e *Encounter) maskHeight(edge DoorEdge) float64 {
	if id, standing := e.doorInEdge(edge); standing {
		for _, seg := range e.field.segments {
			for _, d := range seg.DoorIDs {
				if d == id {
					return seg.Height
				}
			}
		}
	}
	for _, seg := range e.field.segments {
		for _, c := range seg.Footprint {
			if cell := e.field.cellAt(c); cell == edge.From || cell == edge.To {
				return seg.Height
			}
		}
	}
	for _, w := range e.field.walls {
		from, to := e.field.cellAt(w.From), e.field.cellAt(w.To)
		if from == edge.From || from == edge.To || to == edge.From || to == edge.To {
			return w.Height
		}
	}

	return 0
}

// doorInEdge is which door stands in a crossing, if any.
func (e *Encounter) doorInEdge(edge DoorEdge) (DoorID, bool) {
	want := normalizeDoorEdge(edge)
	for _, d := range e.doors {
		for _, have := range d.edges {
			if normalizeDoorEdge(have) == want {
				return d.id, true
			}
		}
	}

	return "", false
}

// maskedThresholds is the cells, already known to the recipient, that the
// masquerade presents as wall footing (see [Encounter.AtlasFor]): the centre
// is covered both by a withheld bound door's placement (its threshold) and by
// the presence of the parent wall it masquerades as (where the twin's solid
// wall would stand), and that parent is presented to the recipient
// (presented answers on the floor as learned). Cells the recipient has not
// learned are not here: presenting a wall teaches no cell.
func (e *Encounter) maskedThresholds(
	placed []AtlasPlacedProp, withheld map[PropID]bool, hiddenCells map[spatial.Position]bool,
	presented func(AtlasPlacedProp) (bool, error),
) (map[spatial.Position]bool, error) {
	byID := make(map[PropID]AtlasPlacedProp, len(placed))
	for _, p := range placed {
		byID[p.ID] = p
	}
	covers := func(p spatial.FootprintPlacement, cell spatial.Position) (bool, error) {
		centre := e.field.plane.CellCentre(cell)
		contact, err := spatial.TraceFootprint(spatial.FootprintTraceInput{Placement: p, From: centre, To: centre})
		return contact.Contact, err
	}
	masked := make(map[spatial.Position]bool)
	for _, p := range placed {
		if !withheld[p.ID] {
			continue
		}
		parentID, bound := e.field.boundParentWall(p.ID, "")
		parent, standing := byID[parentID]
		if !bound || !standing {
			continue
		}
		shown, err := presented(parent)
		if err != nil {
			return nil, err
		}
		if !shown {
			continue
		}
		// p.Cells includes nearest-cell support; only a covered centre is
		// a threshold.
		for _, cell := range p.Cells {
			if hiddenCells[cell] {
				continue
			}
			threshold, err := covers(p.Placement, cell)
			if err != nil {
				return nil, fmt.Errorf("structural door %q threshold: %w", p.ID, err)
			}
			footing, err := covers(parent.Placement, cell)
			if err != nil {
				return nil, fmt.Errorf("structural wall %q footing: %w", parent.ID, err)
			}
			if threshold && footing {
				masked[cell] = true
			}
		}
	}

	return masked, nil
}

// segmentHidden reports whether a wall stands WHOLLY inside hidden space —
// every cell it passes through in a room this recipient cannot see. Such a wall
// is withheld with the room it is inside; every other one is presented, because
// a room the recipient CAN see is entitled to its walls.
//
// A segment with no footprint at all is presented: it stands on nothing that
// could be hidden, so there is nothing for it to trace.
func (f *field) segmentHidden(seg SegmentInput, hiddenCells map[spatial.Position]bool) bool {
	if len(seg.Footprint) == 0 {
		return false
	}
	for _, c := range seg.Footprint {
		if !hiddenCells[f.cellAt(c)] {
			return false
		}
	}

	return true
}

// mayFaceSight reports whether a hidden prop could be a face a sight sweep
// reads ([sightReach.seesCell]): a placed prop that blocks sight, or a
// structural wall a door masquerades as. A cell prop never is, nor a placed
// prop that blocks no sight; an id this field cannot place answers true, so
// an unknown is never cheaper than it is.
func (f *field) mayFaceSight(id PropID) bool {
	for i := range f.structuralWalls {
		if f.structuralWalls[i].id == id {
			return true
		}
	}
	if i := f.placedIndexOf(id); i >= 0 {
		return f.placed[i].blocksLineOfSight
	}
	return f.propIndexOf(id) < 0
}

// concealsFloorOrDoors reports whether any concealment hides a cell or a
// door: only then can a crossing masquerade as wall ([Encounter.masqueradeBlocks]).
// A field whose secrets are props alone answers false, and a route over it
// folds no member's knowledge per edge (rpg-project#958).
func (f *field) concealsFloorOrDoors() bool {
	for i := range f.concealments {
		if len(f.concealments[i].cells) > 0 || len(f.concealments[i].doors) > 0 {
			return true
		}
	}
	return false
}
