// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"math"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// compilefield.go is THE REGIONS ARE THE FLOOR (rpg-project#256), and since
// rpg-project#360 the scenery is the rest of it.
//
// A cell carries two facts: an OWNER, which decides visibility, lighting and
// meaning, and whether anyone can STAND on it. The regions give both. Scenery
// gives neither: floor that belongs to nobody, that a wall may stand on and a
// sightline crosses, and that no foot ever touches.
//
// So there are three questions and three answers, and every caller in this
// package asks the one it means:
//
//   - [field.regionOf] answers the OWNER — whose floor is this.
//   - [field.isStandable] answers STANDABLE — may feet be here.
//   - [field.isFloor] is derived from both: owned or scenery, which is what a
//     wall's endpoint, a door's edge, a prop and a sightline actually need.
//
// isFloor is the derived one rather than a fact of its own, which is why it
// asks regionOf rather than reading the owner map: ownership is answered in
// exactly one place (rpg-toolkit#1108).
//
// One function, [compileField], turns an authored [FieldInput] into the one
// thing this composition runs on: a validated, absolute picture of the floor
// and everything standing on it. Both construction seams call it — Setup with
// the caller's input, Load with the blob converted back into the same input —
// so every rule about what a field may be is stated exactly once and the two
// seams cannot drift (#929 T2's shared-validator lesson, kept).
//
// # What changed, and why it is simpler
//
// The room chain (RoomInput, Origin, ConnectionInput) described the floor as
// rectangles-plus-anchors and derived the cells from them at every question:
// a mask function, interval runs for overlap, a bounding-box sweep for the
// canvas, and a separate projection for every authored coordinate. A region
// LISTS its cells, so all of that collapses into a map from absolute cell to
// owner, built once. Overlap is a duplicate key. The canvas span is the
// bounding box of the keys. The floor mask is a lookup. There is nothing left
// to derive, and nothing to keep in step.
//
// # Hex only, and one conversion
//
// Every authored coordinate — a region's cells, a prop's cell, a wall's
// endpoints, a member's seat, an ending's target — is an offset [col,row] pair
// under [CanvasInput.Orientation], and [HexCellAt] is the ONE function that
// turns it into the absolute axial cell the canvas runs on. The square family
// left with the room chain: a region is painted on a hex grid, and a second
// family would be a second frame for every coordinate in this file to be
// wrong in (the rpg-toolkit#1141/#1150 lesson).

