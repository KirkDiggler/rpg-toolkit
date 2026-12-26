package dungeonspec

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// CompileSingleRoom lowers the complete single-room source into the existing
// encounter field contract. Source cells are axial; FieldInput remains the
// legacy offset frame and is reached only through the canonical spatial
// inverse.
//
// The complete editor scene does not cross this boundary. Declared props lower
// to PlacedPropInput; structural walls additionally carry their fixed layout and
// opaque appearance refs for permitted projection. Gameplay never needs an
// unrestricted fetch of the source document.
//
// THE FLOOR IS THE AUTHORED REGIONS (rpg-project#725). Each region that owns
// a cell lowers to one RegionInput with its own name and lighting; the
// encounter's atlas, RegionAt and every member's region report those. The
// WALLS divide the same floor a second time, independently: PartitionFloor
// derives the partitions from the existing geometry with doors treated as
// closed for topology only, wall footing no partition can claim leaves its
// region for scenery, and the party's seats stay in the starting partition.
// The partitions themselves are not compiled into the field — the encounter
// derives them again at construction and at load (R8).
//
// THE SITE SCOPE AND THE ORDERS COMPILE THROUGH THE SHARED COMPILERS
// (rpg-project#477, rpg-toolkit#1826; rpg-project#484). `factions:` and
// `dispositions:` go through [factionsOf] and [dispositionsOf] over this
// dialect's own cast, so the faction-of-one mind rule and the predicate
// compilation are the same ones the other dialect gets; a creature's compiled
// orders are [ordersOf] — its faction's table with its own laid over
// wholesale, its word beating its faction's mix, and its weapons verbatim in
// the authored order. Neither dialect writes those three lines itself.
//
// WHAT THE ROOM IS FOR COMPILES THE SAME WAY (rpg-project#488,
// single_room_gameplay.go). The root's `intel:` is minted by the shared
// [intelRecordsOf]; a creature's `holds:`, `intimidate:`, `persuade:` and
// `arrives:` go through [intelHoldingsOf], [approachesOf] and [predicateOf] —
// the four compilers [monstersOf] already calls for a v2 placement. One key,
// one compiler, two dialects.
//
// AND SO DOES THE RUN ITSELF (rpg-project#488, slice 1). The root's `exits:`
// go through the one [exitsOf] with this dialect's frame spent on the way in
// ([RoomExit], R2); `endings:` and `scenarios:` go through [endingsOf] and
// [scenariosOf] unchanged, because neither names a cell and neither has a
// half a dialect could own. One key, one compiler, two dialects — and an
// exit's cell is put through the same standability `partyStart` is, at the
// exit's own path.
//
// `propBindings` compiles the same way (rpg-toolkit#1854): its three keys are
// laid onto the placement the item's own declaration produced, by
// [applyPropBindings], through [intelHoldingsOf] and [predicateOf] — the
// compilers the monster binding already uses. It was refused at this seam
// until a placed footprint could be held and could arrive; it can, so it is
// not.
//
// A DOCUMENT WITH NONE OF THOSE KEYS COMPILES TO WHAT IT ALWAYS DID.
// [encounter.Layer] of two nil tables is nil, [temperOf] of two absences is
// the zero temper, and an absent faction stays the empty string the reserved
// `monsters` side is written as — so every field they fill is omitted from
// the committed pictures exactly as before.
func CompileSingleRoom(in CompileSingleRoomInput) (Compiled, error) {
	if in.Spec == nil {
		return Compiled{}, singleRoomCompileError("source", "single room spec is nil")
	}
	// THE CALLER'S SPEC IS NOT REWRITTEN (rpg-project#1025): the
	// conversations expand into a copy of the carriers' lists, which the
	// compile below reads.
	spec := withOwnLines(in.Spec)
	if in.RulebookStatuses != nil {
		spec.rulebookStatuses = in.RulebookStatuses
	}
	if in.Tools != nil {
		spec.tools = in.Tools
	}
	if in.ItemNames != nil {
		spec.itemNames = in.ItemNames
	}
	read, errs := validateSingleRoom(spec)
	if len(errs) > 0 {
		return Compiled{}, &ValidationError{Errors: errs}
	}
	// The cast this dialect placed, and what each declared side hands it.
	cast := roomMembers(&spec.Room.Gameplay)
	from := inheritedOrders(spec.Factions, spec.Tables)
	o := spatial.HexOrientationPointyTop
	// ONE REGION INPUT PER AUTHORED REGION (rpg-project#725): the floor is
	// their union, each lit as its author lit it. A region with no cells is
	// declared and unpainted and contributes nothing.
	authored := authoredRegionInputs(&spec.Room.Gameplay, o)
	inputs := make([]encounter.RegionInput, len(authored))
	for i, a := range authored {
		inputs[i] = a.input
	}
	props, err := spec.Room.CanonicalPlacedProps()
	if err != nil {
		return Compiled{}, singleRoomCompileError("room.room.propDeclarations", err.Error())
	}
	// AND WHAT EACH PLACED ITEM DOES (rpg-project#488 R1, rpg-toolkit#1854).
	// The declaration gave the footprint; the binding gives the orders, laid
	// onto the same placement rather than onto a second list of props.
	// THE STATUSES ONCE, failing closed (statuses.go): one that cannot be
	// written refuses the site rather than leaving its rows without a grant.
	statuses, err := statusesOf(spec.Statuses)
	if err != nil {
		var se *statusError
		if errors.As(err, &se) {
			return Compiled{}, singleRoomCompileError("statuses."+se.id, se.message)
		}
		return Compiled{}, err
	}
	// THE CUSTOM ITEMS ONCE, failing closed the same way (custom_items.go).
	items, err := customItemsOf(spec.CustomItems)
	if err != nil {
		var ie *itemError
		if errors.As(err, &ie) {
			return Compiled{}, singleRoomCompileError("customItems."+ie.id, ie.message)
		}
		return Compiled{}, err
	}
	applyPropBindings(spec.Key, props, spec.Room.Gameplay.PropBindings, statuses, items, spec.itemNames)
	// AND THE STRUCTURAL WALLS (rpg-project#169, single_room_walls.go). One
	// authored wall lowers to its IDENTITY-ONLY presence entry (raw wall id,
	// complete blocker, both flags false) plus one blocking contributor per
	// remaining blocker span — the SAME list the authored props are in,
	// because the connected-sight contract reads one contributor set and a
	// second one would be a second answer about what blocks. The doors are
	// built first so a generated span id can be checked against their
	// compiled identities rather than silently replacing one.
	wallLowerings, err := canonicalWallLowerings(spec.Room.Gameplay.Walls)
	if err != nil {
		return Compiled{}, singleRoomCompileError("room.room.walls", err.Error())
	}
	// AND THE FIXED STRUCTURAL LAYOUT (rpg-project#169): the same authored
	// walls as canonical lines with their openings, converted once. It rides
	// beside the placed spans rather than replacing them — the spans are what
	// blocks, this is what the layout IS — and a room with no walls carries
	// none, so its bytes are untouched.
	structuralWalls, err := canonicalStructuralWalls(spec.Key, spec.Room.Gameplay.Walls, read.WallFinishes)
	if err != nil {
		return Compiled{}, singleRoomCompileError("room.room.walls", err.Error())
	}
	doors := singleRoomDoors(spec.Key, &spec.Room.Gameplay, read)
	// AND THE DOORS ATTACHED TO A WALL OPENING (rpg-project#169). A bound door
	// has no scene item and no prop declaration, so it brings its own
	// nonblocking placed entry for the observer atlas plus the live door; both
	// share the one placement resolved from the opening. They are appended
	// BEFORE the collision walk so a generated span id cannot silently replace
	// either the raw attached id or the minted `<key>/<id>`.
	boundPlaced, boundDoors, err := attachedDoorLowering(spec.Key, &spec.Room.Gameplay)
	if err != nil {
		return Compiled{}, singleRoomCompileError("room.room.walls", err.Error())
	}
	props = append(props, boundPlaced...)
	doors = append(doors, boundDoors...)
	if err := wallCollision(props, wallLowerings, doors); err != nil {
		return Compiled{}, err
	}
	for _, lowered := range wallLowerings {
		// THE PRESENCE ENTRY FIRST, then its blocking spans. The presence
		// carries the raw wall id the client joins by, and BOTH FLAGS FALSE
		// so identity can never refill an opening the spans left clear.
		props = append(props, lowered.presence)
		props = append(props, lowered.spans...)
	}
	// One id order for the one list (C8), so a map or an authored wall order
	// never leaks into which overlapping contributor a cell fold names first.
	// A room with no walls re-sorts its already-sorted props and is unchanged.
	sort.SliceStable(props, func(i, j int) bool { return props[i].ID < props[j].ID })
	// And one order for the doors, which now has two sources: the standalone
	// bindings and the attached ones.
	sort.SliceStable(doors, func(i, j int) bool { return doors[i].ID < doors[j].ID })
	field := encounter.FieldInput{
		Canvas:            encounter.CanvasInput{Void: encounter.VoidIsTransparent(), Orientation: encounter.HexesArePointyTop()},
		Regions:           inputs,
		Placed:            props,
		PropPresentations: propPresentationsOf(read, spec),
		// THE DOORS, standing as the footprints their prop declarations draw
		// (rpg-project#485, single_room_doors.go). A door item is in BOTH
		// lists and that is not a duplicate: `Placed` is the rectangle the
		// map DRAWS and reports in its atlas, carrying the two flags the
		// author left false, and this is the same rectangle with its state
		// deciding what it blocks. One authored footprint, one adapter, two
		// questions.
		Doors: doors,
		Start: nil,
		// THE RECORDS, minted `<key>/<id>` by the shared [intelRecordsOf] —
		// the composition reads a record's reveals when it changes hands, so
		// the table has to be where the field is. Nil when the site declares
		// none.
		Intel: intelRecordsOf(spec.Key, spec.Intel, singleRoomConcealmentOf(spec.Key)),
		// THE FIXED STRUCTURAL LAYOUT (rpg-project#169). Nil when the room
		// authored no walls, so a wall-less document pictures exactly as it
		// did before this key existed.
		StructuralWalls: structuralWalls,
		// WHAT THIS ROOM HIDES (rpg-project#490,
		// single_room_concealments.go): the root's `concealments:`, with the
		// author's one list of placed ids sorted into the engine's doors and
		// props. A wall id in that list expands to the wall's presence entry
		// and every span the SAME lowering produced (rpg-project#169). Nil
		// when the room hides nothing.
		Concealments: singleRoomConcealments(spec.Key, spec, o, wallSpanIDs(wallLowerings)),
		// The sides ride the FIELD, for [Compile]'s reason: the stance graph
		// is seeded from them at every Setup and Load, so they have to be
		// where the field is. Nil when the site declares none.
		Factions:     factionsOf(spec.Factions, cast),
		Dispositions: dispositionsOf(spec.Dispositions),
	}
	// The walls divide the floor a second time, independently of the
	// regions: the footing no partition can claim leaves the region that
	// painted it, and the party's seats stay in the starting partition.
	layout, err := singleRoomRegions(field, authored)
	if err != nil {
		return Compiled{}, err
	}
	field.Regions = layout.regions
	field.Scenery = append(field.Scenery, layout.footing...)
	// THE WAYS OUT, lowered by the one [exitsOf] the other dialect uses, with
	// this dialect's frame spent on the way in (rpg-project#488 R2). Held
	// aside until every cell below has been judged: they join the field after
	// the placement walk, exactly as the start does, so a bad exit is named
	// at its own path rather than as whichever cell happened to be asked
	// about first.
	exits := exitsOf(spec.Exits, func(ex RoomExit) (string, spatial.Position) {
		return ex.ID, axialOffset(ex.Cell, o)
	})
	starts := []spatial.Position{}
	if spec.Room.Gameplay.PartyStart == nil {
		return Compiled{}, singleRoomCompileError("room.room.partyStart", "is required")
	}
	starts = append(starts, axialOffset(*spec.Room.Gameplay.PartyStart, o))
	monsters := make([]MonsterPlacement, 0, len(spec.Room.Gameplay.MonsterDeclarations))
	occupied := map[RoomCell]bool{}
	if occupied[*spec.Room.Gameplay.PartyStart] {
		return Compiled{}, singleRoomCompileError("room.room.partyStart", "is occupied")
	}
	site, serr := newBehaviorSite(spec)
	if serr != nil {
		return Compiled{}, serr
	}
	// THE SENDERS A LIST MAY STATE are built from the site's own tables, which
	// are compiled FIRST and handed to the factory once: a seat names a
	// placement by its authored id, and an authored id is the member id
	// ([mintMemberIDs]), so the tables need none of the lowering below.
	senders, serr := sendersOfSite(in.SendersFor, spec)
	if serr != nil {
		return Compiled{}, serr
	}
	site.senders = senders
	if err := guardWordsWithSenders(spec, senders.list); err != nil {
		return Compiled{}, err
	}
	if err := outcomesWithSenders(spec, senders); err != nil {
		return Compiled{}, err
	}
	if serr := checkStatedUnplaced(spec, senders); serr != nil {
		return Compiled{}, serr
	}
	for i, m := range spec.Room.Gameplay.MonsterDeclarations {
		if m.StartingCell.Location == *spec.Room.Gameplay.PartyStart || occupied[m.StartingCell.Location] {
			return Compiled{}, singleRoomCompileError(fmt.Sprintf("room.room.monsterDeclarations[%d].startingCell.location", i), "is occupied")
		}
		occupied[m.StartingCell.Location] = true
		at := axialOffset(m.StartingCell.Location, o)
		starts = append(starts, at)
		// Its membership comes off the actor and its orders off the binding —
		// absent is the zero block, which orders nothing.
		b := spec.Room.Gameplay.MonsterBindings[m.ID]
		// Materialize the canonical ordered attachments. Inheritance chooses
		// a whole source binding list; no old machine/table importer or
		// runtime lookup survives this producer boundary.
		bound, berr := roomBehaviorInput(spec, site, m.ID)
		if berr != nil {
			return Compiled{}, berr
		}
		mp := MonsterPlacement{
			ID: m.ID, Ref: m.Ref, Faction: b.Faction,
			Temper: temperOf(b.Temper, from.temper[sideOf(b.Faction)]), Weapons: slices.Clone(b.Weapons),
			Behaviors: bound.Input, BlockingStates: bound.BlockingStates, Posts: bound.Posts, Outcomes: bound.Outcomes, RoleOutcomes: bound.RoleOutcomes,
		}
		// Weapon additions and removals remain carrier data: the session owns resolution
		// against the base monster and so receives both authored lists verbatim.
		mp.AddWeapons = slices.Clone(b.AddWeapons)
		mp.RemoveWeapons = slices.Clone(b.RemoveWeapons)
		mp.Region = layout.owner[at]
		mp.At = at
		mp.Facing = m.StartingCell.Facing
		mp.AppearanceRef = m.AppearanceRef
		mp.DefaultActivityRef = m.DefaultActivityRef
		mp.MaterialChannels = materialChannelsOf(m.MaterialChannels)
		// AND THE FOUR GAMEPLAY KEYS THE BINDING CARRIES (rpg-project#488
		// R1/R5), each through the SAME compiler the v2 dialect's placement
		// goes through: the records it holds minted by [intelHoldingsOf], the
		// lines it can be spoken to with by [optionsOf], and the predicate
		// that brings it in by [predicateOf]. Absent is nil in every one of them, which is
		// why a document with no orders pictures exactly as it did before.
		mp.Holds, mp.HoldsProps = holdingsOf(spec.Key, b.Holds, spec.Room.Gameplay.PropDeclarations)
		mp.Options = optionsOf(spec.Key, from.optionsFor(b.Options, b.Faction), encounter.HexesArePointyTop(), statuses, items)
		mp.Arrives = predicateOf(b.Arrives)
		mp.Equipment = equipmentOf(b.Equipment, items)
		monsters = append(monsters, mp)
	}
	// Validate each source placement independently. Besides identifying the
	// actual failing placement (rather than the last one in the batch), this
	// keeps the diagnostic in the author's axial frame instead of exposing the
	// legacy offset cell used by the encounter field.
	placements := make([]struct {
		path string
		cell RoomCell
		at   spatial.Position
	}, 0, len(starts))
	placements = append(placements, struct {
		path string
		cell RoomCell
		at   spatial.Position
	}{path: "room.room.partyStart", cell: *spec.Room.Gameplay.PartyStart, at: starts[0]})
	for i, m := range spec.Room.Gameplay.MonsterDeclarations {
		placements = append(placements, struct {
			path string
			cell RoomCell
			at   spatial.Position
		}{path: fmt.Sprintf("room.room.monsterDeclarations[%d].startingCell.location", i), cell: m.StartingCell.Location, at: starts[i+1]})
	}
	// AND EVERY WAY OUT, because an exit is the same kind of authored cell a
	// start is (rpg-project#488 R2). v2 answers this against the floor its
	// regions painted; this dialect has one standability and it is the one
	// above — a walkable hex, nothing blocking standing on it, and a shut
	// door's footprint counted as occupying its cells. Asked at the exit's
	// own path and in the author's own axial frame, like every placement
	// here.
	for i, ex := range exits {
		placements = append(placements, struct {
			path string
			cell RoomCell
			at   spatial.Position
		}{path: fmt.Sprintf("exits[%d].cell", i), cell: spec.Exits[i].Cell, at: ex.At})
	}
	// THE FIELD IS COMPILED ONCE for every standability question below — each
	// placement here and every candidate seat after (rpg-toolkit#2047). Asking
	// [encounter.ValidateStaticPlacements] per cell recompiled the whole field
	// per cell, which made an open floor quadratic in its hexes. A field that
	// does not compile is refused where the per-cell call refused it: at the
	// first placement asked about, the party start.
	static, err := encounter.CompileStaticPlacements(field)
	if err != nil {
		return Compiled{}, singleRoomCompileError(placements[0].path,
			fmt.Sprintf("at author's axial q=%d r=%d: %s", placements[0].cell.Q, placements[0].cell.R, err))
	}
	for _, placement := range placements {
		if err := static.Validate([]spatial.Position{placement.at}); err != nil {
			var placementErr *encounter.StaticPlacementError
			if errors.As(err, &placementErr) {
				err = errors.New(placementErr.Reason)
			}
			return Compiled{}, singleRoomCompileError(placement.path,
				fmt.Sprintf("at author's axial q=%d r=%d: %s", placement.cell.Q, placement.cell.R, err))
		}
	}
	// Party seats stay nearest-first in the STARTING PARTITION — the room
	// as the walls make it — not across a wall merely because both sides
	// share an editing document, and not cut short by a region boundary the
	// author painted across open floor (rpg-project#725, R4). Each seat
	// reports the AUTHORED region it stands in.
	entry := layout.partition[starts[0]]
	var entryCells []spatial.Position
	for _, region := range layout.regions {
		for _, cell := range region.Cells {
			if layout.partition[cell] == entry {
				entryCells = append(entryCells, cell)
			}
		}
	}
	party := deriveSingleRoomSeats(entryCells, starts[0], occupied, o, static)
	for i := range party {
		party[i].Region = layout.owner[party[i].At]
	}
	if len(party) == 0 {
		return Compiled{}, singleRoomCompileError("room.room.partyStart", "has no free seat")
	}
	monsters, err = mintMemberIDs(monsters)
	if err != nil {
		return Compiled{}, err
	}
	if monsters, err = lowerFacings(monsters); err != nil {
		return Compiled{}, err
	}
	field.Start = &encounter.FieldStart{At: starts[0]}
	// AND THE WAYS OUT RIDE THE FIELD, for the start's reason ([Compiled.Field]):
	// they are part of the world the composition runs, so a copy kept only on
	// Compiled would be lost the moment the dungeon was saved.
	field.Exits = exits
	// AND THE PARTY'S SHARING DIAL (rpg-project#935), for the interactions'
	// reason: the run's setting, carried so the host passes it unread.
	field.Sharing = sharingOf(spec)
	// AND THE AREAS (areas.go), the regions' cells in hand for a `region:`
	// place and a written one turned into this field's frame.
	field.Places = placeInputsOf(roomAreaWords(spec.Areas), func(i int) []spatial.Position {
		var cells []spatial.Position
		for _, c := range ExpandRows(spec.Areas[i].Cells, fmt.Sprintf("areas[%d].cells", i), func(string, string) {}) {
			cells = append(cells, axialOffset(c, o))
		}
		return cells
	}, field.Regions)
	out := Compiled{
		Key: spec.Key, Name: read.Name, Field: field, PartyStart: party, Monsters: monsters,
		// The same lists the field carries, surfaced for a host that wants to
		// read what the site declares without reaching into it ([Compiled]).
		Intel: field.Intel, Factions: field.Factions, Dispositions: field.Dispositions,
		Concealments: field.Concealments,
		// AND WHAT THE ROOM IS FOR (rpg-project#488): the endings this
		// document authored, each `when` compiled by the one [predicateOf],
		// and the scenario bindings deep-copied so a caller cannot reach back
		// into the spec through the map it is handed. Both through the shared
		// compilers, both nil when the document declares none.
		Scenarios: scenariosOf(spec.Scenarios),
		Endings:   endingsOf(spec.Endings),
		// AND THE STAT BLOCKS, carried as the strings they were authored as
		// (rpg-project#555, design law C1): nil when the document declares
		// none, so every room authored before them compiles as it did.
		Templates: templatesOf(spec.Templates),
		// AND THE TABLES, each seat read off the minted placement.
		GameTables: gameTablesOf(spec.Games, spec.GameTables, monsters),
		// AND THE STATUSES IT LISTS, once ([Compiled.Statuses]): nil when the
		// document lists none.
		Statuses: listedStatuses(statuses),
	}
	return out, nil
}