// field is the compiled field: the authored input, deep-copied and
// validated, plus the absolute facts derived from it exactly once.
type field struct {
	// regions, props and walls are the authored input, deep-copied so the
	// persistence source never aliases caller-owned state (T6 review M4),
	// in authored order. Cells and endpoints stay in the AUTHORED frame here
	// — this is what ToData writes back out.
	regions []RegionInput
	props   []PropInput
	walls   []WallInput

	// scenery is the authored scenery cells, deep-copied, in the AUTHORED
	// frame — what ToData writes back out, beside regions/props/walls.
	scenery []spatial.Position

	// segments is the authored walls as lines, deep-copied, in the AUTHORED
	// frame. Carried, drawn by somebody else, and read here only for a
	// masquerade's height and a presented wall's footing.
	segments []SegmentInput

	// sealed is the authored sealed cells, deep-copied, in the AUTHORED
	// frame — what ToData writes back out beside scenery.
	sealed []spatial.Position

	void        Void
	orientation Orientation

	// owner is HALF THE MASK: every OWNED cell, absolute axial, to the region
	// that owns it. A cell absent here is void or scenery — sceneryCells is
	// the other half, and [field.isFloor] is the two of them together. Unique
	// by construction — compileField refuses the field otherwise (W2).
	owner map[spatial.Position]RegionID

	// regionCells is each region's cells, absolute axial and sorted by
	// coordinate — the read [Encounter.Atlas] reports, built once rather
	// than re-derived per call.
	regionCells map[RegionID][]spatial.Position

	// regionGround is the captured appearance in absolute cells, derived once
	// beside regionCells. The authored copy in regions owns persistence.
	regionGround map[RegionID]*RegionGround

	// partitions is the field's SECOND DIVISION: every owned cell to the
	// wall partition holding it, and each partition's cells
	// (rpg-project#725; partitions.go). DERIVED when first asked
	// ([field.partitionsNow], rpg-project#762 T13) — at construction, and
	// after a load only if the verb reads one — and never written to
	// [FieldData] (R8). A pointer, so the shallow copies the field makes of
	// itself share the one memo. Nil on a field compiled for a question that
	// does not need them (validation, static placements).
	partitions *partitionMemo

	// sceneryCells is THE OTHER HALF OF THE MASK: every scenery cell,
	// absolute axial (rpg-project#360). A cell here is FLOOR that no region
	// owns — a wall may stand on it, a prop may sit on it, a sightline
	// crosses it, and nobody's feet ever touch it. Disjoint from owner by
	// construction; compileField refuses the field otherwise.
	sceneryCells map[spatial.Position]bool

	// cells is the whole floor — owner ∪ scenery — absolute axial, sorted by
	// coordinate.
	cells []spatial.Position

	// sealedCells is every OWNED cell a wall leaves no room to stand in,
	// absolute axial (rpg-project#360, design C10). The one thing that makes
	// [field.isStandable] narrower than [field.regionOf]: a sealed cell keeps
	// its region, its lighting and its archetype, and nobody's feet go on it.
	sealedCells map[spatial.Position]bool

	// placed is THE PLACED FOOTPRINT CONTRIBUTORS (issue #1753): every
	// authored footprint placement, deep-copied, in the CANONICAL frame —
	// what ToData writes back out beside regions/props/walls. One set, read
	// by standing ([Encounter.CellAt]), the crossing fold and the sight
	// lanes; see placed_props.go.
	placed []placedContributor

	// doorFootprints are THE DOORS THAT STAND AS RECTANGLES (rpg-project#485,
	// R1): every door whose geometry is a footprint rather than a set of
	// edges, held as the records themselves so every read asks the door's
	// LIVE state. A closed one contributes exactly what a movement- and
	// sight-blocking placed prop contributes; an open one contributes
	// nothing; and opening it is [Encounter.OpenDoor] writing one state, not
	// this list being rebuilt.
	//
	// Attached by [field.compileCanvas], which is where both construction
	// seams hand the compiled door records over — so a field that was built
	// without doors has none of these, exactly as it has no canvas.
	doorFootprints []*doorRecord
	// blockingDoors is [field.blockingDoorFootprints]'s last answer and
	// blockingMask the blocks() reading of every footprint door it was taken
	// under, index for index with doorFootprints (rpg-project#879 F5: the
	// slice was rebuilt on every crossing check, 20 MB a Move). A call
	// compares the readings and rebuilds only when a door has changed, so no
	// writer of a door's state has to remember the cache.
	blockingDoors []*doorRecord
	blockingMask  []bool

	// doorOpenings is every attached door's opening, normalized
	// ([field.doorOpening], rpg-project#879 S9): the crossings a door's
	// rectangle lies across, which depend on the floor and the door's
	// placement and on nothing a game changes. SITE DATA (R4), so it lives
	// on the field and not on the instance. BUILT EAGERLY when the doors
	// attach ([field.attachDoorFootprints]) and never written after, so a
	// field shared by several games (R3, the site tier) is only ever read:
	// new door content is a new attach and a new map, and the floor never
	// changes without a new field. A fresh map on every attach, never one
	// written in place, so the field's shallow copies
	// ([field.partitionCanvas]) never write the live field's.
	doorOpenings map[DoorID][]DoorEdge
	// openingsAreSite says doorOpenings was measured by [CompileSite] from
	// the site's own door geometry, which every instance's doors are checked
	// to equal ([Site.checkDoors]): attaching an instance's records keeps the
	// site's map rather than measuring the doors again (rpg-project#879 S5).
	openingsAreSite bool

	// openedFacts is every fact a door teaches when it opens
	// ([DoorInput.Opened], rpg-project#569 R12), read off the authored
	// doors at compile so [mintedFactIDs] can count them: a door's fact is
	// field structure the way a record's reveal is, and both construction
	// seams hand the doors in on [FieldInput.Doors] before this compile runs.
	openedFacts []FactID

	// plane is the continuous frame the placed facts are measured in: this
	// field's own hex layout at FeetPerCell across the flats, so a cell
	// centre means the same point to a footprint as to the grid that
	// rasterizes around it. Built once, in the orientation the canvas was
	// declared with — a flat-top field measures in the flat-top plane.
	plane spatial.HexEmbedding

	// intel is the authored knowledge records, deep-copied, in authored
	// order — construction truth, what ToData writes back out.
	intel []IntelRecord

	// intelByID indexes the records by id. The read [Encounter.Loot] makes
	// when a holding changes hands: a holding names a RECORD, and this is
	// where the record says what it reveals.
	intelByID map[IntelID]IntelRecord

	// concealments is THE ONE THING THAT HIDES (rpg-project#490,
	// concealment.go): the authored concealments, deep-copied, in authored
	// order, each carrying its cells twice — the authored frame for ToData
	// and the absolute one every read asks. Empty for a field with no
	// secret, which is what every field was before this list existed.
	concealments []concealment

	// concealmentIndex, concealmentOfCell, concealmentOfDoor and
	// concealmentOfProp are the reverse reads: which concealment holds this
	// id, this cell, this door, this prop. Built once, because "does this
	// belong to a secret" is asked by the projection, the sweep, the probe
	// law and the move law, and four walks of the list would be four places
	// to answer it differently.
	concealmentIndex  map[ConcealmentID]int
	concealmentOfCell map[spatial.Position]ConcealmentID
	concealmentOfDoor map[DoorID]ConcealmentID
	concealmentOfProp map[PropID]ConcealmentID

	// structuralWalls is THE STRUCTURAL WALL DEFINITIONS (rpg-project#169,
	// structural_walls.go): every authored wall as its canonical line, its
	// assembled dimensions and its openings, deep-copied — what ToData writes
	// back out beside the regions, props and segments. The placed spans carved
	// from the same wall are a separate, mechanical contributor set; this is
	// the layout a client draws and a reveal patches.
	structuralWalls   []structuralWall
	propPresentations []PropPresentation

	// exits is the authored ways out, deep-copied, in the AUTHORED frame —
	// what ToData writes back out beside the regions and the props.
	exits []FieldExit

	// places is the authored places, deep-copied, in the AUTHORED frame, and
	// placeCells each one's absolute cells, sorted (places.go).
	places     []PlaceInput
	placeCells map[string][]spatial.Position

	// start is where the party comes in and which way they face, in the
	// AUTHORED frame — nil when the field declares none (rpg-project#374).
	// Carried, never read by anything in this composition; see [FieldStart].
	start *FieldStart

	// exitCells is every authored exit's ID to the ABSOLUTE cell somebody
	// stands on to leave through it — converted once, at construction,
	// through the same [HexCellAt] the regions went through. An ending is
	// compared to a departing member's live cell by EQUALITY, so a second
	// projection anywhere else would land the exit somewhere nobody can
	// stand and the run would simply never end — [compileEndings]' own
	// argument, one noun over.
	exitCells map[ExitID]spatial.Position

	// holdable is every prop id the author declared holdable — CELL PROPS
	// AND PLACED FOOTPRINTS IN ONE SET (rpg-toolkit#1854). Built here
	// because "is this a thing that can be picked up" is a question about
	// the FIELD, asked by [Encounter.Hold] and by the ending validation, and
	// neither should walk a prop list to answer it, let alone two lists and
	// risk two answers. The id namespace is shared by construction
	// (compilePlaced refuses a collision), which is what makes one set safe.
	holdable map[PropID]bool

	// holdings is the run's WHO-HAS-WHAT reader, attached by the two
	// construction seams ([NewEncounter], [LoadEncounter]) so the placed
	// contributors can be asked where they are right now.
	//
	// THE READER ITSELF, NEVER A SNAPSHOT — [field.doorFootprints]' rule for
	// the second kind of thing that changes mid-scene. A placement somebody
	// picked up stops blocking the moment the fact is appended, with nothing
	// here to invalidate, and a field compiled without a run (validation
	// seams such as [ValidateStaticPlacements]) has nil here and reads the
	// authored geometry, which is what a field nobody is playing is.
	holdings *holdings

	// factions and dispositions are the authored sides, deep-copied, in
	// authored order — construction truth, what ToData writes back out
	// (rpg-project#375). factionIndex and dispositionOf index them by id and
	// by normalized pair; see disposition.go.
	factions      []FactionInput
	factionIndex  map[FactionID]int
	dispositions  []DispositionInput
	dispositionOf map[factionPair]int

	// width and height are the span of the one hex grid that holds the
	// floor's bounding box (W6).
	width, height int

	// centres and index are THE FIELD'S PLACEMENT INDEX (placement_index.go,
	// rpg-project#753): the floor's cell centres bucketed, and what every
	// authored placement, wall and cell prop covers. Built in compileField
	// and never written after; nil only on a field built by hand, which
	// every read below answers by walking the floor as it always did.
	centres *cellCentres
	index   *placementIndex

	// sightPass is the memo of the sight pass under way, nil between passes
	// (rpg-toolkit#2097). See [sightPassMemo].
	sightPass *sightPassMemo
	walkSight *walkSight // optional ray reuse within one uninterrupted walk

	// originOpacityComputed and placedCellsComputed count the answers the
	// field actually computed, memo hits excluded (rpg-toolkit#2097). They
	// are measures, read by the package's own tests, and never decide
	// anything.
	originOpacityComputed int
	placedCellsComputed   int
	// cellsMeasured counts every run of the two per-placement floor
	// measures, [field.placedCells] and [field.footprintObservationCells],
	// the index's own build included (rpg-project#753, S3): what a
	// projection must never pay for an authored placement or wall. A
	// measure, never a decision.
	cellsMeasured int

	// atlasProjections counts [Encounter.Atlas] builds, every AtlasFor's
	// included (rpg-project#753): a measure the package's tests read to hold
	// a read to "no projection", never a decision.
	atlasProjections int
}

// maxAnchorCoord bounds the magnitude of every authored coordinate — pure
// integer-overflow defense, not a gameplay limit: no real dungeon is within
// six orders of magnitude of 1<<30. maxFieldCells bounds the number of cells
// a field may list, which is also the size of the map this package keeps and
// the list the Atlas hands out, so the bound guards a real allocation.
const (
	maxAnchorCoord = 1 << 30
	maxFieldCells  = 1 << 22
)

// compileField validates an authored field and builds the compiled one.
//
// Validation order (first failure wins, R5: no observable state until
// construction succeeds): the canvas's two declarations; the region list
// (empty, then per region: empty or duplicate ID, no cells, no archetype, no
// lighting, an intensity outside [0,1], the field's cell budget, a
// non-integral or out-of-range cell, a cell owned twice — within one region
// or across two); the scenery (a non-integral cell, one listed twice, one a
// region already owns); props (no ref, an unsaid blocking answer, a
// non-integral cell, a cell that is not floor, two props on one cell); walls
// (a non-integral endpoint, an endpoint that is not floor, endpoints that are
// not adjacent under the orientation, the same edge twice). Doors are checked
// by the caller through validateDoorInputs, against the result.
//
// Error messages carry NO verb prefix: each caller wraps its own at the call
// site, so the same validator is honest about which seam refused.
func compileField(in FieldInput) (*field, error) {
	if in.Canvas.Void == nil {
		return nil, fmt.Errorf("field does not say what its void is (FieldInput.Canvas.Void): %w", ErrNoField)
	}
	if in.Canvas.Orientation == nil {
		return nil, fmt.Errorf(
			"field does not say which way its hexes point (FieldInput.Canvas.Orientation): %w", ErrNoField)
	}
	if len(in.Regions) == 0 {
		return nil, fmt.Errorf("field has no regions: %w", ErrNoField)
	}

	f := &field{
		void:         in.Canvas.Void,
		orientation:  in.Canvas.Orientation,
		owner:        make(map[spatial.Position]RegionID),
		regionCells:  make(map[RegionID][]spatial.Position, len(in.Regions)),
		regionGround: make(map[RegionID]*RegionGround, len(in.Regions)),
		sceneryCells: make(map[spatial.Position]bool, len(in.Scenery)),
		sealedCells:  make(map[spatial.Position]bool, len(in.Sealed)),
	}

	// THE PLACED PLANE, before anything measures a footprint: cell centres
	// in feet, this field's orientation, the one frame every continuous
	// fact is asked in. A validated width cannot fail; see placed_props.go.
	f.plane = spatial.NewHexEmbedding(spatial.HexEmbeddingConfig{
		CellWidth:   placedPlaneCellWidth,
		Orientation: f.orientation.spatial(),
	})

	if err := f.compileRegions(in.Regions); err != nil {
		return nil, err
	}
	// SCENERY BEFORE PROPS AND WALLS, because both ask what is floor and
	// scenery is half the answer (rpg-project#360). After the regions,
	// because a cell a region already owns is the defect this refuses.
	if err := f.compileScenery(in.Scenery); err != nil {
		return nil, err
	}
	// THE FLOOR IS WHOLE NOW: every cell is a region's or scenery's, and
	// nothing after this adds one. Bucket the centres before the first
	// footprint is measured, so every measurement below is the footprint's
	// cost and not the floor's.
	f.centres = newCellCentres(f)
	if err := f.compileProps(in.Props); err != nil {
		return nil, err
	}
	// PLACED FOOTPRINTS AFTER THE PROPS, so a placed id is checked against
	// the cell prop ids the props pass just built. Nothing here asks for
	// floor: a footprint may overhang the void (placed_props.go).
	if err := f.compilePlaced(in.Placed); err != nil {
		return nil, err
	}
	if err := f.compileWalls(in.Walls); err != nil {
		return nil, err
	}
	// SEALED AFTER THE WALLS, because a sealed cell is what a wall does to
	// one, and after the regions because a sealed cell must be a region's.
	if err := f.compileSealed(in.Sealed); err != nil {
		return nil, err
	}
	if err := f.compileSegments(in.Segments); err != nil {
		return nil, err
	}
	// THE STRUCTURAL WALL DEFINITIONS LAST OF THE GEOMETRY, because they
	// resolve against two things already compiled: the static placed
	// contributors a wall presence and a bound door presence name, and the
	// authored doors a binding's DoorID must resolve to. A field that declares
	// none is untouched.
	for _, d := range in.Doors {
		if d.Opened != "" {
			f.openedFacts = append(f.openedFacts, d.Opened)
		}
	}
	if err := f.compileStructuralWalls(in.StructuralWalls, in.Doors); err != nil {
		return nil, err
	}
	if err := f.compilePropPresentations(in.PropPresentations, in.Doors); err != nil {
		return nil, err
	}
	// EXITS LAST, because standable is the question they ask and the sealed
	// cells above are half its answer.
	// The start, copied rather than aliased so a caller mutating the input
	// it handed in cannot reach into the compiled field. Nothing validates
	// it: the cell is presentation and the facing is a word this module
	// carries without reading (see [FieldStart]).
	if in.Start != nil {
		startCopy := *in.Start
		f.start = &startCopy
	}

	if err := f.compileExits(in.Exits); err != nil {
		return nil, err
	}
	if err := f.compilePlaces(in.Places); err != nil {
		return nil, err
	}
	// INTEL after the doors are known to the caller — what a record reveals
	// is checked against them by [validateIntelTargets], which the two
	// construction seams run once they hold the door list.
	if err := f.compileIntel(in.Intel); err != nil {
		return nil, err
	}
	// THE CONCEALMENTS after the regions, the scenery, the props and the
	// placed footprints, because every one of those is something a
	// concealment can name: a cell must be floor this field has, and a prop
	// must be one of the two lists. The doors it names are checked by
	// [validateConcealmentDoors] once the caller holds them, exactly as a
	// record's target is.
	if err := f.compileConcealments(in.Concealments); err != nil {
		return nil, err
	}
	// THE SIDES LAST (rpg-project#375): a disposition's predicate can name a
	// member or a fact, neither of which this field checks against anything
	// — members arrive later, facts are declared by mention — so the only
	// thing the table depends on is itself.
	if err := f.compileFactions(in.Factions, in.Dispositions); err != nil {
		return nil, err
	}
	// A prop's arrival predicate LAST OF ALL, because a `{ stance }` is judged
	// against the compiled sides (rpg-project#375, reserve.go).
	if err := f.validatePropArrivals(); err != nil {
		return nil, err
	}

	// WHAT STANDS WHERE, as authored, once every placement, wall and cell
	// prop is compiled (placement_index.go).
	f.buildPlacementIndex()

	// W6 — the field is one canvas: an origin-centred hex span wide enough to
	// hold the floor's bounding box. A hex grid always fits (negative axial
	// coordinates are ordinary there), so this never refuses.
	qMin, qMax, rMin, rMax := cellBounds(f.cells)
	f.width, f.height = 2*max(-qMin, qMax+1), 2*max(-rMin, rMax+1)

	return f, nil
}