// templatesOf deep-copies the authored stat blocks, [scenariosOf]'s reason
// one root key over: the maps and lists inside a [TemplateSpec] are the
// spec's own, and a caller holding the compile must not be able to reach
// back through them. Nil for none.
func templatesOf(templates map[string]TemplateSpec) map[string]TemplateSpec {
	if len(templates) == 0 {
		return nil
	}
	out := make(map[string]TemplateSpec, len(templates))
	for id, t := range templates {
		t.Abilities = maps.Clone(t.Abilities)
		t.Skills = slices.Clone(t.Skills)
		t.Weapons = slices.Clone(t.Weapons)
		t.AddWeapons = slices.Clone(t.AddWeapons)
		t.RemoveWeapons = slices.Clone(t.RemoveWeapons)
		t.Lets = letsCopy(t.Lets)
		out[id] = t
	}
	return out
}

// CompileSingleRoomInput supplies a decoded single-room specification.
type CompileSingleRoomInput struct {
	Spec *SingleRoomSpec

	// SendersFor builds the senders a list may state (`from: <sender>`) from the
	// site's compiled game tables. Called once per compile; nil is the world
	// only, and a site with a stated list then does not compile.
	SendersFor SendersFor

	// RulebookStatuses is the rulebook's readable statuses ([RulebookStatusNames]); nil
	// keeps what the decoded spec was given, which is none unless its decode
	// was.
	RulebookStatuses RulebookStatusNames

	// Tools is the rulebook's tools a rolled way's `tool:` may name
	// ([ToolNames]); nil keeps what the decoded spec was given.
	Tools ToolNames

	// ItemNames is the rulebook's items a prop's `item:` may name
	// ([ItemNames]); nil keeps what the decoded spec was given.
	ItemNames ItemNames
}