// compileRegions builds the owner map and the per-region cell lists, refusing
// every region defect by name.
func (f *field) compileRegions(regions []RegionInput) error {
	f.regions = make([]RegionInput, len(regions))
	seen := make(map[string]bool, len(regions))
	var total int64

	for i, r := range regions {
		if r.ID == "" {
			return fmt.Errorf("regions[%d] has empty id: %w", i, ErrNoField)
		}
		if seen[r.ID] {
			return fmt.Errorf("duplicate region %q: %w", r.ID, ErrNoField)
		}
		seen[r.ID] = true

		if len(r.Cells) == 0 {
			return fmt.Errorf("region %q: %w", r.ID, ErrRegionEmpty)
		}
		if r.Archetype == "" {
			return fmt.Errorf("region %q: %w", r.ID, ErrRegionArchetypeMissing)
		}
		if r.Lighting == nil {
			return fmt.Errorf("region %q: %w", r.ID, ErrRegionLightingMissing)
		}
		if !(r.Lighting.Intensity >= 0 && r.Lighting.Intensity <= 1) {
			return fmt.Errorf("region %q lighting intensity %g is outside [0,1]: %w",
				r.ID, r.Lighting.Intensity, ErrNoField)
		}

		total += int64(len(r.Cells))
		if total > maxFieldCells {
			return fmt.Errorf("field lists more than %d cells: %w", maxFieldCells, ErrNoField)
		}

		abs := make([]spatial.Position, 0, len(r.Cells))
		for j, c := range r.Cells {
			if !isAuthoredCell(c) {
				return fmt.Errorf("region %q cells[%d] (%g,%g) is not a representable integral cell: %w",
					r.ID, j, c.X, c.Y, ErrNoField)
			}
			cell := f.cellAt(c)
			if owner, taken := f.owner[cell]; taken {
				if owner == r.ID {
					return fmt.Errorf("region %q cells[%d] [%g,%g] is listed twice: %w",
						r.ID, j, c.X, c.Y, ErrRegionOverlap)
				}
				return fmt.Errorf("region %q cells[%d] [%g,%g] already belongs to region %q: %w",
					r.ID, j, c.X, c.Y, owner, ErrRegionOverlap)
			}
			f.owner[cell] = r.ID
			abs = append(abs, cell)
		}
		sortCells(abs)
		f.regionCells[r.ID] = abs
		f.cells = append(f.cells, abs...)
		if err := validateRegionGround(r.Ground, r.Cells); err != nil {
			return fmt.Errorf("region %q: %w", r.ID, err)
		}
		f.regionGround[r.ID] = copyRegionGround(r.Ground, f.cellAt)

		// Deep copy: Lighting is a pointer, and a caller editing theirs after
		// construction must not change what ToData writes.
		lighting := *r.Lighting
		f.regions[i] = RegionInput{
			ID: r.ID, Name: r.Name, Archetype: r.Archetype, Lighting: &lighting,
			Cells:  append([]spatial.Position(nil), r.Cells...),
			Ground: copyRegionGround(r.Ground, nil),
		}
	}
	sortCells(f.cells)

	return nil
}

// compileScenery marks every authored scenery cell as floor nobody owns,
// refusing a cell some region already holds.
//
// The budget is shared with the regions on purpose: maxFieldCells bounds the
// list [Encounter.Atlas] hands out, and scenery is in it.
func (f *field) compileScenery(scenery []spatial.Position) error {
	if len(scenery) == 0 {
		return nil
	}
	if int64(len(f.cells))+int64(len(scenery)) > maxFieldCells {
		return fmt.Errorf("field lists more than %d cells: %w", maxFieldCells, ErrNoField)
	}

	abs := make([]spatial.Position, 0, len(scenery))
	for i, c := range scenery {
		if !isAuthoredCell(c) {
			return fmt.Errorf("scenery[%d] (%g,%g) is not a representable integral cell: %w",
				i, c.X, c.Y, ErrNoField)
		}
		cell := f.cellAt(c)
		// Through regionOf, never the map: ownership is answered in ONE
		// place (rpg-toolkit#1108, pinned by
		// TestRegionOwnershipIsAskedInOneFunction).
		if owner, taken := f.regionOf(cell); taken {
			return fmt.Errorf("scenery[%d] [%g,%g] already belongs to region %q: %w",
				i, c.X, c.Y, owner, ErrRegionOverlap)
		}
		if f.sceneryCells[cell] {
			return fmt.Errorf("scenery[%d] [%g,%g] is listed twice: %w", i, c.X, c.Y, ErrRegionOverlap)
		}
		f.sceneryCells[cell] = true
		abs = append(abs, cell)
	}

	f.scenery = append([]spatial.Position(nil), scenery...)
	f.cells = append(f.cells, abs...)
	sortCells(f.cells)

	return nil
}

// compileProps checks every prop says what it is and what it does, and stands
// on a floor cell of its own.
func (f *field) compileProps(props []PropInput) error {
	f.props = make([]PropInput, len(props))
	f.holdable = map[PropID]bool{}
	seen := make(map[spatial.Position]bool, len(props))
	seenID := make(map[PropID]int, len(props))

	for i, p := range props {
		if p.Ref == "" {
			return fmt.Errorf("props[%d] at (%g,%g) has no ref: %w", i, p.At.X, p.At.Y, ErrNoField)
		}
		// A PROP MUST SAY WHAT IT DOES (rpg-toolkit#1128, and #1033's law
		// behind it): all four blocking combinations are real content, so no
		// zero value could stand in for a missing answer.
		if p.BlocksMovement == nil {
			return fmt.Errorf("prop %q does not say whether it blocks_movement: %w", p.Ref, ErrNoField)
		}
		if p.BlocksLineOfSight == nil {
			return fmt.Errorf("prop %q does not say whether it blocks_line_of_sight: %w", p.Ref, ErrNoField)
		}
		if !isAuthoredCell(p.At) {
			return fmt.Errorf("prop %q at (%g,%g) is not a representable integral cell: %w",
				p.Ref, p.At.X, p.At.Y, ErrNoField)
		}
		cell := f.cellAt(p.At)
		// A PROP MAY STAND ON ANY FLOOR, scenery included (rpg-project#360,
		// design C3): a prop is furniture, not feet, and rubble in a doorway
		// is exactly what an author reaches for a scenery brush to paint.
		if !f.isFloor(cell) {
			return fmt.Errorf("prop %q at [%g,%g] stands on no floor: %w",
				p.Ref, p.At.X, p.At.Y, ErrBadPlacement)
		}
		if seen[cell] {
			return fmt.Errorf("two props at [%g,%g]: %w", p.At.X, p.At.Y, ErrNoField)
		}
		seen[cell] = true

		// An id is optional; a DUPLICATE one is not, because every verb that
		// names a prop by id would then have two answers (rpg-project#368).
		if p.ID != "" {
			if prev, dup := seenID[p.ID]; dup {
				return fmt.Errorf("props[%d] and props[%d] share the id %q: %w", prev, i, p.ID, ErrNoField)
			}
			seenID[p.ID] = i
			if p.Holdable {
				f.holdable[p.ID] = true
			}
		} else if p.Holdable {
			// A TAKEABLE PROP MUST BE NAMEABLE. Without an id, every atlas
			// would advertise a thing anybody can pick up and no [HoldInput]
			// could ever name it — an offer with nothing behind it, which is
			// the shape of lie [PropInput]'s two blocking flags are pointers
			// to avoid. dungeonspec refuses this at the file; refused here
			// too, so a host assembling a field by hand cannot produce it
			// either (Copilot, PR #1497 review).
			return fmt.Errorf("prop %q at [%g,%g] is holdable and has no id: %w",
				p.Ref, p.At.X, p.At.Y, ErrNoField)
		} else if p.Arrives != nil {
			// AND SO MUST A PROP THAT ARRIVES (rpg-project#375, reserve.go):
			// its arrival is a fact keyed by its id, and every later map
			// folds its presence from that fact. Nameless, it could never be
			// recorded as having come.
			return fmt.Errorf("prop %q at [%g,%g] arrives on a predicate and has no id: %w",
				p.Ref, p.At.X, p.At.Y, ErrNoField)
		}

		// Fresh pointers: a caller flipping a bool after construction must
		// not change what ToData writes (the T6 defect one indirection down).
		// Facing and Offset need no such copy — a string and a value array
		// are already immune to the aliasing the two flags guard against.
		blocksMovement, blocksSight := *p.BlocksMovement, *p.BlocksLineOfSight
		if err := validatePropOptions(p.ID, p.Ref, p.Options); err != nil {
			return err
		}
		f.props[i] = PropInput{
			ID: p.ID, Holdable: p.Holdable, Holds: append([]IntelID(nil), p.Holds...),
			Ref: p.Ref, At: p.At, BlocksMovement: &blocksMovement, BlocksLineOfSight: &blocksSight,
			Facing: p.Facing, Offset: p.Offset, Arrives: p.Arrives, Options: cloneOptions(p.Options),
		}
	}

	return nil
}