func singleRoomCompileError(path, message string) error {
	return &ValidationError{Errors: []FieldError{{Path: path, Message: message}}}
}

func axialOffset(c RoomCell, o spatial.HexOrientation) spatial.Position {
	cube := spatial.CubeCoordinate{X: c.Q, Y: -c.Q - c.R, Z: c.R}
	return cube.ToOffsetCoordinateWithOrientation(o)
}

func deriveSingleRoomSeats(cells []spatial.Position, start spatial.Position, monsters map[RoomCell]bool, o spatial.HexOrientation, static *encounter.StaticPlacements) []Seat {
	type seatDist struct {
		seat Seat
		d    int
	}
	out := make([]seatDist, 0, len(cells))
	startCube := spatial.OffsetCoordinateToCubeWithOrientation(start, o)
	for _, c := range cells {
		if c == start {
			out = append(out, seatDist{Seat{At: c}, 0})
			continue
		}
		cube := spatial.OffsetCoordinateToCubeWithOrientation(c, o)
		// monster exclusion is checked by authored axial identity.
		axial := RoomCell{Q: cube.X, R: cube.Z}
		if monsters[axial] {
			continue
		}
		if static.Validate([]spatial.Position{c}) != nil {
			continue
		}
		out = append(out, seatDist{Seat{At: c}, startCube.Distance(cube)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].d != out[j].d {
			return out[i].d < out[j].d
		}
		if out[i].seat.At.X != out[j].seat.At.X {
			return out[i].seat.At.X < out[j].seat.At.X
		}
		return out[i].seat.At.Y < out[j].seat.At.Y
	})
	seats := make([]Seat, len(out))
	for i := range out {
		seats[i] = out[i].seat
		seats[i].Region = ""
	}
	for i := range seats {
		seats[i].Region = ""
	}
	return seats
}