// compileExits checks every authored way out names itself, names itself
// once, and stands somewhere a member's feet can actually be — then converts
// each cell once, through the field's one conversion.
//
// STANDABLE, NOT MERELY FLOOR. An exit on scenery or on a cell a wall has
// left no room in is an exit nobody can leave through, which is
// [ErrNoEnding]'s liveness argument about an unreachable trigger cell asked
// about the cell the trigger is about. Refused here rather than at the
// ending, because it is true of the exit whether or not any ending names it.
func (f *field) compileExits(exits []FieldExit) error {
	f.exits = append([]FieldExit(nil), exits...)
	f.exitCells = make(map[ExitID]spatial.Position, len(exits))

	for i, ex := range exits {
		if ex.ID == "" {
			return fmt.Errorf("exits[%d] has no id: %w", i, ErrNoExit)
		}
		if _, dup := f.exitCells[ex.ID]; dup {
			return fmt.Errorf("duplicate exit %q: %w", ex.ID, ErrNoExit)
		}
		if !isAuthoredCell(ex.At) {
			return fmt.Errorf("exit %q at (%g,%g) is not a representable integral cell: %w",
				ex.ID, ex.At.X, ex.At.Y, ErrNoExit)
		}
		cell := f.cellAt(ex.At)
		if !f.isStandable(cell) {
			return fmt.Errorf("exit %q at [%g,%g] %s: %w", ex.ID, ex.At.X, ex.At.Y, f.notStandable(cell), ErrNoExit)
		}
		f.exitCells[ex.ID] = cell
	}
	return nil
}

// propIndexOf is the index of the prop with this id, or -1. Linear over a
// list of props, deliberately: the holdable index above answers the hot
// question, and this one exists only for the probe law's "does anything at
// all have that id", asked once per refused Hold.
// isThing reports whether id is a prop of this field, of either kind: a thing
// that may keep notes (rpg-project#1409).
func (f *field) isThing(id PropID) bool {
	return f.propIndexOf(id) >= 0 || f.placedIndexOf(id) >= 0
}

func (f *field) propIndexOf(id PropID) int {
	if id == "" {
		return -1
	}
	for i, p := range f.props {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// compileIntel checks every authored record names itself, names itself once,
// and says something it reveals — then indexes them for the one read that
// matters, which is [Encounter.transferHoldings] asking what a record means.
//
// WHAT A RECORD REVEALS IS NOT CHECKED HERE. The concealments are compiled
// after the records ([validateIntelTargets] runs once the whole field is
// built), and splitting it that way keeps this function about the records
// themselves — the same split compileField already makes for a door's edges.
func (f *field) compileIntel(records []IntelRecord) error {
	f.intel = append([]IntelRecord(nil), records...)
	f.intelByID = make(map[IntelID]IntelRecord, len(records))

	for i, rec := range records {
		if rec.ID == "" {
			return fmt.Errorf("intel[%d] has no id: %w", i, ErrNoIntel)
		}
		if _, dup := f.intelByID[rec.ID]; dup {
			return fmt.Errorf("duplicate intel record %q: %w", rec.ID, ErrNoIntel)
		}
		// A RECORD THAT REVEALS NOTHING is one an author started and did not
		// finish. Refused rather than carried as a holding that does nothing
		// — nothing is defaulted, and there is no "reveals the nearest
		// secret" (rpg-toolkit#1033).
		if rec.Reveals == (RevealTargets{}) {
			return fmt.Errorf("intel record %q does not say what it reveals: %w", rec.ID, ErrNoIntel)
		}
		// EXACTLY ONE TARGET (rpg-project#375, design §2): a record that
		// reveals a concealment AND a fact is two records the author wrote
		// as one, and which of the two a holder learns first is not a
		// question this composition should answer for them.
		if rec.Reveals.Concealment != "" && rec.Reveals.Fact != "" {
			return fmt.Errorf(
				"intel record %q reveals both concealment %q and fact %q, and a record reveals exactly one thing: %w",
				rec.ID, rec.Reveals.Concealment, rec.Reveals.Fact, ErrNoIntel)
		}
		f.intelByID[rec.ID] = rec
	}
	return nil
}

// compileWalls checks every wall is an edge between two adjacent floor cells
// and no edge is drawn twice.
func (f *field) compileWalls(walls []WallInput) error {
	f.walls = append([]WallInput(nil), walls...)
	seen := make(map[DoorEdge]bool, len(walls))

	for i, w := range walls {
		edge, err := f.edgeOf(w.From, w.To)
		if err != nil {
			return fmt.Errorf("walls[%d]: %w", i, err)
		}
		if seen[edge] {
			return fmt.Errorf("walls[%d] [%g,%g]-[%g,%g] is listed twice: %w",
				i, w.From.X, w.From.Y, w.To.X, w.To.Y, ErrNoField)
		}
		seen[edge] = true
	}

	return nil
}

// compileSealed marks every cell a wall has left no room to stand in, refusing
// one that is not a region's.
//
// NOT RECOMPUTED, CARRIED. The area rule that produced this list is geometry,
// and this module embeds no hexes (design C9): Load restores standability from
// the list the compiler wrote, exactly as Setup does, so a saved encounter and
// a fresh one answer the same question the same way without either of them
// measuring anything.
func (f *field) compileSealed(sealed []spatial.Position) error {
	if len(sealed) == 0 {
		return nil
	}
	for i, c := range sealed {
		if !isAuthoredCell(c) {
			return fmt.Errorf("sealed[%d] (%g,%g) is not a representable integral cell: %w",
				i, c.X, c.Y, ErrNoField)
		}
		cell := f.cellAt(c)
		if _, owned := f.regionOf(cell); !owned {
			return fmt.Errorf("sealed[%d] [%g,%g] is not a region's cell, so nothing was sealed there: %w",
				i, c.X, c.Y, ErrNoField)
		}
		f.sealedCells[cell] = true
	}
	f.sealed = append([]spatial.Position(nil), sealed...)

	return nil
}

// compileSegments carries the authored walls as lines, refusing a segment
// whose footprint is not floor — the one thing about a segment this module is
// in a position to check, and the one that matters, since a segment's
// footprint decides whether it is presented to a recipient at all.
func (f *field) compileSegments(segments []SegmentInput) error {
	if len(segments) == 0 {
		return nil
	}
	f.segments = make([]SegmentInput, len(segments))
	for i, s := range segments {
		for j, c := range s.Footprint {
			if !isAuthoredCell(c) {
				return fmt.Errorf("segments[%d] footprint[%d] (%g,%g) is not a representable integral cell: %w",
					i, j, c.X, c.Y, ErrNoField)
			}
			if !f.isFloor(f.cellAt(c)) {
				return fmt.Errorf("segments[%d] footprint[%d] [%g,%g] is not floor: %w",
					i, j, c.X, c.Y, ErrEdgeOffFloor)
			}
		}
		f.segments[i] = SegmentInput{
			Name: s.Name, From: s.From, To: s.To, Height: s.Height,
			Footprint: append([]spatial.Position(nil), s.Footprint...),
			DoorIDs:   append([]DoorID(nil), s.DoorIDs...),
		}
	}

	return nil
}

// wallEdges is every authored wall as a normalized absolute crossing — what
// validateDoorInputs checks a door against. Only called on a compiled field,
// whose walls have already passed edgeOf.
func (f *field) wallEdges() map[DoorEdge]bool {
	out := make(map[DoorEdge]bool, len(f.walls))
	for _, w := range f.walls {
		out[normalizeDoorEdge(DoorEdge{From: f.cellAt(w.From), To: f.cellAt(w.To)})] = true
	}

	return out
}

// edgeOf converts an authored edge to its normalized absolute crossing,
// refusing one that is not a crossing between two adjacent floor cells.
//
// ADJACENCY IS ASKED UNDER THE ORIENTATION, not computed from the offset
// pair: the two endpoints are converted through [HexCellAt] and spatial
// measures the cube distance between the results. That is what makes the
// same authored pair a legal wall under one layout and a refusal under the
// other, which TestEdges_MustBeAdjacentUnderOrientation pins.
func (f *field) edgeOf(from, to spatial.Position) (DoorEdge, error) {
	for _, end := range []spatial.Position{from, to} {
		if !isAuthoredCell(end) {
			return DoorEdge{}, fmt.Errorf("endpoint (%g,%g) is not a representable integral cell: %w",
				end.X, end.Y, ErrNoField)
		}
	}
	a, b := f.cellAt(from), f.cellAt(to)
	// A WALL STANDS ON FLOOR, WHICH IS NOT ONLY THE ROOMS (rpg-project#360,
	// design C2). The envelope is still implied — a crossing into the void has
	// nothing to stand on — but scenery is floor, so a wall may run along a
	// strip nobody stands on and a door may open into one.
	for _, end := range []struct {
		authored, abs spatial.Position
	}{{from, a}, {to, b}} {
		if !f.isFloor(end.abs) {
			return DoorEdge{}, fmt.Errorf("endpoint [%g,%g] is not floor: %w",
				end.authored.X, end.authored.Y, ErrEdgeOffFloor)
		}
	}
	if adjacencyGrid.Distance(a, b) != 1 {
		return DoorEdge{}, fmt.Errorf("[%g,%g]-[%g,%g] joins cells that are not adjacent under %s: %w",
			from.X, from.Y, to.X, to.Y, f.orientation.Kind(), ErrEdgeNotAdjacent)
	}

	return normalizeDoorEdge(DoorEdge{From: a, To: b}), nil
}

// adjacencyGrid is the calculator every adjacency question in this package
// asks. AxialHexGrid.Distance converts both arguments to cube coordinates and
// subtracts — it never reads the grid's own bounds — so any instance of the
// family measures absolute cells correctly; the span exists only so a future
// caller reaching for IsValidPosition on it is not surprised.
var adjacencyGrid = spatial.NewAxialHexGrid(spatial.AxialHexGridConfig{SpanWidth: 1e6, SpanHeight: 1e6})

// cellAt is the field's one call into [HexCellAt]: the authored offset pair
// to the absolute axial cell it names under this field's orientation.
func (f *field) cellAt(authored spatial.Position) spatial.Position {
	return HexCellAt(f.orientation, int(authored.X), int(authored.Y))
}

// regionOf reports which region owns an absolute cell — THE ownership lookup,
// and the only one.
func (f *field) regionOf(cell spatial.Position) (RegionID, bool) {
	id, ok := f.owner[cell]

	return id, ok
}

// isFloor reports whether a cell is FLOOR: owned by a region, or marked
// scenery (rpg-project#360, design §1.1).
//
// The one answer to "is there ground here", and deliberately a different
// question from [field.regionOf], which answers "whose ground". A wall's
// endpoint, a door's edge, a prop's cell and a sightline ask this one; a
// member's seat, a step and an ending's trigger ask regionOf, because feet
// need an owner and scenery has none.
func (f *field) isFloor(cell spatial.Position) bool {
	if _, owned := f.regionOf(cell); owned {
		return true
	}

	return f.sceneryCells[cell]
}

// isStandable reports whether anybody's FEET may be on a cell: it is a
// region's, and no region's cell is anything but standable in slice 1
// (rpg-project#360, design §1.3).
//
// The other half of the pair [field.isFloor] opens. Every call site asks the
// one it means, and which one it means is not a matter of taste: a wall's
// endpoint, a door's edge, a prop's cell and a sightline ask isFloor, while a
// member's seat, a step, an arrival and an ending's trigger cell ask this.
// Before scenery the two were the same question and one predicate answered
// both, which is exactly why the difference had to be named the moment a cell
// could be one without the other.
//
// THE SEALED CELLS ARE SUBTRACTED HERE AND NOWHERE ELSE (rpg-project#360,
// design C10): a cell a wall halves keeps its owner and loses its feet, which
// is this predicate's business and not isFloor's. That is the whole of what
// slice 2 changed about standing: every caller that asks this question — a
// seat, a step, an arrival, an ending's trigger — got the new answer without
// being touched.
func (f *field) isStandable(cell spatial.Position) bool {
	if f.sealedCells[cell] {
		return false
	}
	_, owned := f.regionOf(cell)

	return owned
}

// notStandable is WHY nobody may stand on a cell, as a phrase to drop into a
// refusal — in the cell's own terms rather than the map's.
//
// Scenery is floor, so telling its author it "is not floor" would be the
// composition lying about a cell its own atlas lists (rpg-project#360, design
// §6 as amended). Void keeps the sentence it has always had, because for void
// that sentence is true. Derived from the two predicates rather than from the
// scenery mask, so this adds no second reader of it.
func (f *field) notStandable(cell spatial.Position) string {
	if f.sealedCells[cell] {
		return "is sealed: a wall leaves no room to stand there"
	}
	if f.isFloor(cell) {
		return "is scenery: floor nobody stands on"
	}

	return "is not floor"
}

// hasVoid reports whether any cell of the canvas is not floor — purely a cost
// decision for the sight scan ([canvasRoom]): where there is no void, opaque
// and transparent mean the same thing. Scenery counts as floor here, so a
// field whose regions and scenery tile their canvas exactly has no void at
// all.
func (f *field) hasVoid() bool {
	return int64(f.width)*int64(f.height) != int64(len(f.cells))
}

// compileCanvas builds the one spatial room the encounter runs on: a grid
// spanning the floor's bounding box, with every prop placed and every wall
// and door registered on it in absolute cells.
//
// arrived is where each prop that entered the run from reserve now stands,
// folded from the journal (holdings.go arrivedProps) — nil at Setup, where
// nothing has arrived yet. A prop with an arrival predicate and no entry here
// is IN RESERVE and stays off the canvas: it blocks nothing and is seen by
// nobody, exactly as if it were never authored (reserve.go).
func (f *field) compileCanvas(doors []*doorRecord, arrived map[PropID]spatial.Position) (*canvasRoom, error) {
	canvas := spatial.NewBasicRoom(spatial.BasicRoomConfig{
		ID:   "canvas",
		Type: "encounter",
		Grid: spatial.NewAxialHexGrid(spatial.AxialHexGridConfig{
			SpanWidth: float64(f.width), SpanHeight: float64(f.height),
		}),
	})

	// Prop entity IDs are index-based: refs legitimately repeat (four
	// pillars in a hall), and a coordinate-derived key is a collision
	// waiting to happen. An index cannot collide on any input.
	for i, p := range f.props {
		cell := f.cellAt(p.At)
		if p.Arrives != nil {
			at, has := arrived[p.ID]
			if !has {
				continue
			}
			cell = at
		}
		if err := canvas.PlaceEntity(propEntityOf(i, p), cell); err != nil {
			return nil, fmt.Errorf("prop placement: %w: %w", ErrBadPlacement, err)
		}
	}

	for _, w := range f.walls {
		if err := canvas.RegisterBoundary(spatial.Boundary{
			From:              f.cellAt(w.From),
			To:                f.cellAt(w.To),
			BlocksMovement:    w.BlocksMovement,
			BlocksLineOfSight: w.BlocksLineOfSight,
		}); err != nil {
			return nil, fmt.Errorf("boundary: %w: %w", ErrBadPlacement, err)
		}
	}

	// Doors LAST, after the walls, so a field that somehow reached here with
	// a door on a walled crossing would end with the door's answer rather
	// than the wall's. Validation refuses that field outright
	// (validateDoorInputs), which makes this ordering unreachable rather than
	// load-bearing — stated so the next editor knows which it is.
	for _, d := range doors {
		if err := registerDoor(canvas, d); err != nil {
			return nil, err
		}
	}

	// AND THE ONES THAT STAND AS RECTANGLES. A footprint door registers no
	// boundary — it has no crossing to put one on — so it is held beside the
	// placed contributors and asked its state on every read
	// (placed_props.go). Set here rather than at compilePlaced because this
	// is where both seams hand the records over, and the records are what
	// carry the live state.
	f.attachDoorFootprints(doors)

	return &canvasRoom{BasicRoom: canvas, field: f}, nil
}

// isAuthoredCell reports whether an authored pair names a whole cell within
// the coordinate bound — finite, integral, and at most maxAnchorCoord in
// magnitude, so the int conversion [cellAt] makes is exact.
func isAuthoredCell(pos spatial.Position) bool {
	for _, v := range []float64{pos.X, pos.Y} {
		if math.IsInf(v, 0) || math.IsNaN(v) || float64(int(v)) != v || math.Abs(v) > maxAnchorCoord {
			return false
		}
	}

	return true
}

// cellBounds is the bounding box of a non-empty cell list in axial space.
func cellBounds(cells []spatial.Position) (qMin, qMax, rMin, rMax int) {
	qMin, qMax = int(cells[0].X), int(cells[0].X)
	rMin, rMax = int(cells[0].Y), int(cells[0].Y)
	for _, c := range cells[1:] {
		qMin, qMax = min(qMin, int(c.X)), max(qMax, int(c.X))
		rMin, rMax = min(rMin, int(c.Y)), max(rMax, int(c.Y))
	}

	return qMin, qMax, rMin, rMax
}

// sortCells puts cells in the one coordinate order every sorted list in this
// package shares: by X, then by Y.
func sortCells(cells []spatial.Position) {
	sort.Slice(cells, func(i, j int) bool { return cellBefore(cells[i], cells[j]) })
}

// cellBefore is the map's coordinate order.
func cellBefore(a, b spatial.Position) bool {
	if a.X != b.X {
		return a.X < b.X
	}

	return a.Y < b.Y
}

// propHolds is the intel records the prop with this id carries, WHICHEVER
// LIST IT IS IN — [PropInput.Holds] for a cell prop,
// [PlacedPropInput.Holds] for a footprint (rpg-toolkit#1854).
//
// One question with one answer, because "what does holding this teach me" is
// about the thing rather than about how its author drew it. The two lists
// cannot both answer: compilePlaced refuses an id that collides. Empty for an
// id this field does not have, which every caller reaches only after
// resolving the prop.
func (f *field) propHolds(id PropID) []IntelID {
	if i := f.propIndexOf(id); i >= 0 {
		return f.props[i].Holds
	}
	if i := f.placedIndexOf(id); i >= 0 {
		return f.placed[i].holds
	}

	return nil
}