// letsCopy deep-copies a stat block's `lets`: its entries are maps holding
// maps and lists, and a caller holding the compile must not reach the spec
// through any of them. Nil for none.
func letsCopy(lets []map[string]any) []map[string]any {
	if len(lets) == 0 {
		return nil
	}
	out := make([]map[string]any, len(lets))
	for i, entry := range lets {
		if entry == nil {
			continue
		}
		out[i], _ = plainValue(entry).(map[string]any)
	}
	return out
}

// sendersOfSite compiles the site's game tables from its declarations and asks
// the factory, once, for the senders. A nil factory is the world only.
func sendersOfSite(build SendersFor, spec *SingleRoomSpec) (*siteSenders, error) {
	var list []encounter.Sender
	if build != nil {
		declared := make([]MonsterPlacement, 0, len(spec.Room.Gameplay.MonsterDeclarations))
		for _, m := range spec.Room.Gameplay.MonsterDeclarations {
			declared = append(declared, MonsterPlacement{ID: m.ID, MemberID: m.ID})
		}
		var err error
		if list, err = build(gameTablesOf(spec.Games, spec.GameTables, declared)); err != nil {
			return nil, singleRoomCompileError("games", fmt.Sprintf("the senders could not be built: %v", err))
		}
	}
	senders, err := newSiteSenders(list)
	if err != nil {
		return nil, singleRoomCompileError("senders", err.Error())
	}

	return senders, nil
}
