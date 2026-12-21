// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/KirkDiggler/rpg-toolkit/world/journal"
)

// BubbleInitiativeData is one running bubble's initiative totals: the number
// each member who rolled got. A member placed without a roll has none.
type BubbleInitiativeData struct {
	// Totals maps a member of the bubble to its initiative total.
	Totals map[MemberID]int `json:"totals,omitempty"`
}

// EncounterData is the persistent representation of an Encounter.
// Outcome is omitted when the encounter is open; present when closed.
// All leaves (Clock, Intel, Log) embed their Data types verbatim.
// Deciders are NOT persisted; they are re-registered at load.
type EncounterData struct {
	// Discovery holds run attempt/re-arm state; learned facts remain in World.
	Discovery map[MemberID]DiscoveryStateData `json:"discovery,omitempty"`
	// SneakVerdicts is every Stealth verdict, and every armed pair a
	// watcher's arc keeps unseen, by sneaking mover then by watcher (sneak.go,
	// rpg-project#606 R10, R14) — discovery's armed shape.
	// Absent when nobody sneaks, so a run with no sneaker persists
	// byte-identically to one from before sneaking existed. Validated at load:
	// the mover a sneaking player, the watcher a non-player member
	// (ErrInvalidData).
	SneakVerdicts map[MemberID]map[MemberID]SneakVerdictData `json:"sneak_verdicts,omitempty"`
	// SightSweeps is each observer's sight sweep key at its last sweep
	// (sightsweep.go, rpg-project#664): an observer whose key still matches
	// skips its sweep, so a guard who stands still does not re-sweep the
	// floor on every verb. Derived state, never a record of knowledge — the
	// journal holds that — so a blob without it loads, and every observer
	// sweeps once and then holds. An opaque digest; nothing reads inside it.
	SightSweeps map[MemberID]string `json:"sight_sweeps,omitempty"`

	// Given is, for each member, the gives of a line's row that have landed
	// for them (rpg-project#1451), each as the key `owner/option/verdict/row/
	// entry`, sorted: an item or coins is given once to each character in a
	// run. Omitted when nothing was given.
	Given   map[MemberID][]string `json:"given,omitempty"`
	Outcome *OutcomeData          `json:"outcome,omitempty"`
	Clock   clock.TickData        `json:"clock"`
	// Bubbles holds the localized initiative bubbles running in this
	// encounter — zero or more, and zero for any encounter not currently in a
	// fight. Absent in blobs written before this field existed, which load as
	// an empty slice: no bubbles, everyone on the world clock, which is what
	// those encounters meant.
	//
	// A list rather than a single optional bubble because a list grows to N
	// additively. There is no identifier per bubble on purpose — a bubble is
	// reached through a member (R6), never addressed by name.
	Bubbles []clock.TurnData `json:"bubbles,omitempty"`
	// Initiative is each running bubble's initiative totals, one entry per
	// Bubbles entry at the same index (rpg-project#1068). A creature that
	// joins the fight is placed against them. A fight saved without them is
	// refused on load, never loaded as if nobody had rolled.
	Initiative []BubbleInitiativeData `json:"initiative,omitempty"`
	// Lapses is each armed status timer, sorted by application and count,
	// with its due round of world time. Omitted when none is armed.
	Lapses []StatusLapseData `json:"lapses,omitempty"`
	// RollWindows is every open roll window whose roll is a check
	// (rollscene.go): what the roll is for and the scene read when it opened,
	// by the opened beat's seq. Omitted when none is open.
	RollWindows []RollWindowData `json:"roll_windows,omitempty"`
	// Landed is every beat landed for the listeners that no raise has
	// matched yet (wakebeats.go, rpg-project#766 S4), in landing order.
	// Omitted when nothing waits, which is every run whose content authored
	// no recipe: a beat lands only when somebody listens for it.
	Landed []WakeBeatData `json:"landed,omitempty"`
	// Perception is what each member HOLDS — channel-sourced testimony, its
	// currency, and its stamps. Named for mind/perception rather than for
	// play/intel underneath it (rpg-toolkit#1691): the store is perception's
	// business, and this composition stopped knowing it exists. The inner
	// "intel" key inside this value is perception's own shape, which its
	// charter admits is intel's Data verbatim.
	Perception perception.Data `json:"perception"`
	// PerceptionSubjects versions encounter-owned subject qualification. Load
	// refuses any value other than the one this build writes.
	PerceptionSubjects uint32         `json:"perception_subjects,omitempty"`
	Log                record.LogData `json:"log"`
	// SiteHash names the compiled site this encounter runs on (site.go,
	// rpg-project#879 S5): THE SITE IS CONTENT THE RECORD REFERENCES, so the
	// field is never written here. REQUIRED at load, and resolved through the
	// load's [SiteProvider]; a hash the provider cannot resolve fails closed
	// with [ErrUnknownSite]. A blob from before the site tier carried a
	// `field` key and no hash, and is refused by name.
	SiteHash SiteHash     `json:"site_hash"`
	Members  []MemberData `json:"members"`
	// Doors are the field's doors and the state each is in RIGHT NOW
	// (rpg-toolkit#1123). Top level rather than inside Field, beside Members
	// and for the same reason: a door's edges are construction truth but its
	// STATE is world state, and Field is the authored half. Absent in blobs
	// from before doors existed, which load as a field with none — an
	// ordinary field where every opening is a gap nobody can shut, which is
	// exactly what those encounters meant.
	Doors      []DoorData      `json:"doors,omitempty"`
	SightAreas []SightAreaData `json:"sight_areas,omitempty"`
	// Sharing is the party's sharing dial as authored ([FieldInput.Sharing],
	// rpg-project#935). Empty is unmarked and reads as [DefaultSharing], so
	// a blob written before the dial existed loads as shared view and an
	// unmarked run writes no key, the exact bytes every earlier blob has.
	// Load asks the same launch rule Setup does.
	Sharing Sharing `json:"sharing,omitempty"`
	// Journal is the run's ONE record of what happened: every knowledge fact
	// (who has found which concealment, rpg-toolkit#1371, rpg-project#490;
	// who has come to know which fact, rpg-project#375; which pair publicly
	// settled), and every holdings fact (holdings, takings and drops,
	// rpg-project#368, holdings.go), in the order they were appended. The
	// order IS the journal's clock, so one list is what lets load replay a
	// knowledge fact and a holdings fact in the interleaving they happened in
	// and reassign the same sequence numbers.
	//
	// PRESENT WHEN THE FIELD DECLARES A CONCEALMENT, OR WHEN ANYTHING HAS
	// HAPPENED THAT THE JOURNAL RECORDS — a plain dungeon where nobody learned
	// or took anything writes no key at all, and a blob carrying an empty
	// journal for a field that hides nothing is refused at load (a shape this
	// build never writes). Absent on a concealing field is legal and means
	// nothing has happened yet (an occupant of hidden floor in such a blob is
	// pierced at load, so presence holds from frame one for reloads too).
	//
	// The graph the facts fold against is NOT stored: it is construction
	// truth, reseeded from the field and the roster at every load, so it
	// cannot drift from the dungeon — and neither is any stance: a pair's
	// posture is derived from these facts on every question. [MemberInput.Holds]
	// seeds the journal at Setup and is deliberately absent from [MemberData]:
	// re-seeding at load would hand a looted captain back the intel somebody
	// already took off them.
	Journal *JournalData `json:"journal,omitempty"`

	// Reserve is every member held back by an arrival predicate
	// (rpg-project#375, design §3.7; reserve.go): its facts, the cell it
	// will arrive at, and the predicate. PRESENT EXACTLY WHEN SOMETHING IS
	// WAITING — a run with nothing in reserve writes no key at all, the
	// exact bytes every earlier blob has, and a run whose last reserved
	// member has arrived writes none either: the member is on Members from
	// then on, and the `arrived:` fact in Holdings is the only trace of how
	// it got there. Nothing here says "arrived"; nothing needs to.
	Reserve []ReserveData `json:"reserve,omitempty"`

	Endings     []EndingData `json:"endings"`
	EverMembers []MemberID   `json:"ever_members"`
	// Retention is the story-beat window this encounter was built with (see
	// SetupInput.Retention). Persisted so a reloaded encounter keeps the policy
	// it was constructed with rather than silently adopting the package default.
	// Absent in blobs written before #937, which load as zero and therefore take
	// DefaultRetention.
	Retention int `json:"retention,omitempty"`

	// GameStatuses are the statuses only a game gives ([SetupInput.GameStatuses]):
	// omitted when there are none, so a run that has none writes the bytes every
	// earlier run wrote and a run saved before this field loads with none.
	GameStatuses []StatusGrant `json:"game_statuses,omitempty"`

	// Pause is the one walk stopped mid-route because a reactor is being
	// asked about a step — a driven turn or a directed walk, told apart by
	// its Kind (pause.go). PRESENT EXACTLY WHILE A FIGHT IS WAITING ON AN
	// ANSWER, which is a rare and short-lived state, so an encounter that is
	// not waiting writes no key at all. Absent means nothing is paused.
	//
	// THIS IS WHAT MAKES A RESTART BETWEEN THE QUESTION AND THE ANSWER A
	// NON-EVENT. The host's own ledger holds the windows; this holds the walk
	// they interrupted. A pause written by another build is refused at load
	// with [ErrStalePause] — and the keys older builds wrote for the two
	// pauses this replaces are simply not read.
	Pause *PauseData `json:"pause,omitempty"`
}

// OutcomeData is the persistent representation of an Outcome.
type OutcomeData struct {
	Ending  string              `json:"ending"`
	At      uint64              `json:"at,omitempty"`
	Members []MemberOutcomeData `json:"members,omitempty"`
}

// MemberOutcomeData is where a member stood when the encounter closed.
//
// Cell is DUNGEON-ABSOLUTE (rpg-toolkit#1068), mirroring the MemberOutcome it
// persists. MemberData followed it in rpg-toolkit#1106, by the same detectable
// rename and for the same reason.
//
// It is a pointer under a NEW key on purpose. This value changed frame without
// changing type, and a bare pair of numbers cannot be told apart by
// inspection, so a blob written before the flip would have loaded clean and
// reported room-local cells as absolute ones — a party drawn in the wrong room
// by a load that reported success. Renaming "position" to "cell" makes the old
// dialect land nowhere, and its absence is then the signal: REQUIRED at load,
// rejected by name, never defaulted to (0,0) — a legal cell that would invent
// a placement. That is the same call RoomData.Origin makes for a missing
// anchor, and this is Kirk's fail-loudly ruling (2026-08-17) for the one
// persisted shape in this family that could be given a detectable one.
//
// THE REGION IS NOT STORED (rpg-toolkit#1108). It used to be, as "room", and it
// was the last derived spatial fact this module persisted: which region holds a
// member is a function of their cell and the authored field, both of which are
// in the blob already. A stored copy could only ever agree with them or lie, so
// load validation had to check it — a whole branch existing to police a second
// truth. It is re-derived at load through the same [regionAt] every live read
// uses, which is why a reloaded outcome cannot disagree with the one the host
// already saw. Blobs written with the old key still load: the key is ignored
// and the value recomputed, which is the same answer unless it was wrong.
type MemberOutcomeData struct {
	ID   MemberID      `json:"id"`
	Cell *PositionData `json:"cell"`
}

// FieldData is the persistent representation of the encounter's field — the
// AUTHORED regions, props and walls, which is construction truth and the only
// thing worth storing: the canvas they compile into is derived from them, and
// a derived thing that is also stored is a second truth waiting to disagree.
// Every field here mirrors [FieldInput] exactly (rpg-project#256).
type FieldData struct {
	// Canvas is what the field declared about its map: its void and its
	// orientation (rpg-toolkit#1116, #1127). REQUIRED at load, both halves,
	// and written by ToData without omitempty: a declaration that persisted
	// as absence could not be told apart from a blob written before there
	// was one.
	Canvas CanvasData `json:"canvas"`

	// Regions are the authored regions, in authored order. REQUIRED
	// non-empty at load.
	Regions []RegionData `json:"regions"`

	// Scenery is the authored floor nobody stands on, in authored order,
	// with cells in the AUTHORED offset frame ([FieldInput.Scenery],
	// rpg-project#360).
	//
	// NOT REQUIRED AT LOAD, on PropData.Facing's rule: omitted and written
	// as an empty list are the same fact by design, so a blob from before
	// scenery existed simply unmarshals to none — the exact bytes every
	// pre-scenery blob already has — and a dungeon that authors none writes
	// no key at all.
	Scenery []PositionData `json:"scenery,omitempty"`

	// Props are the authored things standing on the floor, in authored
	// order, with cells in the AUTHORED offset frame.
	Props []PropData `json:"props,omitempty"`

	// Placed are the authored footprint placements (issue #1753), in
	// authored order, with geometry in the CANONICAL frame: feet, exactly
	// as [FieldInput.Placed] carries it — the placement is already the
	// compiled geometry and never re-converted on the wire.
	//
	// Scenery's omitempty rule: omitted and written as an empty list are
	// the same fact, so a blob from before placed contributors existed
	// simply loads with none.
	Placed []PlacedPropData `json:"placed,omitempty"`

	// Intel is the authored knowledge records, in authored order
	// (rpg-project#372). Scenery's omitempty rule: omitted and empty are the
	// same fact, so a blob written before intel existed simply loads with
	// none.
	Intel []IntelData `json:"intel,omitempty"`

	// Concealments are the authored concealments, in authored order, with
	// cells in the AUTHORED offset frame ([FieldInput.Concealments],
	// rpg-project#490). Scenery's omitempty rule: omitted and empty are the
	// same fact, so a field that hides nothing writes no key at all.
	Concealments []ConcealmentData `json:"concealments,omitempty"`

	// Exits are the authored ways out, in authored order, with cells in the
	// AUTHORED offset frame ([FieldInput.Exits], rpg-project#368). Scenery's
	// omitempty rule: omitted and empty are the same fact, so a blob written
	// before exits existed simply loads with none.
	Exits []ExitData `json:"exits,omitempty"`

	// Start is the authored way in, with its cell in the AUTHORED offset
	// frame ([FieldInput.Start], rpg-project#374). Omitted when the field
	// declares none — a POINTER rather than a value for the reason
	// [AtlasStart] gives: a zero-valued start is a real dungeon, so absence
	// has to be spelled differently from [0,0] facing nowhere. A blob
	// written before starts were carried loads with none, which is exactly
	// what every stored field had.
	Start *StartData `json:"start,omitempty"`

	// Factions and Dispositions are the authored sides, in authored order
	// (rpg-project#375). Scenery's omitempty rule: omitted and empty are the
	// same fact, so a blob written before factions existed loads with none —
	// the two reserved factions and the one default hostility, which is what
	// every stored run meant.
	Factions     []FactionData     `json:"factions,omitempty"`
	Dispositions []DispositionData `json:"dispositions,omitempty"`

	// Walls are the authored walls, in authored order, with endpoints in the
	// AUTHORED offset frame.
	Walls []BoundaryData `json:"walls,omitempty"`

	// Segments are the authored walls AS LINES, in authored order
	// ([FieldInput.Segments], rpg-project#360). Scenery's omitempty rule:
	// omitted and empty are the same fact, and a blob written before lines
	// existed simply loads with none.
	Segments []SegmentData `json:"segments,omitempty"`

	// StructuralWalls are the authored structural wall definitions
	// ([FieldInput.StructuralWalls], rpg-project#169), in authored order, with
	// their lines and dimensions in the CANONICAL feet frame — the geometry is
	// already the compiled layout and is never re-converted on the wire.
	//
	// Scenery's omitempty rule: omitted and empty are the same fact, so a blob
	// written before this noun existed simply loads with none, and a field that
	// declares none writes no key at all.
	StructuralWalls []StructuralWallData `json:"structural_walls,omitempty"`

	// PropPresentations freeze appearance with this encounter's definitions,
	// never with a character profile or a later edited content key.
	PropPresentations []PropPresentationData `json:"prop_presentations,omitempty"`

	// Sealed is every cell a wall leaves no room to stand in, in the AUTHORED
	// offset frame ([FieldInput.Sealed], rpg-project#360).
	//
	// PERSISTED, NOT RECOMPUTED. The rule that produced it is an area
	// fraction of a clipped hex, which lives in the authoring compiler and
	// nowhere else (design C9): a Load that re-derived it here would be a
	// second implementation of the one rule, free to drift from the compiler
	// that wrote the dungeon. Scenery's omitempty rule again.
	Sealed []PositionData `json:"sealed,omitempty"`

	// Rooms and Connections are TOMBSTONES: the keys the room chain wrote
	// (rpg-toolkit#1106 through #1139), kept solely so a blob carrying either
	// is refused by name rather than loaded as a field with no regions.
	//
	// The precedent (rpg-toolkit#1053/#1068, Kirk's fail-loudly ruling,
	// 2026-08-17) is that a changed shape gets a detectable name so the old
	// dialect lands nowhere. Regions being REQUIRED already makes an old blob
	// fail, but it would fail saying "no regions", which sends whoever reads
	// it to the wrong place; these say which dialect the blob is in.
	//
	// json.RawMessage because nothing decodes them: the only question asked
	// is whether the key was present at all.
	Rooms       json.RawMessage `json:"rooms,omitempty"`
	Connections json.RawMessage `json:"connections,omitempty"`
}

// CanvasData is the persistent representation of [CanvasInput].
//
// Both fields carry the declaration's own word ([VoidKind],
// [OrientationKind]), not an index into a set: a wire form that meant "the
// second kind" would silently reinterpret every old blob the day a third kind
// is added. An absent or unknown word is refused by name at load rather than
// defaulted — see voidFromData and orientationFromData.
type CanvasData struct {
	Void        string `json:"void"`
	Orientation string `json:"orientation"`
}

// RegionData mirrors [RegionInput] exactly to persist construction inputs
// (rpg-project#256). Cells are in the AUTHORED offset frame, as written;
// they are converted at load through the same compileField Setup runs.
//
// Lighting is a pointer under the same rule PropData's flags follow: REQUIRED
// at load, refused by name when absent, never defaulted — a region whose
// light nobody stated is a fact this module may not invent (rpg-toolkit#1033).
type RegionData struct {
	ID        string            `json:"id"`
	Name      string            `json:"name,omitempty"`
	Cells     []PositionData    `json:"cells"`
	Archetype string            `json:"archetype"`
	Lighting  *LightingData     `json:"lighting"`
	Ground    *RegionGroundData `json:"ground,omitempty"`

	// Concealed is a TOMBSTONE: the key a region wrote while a region was
	// the thing that could be hidden (rpg-toolkit#1371 through
	// rpg-project#490), kept solely so a blob carrying it is refused BY
	// NAME rather than loaded as a region whose secret quietly evaporated.
	//
	// FieldData.Rooms' precedent, and the standing fail-loudly ruling
	// behind it (rpg-toolkit#1053/#1068): a changed shape gets a detectable
	// name so the old dialect lands nowhere. A region that said nothing
	// wrote no key, so every blob of an unconcealed region loads unchanged;
	// a blob that hid one says which dialect it is in.
	//
	// json.RawMessage because nothing decodes it: the only question asked is
	// whether the key was present at all.
	Concealed json.RawMessage `json:"concealed,omitempty"`
}

// LightingData is the persistent representation of a [Lighting] block.
// Intensity is a pointer so a persisted 0 and a persisted nothing are
// different facts: REQUIRED at load, refused by name.
type LightingData struct {
	Intensity *float64 `json:"intensity"`
}

// PropData is the persistent representation of a [PropInput].
//
// BOTH FLAGS ARE POINTERS HERE TOO, and for the input's reason rather than a
// mechanical mirror of it: a persisted false and a persisted nothing are
// different facts, and a blob that lost the difference would reload a coffin
// as decoration. Required at load, refused by name, never defaulted.
type PropData struct {
	// ID and Holdable mirror [PropInput.ID] and [PropInput.Holdable]
	// (rpg-project#368). NEITHER IS REQUIRED AT LOAD, on Facing's rule
	// below: omitted and written-as-the-zero-value are the same fact, so a
	// blob from before either existed loads as a nameless prop nobody can
	// pick up — which is exactly what every prop was.
	ID       PropID `json:"id,omitempty"`
	Holdable bool   `json:"holdable,omitempty"`

	// Holds is the intel records this prop carries ([PropInput.Holds],
	// rpg-project#372 R6). Field STRUCTURE, like the record table itself:
	// what a scroll says never changes during a run, and who is holding the
	// scroll is the holdings journal's business.
	//
	// PERSISTED, and it has to be. A host that saves between verbs rebuilds
	// the field from these bytes, so a prop whose records did not survive
	// the round trip would be a scroll that taught the first person to pick
	// it up and nobody after — found by the session seam's own scene, which
	// loads a stored encounter rather than building one in memory.
	Holds []IntelID `json:"holds,omitempty"`

	Ref               string       `json:"ref"`
	At                PositionData `json:"at"`
	BlocksMovement    *bool        `json:"blocks_movement"`
	BlocksLineOfSight *bool        `json:"blocks_line_of_sight"`

	// Facing and Offset mirror [PropInput.Facing] and [PropInput.Offset]
	// (rpg-project#261). NEITHER IS REQUIRED AT LOAD, unlike the two flags
	// above: omitted and written-as-the-zero-value are the same fact by
	// design, so there is no pointer here and no by-name refusal when
	// absent — an old blob simply unmarshals both to their zero values.
	Facing string     `json:"facing,omitempty"`
	Offset [3]float64 `json:"offset"`

	// Arrives is the predicate that brings this prop into the run
	// ([PropInput.Arrives], rpg-project#375). Field STRUCTURE: the author
	// wrote it, and whether the prop has come is the holdings journal's
	// `arrived:` fact, never a flag here. Omitted when the prop stands there
	// from the first frame, so every blob from before arrivals existed reads
	// exactly as it did.
	Arrives *TriggerData `json:"arrives,omitempty"`

	// Options mirrors [PropInput.Options] (rpg-project#569). Field
	// STRUCTURE, persisted for [PropData.Holds]' reason: a host that saves
	// between verbs rebuilds the field from these bytes, and an altar whose
	// lines did not survive the round trip would fall silent after the first
	// save. Omitted when the prop has none.
	Options []OptionData `json:"options,omitempty"`
}

// PlacedPropData is the persistent representation of one [PlacedPropInput]
// (issue #1753).
//
// THE GEOMETRY IS VALUE, NOT POINTER: Origin, LocalOffset and the box's two
// sides are plain floats in the CANONICAL frame, so a blob that carried them
// as absence could be told apart from one that carried (0,0) facing nowhere —
// a real placement — only by the field-level omitempty, which is why the
// whole list is omitted when empty rather than any member of it.
// Facing is REQUIRED only in the sense a float always is: any finite degree
// is legal, and compilePlaced refuses a non-finite one by name at load.
type PlacedPropData struct {
	// ID mirrors [PlacedPropInput.ID]. REQUIRED non-empty at load and
	// refused by name (compilePlaced), because a contributor without a name
	// is a blocker nothing can be told about.
	ID PropID `json:"id"`

	// Placement mirrors [PlacedPropInput.Placement], copied out and back
	// without conversion in either direction.
	Placement PlacementData `json:"placement"`

	// BlocksMovement and BlocksLineOfSight mirror the input's two answers
	// ([PlacedPropInput]). Written without omitempty, on PropData flags'
	// rule: these are plain bools rather than pointers because a placed
	// contributor was BORN with the requirement that it say both — there is
	// no blob from before the flags existed that could have omitted one, so
	// absence cannot mean anything but the zero value.
	BlocksMovement    bool `json:"blocks_movement"`
	BlocksLineOfSight bool `json:"blocks_line_of_sight"`

	// Holdable, Holds and Arrives mirror the three orders a placement can
	// carry ([PlacedPropInput], rpg-toolkit#1854). NONE IS REQUIRED AT LOAD,
	// on [PropData]'s own rule for the same three: omitted and
	// written-as-the-zero-value are the same fact, so a blob from before
	// #1854 loads as a footprint nobody can pick up that is there from the
	// first frame — which is exactly what every placement was.
	//
	// PERSISTED, and Holds has to be, for [PropData.Holds]' reason: a host
	// that saves between verbs rebuilds the field from these bytes, and a
	// placement whose records did not survive the round trip would be a
	// scroll that taught the first person to pick it up and nobody after.
	Holdable bool         `json:"holdable,omitempty"`
	Holds    []IntelID    `json:"holds,omitempty"`
	Arrives  *TriggerData `json:"arrives,omitempty"`

	// Options mirrors [PlacedPropInput.Options], persisted for
	// [PropData.Options]' reason.
	Options []OptionData `json:"options,omitempty"`

	// Item mirrors [PlacedPropInput.Item] (rpg-project#850): the custom item
	// this placement is, as its author wrote it. Omitted when it is none.
	Item *ItemGrant `json:"item,omitempty"`
}

// PlacementData is the persistent representation of a
// [spatial.FootprintPlacement]: the box and its pose, in feet, in the
// canonical plane. Values, never a second authored pose — see
// [PlacedPropData].
type PlacementData struct {
	// Footprint is the placement's rectangle: W across its facing, D along
	// it (spatial's own Box convention — deliberate name swap from the
	// source frame, single-room-play.md §3).
	Footprint FootprintData `json:"footprint"`

	// Origin is where the placement sits in the plane, in feet.
	Origin PositionData `json:"origin"`

	// Facing is the rectangle's facing in degrees.
	Facing float64 `json:"facing"`

	// LocalOffset is the box's offset inside the placement's own axes,
	// before Facing.
	LocalOffset PositionData `json:"local_offset"`
}

// FootprintData is the persistent box: W across, D along.
type FootprintData struct {
	W float64 `json:"w"`
	D float64 `json:"d"`
}

// ReserveData is the persistent representation of one [reservedMember]: a
// member's facts, held for the day it arrives (rpg-project#375, reserve.go).
//
// Every field mirrors [MemberData]'s, with two differences that are the
// point. Cell is where the member WILL arrive — its authored seat or its
// joiner's cell, dungeon-absolute, standable — not a place anybody stands.
// Like MemberData it carries no speed, sight, actions or targeting
// (rpg-project#538); an old blob's keys for them are ignored at load.
// And Holds is here where MemberData deliberately has none: a roster member's
// records live in the journal, seeded when it entered the run, but a reserved
// member has not entered it yet, so the author's placement is still a fact
// about the member and not yet a fact about the run. Arrives is the predicate,
// REQUIRED — a reserve entry with none would be a member waiting for nothing.
type ReserveData struct {
	ID   MemberID   `json:"id"`
	Kind MemberKind `json:"kind"`
	Name string     `json:"name,omitempty"`
	// AppearanceRef retains the authored visual choice before arrival.
	AppearanceRef string `json:"appearance_ref,omitempty"`
	// DefaultActivityRef retains the authored default before arrival.
	DefaultActivityRef string `json:"default_activity_ref,omitempty"`
	// MaterialChannels retains channel intent before arrival, not an observation.
	MaterialChannels []MaterialChannelAdjustmentData `json:"material_channels,omitempty"`
	Cell             PositionData                    `json:"cell"`

	// Options, Table and Temper are [MemberData]'s own keys, kept for a
	// member still waiting to arrive — its facts are the same facts, and
	// losing them across a save would make an arrival speechless, or
	// policyless, for reasons nobody authored.
	//
	// TEMPER IS THE UNDEALT SHAPE HERE, which is the difference between a
	// member on the board and one still waiting: this one's deal has not
	// happened yet. See [UndealtTemperData].
	Options []OptionData            `json:"options,omitempty"`
	Table   map[string][]AnswerData `json:"table,omitempty"`
	Temper  UndealtTemperData       `json:"temper,omitzero"`
	// Behaviors is canonical policy retained while this member is in reserve.
	Behaviors *BehaviorData `json:"behaviors,omitempty"`

	// Recipe recognizes a retired field so it is refused, not silently reset.
	Recipe *machine.Recipe `json:"recipe,omitempty"`
	// BlockingStates is [MemberData.BlockingStates] for a member still
	// waiting, refused at load as the member's are.
	BlockingStates []string `json:"blocking_states,omitempty"`
	// Posts is [MemberData.Posts] for a member still waiting, refused at
	// load as the member's are.
	Posts map[string]PostData `json:"posts,omitempty"`
	// Outcomes is [MemberData.Outcomes] for a member still waiting, refused
	// at load as the member's are.
	Outcomes map[string][]Consequence `json:"outcomes,omitempty"`
	// RoleOutcomes is [MemberData.RoleOutcomes] for a member still waiting,
	// refused at load as the member's are.
	RoleOutcomes map[string]map[string][]Consequence `json:"role_outcomes,omitempty"`

	BlocksMovement bool        `json:"blocks_movement,omitempty"`
	Faction        FactionID   `json:"faction,omitempty"`
	Holds          []IntelID   `json:"holds,omitempty"`
	Arrives        TriggerData `json:"arrives"`

	// Equipment is [MemberData.Equipment] for a member still waiting to
	// arrive: its facts are the same facts, and a save must not lose them.
	Equipment []ItemGrant `json:"equipment,omitempty"`

	// Facing is the way the waiting member will face when it arrives —
	// [MemberData.Facing]'s key and rule, kept across a save for the same
	// reason as its other facts.
	Facing *float64 `json:"facing,omitempty"`
}

// IntelData is the persistent representation of one authored knowledge
// record — [IntelRecord]. Field STRUCTURE, not state: what a record reveals
// never changes during a run, and who holds it lives in the holdings journal.
type IntelData struct {
	ID IntelID `json:"id"`

	// Concealment is what the record reveals, when that is a secret. One
	// key per target, omitted when unset — the same shape [RevealTargets]
	// has, and a persisted record naming a target this build does not know
	// is refused at load rather than carried.
	//
	// It was `door` until the concealment primitive landed
	// (rpg-project#490): a blob carrying the old key simply loads as a
	// record that reveals nothing, which compileIntel refuses by name at the
	// record, and the field's own `concealed` tombstones
	// ([RegionData.Concealed], [DoorData.Concealed]) refuse such a blob
	// before it ever gets here.
	Concealment ConcealmentID `json:"concealment,omitempty"`

	// Fact is what the record reveals, when that is a fact
	// (rpg-project#375) — the second key, under the same rule.
	Fact FactID `json:"fact,omitempty"`
}

// FactionData is the persistent representation of a [FactionInput]: field
// STRUCTURE, like the record table — who belongs to it is each member's own
// row, and what it knows is the journal's.
type FactionData struct {
	ID   FactionID `json:"id"`
	Mind MemberID  `json:"mind,omitempty"`
}

// DispositionData is the persistent representation of a [DispositionInput].
// Structure again: the DECLARED stance and the predicate that ends it. The
// stance a pair holds right now is never here — it is derived on every load
// from these and the journal's facts (design §3.4), so a saved run and a
// fresh fold cannot disagree about who is fighting whom.
type DispositionData struct {
	Between []FactionID  `json:"between"`
	Stance  string       `json:"stance"`
	Until   *TriggerData `json:"until,omitempty"`

	// Then is a ONE-STEP until's [UntilStep.Then], omitted when empty so a
	// disposition written before it existed persists byte for byte as it
	// did.
	Then string `json:"then,omitempty"`

	// Steps is an until of MORE THAN ONE step, in order (rpg-project#717).
	// A one-step until persists as Until and Then, the shape every saved run
	// before the list has, so a blob never carries both.
	Steps []UntilStepData `json:"steps,omitempty"`
}

// UntilStepData is the persistent representation of one [UntilStep].
type UntilStepData struct {
	When TriggerData `json:"when"`
	Then string      `json:"then,omitempty"`
}

// TriggerData is the persistent representation of one [Trigger] — the
// predicate grammar on the wire (rpg-project#375). Kind is one of
// reached_position, external, member_down, exited_holding, round, fact,
// stance, holds, left, not (its inner in Not) and recognized (its topic, rpg-project#928), and the other fields are populated per kind exactly as
// [EndingData]'s own are; a disposition's until persists as one of these,
// an ending is one of these plus its key, and an option's requirement is a
// fact or a holds (rpg-project#569) — `holds` naming its prop in Item.
type TriggerData struct {
	Kind    string        `json:"kind"`
	At      *PositionData `json:"at,omitempty"`
	Member  MemberID      `json:"member,omitempty"`
	Exit    ExitID        `json:"exit,omitempty"`
	Item    PropID        `json:"item,omitempty"`
	Round   int           `json:"round,omitempty"`
	Fact    FactID        `json:"fact,omitempty"`
	Between []FactionID   `json:"between,omitempty"`
	Stance  string        `json:"stance,omitempty"`

	// Not is a `not` trigger's one inner predicate (rpg-project#719), kind
	// "not"; written only for that kind.
	Not *TriggerData `json:"not,omitempty"`

	// Topic is a `recognized` trigger's topic (rpg-project#928); written
	// only for that kind.
	Topic TopicID `json:"topic,omitempty"`

	// As is a `recognized` trigger's value (rpg-project#1007); written only
	// for that kind, and only when it asks for one.
	As string `json:"as,omitempty"`

	// Anyone is a `recognized` trigger asking about anybody, not about "me"
	// (rpg-project#989); written only for that kind, and only when true. A
	// blob without it is a note about "me".
	Anyone bool `json:"anyone,omitempty"`

	// Has is a `has` trigger's key (rpg-project#1448): the item's id or the
	// coin amount as written; written only for that kind, so a blob that
	// requires nothing carried is byte-identical to one from before it.
	Has HasKey `json:"has,omitempty"`
}

// triggerDataFrom renders a trigger for the blob — ONE switch for endings and
// dispositions alike, so the two cannot spell a kind differently.
func triggerDataFrom(t Trigger) TriggerData {
	switch t := t.(type) {
	case TriggerReachedPosition:
		return TriggerData{
			Kind: "reached_position", At: &PositionData{X: t.Position.X, Y: t.Position.Y}, Member: t.Member,
		}
	case TriggerExternal:
		return TriggerData{Kind: "external"}
	case TriggerMemberDown:
		return TriggerData{Kind: "member_down", Member: t.Member}
	case TriggerExitedHolding:
		return TriggerData{Kind: "exited_holding", Exit: t.Exit, Item: t.Item}
	case TriggerRound:
		return TriggerData{Kind: "round", Round: t.Round}
	case TriggerFact:
		return TriggerData{Kind: "fact", Fact: t.Fact}
	case TriggerStance:
		return TriggerData{Kind: "stance", Between: []FactionID{t.Between[0], t.Between[1]}, Stance: string(t.Stance)}
	case TriggerHolds:
		return TriggerData{Kind: "holds", Item: t.Prop}
	case TriggerSpokenToHolds:
		return TriggerData{Kind: "spoken_to_holds", Item: t.Prop}
	case TriggerLeft:
		return TriggerData{Kind: "left", Exit: t.Exit}
	case TriggerNot:
		inner := triggerDataFrom(t.Inner)
		return TriggerData{Kind: "not", Not: &inner}
	case TriggerRecognized:
		return TriggerData{Kind: "recognized", Topic: t.Topic, As: t.As, Anyone: t.Anyone}
	case TriggerHas:
		return TriggerData{Kind: "has", Has: t.Key}
	}
	return TriggerData{}
}

// triggerFromData resolves a persisted trigger back to the runtime one,
// refusing a kind this build does not write, a positional trigger with no
// cell, and a stance that does not name two factions — the trust boundary
// for the predicate half of the blob, for endings and dispositions alike.
func triggerFromData(td TriggerData) (Trigger, error) {
	switch td.Kind {
	case "reached_position":
		if td.At == nil {
			return nil, fmt.Errorf(
				"reached_position has no at — a room-local target from before rpg-project#256, recreate the save: %w",
				ErrNoEnding)
		}
		return TriggerReachedPosition{Position: spatial.Position{X: td.At.X, Y: td.At.Y}, Member: td.Member}, nil
	case "external":
		return TriggerExternal{}, nil
	case "member_down":
		return TriggerMemberDown{Member: td.Member}, nil
	case "exited_holding":
		return TriggerExitedHolding{Exit: td.Exit, Item: td.Item}, nil
	case "round":
		return TriggerRound{Round: td.Round}, nil
	case "fact":
		return TriggerFact{Fact: td.Fact}, nil
	case "stance":
		if len(td.Between) != 2 {
			return nil, fmt.Errorf("stance names %d factions, and a stance is between two: %w", len(td.Between), ErrNoEnding)
		}
		return TriggerStance{Between: [2]FactionID{td.Between[0], td.Between[1]}, Stance: Stance(td.Stance)}, nil
	case "holds":
		return TriggerHolds{Prop: td.Item}, nil
	case "spoken_to_holds":
		return TriggerSpokenToHolds{Prop: td.Item}, nil
	case "left":
		return TriggerLeft{Exit: td.Exit}, nil
	case "recognized":
		return TriggerRecognized{Topic: td.Topic, As: td.As, Anyone: td.Anyone}, nil
	case "has":
		return TriggerHas{Key: td.Has}, nil
	case "not":
		if td.Not == nil {
			return nil, fmt.Errorf("not names nothing to negate: %w", ErrNoEnding)
		}
		inner, err := triggerFromData(*td.Not)
		if err != nil {
			return nil, fmt.Errorf("not: %w", err)
		}
		return TriggerNot{Inner: inner}, nil
	default:
		return nil, fmt.Errorf("unknown trigger kind %q: %w", td.Kind, ErrNoEnding)
	}
}

// ExitData is the persistent representation of one authored way out —
// [FieldExit], with its cell in the AUTHORED offset frame.
type ExitData struct {
	ID ExitID       `json:"id"`
	At PositionData `json:"at"`
}

// StartData is the persistent representation of the authored way in —
// [FieldStart], with its cell in the AUTHORED offset frame.
//
// The facing is omitempty because empty is a FACT here, not a gap: an author
// who stated no direction and a blob that predates facings say the same
// thing, and both should read as "open the camera however you opened it
// before".
type StartData struct {
	At     PositionData `json:"at"`
	Facing string       `json:"facing,omitempty"`
}

// PositionData is the persistent representation of spatial.Position.
type PositionData struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// BoundaryData is the persistent representation of spatial.Boundary.
type BoundaryData struct {
	From              PositionData `json:"from"`
	To                PositionData `json:"to"`
	BlocksMovement    bool         `json:"blocks_movement,omitempty"`
	BlocksLineOfSight bool         `json:"blocks_line_of_sight,omitempty"`

	// Height is the authored wall-height multiplier; 0 = not authored =
	// standard height ([WallInput.Height]). omitempty is safe for exactly
	// that reason: an absent key and an authored 0 cannot both exist — 0 is
	// not an authorable value ([1, 3] bounds) — so absent always means "not
	// authored," never a lost fact.
	Height float64 `json:"height,omitempty"`
}

// SegmentData is the persistent representation of [SegmentInput]: one authored
// wall as the line it is.
type SegmentData struct {
	// Name is the author's word for the wall.
	Name string `json:"name,omitempty"`

	// From and To are the wall's ends in FRACTIONAL axial — halves, since a
	// wall ends at a side midpoint or a centre.
	From AxialPointData `json:"from"`
	To   AxialPointData `json:"to"`

	// Height is the authored wall-height multiplier; BoundaryData.Height's
	// contract and its omitempty reasoning exactly.
	Height float64 `json:"height,omitempty"`

	// Footprint is every floor cell the wall passes through, in the AUTHORED
	// offset frame, in order along the wall.
	Footprint []PositionData `json:"footprint,omitempty"`

	// DoorIDs is every door standing in this wall.
	DoorIDs []DoorID `json:"door_ids,omitempty"`
}

// AxialPointData is the persistent representation of [AxialPointF]. Written
// without omitempty: a wall end at axial 0 is an ordinary place to be, and an
// absent coordinate would be indistinguishable from it.
type AxialPointData struct {
	Q float64 `json:"q"`
	R float64 `json:"r"`
}

// StructuralWallData is the persistent representation of a
// [StructuralWallInput]: a stable identity, an opaque appearance reference, a
// canonical-feet line with its assembled dimensions, and the openings cut into
// it.
//
// The endpoints and dimensions are written without omitempty because zero is an
// ordinary canonical value (a wall may start at the origin and sit at the floor
// with no elevation), so absence and zero have to be told apart by the shape.
// Openings omit when there are none, which is the same fact as an absent list.
type StructuralWallData struct {
	ID                string                          `json:"id"`
	Ref               string                          `json:"ref"`
	From              PositionData                    `json:"from"`
	To                PositionData                    `json:"to"`
	Height            float64                         `json:"height"`
	Thickness         float64                         `json:"thickness"`
	Elevation         float64                         `json:"elevation"`
	Openings          []StructuralOpeningData         `json:"openings,omitempty"`
	MaterialOverrides []MaterialOverrideData          `json:"material_overrides,omitempty"`
	MaterialChannels  []MaterialChannelAdjustmentData `json:"material_channels,omitempty"`
	FaceFinishes      []WallFaceFinishData            `json:"face_finishes,omitempty"`
	Sections          []WallSectionData               `json:"sections,omitempty"`
}

// StructuralOpeningData is the persistent representation of a
// [StructuralOpeningInput]: its identity, its centre along the line and its
// width, all canonical feet, plus its optional bound door.
type StructuralOpeningData struct {
	ID       string                     `json:"id"`
	Position float64                    `json:"position"`
	Width    float64                    `json:"width"`
	Door     *StructuralDoorBindingData `json:"door,omitempty"`
}

// StructuralDoorBindingData is the persistent representation of a
// [StructuralDoorBindingInput]: the two existing world identities it ties
// together and the resolved visual opening endpoints, in canonical feet.
type StructuralDoorBindingData struct {
	FramePresentation *DoorFramePresentationData `json:"frame_presentation,omitempty"`
	PlacedID          string                     `json:"placed_id"`
	DoorID            string                     `json:"door_id"`
	Ref               string                     `json:"ref"`
	From              PositionData               `json:"from"`
	To                PositionData               `json:"to"`
}

// DoorData is the persistent representation of a door: what it is called,
// where it stands, and the state it is in right now.
//
// State carries the declaration's own word ([DoorStateKind]) rather than an
// index, for CanvasData.Void's reason: a wire form meaning "the third kind"
// would silently reinterpret every old blob the day a fourth is added. Absent
// or unknown is refused by name at load, never defaulted — see doorFromData.
//
// Lock is present exactly when State is "locked", and its absence there is a
// defect rather than a lock with no DC. Both halves are checked: a lock on an
// unlocked door is as wrong as a locked door with none.
type DoorData struct {
	ID    string     `json:"id"`
	Edges []EdgeData `json:"edges"`
	State string     `json:"state"`
	Lock  *LockData  `json:"lock,omitempty"`

	// Placement is the door's FOOTPRINT when it stands as one rather than
	// in crossings (rpg-project#485, R1) — [PlacementData], the same shape
	// a placed prop persists its geometry as.
	//
	// ABSENT FOR AN EDGE DOOR, which is every door in every blob written
	// before footprint doors existed, so those blobs load unchanged. A door
	// carries exactly one geometry: present here means `edges` is empty,
	// and the shared validator refuses any other combination at load
	// exactly as it refuses it at construction.
	//
	// IT HAS TO BE HERE. A footprint door's blocking is measured from this
	// rectangle on every read, so a blob that dropped it would load a door
	// that names a state and stops nothing — a closed door somebody walks
	// through after a save.
	Placement *PlacementData `json:"placement,omitempty"`

	// Opened is [DoorInput.Opened], the fact the door teaches when it
	// becomes open (rpg-project#569 R12). Absent for a door that teaches
	// nothing, which is every door in every blob written before R12, so
	// those blobs load unchanged.
	Opened FactID `json:"opened,omitempty"`

	// Concealed is a TOMBSTONE, [RegionData.Concealed]'s twin on the other
	// retired flag: the key a door wrote while a door carried its own find
	// check, kept solely so a blob carrying it is refused BY NAME rather
	// than loaded as a door whose secret quietly evaporated
	// (rpg-project#490). A door that was never hidden wrote no key, so every
	// such blob loads unchanged.
	Concealed json.RawMessage `json:"concealed,omitempty"`
}

// ConcealmentData is the persistent representation of a [ConcealmentInput]:
// the checks, the optional passive tell, and the three lists of what it
// hides. Cells are in the AUTHORED offset frame, as written; they are
// converted at load through the same compileField Setup runs.
//
// Checks is written without omitempty — a concealment with no way to find it
// is refused at both seams, so an absent list is a defect rather than a
// shorter spelling, and the blob says which. Notice keeps nil-vs-empty the
// way [ConcealmentInput.Notice] does: omitted is "no passive tell", and a
// written empty list is the defect both seams refuse.
type ConcealmentData struct {
	// Attempts freezes the effective policy. Nil is a pre-policy snapshot and
	// resolves through the same defaults as omitted authored configuration.
	Attempts *DiscoveryPolicy    `json:"attempts,omitempty"`
	ID       string              `json:"id"`
	Checks   []CheckApproachData `json:"checks"`
	Notice   []CheckApproachData `json:"notice,omitempty"`
	Cells    []PositionData      `json:"cells,omitempty"`
	Doors    []string            `json:"doors,omitempty"`
	Props    []string            `json:"props,omitempty"`
}

// EdgeData is the persistent representation of a [DoorEdge]: one crossing,
// both cells dungeon-absolute.
type EdgeData struct {
	From PositionData `json:"from"`
	To   PositionData `json:"to"`
}

// LockData is the persistent representation of a [Lock]: the approach list,
// wholesale. It reshaped in place from a flat dc/ability/tool when the
// multi-approach ruling landed (rpg-project#350) — free under the pin
// system pre-adoption, no migration, per the standing precedent
// (rpg-toolkit#1053/#1068: fail loudly on a shape this build does not speak).
type LockData struct {
	Approaches []CheckApproachData `json:"approaches"`
}

// CheckApproachData is the persistent representation of a [CheckApproach].
// Ability and Tool are opaque host/rulebook refs this module never looks
// inside, so they persist verbatim and omit when empty.
type CheckApproachData struct {
	Ability string `json:"ability,omitempty"`
	Tool    string `json:"tool,omitempty"`
	DC      int    `json:"dc"`
	Key     string `json:"key,omitempty"`
}

// JournalData is the persistent representation of the run's journal: the
// facts, and nothing else — see [EncounterData.Journal] for why the graph is
// reseeded rather than stored and why one list.
type JournalData struct {
	// Facts are every persisted fact in append order. Order IS the journal's
	// clock (facts fold in sequence, and a later fact about the same subject
	// supersedes an earlier one), so load replays them in this order and the
	// reassigned sequence numbers come out identical.
	Facts []FactData `json:"facts"`
}

// journalEntry is one stored fact with its place in [JournalData.Facts], so a
// validator that sees only one kind's facts still names the fact by its place
// in the whole list.
type journalEntry struct {
	at   int
	fact FactData
}

// splitJournal separates a stored journal's facts by the validator that owns
// them, each in stored order: the holdings kinds ([isHoldingsKind]) and every
// other kind, which the world's validator judges. It only sorts for
// validation; replay walks the one list.
func splitJournal(data *JournalData) (world, held []journalEntry) {
	for i, fd := range data.Facts {
		if isHoldingsKind(fd.Kind) {
			held = append(held, journalEntry{at: i, fact: fd})
		} else {
			world = append(world, journalEntry{at: i, fact: fd})
		}
	}
	return world, held
}

// journalDataFrom renders the journal for the blob, every persisted fact in
// append order — the knowledge kinds and the holdings kinds interleaved as they
// happened. It is nil when the field hides nothing and nothing has happened.
func journalDataFrom(w *encounterWorld) *JournalData {
	var out *JournalData
	if w.conceals() {
		out = &JournalData{Facts: []FactData{}}
	}
	for _, f := range w.log.All() {
		if !isWorldKind(string(f.Kind)) && !isHoldingsKind(string(f.Kind)) {
			continue
		}
		if out == nil {
			out = &JournalData{Facts: []FactData{}}
		}
		out.Facts = append(out.Facts, factDataFrom(f))
	}
	return out
}

// factDataFrom renders one journal fact for the blob, the audience always a
// list — an absent key and an empty list are different facts to a reader.
func factDataFrom(f journal.Fact) FactData {
	audience := make([]string, 0, len(f.Audience))
	for _, id := range f.Audience {
		audience = append(audience, string(id))
	}
	return FactData{
		Kind:     string(f.Kind),
		Actor:    string(f.Actor),
		Subject:  string(f.Subject),
		Audience: audience,
		Detail:   f.Outcome.Detail,
	}
}

// validateHoldingsFacts is THE TRUST BOUNDARY for the holdings journal —
// [validateWorldFacts]'s job, one journal over (Copilot, PR #1497 review).
//
// The concealment world validated its facts and this one did not, which left
// a real hole rather than a theoretical one: a `dropped:` fact naming a cell
// off the floor puts a prop in the void in every atlas, and a `holds:prop:`
// fact naming an actor who was never a member gives the run's artifact to a
// ghost, so the ending can never fire and no living member can pick it up.
// Both are silent. Loading is where bytes stop being somebody else's problem.
//
// Four things are checked, and nothing else is: a kind this build mints, a
// prop or intel record this field declares, an actor this encounter has ever
// had, and a drop cell that is floor. What a fold MEANS is not re-derived here — that
// is holdings.go's, and a second copy of it would be a second thing to be
// wrong.
func validateHoldingsFacts(facts []journalEntry, f *field, everMembers []MemberID) error {
	// BOTH KINDS OF PROP (rpg-toolkit#1854). A placed footprint is held,
	// dropped and arrives through these same facts, so a boundary that knew
	// only the cell prop list would refuse every save of a run in which somebody
	// picked one up — which is what it did, caught on the #1854 walk when a
	// held placed letter turned the camp and the dissolve reloaded the world.
	// The id namespace is shared by construction (compilePlaced refuses a
	// collision), so one set cannot hide two things.
	props := make(map[PropID]bool, len(f.props)+len(f.placed))
	arrivals := make(map[PropID]bool, len(f.props)+len(f.placed))
	for _, p := range f.props {
		if p.ID != "" {
			props[p.ID] = true
			if p.Arrives != nil {
				arrivals[p.ID] = true
			}
		}
	}
	for i := range f.placed {
		p := &f.placed[i]
		props[p.id] = true
		if p.arrives != nil {
			arrivals[p.id] = true
		}
	}
	members := make(map[string]bool, len(everMembers))
	for _, id := range everMembers {
		members[string(id)] = true
	}

	for _, entry := range facts {
		i, fd := entry.at, entry.fact
		// AN ARRIVAL IS ITS OWN SHAPE (rpg-project#375, reserve.go): the
		// actor is the thing that arrived — a prop, which is no member, or a
		// member the run has since had — the subject says which, and the
		// cell is floor of the kind that thing can stand on. Checked before
		// the member rule below, which is about holders.
		if strings.HasPrefix(fd.Kind, arrivedPrefix) {
			id, at, ok := parseArrived(fd.Kind)
			if !ok {
				return fmt.Errorf("holdings fact %d names kind %q, which is not an arrival this build writes: %w",
					i, fd.Kind, ErrInvalidData)
			}
			if fd.Actor != id {
				return fmt.Errorf("holdings fact %d is the arrival of %q and names actor %q: %w", i, id, fd.Actor, ErrInvalidData)
			}
			if len(fd.Audience) > 0 {
				return fmt.Errorf("holdings fact %d is an arrival with an audience — this module writes arrivals on the truth grain: %w",
					i, ErrInvalidData)
			}
			switch journal.EntityID(fd.Subject) {
			case propSubject(id):
				if !arrivals[id] {
					return fmt.Errorf("holdings fact %d is the arrival of prop %q, which this field does not place with a predicate: %w",
						i, id, ErrInvalidData)
				}
				if !f.isFloor(at) {
					return fmt.Errorf("holdings fact %d lands prop %q at [%g,%g], which is not floor: %w",
						i, id, at.X, at.Y, ErrInvalidData)
				}
			case memberSubject(MemberID(id)):
				if !members[id] {
					return fmt.Errorf("holdings fact %d is the arrival of member %q, who is no member this encounter has ever had: %w",
						i, id, ErrInvalidData)
				}
				if !f.isStandable(at) {
					return fmt.Errorf("holdings fact %d lands member %q at [%g,%g], where nobody can stand: %w",
						i, id, at.X, at.Y, ErrInvalidData)
				}
			default:
				return fmt.Errorf("holdings fact %d is an arrival whose subject %q is neither a prop nor a member: %w",
					i, fd.Subject, ErrInvalidData)
			}
			continue
		}

		if fd.Actor == "" || !members[fd.Actor] {
			return fmt.Errorf("holdings fact %d actor %q is no member this encounter has ever had: %w",
				i, fd.Actor, ErrInvalidData)
		}
		// Audienced to the holder alone since rpg-project#375, and to nobody
		// in a blob from before — both are this module's own shapes; any
		// other audience is an edited blob.
		if len(fd.Audience) > 0 && (len(fd.Audience) != 1 || fd.Audience[0] != fd.Actor) {
			return fmt.Errorf(
				"holdings fact %d is audienced to somebody other than its actor — this module never writes that shape: %w",
				i, ErrInvalidData)
		}

		kind := fd.Kind
		switch {
		case strings.HasPrefix(kind, holdsIntelPrefix):
			// EXTENDED FOR THE RECORD (rpg-project#372, design §3). The fact
			// names a record now, so this asks the field's intel table
			// rather than its door list — a holding naming a record nobody
			// declared would resolve to nothing at transfer time and reveal
			// silently nothing, which is the quiet corruption this boundary
			// exists to refuse.
			id := strings.TrimPrefix(kind, holdsIntelPrefix)
			if _, declared := f.intelByID[id]; !declared {
				return fmt.Errorf("holdings fact %d holds intel %q, which this field does not declare: %w",
					i, id, ErrInvalidData)
			}
		case strings.HasPrefix(kind, holdsPropPrefix):
			if id := strings.TrimPrefix(kind, holdsPropPrefix); !props[id] {
				return fmt.Errorf("holdings fact %d holds prop %q, which this field does not place: %w",
					i, id, ErrInvalidData)
			}
		case strings.HasPrefix(kind, heldPrefix):
			if id := strings.TrimPrefix(kind, heldPrefix); !props[id] {
				return fmt.Errorf("holdings fact %d picks up prop %q, which this field does not place: %w",
					i, id, ErrInvalidData)
			}
		case strings.HasPrefix(kind, relocatedPrefix):
			// A MEMBER SET DOWN ELSEWHERE (relocate.go): the actor is the
			// member, the subject says so, and the cell is one a member can
			// stand on.
			id, at, ok := parseRelocated(kind)
			if !ok {
				return fmt.Errorf("holdings fact %d names kind %q, which is not a relocation this build writes: %w",
					i, kind, ErrInvalidData)
			}
			if fd.Actor != string(id) || journal.EntityID(fd.Subject) != memberSubject(id) {
				return fmt.Errorf("holdings fact %d relocates %q and names actor %q, subject %q: %w",
					i, id, fd.Actor, fd.Subject, ErrInvalidData)
			}
			if !f.isStandable(at) {
				return fmt.Errorf("holdings fact %d sets member %q down at [%g,%g], where nobody can stand: %w",
					i, id, at.X, at.Y, ErrInvalidData)
			}
		case strings.HasPrefix(kind, droppedPrefix):
			id, at, ok := parseDropped(kind)
			if !ok {
				return fmt.Errorf("holdings fact %d names kind %q, which is not a drop this build writes: %w",
					i, kind, ErrInvalidData)
			}
			if !props[id] {
				return fmt.Errorf("holdings fact %d drops prop %q, which this field does not place: %w",
					i, id, ErrInvalidData)
			}
			// FLOOR, not standable: a prop may sit on any floor, scenery
			// included ([PropInput]'s own rule), and a cell off the floor
			// would put the thing in the void on every map.
			if !f.isFloor(at) {
				return fmt.Errorf("holdings fact %d drops prop %q at [%g,%g], which is not floor: %w",
					i, id, at.X, at.Y, ErrInvalidData)
			}
		default:
			return fmt.Errorf("holdings fact %d names kind %q, which this build does not mint: %w",
				i, kind, ErrInvalidData)
		}
	}
	return nil
}

// replayJournal restores the one journal from the blob, every fact in the
// stored order — knowledge and holdings interleaved exactly as they were
// appended, so the journal reassigns the same sequence numbers and a fold over
// the reloaded world answers exactly what the saved one did.
func replayJournal(w *encounterWorld, data *JournalData) error {
	for i, fd := range data.Facts {
		audience := make(journal.Audience, 0, len(fd.Audience))
		for _, id := range fd.Audience {
			audience = append(audience, journal.EntityID(id))
		}
		if _, err := w.log.Append(journal.Fact{
			Kind:     journal.Kind(fd.Kind),
			Actor:    journal.EntityID(fd.Actor),
			Subject:  journal.EntityID(fd.Subject),
			Audience: audience,
			Outcome:  journal.Outcome{Detail: fd.Detail},
		}); err != nil {
			return fmt.Errorf("journal fact %d (%q): %w: %w", i, fd.Kind, ErrInvalidData, err)
		}
	}
	return nil
}

// FactData is the persistent representation of one journal fact, exactly as
// this composition writes them: a minted knowledge kind, the learner as
// actor and sole audience, the concealed entity as subject, and the cause as
// detail. Persisted verbatim and validated at load against the kinds this
// field's concealed structure mints — a fact naming a kind this dungeon
// cannot produce is a blob from some other dungeon, refused by name.
type FactData struct {
	Kind     string   `json:"kind"`
	Actor    string   `json:"actor"`
	Subject  string   `json:"subject,omitempty"`
	Audience []string `json:"audience"`
	Detail   string   `json:"detail,omitempty"`
}

// validateWorldFacts rejects persisted world facts this field cannot have
// produced, before any construction begins (R5). The check is exact, not
// permissive, so any other shape means the blob was edited and is refused by
// name rather than loaded as something nobody here ever minted (the
// idle-bubble precedent in this file, applied to the world; PR #1373 review,
// Minor 2).
//
// TWO SHAPES, because the one journal now carries two kinds of world fact:
//
//   - KNOWLEDGE (`known:`) — a minted knowledge kind, its entity as subject
//     (the learner, for a fact), a member this encounter has ever had as
//     actor, audienced to that actor alone.
//   - A PAIR'S PUBLIC TURN (`settled:`, rpg-project#493) — a kind minted for
//     a pair this field can actually turn, actor and subject both that
//     pair's first side, audienced to the two factions and nobody else.
//
// facts is every fact id the field can mention ([mintedFactIDs]): a
// `known:fact:<id>` naming another dungeon's fact is refused exactly as a
// door of another dungeon is. turnable is [turnablePairsOf], and it refuses
// the same way: a blob claiming an allied pair turned hostile is claiming
// something this field has no machinery for.
func validateWorldFacts(
	entries []journalEntry, floor *field, facts []FactID,
	turnable []factionPair, everMembers []MemberID,
) error {
	// kind -> the subject that kind's writer always records; "" for a fact
	// kind, whose subject is its own actor.
	minted := make(map[string]string)
	for i := range floor.concealments {
		id := floor.concealments[i].id
		minted[string(concealmentKnownKind(id))] = string(concealmentEntityID(id))
	}
	for _, id := range facts {
		minted[string(factKnownKind(id))] = ""
	}
	// The retired whole-room kind still loads, and teaches nothing
	// ([legacyRoomKnownPrefix]); its shape is judged as it always was.
	for _, region := range floor.regions {
		minted[string(legacyRoomKnownKind(region.ID))] = ""
	}
	minted[string(cellsKnownKind)] = ""
	settled := make(map[string]factionPair, 2*len(turnable))
	for _, pair := range turnable {
		for _, to := range floor.settledStancesOf(pair) {
			settled[string(settledKind(to, pair))] = pair
		}
	}
	members := make(map[string]bool, len(everMembers))
	for _, id := range everMembers {
		members[string(id)] = true
	}

	for _, entry := range entries {
		i, f := entry.at, entry.fact
		if pair, turns := settled[f.Kind]; turns {
			if err := validateSettledFact(i, f, pair); err != nil {
				return err
			}
			continue
		}
		subject, mints := minted[f.Kind]
		if f.Kind == "" || !mints {
			return fmt.Errorf("world fact %d names kind %q, which this field's structure does not mint: %w",
				i, f.Kind, ErrInvalidData)
		}
		if subject == "" {
			subject = f.Actor
		}
		if f.Subject != subject {
			return fmt.Errorf("world fact %d subject %q does not match its kind (want %q): %w",
				i, f.Subject, subject, ErrInvalidData)
		}
		if f.Actor == "" || !members[f.Actor] {
			return fmt.Errorf("world fact %d actor %q is no member this encounter has ever had: %w",
				i, f.Actor, ErrInvalidData)
		}
		if len(f.Audience) != 1 || f.Audience[0] != f.Actor {
			return fmt.Errorf(
				"world fact %d is not audienced to exactly its actor — this module never writes that shape: %w",
				i, ErrInvalidData)
		}
		if f.Kind == string(cellsKnownKind) {
			if err := validateCellsKnown(i, f, floor); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateCellsKnown is the payload half of a `known:cells` fact: a decodable
// cell list — row runs or the legacy one-per-cell form, decoded as the fold
// decodes them ([decodeCellsKnown]) — that names only this field's floor. A
// cell off the map would put knowledge of nothing into somebody's atlas
// fold, which is the void-cell precedent `dropped:` facts already refuse.
// Runs are counted before they are listed: a fact can name no more cells than
// the floor holds, so a span of a billion cells is refused unexpanded.
func validateCellsKnown(i int, f FactData, floor *field) error {
	cells, err := decodeCellsKnown(f.Detail, len(floor.cells))
	if err != nil {
		return fmt.Errorf("world fact %d is a known:cells fact whose cells do not decode (%v): %w", i, err, ErrInvalidData)
	}
	if len(cells) == 0 {
		return fmt.Errorf("world fact %d is a known:cells fact that teaches no cell: %w", i, ErrInvalidData)
	}
	for _, cell := range cells {
		if !floor.isFloor(cell) {
			return fmt.Errorf("world fact %d teaches cell %v, which is not this field's floor: %w", i, cell, ErrInvalidData)
		}
	}
	return nil
}

// validateSettledFact is the shape half of [validateWorldFacts] for a pair's
// public turn: actor and subject are the pair's first side, and the audience
// is exactly the two factions, in the pair's own normalized order
// ([encounterWorld.settlePair] writes nothing else).
func validateSettledFact(i int, f FactData, pair factionPair) error {
	side := string(factionEntityID(pair.a))
	if f.Actor != side || f.Subject != side {
		return fmt.Errorf("world fact %d settles %s and names %q — a turn is written by its pair (want %q): %w",
			i, pair, f.Actor, side, ErrInvalidData)
	}
	want := []string{string(factionEntityID(pair.a)), string(factionEntityID(pair.b))}
	if len(f.Audience) != len(want) || f.Audience[0] != want[0] || f.Audience[1] != want[1] {
		return fmt.Errorf(
			"world fact %d settles %s and is not audienced to exactly those two factions: %w", i, pair, ErrInvalidData)
	}
	return nil
}

// placementDataFrom renders one canonical footprint placement for the blob,
// and placementFromData reads it back. ONE SPELLING EACH WAY: a placed prop
// and a footprint door persist the same geometry, and two copies of this
// arithmetic is two things to get out of step.
//
// The box is freshly allocated on the way back in, never shared: two doors
// loaded from one blob must not alias one rectangle.
func placementDataFrom(p spatial.FootprintPlacement) PlacementData {
	return PlacementData{
		Footprint:   FootprintData{W: p.Footprint.Box.W, D: p.Footprint.Box.D},
		Origin:      PositionData{X: p.Origin.X, Y: p.Origin.Y},
		Facing:      p.Facing,
		LocalOffset: PositionData{X: p.LocalOffset.X, Y: p.LocalOffset.Y},
	}
}

func placementFromData(d PlacementData) spatial.FootprintPlacement {
	return spatial.FootprintPlacement{
		Footprint:   spatial.Footprint{Box: &spatial.Box{W: d.Footprint.W, D: d.Footprint.D}},
		Origin:      spatial.Point{X: d.Origin.X, Y: d.Origin.Y},
		Facing:      d.Facing,
		LocalOffset: spatial.Point{X: d.LocalOffset.X, Y: d.LocalOffset.Y},
	}
}

// doorDataFrom renders a door record for the blob.
func doorDataFrom(d *doorRecord) DoorData {
	out := DoorData{
		ID:     d.id,
		Edges:  make([]EdgeData, 0, len(d.edges)),
		State:  string(d.state.Kind()),
		Opened: d.opened,
	}
	if d.placement != nil {
		placement := placementDataFrom(*d.placement)
		out.Placement = &placement
	}
	for _, e := range d.edges {
		out.Edges = append(out.Edges, EdgeData{
			From: PositionData{X: e.From.X, Y: e.From.Y},
			To:   PositionData{X: e.To.X, Y: e.To.Y},
		})
	}
	if lock, locked := d.state.Lock(); locked {
		out.Lock = &LockData{Approaches: approachesDataFrom(lock.Approaches)}
	}

	return out
}

// approachesDataFrom renders a check's approaches for the blob, nil staying
// nil so an absent check writes no key at all.
func approachesDataFrom(approaches []CheckApproach) []CheckApproachData {
	if approaches == nil {
		return nil
	}
	out := make([]CheckApproachData, 0, len(approaches))
	for _, a := range approaches {
		out = append(out, CheckApproachData(a))
	}

	return out
}

// OptionData is the persistent representation of one [Option]: the line,
// its check, its requirements as a LIST of persisted triggers
// (rpg-project#922), and both verdicts' rows (rpg-project#569). Requires and
// the rows omit when unset, and so does the check: a plain line
// (rpg-project#785 R5) rolls none. Id is always written; say, or do and its
// seen words (rpg-project#959), as the option's kind has them.
type OptionData struct {
	ID       string              `json:"id"`
	Say      string              `json:"say,omitempty"`
	Do       string              `json:"do,omitempty"`
	Seen     string              `json:"seen,omitempty"`
	Loudness string              `json:"loudness,omitempty"`
	Check    []CheckApproachData `json:"check,omitempty"`
	Requires []TriggerData       `json:"requires,omitempty"`
	Success  []AnswerData        `json:"success,omitempty"`
	Failure  []AnswerData        `json:"failure,omitempty"`

	// Grants is [Option.Grants] (rpg-project#929). Absent for none.
	Grants []RowGrant `json:"grants,omitempty"`
}

// UnmarshalJSON reads one persisted option, REFUSING the single-object
// `requires` every blob before rpg-project#922 wrote: [ErrInvalidData], by
// name. Pre-release, a run saved before the list is started again, never
// migrated — and never read as no requirement, which would offer a gated
// line to everybody.
func (od *OptionData) UnmarshalJSON(raw []byte) error {
	var probe struct {
		Requires json.RawMessage `json:"requires"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return err
	}
	if trimmed := bytes.TrimSpace(probe.Requires); len(trimmed) > 0 && trimmed[0] == '{' {
		var named struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(raw, &named)
		return fmt.Errorf("option %q requires is one object, the shape before rpg-project#922; "+
			"requires is a list now, start the run again: %w", named.ID, ErrInvalidData)
	}
	type plain OptionData
	return json.Unmarshal(raw, (*plain)(od))
}

// UnmarshalJSON reads one persisted answer row, REFUSING the retired `play`
// word by name ([RetiredPlay], [ErrBadAnswer]) wherever the row sits: a table
// list, a group's rows, an option's success or failure rows. A row's style is
// never dropped on a load that otherwise succeeds (rpg-project#1583).
func (a *AnswerData) UnmarshalJSON(raw []byte) error {
	type plain AnswerData
	if err := json.Unmarshal(raw, (*plain)(a)); err != nil {
		return err
	}
	if a.Play != "" {
		return fmt.Errorf("answer row: `play` is retired: "+RetiredPlay+": %w", ErrBadAnswer)
	}
	return nil
}

// optionsDataFrom renders a list of options for the blob, nil staying nil so
// a creature nobody wrote a line for writes no key at all.
func optionsDataFrom(options []Option) []OptionData {
	if options == nil {
		return nil
	}
	out := make([]OptionData, 0, len(options))
	for _, o := range options {
		od := OptionData{
			ID: o.ID, Say: o.Say, Do: o.Do, Seen: o.Seen, Loudness: o.Loudness, Check: approachesDataFrom(o.Check),
			Success: rowsDataFrom(o.Success), Failure: rowsDataFrom(o.Failure),
			Grants: cloneGrants(o.Grants),
		}
		for _, t := range o.Requires {
			od.Requires = append(od.Requires, triggerDataFrom(t))
		}
		out = append(out, od)
	}

	return out
}

// rowsDataFrom renders one verdict's rows, nil staying nil.
func rowsDataFrom(rows []Answer) []AnswerData {
	if rows == nil {
		return nil
	}
	out := make([]AnswerData, 0, len(rows))
	for _, row := range rows {
		out = append(out, answerDataFrom(row))
	}

	return out
}

// optionsFromData resolves persisted options back to the lines they name,
// refusing a requirement whose kind this build does not write — the trust
// boundary for the options half of the blob. What the options SAY is judged
// at the door they re-enter through, as a table's rows are.
func optionsFromData(data []OptionData) ([]Option, error) {
	if data == nil {
		return nil, nil
	}
	out := make([]Option, 0, len(data))
	for _, od := range data {
		o := Option{
			ID: od.ID, Say: od.Say, Do: od.Do, Seen: od.Seen, Loudness: od.Loudness, Check: approachesFromData(od.Check),
			Success: rowsFromData(od.Success), Failure: rowsFromData(od.Failure),
			Grants: cloneGrants(od.Grants),
		}
		for n, td := range od.Requires {
			t, err := triggerFromData(td)
			if err != nil {
				return nil, fmt.Errorf("option %q requires[%d]: %w", od.ID, n, err)
			}
			o.Requires = append(o.Requires, t)
		}
		out = append(out, o)
	}

	return out, nil
}

// loadOptions resolves one member's persisted lines and refuses them by the
// two refusals Setup and Join make: lines this composition could not run
// ([validateOptions]), and a holding nobody can pick up
// ([field.validateOptionHolds]). Each refusal is [ErrBadMember]; the caller
// adds [ErrInvalidData].
func (f *field) loadOptions(id MemberID, data []OptionData) ([]Option, error) {
	options, err := optionsFromData(data)
	if err != nil {
		return nil, fmt.Errorf("member %q: %w: %w", id, err, ErrBadMember)
	}
	if err := validateCreatureOptions(options); err != nil {
		return nil, fmt.Errorf("member %q: %w: %w", id, err, ErrBadMember)
	}
	if err := f.validateOptionHolds(options); err != nil {
		return nil, fmt.Errorf("member %q: %w: %w", id, err, ErrBadMember)
	}

	return options, nil
}

// rowsFromData resolves one verdict's persisted rows, nil staying nil.
func rowsFromData(data []AnswerData) []Answer {
	if data == nil {
		return nil
	}
	out := make([]Answer, 0, len(data))
	for _, row := range data {
		out = append(out, answerFromData(row))
	}

	return out
}

// taughtOptionFactsOf is every fact id a member's persisted options can teach
// — [taughtFactsOf] for the lines rather than the table.
func taughtOptionFactsOf(data []OptionData) []FactID {
	var out []FactID
	for _, o := range data {
		for _, row := range wordRowsData(append(append([]AnswerData(nil), o.Success...), o.Failure...)) {
			if row.Fact != "" {
				out = append(out, row.Fact)
			}
		}
	}

	return out
}

// AnswerData is one authored answer entry on the blob — [Answer], with
// the same fields and the same presence rules (rpg-project#458,
// rpg-project#465).
//
// WEIGHT IS ALWAYS WRITTEN, unlike every other key here. An omitted weight in
// the AUTHORING dialect means 1; by the time an entry reaches this
// composition it carries its own number, and persisting a 1 as an absence
// would put the dialect's default back into a blob that is supposed to be
// resolved. The others omit when unset because their absences mean nothing
// else.
type AnswerData struct {
	// Activity is absent on legacy rows and never reconstructed from live content.
	Activity *ActivityCueData `json:"activity,omitempty"`
	Weight   int              `json:"weight"`
	Say      string           `json:"say,omitempty"`
	Loudness string           `json:"loudness,omitempty"`
	When     []WhenData       `json:"when,omitempty"`
	Fact     FactID           `json:"fact,omitempty"`
	Flee     bool             `json:"flee,omitempty"`
	Hold     bool             `json:"hold,omitempty"`
	Attack   *SelectorData    `json:"attack,omitempty"`
	Toward   *SelectorData    `json:"toward,omitempty"`
	// Dash is `dash: <selector>` (rpg-project#671, R17). Omitted when the
	// row does not dash, so every blob written before the word existed
	// reads as it did.
	Dash *SelectorData `json:"dash,omitempty"`
	// Activate is `activate: <word>` (rpg-project#1131, ADR-0051): the ability
	// the row uses, by the word a stat block's `lets` writes. Omitted when the
	// row activates nothing, so every blob written before the word existed
	// reads as it did.
	Activate string `json:"activate,omitempty"`
	// Play is a RETIRED word, kept only so a blob that still carries it is
	// refused by name ([AnswerData.UnmarshalJSON], [RetiredPlay]) instead of
	// losing it silently. Nothing writes it.
	Play string        `json:"play,omitempty"`
	Away *SelectorData `json:"away,omitempty"`
	// Search is `search: { distance, heading }` (rpg-project#668 R4, #679). Omitted when
	// the row does not search, so every blob written before the word existed
	// reads as it did.
	Search *SearchData `json:"search,omitempty"`

	// Rows, As, From and Params are a GROUP row ([Answer.Rows],
	// rpg-project#670): its rows, the temperament word it counts as, and the
	// bundle and parameters it was compiled from, for the record. ALL FOUR
	// RIDE THE BLOB, the S1 lesson: a group saved without its rows would
	// reload as a wordless row. Omitted on a word row, so every blob written
	// before groups existed reads as it did.
	Rows   []AnswerData      `json:"rows,omitempty"`
	As     string            `json:"as,omitempty"`
	From   string            `json:"from,omitempty"`
	Params map[string]string `json:"params,omitempty"`
}

// SearchData is one persisted `search`: how many cells on from the lost cell.
// The distance is resolved — the dialect's default is already in it — so it
// is written whatever its value.
type SearchData struct {
	Distance int `json:"distance"`
	// Heading is [Search.Heading], always written: a row that reloads with
	// no heading is a wordless search, refused at the door.
	Heading SearchHeading `json:"heading"`
}

// WhenData is the persistent representation of a [When]: ONE condition of the
// list an entry is on the table under. [AnswerData.When] is the list, and
// every condition in it must hold (rpg-project#569 R8).
//
// A LIST, NOT A SINGLE CONDITION. A blob written before the list existed
// carries `when` as an object and no longer loads: the field changed shape,
// and a second spelling kept to read it would be the dual representation this
// module refuses everywhere else.
type WhenData struct {
	Enemy  string `json:"enemy,omitempty"`
	Deed   string `json:"deed,omitempty"`
	Within int    `json:"within,omitempty"`

	// Scope says whose deed this condition is about — the creature itself
	// (omitted), its own side, or the creature as the doer
	// (rpg-toolkit#1883).
	//
	// IT HAS TO BE HERE, and finding that out is why this field exists: the
	// compiled condition carries the scope, so a table saved and loaded
	// without it would come back reading `Deeds` — an `on: ally` or
	// `as: actor` row would silently revert to the self reading, which is the
	// quiet degrade this module refuses everywhere else.
	//
	// OMITTED WHEN EMPTY, like its siblings: the self reading is the empty
	// string, so a record written before scopes existed loads to exactly the
	// condition it always meant.
	Scope string `json:"scope,omitempty"`

	// Who is the member a `fell` condition names ([behavior.When.Who],
	// rpg-project#716). Scope's reason makes it a field here: a `who` row
	// saved without it would load back reading every fall, the king's and
	// the cook's alike. Omitted when empty, so a record written before `who`
	// existed loads to exactly the condition it always meant.
	Who string `json:"who,omitempty"`

	// Heard is a `heard: { kind, within }` condition, Fact a `fact: <id>`
	// one, and Not the one condition a `not` wraps. Each omitted when it is
	// not the condition this entry names.
	//
	// Fact and a `heard` kind are a [behavior.Name]: a literal is stored as
	// the plain string it always was, and a pattern as `/…/`, so a blob
	// written before patterns existed is byte-identical (rpg-project#670).
	Heard *HeardData    `json:"heard,omitempty"`
	Fact  behavior.Name `json:"fact,omitzero"`
	Not   *WhenData     `json:"not,omitempty"`

	// Threat is a `threat: none | walk | dash` condition (rpg-project#671,
	// R18). Omitted when empty, Scope's reason: a blob written before the
	// word existed loads to the condition it always meant.
	Threat string `json:"threat,omitempty"`

	// HitPoints is a `hit_points: { at_most: N }` or `{ at_most: N% }`
	// condition (rpg-project#1131). Omitted when nil, Threat's reason: a blob
	// written before the word existed loads to the condition it always meant.
	HitPoints *HitPointsData `json:"hit_points,omitempty"`

	// Status is a `status: <id>` condition (rpg-project#1561): the creature
	// itself holds that site status. Omitted when empty, Threat's reason: a
	// blob written before the word existed loads to the condition it always
	// meant, byte for byte.
	Status string `json:"status,omitempty"`

	// Number is a `number: { name, at_least, at_most }` condition
	// (rpg-project#1569): a number the asker hands compared to a bound.
	// Omitted when nil, Status' reason: a blob written before the word existed
	// loads to the condition it always meant, byte for byte.
	Number *NumberData `json:"number,omitempty"`

	// Noted is a `noted: <topic>` condition (rpg-project#1591): the creature
	// has noted that topic about the one the moment is about. Omitted when
	// zero, Number's reason: a blob written before the word existed loads to
	// the condition it always meant, byte for byte.
	Noted behavior.Name `json:"noted,omitzero"`
}

// NumberData is the persisted body of a `number` condition. A bound is a
// pointer so an absent bound and a bound of zero stay different.
type NumberData struct {
	Name    string `json:"name"`
	AtLeast *int   `json:"at_least,omitempty"`
	AtMost  *int   `json:"at_most,omitempty"`
}

// HitPointsData is the persistent representation of a [behavior.HitPointsWhen]:
// a number of hit points, or a share of the creature's own maximum when
// Percent is set.
type HitPointsData struct {
	// AtMost is the number: hit points, 1 or more, unless Percent is set, and
	// then a whole percent, 1 to 100.
	AtMost int `json:"at_most"`

	// Percent says AtMost is a share of the maximum. Left out when false, so a
	// number of hit points saves as `{"at_most":8}` alone. Both tags: this
	// module marshals some blobs with encoding/json/v2, where omitempty does
	// not leave a false bool out and omitzero does.
	Percent bool `json:"percent,omitempty,omitzero"`
}

// HeardData is the persistent representation of a [HeardWhen]: the sound's
// kind (a literal or a `/…/` pattern) and how many rounds it may be old and
// still count.
type HeardData struct {
	Kind   behavior.Name `json:"kind"`
	Within int           `json:"within"`
	// Loudness is the quietest a heard voice may be ([HeardWhen.Loudness]),
	// omitted when the condition names none, so a blob from before it
	// existed stores what it always did.
	Loudness string `json:"loudness,omitempty"`
}

// SelectorData is the persistent representation of a [Selector]: the word,
// the authored cell, or the authored route.
type SelectorData struct {
	Word string         `json:"word,omitempty"`
	At   *PositionData  `json:"at,omitempty"`
	Path []PositionData `json:"path,omitempty"`

	// Facings is the route's per-waypoint pause facing ([Selector.Facings],
	// rpg-project#624), null where a waypoint states none. Omitted when no
	// waypoint states one, so an unfaced route stores what it always did.
	Facings []*float64 `json:"facings,omitempty"`

	// Waits is the route's per-waypoint rounds to stand ([Selector.Waits],
	// rpg-project#624), 0 where a waypoint states none. Omitted when no
	// waypoint states one.
	Waits []int `json:"waits,omitempty"`
}

// TemperData is the persistent representation of a resolved [Temper]: the
// word this member came out as and the profile that word means.
//
// THE MIX IS NOT HERE, and that is the point. A faction's spread is dealt
// once, at the door the member came in through, and what persists is the
// creature that came out of the deal — re-dealing on every load would give a
// streamer a different goblin every time the run was reopened.
type TemperData struct {
	Word    string            `json:"word,omitempty"`
	Profile TemperProfileData `json:"profile,omitzero"`
}

// UndealtTemperData is the persistent representation of a temperament that
// has NOT been dealt yet: what a member still waiting to arrive was written
// down with — a word the author chose, or the faction's MIX it will be dealt
// one word out of at the door it comes in through.
//
// A SECOND SHAPE BECAUSE IT IS A SECOND STATE, not a looser [TemperData].
// A member on the board has a creature the deal produced, and its mix is
// discarded on purpose so a reload cannot re-deal it. A member in the reserve
// has nothing to discard: its deal happens when it arrives (design §3), and a
// save taken before then that dropped the mix handed the arrival an empty
// temperament and no `tempered` beat at all. rpg-api saves after every RPC, so
// on a live stack that was every straggler, every time — the walk's bandits
// arrived as soldiers nobody had dealt.
//
// Two shapes rather than a Mix key on [TemperData] keeps "a member's stored
// temperament never carries a mix" a fact about the TYPE, which is the only
// version of that rule a future reader cannot misread.
type UndealtTemperData struct {
	// Word and Profile are an authored temperament, passed straight through
	// by the deal — the author already answered the question a mix asks.
	Word    string            `json:"word,omitempty"`
	Profile TemperProfileData `json:"profile,omitzero"`

	// Mix is the faction's authored spread, word → positive share, and
	// Profiles is what each of its words means. Both are the deal's INPUT
	// and neither survives it: what the member stores after arriving is a
	// [TemperData] holding the word that came out.
	Mix      map[string]int               `json:"mix,omitempty"`
	Profiles map[string]TemperProfileData `json:"profiles,omitempty"`
}

// TemperProfileData is the persistent representation of a [TemperProfile]:
// the percent multiplier per table word.
type TemperProfileData struct {
	Attack int `json:"attack,omitempty"`
	Toward int `json:"toward,omitempty"`
	Away   int `json:"away,omitempty"`
	Flee   int `json:"flee,omitempty"`
	Hold   int `json:"hold,omitempty"`
}

// tableDataFrom renders a member's table for the blob, nil staying nil for
// approachesDataFrom's reason: a placement nobody authored a table on, and
// whose rulebook shipped none, writes no key at all.
func tableDataFrom(table Table) map[string][]AnswerData {
	if table == nil {
		return nil
	}
	out := make(map[string][]AnswerData, len(table))
	for key, entries := range table {
		rows := make([]AnswerData, 0, len(entries))
		for _, entry := range entries {
			rows = append(rows, answerDataFrom(entry))
		}
		out[string(key)] = rows
	}

	return out
}

// answerDataFrom renders one entry, pointers and all.
func answerDataFrom(entry Answer) AnswerData {
	out := AnswerData{
		Activity: activityDataFrom(entry.Activity),
		Weight:   entry.Weight,
		Say:      entry.Say,
		Loudness: entry.Loudness,
		Fact:     entry.Fact,
		Flee:     entry.Flee,
		Hold:     entry.Hold,
		Attack:   selectorDataFrom(entry.Attack),
		Toward:   selectorDataFrom(entry.Toward),
		Dash:     selectorDataFrom(entry.Dash),
		Activate: entry.Activate,
		Away:     selectorDataFrom(entry.Away),
	}
	if entry.Search != nil {
		out.Search = &SearchData{Distance: entry.Search.Distance, Heading: entry.Search.Heading}
	}
	for _, w := range entry.When {
		out.When = append(out.When, whenDataFrom(w))
	}
	if entry.Rows != nil {
		out.Rows = make([]AnswerData, 0, len(entry.Rows))
		for _, row := range entry.Rows {
			out.Rows = append(out.Rows, answerDataFrom(row))
		}
	}
	out.As, out.From = entry.As, entry.From
	if entry.Params != nil {
		out.Params = make(map[string]string, len(entry.Params))
		for k, v := range entry.Params {
			out.Params[k] = v
		}
	}

	return out
}

// whenDataFrom renders one condition, a `not`'s inner condition included.
func whenDataFrom(w When) WhenData {
	out := WhenData{
		Enemy: string(w.Enemy), Deed: w.Deed, Within: w.Within,
		Scope: string(w.Scope), Who: string(w.Who), Fact: w.Fact, Threat: string(w.Threat),
		Status: w.Status, Noted: w.Noted,
	}
	if w.Heard != nil {
		out.Heard = &HeardData{Kind: w.Heard.Kind, Within: w.Heard.Within, Loudness: w.Heard.Loudness}
	}
	if w.HitPoints != nil {
		out.HitPoints = &HitPointsData{AtMost: w.HitPoints.AtMost, Percent: w.HitPoints.Percent}
	}
	if w.Number != nil {
		out.Number = &NumberData{Name: w.Number.Name, AtLeast: copyInt(w.Number.AtLeast), AtMost: copyInt(w.Number.AtMost)}
	}
	if w.Not != nil {
		inner := whenDataFrom(*w.Not)
		out.Not = &inner
	}

	return out
}

// selectorDataFrom renders a selector and the cell it may name.
func selectorDataFrom(sel *Selector) *SelectorData {
	if sel == nil {
		return nil
	}
	out := &SelectorData{Word: string(sel.Word)}
	if sel.At != nil {
		out.At = &PositionData{X: sel.At.X, Y: sel.At.Y}
	}
	for _, p := range sel.Path {
		out.Path = append(out.Path, PositionData{X: p.X, Y: p.Y})
	}
	out.Facings = copyFacings(sel.Facings)
	if sel.Waits != nil {
		out.Waits = append([]int(nil), sel.Waits...)
	}

	return out
}

// copyFacings deep-copies a route's per-waypoint facings, nil staying nil
// and a waypoint with none staying none.
func copyFacings(in []*float64) []*float64 {
	if in == nil {
		return nil
	}
	out := make([]*float64, len(in))
	for i, f := range in {
		if f != nil {
			degrees := *f
			out[i] = &degrees
		}
	}

	return out
}

// tableFromData resolves a persisted table back to the entries it names, nil
// staying nil for tableDataFrom's reason. What it CANNOT do is judge the
// table: an unknown key, an unrollable weight, a word under the wrong key or
// a malformed condition is refused by [validateTable] at the load's own
// validation step, where every other blob refusal lives.
func tableFromData(data map[string][]AnswerData) Table {
	if data == nil {
		return nil
	}
	out := make(Table, len(data))
	for key, rows := range data {
		entries := make([]Answer, 0, len(rows))
		for _, row := range rows {
			entries = append(entries, answerFromData(row))
		}
		out[AnswerKey(key)] = entries
	}

	return out
}

// answerFromData resolves one persisted entry.
func answerFromData(row AnswerData) Answer {
	out := Answer{
		Activity: activityFromData(row.Activity),
		Weight:   row.Weight,
		Say:      row.Say,
		Loudness: row.Loudness,
		Fact:     row.Fact,
		Flee:     row.Flee,
		Hold:     row.Hold,
		Attack:   selectorFromData(row.Attack),
		Toward:   selectorFromData(row.Toward),
		Dash:     selectorFromData(row.Dash),
		Activate: row.Activate,
		Away:     selectorFromData(row.Away),
	}
	if row.Search != nil {
		out.Search = &Search{Distance: row.Search.Distance, Heading: row.Search.Heading}
	}
	for _, w := range row.When {
		out.When = append(out.When, whenFromData(w))
	}
	if row.Rows != nil {
		out.Rows = make([]Answer, 0, len(row.Rows))
		for _, inner := range row.Rows {
			out.Rows = append(out.Rows, answerFromData(inner))
		}
	}
	out.As, out.From = row.As, row.From
	if row.Params != nil {
		out.Params = make(map[string]string, len(row.Params))
		for k, v := range row.Params {
			out.Params[k] = v
		}
	}

	return out
}

// whenFromData resolves one persisted condition, a `not`'s inner condition
// included.
func whenFromData(w WhenData) When {
	out := When{
		Enemy: EnemyWord(w.Enemy), Deed: w.Deed, Within: w.Within,
		Scope: DeedScope(w.Scope), Who: core.EntityID(w.Who), Fact: w.Fact, Threat: behavior.ThreatWord(w.Threat),
		Status: w.Status, Noted: w.Noted,
	}
	if w.Heard != nil {
		out.Heard = &HeardWhen{Kind: w.Heard.Kind, Within: w.Heard.Within, Loudness: w.Heard.Loudness}
	}
	if w.HitPoints != nil {
		out.HitPoints = &behavior.HitPointsWhen{AtMost: w.HitPoints.AtMost, Percent: w.HitPoints.Percent}
	}
	if w.Number != nil {
		out.Number = &behavior.NumberWhen{Name: w.Number.Name, AtLeast: copyInt(w.Number.AtLeast), AtMost: copyInt(w.Number.AtMost)}
	}
	if w.Not != nil {
		inner := whenFromData(*w.Not)
		out.Not = &inner
	}

	return out
}

// selectorFromData resolves a persisted selector.
func selectorFromData(data *SelectorData) *Selector {
	if data == nil {
		return nil
	}
	out := &Selector{Word: SelectorWord(data.Word)}
	if data.At != nil {
		out.At = &spatial.Position{X: data.At.X, Y: data.At.Y}
	}
	for _, p := range data.Path {
		out.Path = append(out.Path, spatial.Position{X: p.X, Y: p.Y})
	}
	out.Facings = copyFacings(data.Facings)
	if data.Waits != nil {
		out.Waits = append([]int(nil), data.Waits...)
	}

	return out
}

// temperDataFrom renders a member's resolved temperament, the zero value
// staying zero: a soldier stores nothing, which is what makes a roster of
// creatures nobody gave a temperament to byte-identical to one written before
// temperaments existed.
func temperDataFrom(t Temper) TemperData {
	return TemperData{Word: t.Word, Profile: temperProfileDataFrom(t.Profile)}
}

// temperProfileDataFrom renders one profile. Named because both temperament
// shapes render it and a reserved member renders a map of them.
func temperProfileDataFrom(p TemperProfile) TemperProfileData {
	return TemperProfileData{
		Attack: p.Attack, Toward: p.Toward, Away: p.Away, Flee: p.Flee, Hold: p.Hold,
	}
}

// temperProfileFromData resolves one persisted profile.
func temperProfileFromData(d TemperProfileData) TemperProfile {
	return TemperProfile{
		Attack: d.Attack, Toward: d.Toward, Away: d.Away, Flee: d.Flee, Hold: d.Hold,
	}
}

// temperFromData resolves a persisted temperament.
func temperFromData(d TemperData) Temper {
	return Temper{Word: d.Word, Profile: temperProfileFromData(d.Profile)}
}

// undealtTemperDataFrom renders a reserved member's UNDEALT temperament, mix
// and profiles included: the deal has not happened, so everything it will need
// to happen has to survive the save.
func undealtTemperDataFrom(t Temper) UndealtTemperData {
	out := UndealtTemperData{
		Word:    t.Word,
		Profile: temperProfileDataFrom(t.Profile),
	}
	if len(t.Mix) > 0 {
		out.Mix = make(map[string]int, len(t.Mix))
		for word, share := range t.Mix {
			out.Mix[word] = share
		}
	}
	if len(t.Profiles) > 0 {
		out.Profiles = make(map[string]TemperProfileData, len(t.Profiles))
		for word, profile := range t.Profiles {
			out.Profiles[word] = temperProfileDataFrom(profile)
		}
	}

	return out
}

// undealtTemperFromData resolves a persisted undealt temperament, so a
// reserved member reloaded is the member that was written down and the deal
// at its arrival is the deal Setup would have made.
func undealtTemperFromData(d UndealtTemperData) Temper {
	out := Temper{
		Word:    d.Word,
		Profile: temperProfileFromData(d.Profile),
	}
	if len(d.Mix) > 0 {
		out.Mix = make(map[string]int, len(d.Mix))
		for word, share := range d.Mix {
			out.Mix[word] = share
		}
	}
	if len(d.Profiles) > 0 {
		out.Profiles = make(map[string]TemperProfile, len(d.Profiles))
		for word, profile := range d.Profiles {
			out.Profiles[word] = temperProfileFromData(profile)
		}
	}

	return out
}

// taughtFactsOf is every fact id a member's table can teach — what joins
// [mintedFactIDs] so a world blob may name a fact only an answer plants.
// Sorted by the table's own key order is not required: mintedFactIDs sorts
// what it is given.
func taughtFactsOf(data *BehaviorData) []FactID {
	if data == nil {
		return nil
	}
	var out []FactID
	for _, bound := range data.Instances {
		for _, rows := range bound.Instance.Table {
			for _, row := range wordRows(rows) {
				if row.Fact != "" {
					out = append(out, FactID(row.Fact))
				}
			}
		}
	}
	return out
}

// wordRowsData is [wordRows] over the blob's rows: every word row, a group's
// rows in its place, so a fact taught one group down is still minted.
func wordRowsData(rows []AnswerData) []AnswerData {
	var out []AnswerData
	for _, row := range rows {
		if len(row.Rows) > 0 {
			out = append(out, wordRowsData(row.Rows)...)
			continue
		}
		out = append(out, row)
	}

	return out
}

// approachesFromData resolves persisted approaches back to the check they
// name, nil staying nil for approachesDataFrom's reason.
func approachesFromData(data []CheckApproachData) []CheckApproach {
	if data == nil {
		return nil
	}
	out := make([]CheckApproach, 0, len(data))
	for _, a := range data {
		out = append(out, CheckApproach(a))
	}

	return out
}

// doorStateFromData resolves the persisted word and lock back to the state they
// name.
//
// Loud on every mismatch, per the standing precedent (rpg-toolkit#1053/#1068:
// fail loudly, no migration). An absent word is a door that never said; an
// unknown one is a blob from a dialect this build does not speak; a locked door
// with no lock, or an unlocked one carrying a lock, is a blob whose two halves
// disagree — and guessing which half is right is exactly what this module is
// not allowed to do.
func doorStateFromData(id string, name string, lock *LockData) (DoorState, error) {
	switch DoorStateKind(name) {
	case DoorOpen, DoorClosed:
		if lock != nil {
			return nil, fmt.Errorf("door %q is %s and carries a lock: %w", id, name, ErrBadDoor)
		}
		if DoorStateKind(name) == DoorOpen {
			return DoorIsOpen(), nil
		}
		return DoorIsClosed(), nil
	case DoorLocked:
		if lock == nil {
			return nil, fmt.Errorf("door %q is locked and says nothing about the lock: %w", id, ErrBadDoor)
		}
		return DoorIsLocked(Lock{Approaches: approachesFromData(lock.Approaches)}), nil
	case "":
		return nil, fmt.Errorf("door %q does not say what state it is in (doors[].state): %w", id, ErrBadDoor)
	default:
		return nil, fmt.Errorf("door %q is in state %q, which this build does not know (doors[].state): %w", id, name, ErrBadDoor)
	}
}

// convertDoorDataToDoorInput converts persisted doors back to construction
// inputs, so Load hands validateDoorInputs exactly what Setup does — the same
// shared-validator discipline #929 T2 established for rooms and connections,
// rather than a mirrored second implementation.
func convertDoorDataToDoorInput(doors []DoorData) ([]DoorInput, error) {
	out := make([]DoorInput, 0, len(doors))
	for _, dd := range doors {
		// The retired flag, checked first — [DoorData.Concealed]'s tombstone,
		// for [RegionData.Concealed]'s reason.
		if len(dd.Concealed) > 0 {
			return nil, fmt.Errorf(
				"door %q carries `concealed`, the flag this build does not speak: hiding is a concealment "+
					"naming the door now (rpg-project#490), recreate the save: %w", dd.ID, ErrBadDoor)
		}
		state, err := doorStateFromData(dd.ID, dd.State, dd.Lock)
		if err != nil {
			return nil, err
		}
		edges := make([]DoorEdge, 0, len(dd.Edges))
		for _, e := range dd.Edges {
			edges = append(edges, DoorEdge{
				From: spatial.Position{X: e.From.X, Y: e.From.Y},
				To:   spatial.Position{X: e.To.X, Y: e.To.Y},
			})
		}
		in := DoorInput{ID: dd.ID, Edges: edges, State: state, Opened: dd.Opened}
		if dd.Placement != nil {
			placement := placementFromData(*dd.Placement)
			in.Placement = &placement
		}
		out = append(out, in)
	}

	return out, nil
}

// MemberData is the persistent representation of a member's current placement.
//
// Cell is DUNGEON-ABSOLUTE (rpg-toolkit#1106), like the outcome cell beside it
// and like every position this composition reports. There is no room field any
// more: which chamber a member stands in is decided by their cell and the
// authored footprints, so persisting a label alongside it would store an answer
// that can disagree with the question.
//
// It is a pointer under a NEW key on purpose, and for exactly the reason
// MemberOutcomeData.Cell is: this value changed frame without changing type,
// and a bare pair of numbers cannot be told apart by inspection. A blob written
// before the flip carries "room" and "position", and both land NOWHERE on this
// shape — so Cell arrives nil, and its absence is the signal. REQUIRED at load,
// rejected by name citing the issue that moved it, never defaulted to (0,0),
// which is a legal cell that would invent a placement. Kirk's fail-loudly
// ruling (2026-08-17), applied to the placement half of the pair #1068 already
// did the outcome half of.
//
// There is nothing to migrate: no consumer of this module persists this shape
// yet (rpg-api runs the old top-level encounter module), so the old dialect has
// no installed base — only a hand-kept fixture, which is exactly what should be
// recreated rather than reinterpreted.
type MemberData struct {
	// Behaviors is the original canonical configuration and its private progress.
	Behaviors *BehaviorData `json:"behaviors,omitempty"`
	ID        MemberID      `json:"id"`
	Kind      MemberKind    `json:"kind"`
	Name      string        `json:"name,omitempty"`
	// AppearanceRef is authored content, not the observer's captured answer.
	AppearanceRef string `json:"appearance_ref,omitempty"`
	// DefaultActivityRef is authored content, separate from captured testimony.
	DefaultActivityRef string `json:"default_activity_ref,omitempty"`
	// MaterialChannels is authored intent; observers retain their own captured copy.
	MaterialChannels []MaterialChannelAdjustmentData `json:"material_channels,omitempty"`
	Cell             *PositionData                   `json:"cell"`

	// speed_feet, sight_feet, actions and targeting are GONE (rpg-project#538).
	// They were copies of the member's sheet taken at Join; the sheet owns
	// them and [Sheets] and [Sight] ask it at use. A blob that still carries
	// the keys LOADS with them ignored — encoding/json drops what no field
	// claims — and loses nothing, because the truth they copied is always
	// on the sheet. Nothing is migrated.

	// Options, Table and Temper carry forward the member's lines and its
	// whole policy (rpg-project#569, rpg-project#465) — see
	// [MemberInput.Options], [MemberInput.Table] and [MemberInput.Temper].
	// All omit when unset, so a blob written for a roster with none of them
	// is byte-identical to one written before these keys existed.
	//
	// `intimidate` AND `persuade` ARE GONE, the way `mind` went: a blob that
	// still carries either LOADS with the key ignored, and the creature it
	// described can no longer be spoken to — there is nothing to migrate a
	// priced verb to that would not invent the line and the answer the
	// author never wrote.
	//
	// `mind` IS GONE, not kept beside `table`. It named a preset that
	// decided everything the table now decides, and two surfaces for one
	// question is the dual representation this repo bans. A blob that still
	// carries the key LOADS, with the key ignored — encoding/json drops what
	// no field claims — which is the honest answer for a word this build has
	// no machinery behind: there is nothing to migrate it to that the blob's
	// own `table` does not already say.
	//
	// A LOADED RUN NEEDS NO SPEC. The table persisted here is the LAYERED
	// one — rulebook under faction under placement — so reopening a run does
	// not re-read the dungeon file, and a dungeon edited mid-campaign does
	// not silently rewrite a creature that is already in play.
	Options []OptionData            `json:"options,omitempty"`
	Table   map[string][]AnswerData `json:"table,omitempty"`
	Temper  TemperData              `json:"temper,omitzero"`

	// Pace is how far this member has walked on the world clock since it
	// last paid a round for it — memberRecord.PaceCells (design §5). Omits
	// at zero, which is a member standing on a round boundary.
	Pace int `json:"pace,omitempty"`

	// Facing is the way this member faces — memberRecord.Facing, a bearing in
	// [0, 360) (rpg-project#582, design R13). ALWAYS WRITTEN, because 0 is a
	// bearing (due north) and not an absence. A blob written before facing
	// existed has no key and loads facing [UnstatedFacing], 180, which is
	// what an unstated facing is; nothing is migrated. A value outside
	// [0, 360) is refused at load (ErrInvalidData, ErrBadFacing).
	Facing *float64 `json:"facing,omitempty"`

	// Sneaking is memberRecord.Sneaking (sneak.go, design R6). Omits at
	// false, so a blob from before sneaking existed loads every member not
	// sneaking, which is what it meant. True on a non-player is refused at
	// load (ErrInvalidData).
	Sneaking bool `json:"sneaking,omitempty"`

	// Dwell is memberRecord.Dwell (dwell.go, rpg-project#624): the waypoint a
	// patrolling creature stands at and the turns it has left there. Omitted
	// when it stands at none, so a blob from before dwells existed loads
	// every creature walking. Negative turns are refused at load
	// (ErrInvalidData).
	Dwell *DwellData `json:"dwell,omitempty"`

	// Machine is memberRecord.Machine (machine.go, rpg-project#766 S3): the
	// creature's machine blob. Omitted when it is the fresh blob (the
	// recipe's initial state, empty bag, no wake, no anchor), which is what
	// an absent one loads as, so a record from before machines loads every
	// creature on its recipe's first state. A machine on a member that runs
	// none, or naming a state its recipe lacks, is refused at load
	// (ErrInvalidData).
	Machine *MachineData `json:"machine,omitempty"`

	// Recipe is memberRecord.Recipe (rpg-project#766 S4): the authored
	// recipe this creature runs, omitted for the default. Compiled at load
	// as at every door, and refused (ErrInvalidData) as the door refuses it.
	Recipe *machine.Recipe `json:"recipe,omitempty"`

	// BlockingStates is memberRecord.BlockingStates (rpg-project#836): the
	// states of Recipe in which this body blocks, omitted when it has none,
	// which is what a record from before them loads as (the body blocks as
	// BlocksMovement says). A name the recipe lacks, or any on a member
	// with no recipe, is refused at load (ErrInvalidData).
	BlockingStates []string `json:"blocking_states,omitempty"`

	// Posts is memberRecord.Posts (rpg-project#852): by state of Recipe, the
	// post that state holds, each with its cells resolved. Omitted when the
	// member holds no passage, which is what a record from before posts
	// loads as. A state the recipe lacks, a door the field lacks, a cell
	// that is not floor, or a post with no cells is refused at load
	// (ErrInvalidData).
	Posts map[string]PostData `json:"posts,omitempty"`

	// Outcomes is memberRecord.Outcomes (rpg-project#989): by state of
	// Recipe, the consequences done once each time a step enters it. Omitted
	// when the member has none, which is what a record from before them loads
	// as. A state the recipe lacks, an entry nothing steps into, or a
	// consequence a machine may not give is refused at load (ErrInvalidData).
	Outcomes map[string][]Consequence `json:"outcomes,omitempty"`

	// RoleOutcomes is memberRecord.RoleOutcomes (rpg-project#989, slice 8n):
	// by the instance id of each of the creature's other routines, then by
	// state of that routine's recipe, the consequences done once each time a
	// step enters it. Omitted when the member has none, which is what a record
	// from before them loads as. A routine the creature does not run, or any
	// refusal [MemberData.Outcomes] has, is refused at load (ErrInvalidData).
	RoleOutcomes map[string]map[string][]Consequence `json:"role_outcomes,omitempty"`

	// Clock is memberRecord.Clock (R5): the clock this member is seated on,
	// omitted for the world clock. This build knows the world clock alone,
	// so any other name is refused at load (ErrInvalidData).
	Clock string `json:"clock,omitempty"`

	// TableHash is memberRecord.TableHash (tablebeat.go, rpg-project#674):
	// per scope, the hash of the table this member last described in the
	// record. Omitted when it has described none, so a blob from before
	// table beats loads every member describing its table afresh on its
	// next answer — one `table` beat, which is what such a record lacks.
	TableHash map[string]string `json:"table_hash,omitempty"`

	// BlocksMovement carries forward memberRecord.BlocksMovement
	// (rpg-toolkit#1434) — see MemberInput.BlocksMovement's own doc. A blob
	// written before this field existed has no blocks_movement key and
	// unmarshals to false, which is exactly what every member's blocking
	// answer already was.
	BlocksMovement bool `json:"blocks_movement,omitempty"`

	// Faction is the faction the caller NAMED for this member, or absent for
	// the kind's default (rpg-project#375) — memberRecord.Faction as stored,
	// never resolved: a member in the default faction writes no key, so a
	// blob from before factions existed and one written today for the same
	// roster are byte-identical, and both load into the same two-faction
	// world.
	Faction FactionID `json:"faction,omitempty"`

	// Equipment is memberRecord.Equipment (rpg-project#850): the custom items
	// this member has equipped, each as its author wrote it. Omitted when
	// there are none, which is what a blob from before items loads as. A grant
	// with no id, a block that is not a JSON object, or an id twice is refused
	// at load (ErrInvalidData).
	Equipment []ItemGrant `json:"equipment,omitempty"`
}

// EndingData is the persistent representation of a declared ending.
// Kind is one of "reached_position", "external" or "member_down".
// At is only populated for reached_position triggers; Member is populated
// for reached_position (optional filter) and member_down (required).
//
// At is the authored offset cell under a NEW key (rpg-project#256): the old
// "room" + room-local "position" pair lands nowhere on this shape, so a blob
// from the room chain arrives with At nil and is refused by name rather than
// read in the wrong frame.
type EndingData struct {
	Key    string        `json:"key"`
	Kind   string        `json:"kind"`
	At     *PositionData `json:"at,omitempty"`
	Member MemberID      `json:"member,omitempty"`

	// Exit and Item carry a [TriggerExitedHolding] (rpg-project#368): the
	// authored way out, and the prop that has to be in hand. Both written
	// only for that kind, and both REQUIRED at load for it — an ending that
	// names neither could never fire, which is the liveness hole
	// [ErrNoEnding] exists for.
	Exit ExitID `json:"exit,omitempty"`
	Item PropID `json:"item,omitempty"`

	// Round, Fact, Between and Stance carry the predicate grammar's three
	// new forms (rpg-project#375): a [TriggerRound], a [TriggerFact], a
	// [TriggerStance]. Written only for their kind, exactly as [TriggerData]
	// writes them — an ending is one of those plus its key.
	Round   int         `json:"round,omitempty"`
	Fact    FactID      `json:"fact,omitempty"`
	Between []FactionID `json:"between,omitempty"`
	Stance  string      `json:"stance,omitempty"`

	// If and Outcome carry a `left` ending's [EndingInput.If] and
	// [EndingInput.Result] (rpg-project#716). Both omitted when empty, so an
	// ending written before them is byte-identical.
	If      *TriggerData `json:"if,omitempty"`
	Outcome EndingResult `json:"outcome,omitempty"`

	// Not carries a `not` ending's inner predicate (rpg-project#719), kind
	// "not"; omitted for every other kind.
	Not *TriggerData `json:"not,omitempty"`
}

// triggerData is the ending's predicate half, as a [TriggerData].
func (ed EndingData) triggerData() TriggerData {
	return TriggerData{
		Kind: ed.Kind, At: ed.At, Member: ed.Member, Exit: ed.Exit, Item: ed.Item,
		Round: ed.Round, Fact: ed.Fact, Between: ed.Between, Stance: ed.Stance, Not: ed.Not,
	}
}

// endingDataFrom is an ending as the blob carries it: its key, and its
// trigger rendered by the one switch every trigger goes through.
func endingDataFrom(de declaredEnding) EndingData {
	td := triggerDataFrom(de.trigger)
	out := EndingData{
		Key: de.key, Kind: td.Kind, At: td.At, Member: td.Member, Exit: td.Exit, Item: td.Item,
		Round: td.Round, Fact: td.Fact, Between: td.Between, Stance: td.Stance, Not: td.Not,
		Outcome: de.result,
	}
	if de.cond != nil {
		cond := triggerDataFrom(de.cond)
		out.If = &cond
	}

	return out
}

// ToData returns a persistent snapshot of this Encounter.
// All slices and embedded data are deep-copied; mutating the returned
// EncounterData will not affect this Encounter (snapshot immunity).
//
// ToData is the storage boundary, and it is where retention enforces (#1381):
// it first trims the live story log to the retention window — advancing the
// floor — then snapshots, so the emitted Log holds at most the window while
// the live Story between saves serves a whole verb's delta regardless of
// size. It is therefore not a pure read: the one mutation it performs is the
// trim, and two consecutive calls still emit identical snapshots because the
// second finds nothing left to trim. For a mid-verb read that must not touch
// the log or the floor, use [Encounter.WorldView] instead (#1385).
func (e *Encounter) ToData() EncounterData {
	// Trim the live log, not just the emitted copy: the host discards the
	// runtime object after saving (load-per-verb), and for the callers that
	// don't — examples, workbenches — the in-memory log stays bounded too,
	// with logFloor always agreeing with the entries the log actually holds.
	// The error is structurally impossible (NextSeq never errs, and the
	// computed floor is always at or below it), so it surfaces loudly rather
	// than letting the blob grow without bound in silence.
	if err := e.enforceRetention(); err != nil {
		panic(fmt.Errorf("encounter: retention at storage boundary: %w", err))
	}

	return e.snapshot(e.story.ToData())
}

// WorldView returns a read-only snapshot of this Encounter for mid-verb
// world reads — the same EncounterData shape ToData emits, with the same
// deep-copy snapshot immunity, but PURE: it does not enforce retention, does
// not trim the live story log, and does not advance the floor, so its Log
// carries every beat the live Story still holds, however far past the
// retention window a verb's delta has grown (#1385).
//
// THE PERSISTED BLOB COMES FROM ToData AND ONLY ToData. Never hand a
// WorldView to storage: ToData is the storage boundary and the one place
// retention runs, and a WorldView written as a blob would persist an
// unbounded log. Same type, different behavior on purpose — consumers reload
// EncounterData wholesale, so the save-vs-view distinction lives here, in
// the name and this contract, not in the shape.
func (e *Encounter) WorldView() EncounterData {
	return e.snapshot(e.story.ToData())
}

// RosterMember identifies a placed member without its sheet or behavior.
type RosterMember struct {
	ID   MemberID
	Kind MemberKind
}

// RosterView separates current members from everyone who has ever belonged
// to the encounter, including those who just left. Both lists are in ID order.
type RosterView struct {
	Members     []RosterMember
	EverMembers []MemberID
}

// RosterView returns the membership of [Encounter.WorldView] as detached
// slices without projecting behavior, perception or the retained story.
func (e *Encounter) RosterView() RosterView {
	members := make([]RosterMember, 0, len(e.members))
	for _, id := range e.rosterIDs() {
		if m, _, placed := e.placedMember(id); placed {
			members = append(members, RosterMember{ID: m.ID, Kind: m.Kind})
		}
	}
	return RosterView{Members: members, EverMembers: e.everMemberIDs()}
}

func (e *Encounter) placedMember(id MemberID) (*memberRecord, spatial.Position, bool) {
	m := e.members[id]
	cell, placed := e.canvas.GetEntityPosition(string(m.ID))
	return m, cell, placed
}

func (e *Encounter) everMemberIDs() []MemberID {
	ids := make([]MemberID, 0, len(e.everMembers))
	for id := range e.everMembers {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// snapshot renders the encounter's current state as EncounterData: the ONE
// snapshot body behind both entries, so the storage boundary (ToData, which
// trims first) and the pure read (WorldView, which never trims) cannot
// drift. log is the record as the caller emits it: the whole retained log
// for ToData and WorldView, the head alone for ToCheckpoint.
func (e *Encounter) snapshot(log record.LogData) EncounterData {
	// Members in sorted-ID order: an unchanged encounter must produce
	// byte-identical snapshots (T6 review M1 — map iteration here made
	// ToData nondeterministic and the round-trip suite ~16% flaky).
	memberIDs := e.rosterIDs()
	membersData := make([]MemberData, 0, len(memberIDs))
	for _, id := range memberIDs {
		m, cell, ok := e.placedMember(id)
		if !ok {
			continue // Not placed (shouldn't happen in valid encounter)
		}
		facing := m.Facing
		membersData = append(membersData, MemberData{
			ID:                 m.ID,
			Kind:               m.Kind,
			Name:               m.Name,
			AppearanceRef:      m.AppearanceRef,
			DefaultActivityRef: m.DefaultActivityRef,
			MaterialChannels:   materialChannelsData(m.MaterialChannels),
			Cell:               &PositionData{X: cell.X, Y: cell.Y},
			Options:            optionsDataFrom(m.Options),
			Table:              tableDataFrom(m.Table),
			Temper:             temperDataFrom(m.Temper),
			Pace:               m.PaceCells,
			Facing:             &facing,
			Sneaking:           m.Sneaking,
			Dwell:              dwellDataFrom(m.Dwell),
			Behaviors:          m.behaviors.toData(),
			BlockingStates:     slices.Clone(m.BlockingStates),
			Posts:              postsDataFrom(m.Posts),
			Outcomes:           cloneOutcomes(m.Outcomes),
			RoleOutcomes:       cloneRoleOutcomes(m.RoleOutcomes),
			Clock:              m.Clock,
			TableHash:          maps.Clone(m.TableHash),
			BlocksMovement:     m.BlocksMovement,
			Faction:            m.Faction,
			Equipment:          cloneEquipment(m.Equipment),
		})
	}

	// Deep-copy endings in declaration order, each trigger through the one
	// switch dispositions' untils go through too (triggerDataFrom).
	endingsData := make([]EndingData, len(e.endings))
	for i, de := range e.endings {
		endingsData[i] = endingDataFrom(de)
	}

	// Deep-copy everMembers in sorted order for determinism
	everMembersSlice := e.everMemberIDs()

	sightAreasData := sightAreasDataFrom(e.sightAreas)

	// Doors, in the records' own stable ID order (C8) — the state each is in
	// right now, not the one it was authored in.
	var doorData []DoorData
	if len(e.doors) > 0 {
		doorData = make([]DoorData, 0, len(e.doors))
		for _, d := range e.doors {
			doorData = append(doorData, doorDataFrom(d))
		}
	}

	// Build outcome if present
	var outcomeData *OutcomeData
	if e.outcome != nil {
		outcomeData = &OutcomeData{
			Ending:  e.outcome.Ending,
			At:      e.outcome.At,
			Members: make([]MemberOutcomeData, len(e.outcome.Members)),
		}
		for i, mo := range e.outcome.Members {
			outcomeData.Members[i] = MemberOutcomeData{
				ID: mo.ID,
				// Always a fresh pointer, always written — RoomData.Origin's
				// precedent — so presence itself is meaningful at load and two
				// ToData calls never alias the same PositionData.
				Cell: &PositionData{X: mo.Position.X, Y: mo.Position.Y},
			}
		}
	}

	var bubblesData []clock.TurnData
	var initiativeData []BubbleInitiativeData
	if len(e.bubbles) > 0 {
		bubblesData = make([]clock.TurnData, 0, len(e.bubbles))
		initiativeData = make([]BubbleInitiativeData, 0, len(e.bubbles))
		for _, b := range e.bubbles {
			bubblesData = append(bubblesData, b.ToData())
			entry := BubbleInitiativeData{}
			if kept := e.initiativeTotals[b]; len(kept) > 0 {
				entry.Totals = make(map[MemberID]int, len(kept))
				for id, total := range kept {
					entry.Totals[id] = total
				}
			}
			initiativeData = append(initiativeData, entry)
		}
	}

	// The one journal, present when the field conceals anything or anything
	// the journal records has happened — see EncounterData.Journal.
	journalData := journalDataFrom(e.world)

	// The reserve, in ID order, present exactly when something is waiting —
	// see EncounterData.Reserve.
	var reserveData []ReserveData
	for _, id := range e.reservedIDs() {
		rm := e.reserve[id]
		facing := rm.record.Facing
		reserveData = append(reserveData, ReserveData{
			ID:                 rm.record.ID,
			Kind:               rm.record.Kind,
			Name:               rm.record.Name,
			AppearanceRef:      rm.record.AppearanceRef,
			DefaultActivityRef: rm.record.DefaultActivityRef,
			MaterialChannels:   materialChannelsData(rm.record.MaterialChannels),
			Cell:               PositionData{X: rm.at.X, Y: rm.at.Y},
			Options:            optionsDataFrom(rm.record.Options),
			Table:              tableDataFrom(rm.record.Table),
			Temper:             undealtTemperDataFrom(rm.record.Temper),
			Behaviors:          rm.record.behaviors.toData(),
			BlockingStates:     slices.Clone(rm.record.BlockingStates),
			Posts:              postsDataFrom(rm.record.Posts),
			Outcomes:           cloneOutcomes(rm.record.Outcomes),
			RoleOutcomes:       cloneRoleOutcomes(rm.record.RoleOutcomes),
			BlocksMovement:     rm.record.BlocksMovement,
			Faction:            rm.record.Faction,
			Holds:              append([]IntelID(nil), rm.holds...),
			Arrives:            triggerDataFrom(rm.arrives),
			Equipment:          cloneEquipment(rm.record.Equipment),
			Facing:             &facing,
		})
	}

	return EncounterData{
		Discovery:          copyDiscoveryStates(e.discovery),
		SneakVerdicts:      copySneakVerdicts(e.sneakVerdicts),
		SightSweeps:        copySightSweeps(e.sightSweeps),
		Given:              copyGiven(e.given),
		Outcome:            outcomeData,
		Clock:              e.clock.ToData(),
		Bubbles:            bubblesData,
		Initiative:         initiativeData,
		Lapses:             e.lapsesData(),
		RollWindows:        e.rollWindowsData(),
		Landed:             wakeBeatsData(e.landed),
		Perception:         e.intelLog.ToData(),
		PerceptionSubjects: perceptionSubjectVersion,
		Log:                log,
		SiteHash:           e.siteHash(),
		Members:            membersData,
		Doors:              doorData,
		SightAreas:         sightAreasData,
		Sharing:            e.sharing,
		Journal:            journalData,
		Reserve:            reserveData,
		Endings:            endingsData,
		EverMembers:        everMembersSlice,
		Retention:          e.retention,
		GameStatuses:       cloneGameStatuses(e.gameStatuses),
		Pause:              pauseDataFrom(e.pause),
	}
}

// fieldDataFrom renders the compiled field's authored inputs for the blob —
// every cell in the authored frame, every pointer fresh.
func fieldDataFrom(f *field) FieldData {
	out := FieldData{
		Canvas: CanvasData{
			Void:        string(f.void.Kind()),
			Orientation: orientationName(f.orientation),
		},
		Regions: make([]RegionData, len(f.regions)),
	}

	for i, r := range f.regions {
		cells := make([]PositionData, len(r.Cells))
		for j, c := range r.Cells {
			cells[j] = PositionData{X: c.X, Y: c.Y}
		}
		// Fresh pointer, always written — a declared 0 persists as an
		// explicit value, never as absence.
		intensity := r.Lighting.Intensity
		out.Regions[i] = RegionData{
			ID: r.ID, Name: r.Name, Cells: cells, Archetype: r.Archetype,
			Lighting: &LightingData{Intensity: &intensity},
			Ground:   regionGroundData(r.Ground),
		}
	}

	for i := range f.concealments {
		c := &f.concealments[i]
		policy := c.attempts
		cd := ConcealmentData{
			Attempts: &policy,
			ID:       c.id,
			Checks:   approachesDataFrom(c.checks),
			Notice:   approachesDataFrom(c.notice),
			Doors:    append([]string(nil), c.doors...),
			Props:    append([]string(nil), c.props...),
		}
		for _, at := range c.authoredCells {
			cd.Cells = append(cd.Cells, PositionData{X: at.X, Y: at.Y})
		}
		out.Concealments = append(out.Concealments, cd)
	}

	if len(f.scenery) > 0 {
		out.Scenery = make([]PositionData, len(f.scenery))
		for i, c := range f.scenery {
			out.Scenery[i] = PositionData{X: c.X, Y: c.Y}
		}
	}

	if len(f.props) > 0 {
		out.Props = make([]PropData, len(f.props))
		for i, p := range f.props {
			// Fresh pointers, never the input's own: two ToData calls must
			// not alias one bool.
			blocksMovement, blocksSight := *p.BlocksMovement, *p.BlocksLineOfSight
			pd := PropData{
				ID:                p.ID,
				Holdable:          p.Holdable,
				Holds:             append([]IntelID(nil), p.Holds...),
				Ref:               p.Ref,
				At:                PositionData{X: p.At.X, Y: p.At.Y},
				BlocksMovement:    &blocksMovement,
				BlocksLineOfSight: &blocksSight,
				Facing:            p.Facing,
				Offset:            p.Offset,
				Options:           optionsDataFrom(p.Options),
			}
			if p.Arrives != nil {
				td := triggerDataFrom(p.Arrives)
				pd.Arrives = &td
			}
			out.Props[i] = pd
		}
	}

	if len(f.placed) > 0 {
		out.Placed = make([]PlacedPropData, len(f.placed))
		for i, p := range f.placed {
			// Fresh box, never the compiled one's own: two ToData calls must
			// not alias one rectangle (PlacedPropData's rule, the input copy's
			// reason twice over).
			ppd := PlacedPropData{
				ID:                p.id,
				Placement:         placementDataFrom(p.placement),
				BlocksMovement:    p.blocksMovement,
				BlocksLineOfSight: p.blocksLineOfSight,
				Holdable:          p.holdable,
				Holds:             append([]IntelID(nil), p.holds...),
				Options:           optionsDataFrom(p.options),
				Item:              cloneItem(p.item),
			}
			if p.arrives != nil {
				td := triggerDataFrom(p.arrives)
				ppd.Arrives = &td
			}
			out.Placed[i] = ppd
		}
	}

	if len(f.intel) > 0 {
		out.Intel = make([]IntelData, len(f.intel))
		for i, rec := range f.intel {
			out.Intel[i] = IntelData{ID: rec.ID, Concealment: rec.Reveals.Concealment, Fact: rec.Reveals.Fact}
		}
	}

	if len(f.factions) > 0 {
		out.Factions = make([]FactionData, len(f.factions))
		for i, fa := range f.factions {
			out.Factions[i] = FactionData(fa)
		}
	}

	if len(f.dispositions) > 0 {
		out.Dispositions = make([]DispositionData, len(f.dispositions))
		for i, d := range f.dispositions {
			dd := DispositionData{Between: []FactionID{d.Between[0], d.Between[1]}, Stance: string(d.Stance)}
			switch len(d.Until) {
			case 0:
			case 1:
				td := triggerDataFrom(d.Until[0].When)
				dd.Until, dd.Then = &td, string(d.Until[0].Then)
			default:
				for _, step := range d.Until {
					dd.Steps = append(dd.Steps, UntilStepData{When: triggerDataFrom(step.When), Then: string(step.Then)})
				}
			}
			out.Dispositions[i] = dd
		}
	}

	if len(f.exits) > 0 {
		out.Exits = make([]ExitData, len(f.exits))
		for i, ex := range f.exits {
			out.Exits[i] = ExitData{ID: ex.ID, At: PositionData{X: ex.At.X, Y: ex.At.Y}}
		}
	}

	if f.start != nil {
		out.Start = &StartData{
			At:     PositionData{X: f.start.At.X, Y: f.start.At.Y},
			Facing: f.start.Facing,
		}
	}

	if len(f.sealed) > 0 {
		out.Sealed = make([]PositionData, len(f.sealed))
		for i, c := range f.sealed {
			out.Sealed[i] = PositionData{X: c.X, Y: c.Y}
		}
	}

	if len(f.segments) > 0 {
		out.Segments = make([]SegmentData, len(f.segments))
		for i, seg := range f.segments {
			sd := SegmentData{
				Name:   seg.Name,
				From:   AxialPointData{Q: seg.From.Q, R: seg.From.R},
				To:     AxialPointData{Q: seg.To.Q, R: seg.To.R},
				Height: seg.Height,
			}
			for _, c := range seg.Footprint {
				sd.Footprint = append(sd.Footprint, PositionData{X: c.X, Y: c.Y})
			}
			sd.DoorIDs = append(sd.DoorIDs, seg.DoorIDs...)
			out.Segments[i] = sd
		}
	}

	// THE STRUCTURAL LAYOUT, deep-copied so two ToData calls cannot alias one
	// record and a caller mutating the output cannot reach the field
	// (rpg-project#169).
	if len(f.structuralWalls) > 0 {
		out.StructuralWalls = make([]StructuralWallData, len(f.structuralWalls))
		for i := range f.structuralWalls {
			w := &f.structuralWalls[i]
			swd := StructuralWallData{
				ID:                w.id,
				Ref:               w.ref,
				From:              PositionData{X: w.from.X, Y: w.from.Y},
				To:                PositionData{X: w.to.X, Y: w.to.Y},
				Height:            w.height,
				Thickness:         w.thickness,
				Elevation:         w.elevation,
				MaterialOverrides: materialOverridesData(w.materialOverrides),
				MaterialChannels:  materialChannelsData(w.materialChannels),
				FaceFinishes:      wallFaceFinishesData(w.faceFinishes),
				Sections:          wallSectionsData(w.sections),
			}
			for j := range w.openings {
				o := &w.openings[j]
				od := StructuralOpeningData{ID: o.id, Position: o.position, Width: o.width}
				if o.door != nil {
					od.Door = &StructuralDoorBindingData{
						FramePresentation: doorFramePresentationData(o.door.framePresentation),
						PlacedID:          o.door.placedID,
						DoorID:            o.door.doorID,
						Ref:               o.door.ref,
						From:              PositionData{X: o.door.from.X, Y: o.door.from.Y},
						To:                PositionData{X: o.door.to.X, Y: o.door.to.Y},
					}
				}
				swd.Openings = append(swd.Openings, od)
			}
			out.StructuralWalls[i] = swd
		}
	}

	for _, p := range f.propPresentations {
		out.PropPresentations = append(out.PropPresentations, propPresentationData(p))
	}
	if len(f.walls) > 0 {
		out.Walls = make([]BoundaryData, len(f.walls))
		for i, w := range f.walls {
			out.Walls[i] = BoundaryData{
				From:              PositionData{X: w.From.X, Y: w.From.Y},
				To:                PositionData{X: w.To.X, Y: w.To.Y},
				BlocksMovement:    w.BlocksMovement,
				BlocksLineOfSight: w.BlocksLineOfSight,
				Height:            w.Height,
			}
		}
	}

	return out
}

// LoadEncounterInput carries everything LoadEncounter needs: what persisted, and
// what is alive for this call.
//
// The two are deliberately separate fields rather than one. Data is the
// persistence shape — the host round-trips it as bytes it never constructs, which
// is the whole basis of this module's replaceability promise. A Decider is a live
// behaviour object and could not ride on Data even if we wanted it to: it does not
// serialize. Keeping them apart in an Input states that distinction where a caller
// reads it, instead of leaving it implied by two positional parameters.
type LoadEncounterInput struct {
	// Data is the persisted encounter, as produced by Encounter.ToData.
	Data EncounterData

	// Capabilities is every capability a loaded encounter asks of its host,
	// exactly as on [SetupInput] and for the same reasons: a loaded encounter
	// runs trigger detection from its first sight refresh, its bubble can land
	// on an unplayed member the moment it is reconstituted, and its clock can
	// advance at once. A blob that comes back without one is as unusable as a
	// Setup without one. Refused at the door, never guarded at the use site,
	// never defaulted. CheckResolver and Witness are required exactly when
	// the persisted field carries concealed structure, which depends on Data,
	// so [LoadEncounter] refuses them in its body rather than in Validate.
	Capabilities

	// IDs is the id source, exactly as on [SetupInput]: optional, nil is
	// the wall clock and crypto/rand.
	IDs record.IDSource

	// Sites resolves [EncounterData.SiteHash] (site.go): optional, nil is
	// [DefaultSites].
	Sites SiteProvider

	// Site is the site's authored source, for a host that holds the site
	// piece apart from the checkpoint and a provider that may not hold the
	// hash yet: compiled on a miss and refused unless it hashes to
	// [EncounterData.SiteHash]. Optional; nil asks the provider by hash alone.
	Site *SiteData

	// Senders are the senders a list may answer to besides the world, exactly
	// as on [SetupInput].
	Senders []Sender
}

// Validate reports whether the input is usable. It checks only the input's own
// shape; everything about the encounter itself is validated by LoadEncounter.
//
// Returns ErrNilInput — not ErrInvalidData — for a nil input, matching
// NewEncounter and every other *XxxInput seam in this module. The distinction is
// the sentinel's own documented one: ErrNilInput "indicates a caller defect",
// while ErrInvalidData means the persisted blob does not describe a valid
// encounter. A nil input supplied no blob at all, so it cannot be invalid data.
func (in *LoadEncounterInput) Validate() error {
	if in == nil {
		return fmt.Errorf("load encounter: %w", ErrNilInput)
	}
	if err := in.Capabilities.Validate(); err != nil {
		return fmt.Errorf("load encounter: %w", err)
	}
	return nil
}

// LoadEncounter reconstructs an Encounter from persistent data and re-attached deciders.
//
// Returns ErrNilInput for a nil input — a caller defect, distinct from the
// ErrInvalidData every rejection below carries, which means the persisted blob
// does not describe a valid encounter.
//
// Validation order (R5 — validate all before constructing): no endings,
// empty/reserved ending keys, duplicate ending keys, kind/reached_position
// checks, undeclared outcome ending; THEN THE SITE (site.go, rpg-project#879
// S5): a checkpoint with no site hash is refused by name, the hash is
// resolved through the provider (a miss with no piece fails closed with
// [ErrUnknownSite]; a piece is compiled by the SAME [CompileSite] Setup's
// field goes through, with the wire-only checks — the room-chain
// tombstones, an absent or unknown void or orientation word, an absent
// REQUIRED pointer — and every compileField rule), the checkpoint's doors
// must stand where the site's do, and their states go through the SAME
// validateDoorInputs Setup uses; THEN the concealment gate (the two
// capabilities required exactly when the field carries concealed structure,
// and the persisted world agreeing with the field — rpg-toolkit#1371); THEN
// empty or duplicate member IDs, member
// cell presence (a missing cell is the pre-#1106 room-local dialect
// announcing itself — MemberData's doc comment) then integrality then that
// cell being floor, ending trigger validity (the SAME validateEndingTriggers
// Setup uses), an abandoned outcome with members still present, outcome
// member cell presence then floor, everMembers missing a current member.
//
// One check runs OUTSIDE this up-front pass, later, during member re-placement and
// decider re-attachment (construction has already begun by then): a player member
// naming a Decider in the reattachment map (design law C2, enforced identically at
// Setup, Join, and here). This is not an R5 violation — nothing external is mutated,
// and the partially-built Encounter is discarded on this error like any other — but it
// is a real ordering asymmetry against the up-front list above; a future cleanup could
// hoist it into the member validation loop instead.
//
// The field validation, run when the site compiles, is deliberately the SAME Setup runs, not a parallel
// reimplementation — Setup and Load diverging on the W-laws was flagged
// explicitly in #929 T1 review as a drift risk. Every error the shared
// validator returns is wrapped once more with ErrInvalidData (multi-%w, this
// module's established load-error style). The shared validator's own
// messages carry no verb prefix, so this wrap is the ONLY place "load
// encounter:" enters those messages — NewEncounter wraps the identical
// unprefixed errors with "newencounter:" instead.
//
// Leaf loaders (clock, intel, record) are called and their rejections are wrapped.
// Intel gets one check of its own first, because it cannot make it itself: a stored
// sight payload naming a room is a pre-#1044 room-local frame, and intel holds
// payloads as opaque bytes by contract — see refuseRoomLocalSightings.
// On success, the field is compiled into the canvas via the same compileCanvas
// Setup uses (no re-surveil), and members are re-placed at their persisted
// absolute cells.
func LoadEncounter(input *LoadEncounterInput) (*Encounter, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := validateSightAreasData(input.Data.SightAreas); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}
	data := input.Data
	senders, err := newSenderSet(input.Senders)
	if err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// R5: Validate everything before constructing
	if err := validateGameStatuses(data.GameStatuses); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}
	// No endings
	if len(data.Endings) == 0 {
		return nil, fmt.Errorf("load encounter: bad endings: %w: %w", ErrInvalidData, ErrNoEnding)
	}

	// Validate ending keys and kinds: empty/reserved, duplicate (#929
	// hardening round E — the SAME liveness hole NewEncounter's
	// identical check closes, mirrored at Load), and kind.
	seenEndingKeys := make(map[string]bool, len(data.Endings))
	for _, ed := range data.Endings {
		if ed.Key == "" || ed.Key == "abandoned" || ed.Key == partyDefeatedEnding {
			return nil, fmt.Errorf("load encounter: bad endings: %w: %w", ErrInvalidData, ErrNoEnding)
		}
		if seenEndingKeys[ed.Key] {
			return nil, fmt.Errorf("load encounter: duplicate ending %q: %w: %w", ed.Key, ErrInvalidData, ErrNoEnding)
		}
		seenEndingKeys[ed.Key] = true

		switch ed.Kind {
		case "reached_position", "external", "member_down", "exited_holding", "round", "fact", "stance", "left":
		case "not":
			// The inner half is bytes too: refused here as any persisted
			// trigger is, before validateEndingTriggers judges its scope.
			if _, nerr := triggerFromData(ed.triggerData()); nerr != nil {
				return nil, fmt.Errorf("load encounter: ending %q: %w: %w", ed.Key, ErrInvalidData, nerr)
			}
		default:
			return nil, fmt.Errorf("load encounter: unknown ending kind %q: %w: %w", ed.Kind, ErrInvalidData, ErrNoEnding)
		}

		// A stance ending names two factions or it is not a stance at all —
		// the trust boundary refusing bytes that are not an ending, before
		// validateEndingTriggers asks whether the pair can reach the stance.
		if ed.Kind == "stance" && len(ed.Between) != 2 {
			return nil, fmt.Errorf(
				"load encounter: ending %q stance names %d factions, and a stance is between two: %w: %w",
				ed.Key, len(ed.Between), ErrInvalidData, ErrNoEnding)
		}

		// A reached_position ending without a position would panic at
		// construction — LoadEncounter is the trust boundary for
		// persisted bytes and must reject, never crash (T6 review M2).
		if ed.Kind == "reached_position" && ed.At == nil {
			return nil, fmt.Errorf(
				"load encounter: ending %q reached_position has no at — a room-local target from before rpg-project#256, recreate the save: %w: %w",
				ed.Key, ErrInvalidData, ErrNoEnding)
		}

		// A member_down ending without a member is the same class of refusal
		// validateEndingTriggers makes at Setup: empty has no semantics yet
		// (see TriggerMemberDown's doc), and the trust boundary rejects it
		// rather than loading an ending that can never fire.
		if ed.Kind == "member_down" && ed.Member == "" {
			return nil, fmt.Errorf(
				"load encounter: ending %q member_down names no member: %w: %w",
				ed.Key, ErrInvalidData, ErrNoEnding)
		}

		// An exited_holding ending missing either half is the same class of
		// refusal: it could never fire. Whether the exit and the item EXIST
		// in this field is validateEndingTriggers' question, run below
		// against the compiled field — this is the trust boundary refusing
		// bytes that are not an ending at all.
		if ed.Kind == "exited_holding" && (ed.Exit == "" || ed.Item == "") {
			return nil, fmt.Errorf(
				"load encounter: ending %q exited_holding names exit %q and item %q, and needs both: %w: %w",
				ed.Key, ed.Exit, ed.Item, ErrInvalidData, ErrNoEnding)
		}

		// A `left` ending's `if` is a predicate in the one grammar, so it is
		// refused here as any persisted trigger is: a kind this build does
		// not write is bytes that are not a condition. Which kinds an `if`
		// may be is validateEndingTriggers' question, below.
		if ed.If != nil {
			if _, ierr := triggerFromData(*ed.If); ierr != nil {
				return nil, fmt.Errorf("load encounter: ending %q if: %w: %w", ed.Key, ErrInvalidData, ierr)
			}
		}
	}

	// Validate outcome (if present) references a declared ending
	if data.Outcome != nil {
		found := false
		if data.Outcome.Ending == "abandoned" || data.Outcome.Ending == partyDefeatedEnding {
			found = true // Composition-owned reserved endings are valid
		} else {
			for _, ed := range data.Endings {
				if ed.Key == data.Outcome.Ending {
					found = true
					break
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("load encounter: outcome ending %q not declared: %w: %w", data.Outcome.Ending, ErrInvalidData, ErrNoEnding)
		}
	}

	// THE SITE, BY HASH (site.go, rpg-project#879 S5): the field is content
	// the record references, compiled once per process and shared. A blob
	// with no hash is the pre-site dialect, which carried its field inline;
	// a hash the provider cannot resolve fails closed by name. Everything a
	// field can get wrong was refused when the site compiled ([CompileSite]),
	// for both seams.
	if data.SiteHash == "" {
		return nil, fmt.Errorf(
			"load encounter: the checkpoint names no site (site_hash) — a blob from before rpg-project#879 S5 carried its field inline, recreate the save: %w: %w",
			ErrInvalidData, ErrUnknownSite)
	}
	site, err := resolveSite(input.Sites, &SiteInput{Hash: data.SiteHash, Data: input.Site})
	if err != nil {
		if errors.Is(err, ErrUnknownSite) {
			return nil, fmt.Errorf("load encounter: %w", err)
		}
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// Doors: the state is the checkpoint's, the geometry the site's. The
	// load-only part is resolving the persisted word and lock back into a
	// state; the geometry must be the site's own, and the state goes
	// through the SAME validator Setup runs (rpg-toolkit#1123).
	doorInputs, err := convertDoorDataToDoorInput(data.Doors)
	if err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}
	if err = site.checkDoors(doorInputs); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}
	f := site.instanceField()
	if err = validateDoorInputs(f, doorInputs); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// Concealment (rpg-toolkit#1371): the two capabilities are required
	// exactly when the field declares a concealment — SetupInput's own
	// rule, applied at the load door.
	fieldConcealed := len(f.concealments) > 0
	if fieldConcealed {
		if err = input.validateConcealed(); err != nil {
			return nil, fmt.Errorf("load encounter: %w", err)
		}
	}
	// Validate members: no duplicates, cells present, integral and floor
	seenIDs := make(map[MemberID]bool)
	memberOptions := make(map[MemberID][]Option, len(data.Members))
	memberChannels := make(map[MemberID][]MaterialChannelAdjustment, len(data.Members))
	for _, m := range data.Members {
		// Empty member IDs are unreachable (Setup and Join both reject).
		if m.ID == "" {
			return nil, fmt.Errorf("load encounter: empty member id: %w: %w", ErrInvalidData, ErrNoMember)
		}
		if seenIDs[m.ID] {
			return nil, fmt.Errorf("load encounter: duplicate member %q: %w: %w", m.ID, ErrInvalidData, ErrDuplicateMember)
		}
		seenIDs[m.ID] = true
		if eqerr := validateEquipment(fmt.Sprintf("member %q", m.ID), m.Equipment); eqerr != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, eqerr)
		}

		// A missing cell is how the pre-#1106 dialect announces itself: that
		// blob's "room" and "position" keys land nowhere on today's shape, so
		// the field arrives absent rather than wrong (MemberData's doc
		// comment). Checked FIRST, so the older mistake is named as itself
		// instead of surfacing as an out-of-bounds (0,0).
		if m.Cell == nil {
			return nil, fmt.Errorf(
				"load encounter: member %q has no cell — a room-local placement from before rpg-toolkit#1106, recreate the save: %w: %w",
				m.ID, ErrInvalidData, ErrBadPlacement)
		}

		cell := spatial.Position{X: m.Cell.X, Y: m.Cell.Y}

		// A stored facing is a bearing this build would have written, or
		// absent (MemberData.Facing).
		if err := validateFacing(m.Facing); err != nil {
			return nil, fmt.Errorf("load encounter: member %q: %w: %w", m.ID, ErrInvalidData, err)
		}
		if err := validateDwellData(m.Dwell); err != nil {
			return nil, fmt.Errorf("load encounter: member %q: %s: %w", m.ID, err, ErrInvalidData)
		}
		if m.Clock != "" && m.Clock != worldClockName {
			return nil, fmt.Errorf("load encounter: member %q: seated on clock %q, and this build knows only the world clock: %w",
				m.ID, m.Clock, ErrInvalidData)
		}

		// Integral axial cells, asked FIRST and named as itself — the same
		// order and the same words Step and Join use (isIntegralHexCell).
		// Ownership refuses a fractional cell too, but it would report it as
		// "owned by no region", which sends whoever reads it to the map
		// instead of to their arithmetic.
		if !isIntegralHexCell(cell) {
			return nil, fmt.Errorf("load encounter: member %q cell is not an integral axial cell: %w: %w", m.ID, ErrInvalidData, ErrBadPlacement)
		}

		// Some region must hold the cell. One check, two defects — a cell
		// outside the field entirely, and a cell in the space BETWEEN
		// regions, which the canvas spans but which is not floor. The SAME
		// lookup the live verbs use (rpg-toolkit#1108).
		if !f.isStandable(cell) {
			return nil, fmt.Errorf("load encounter: member %q cell is owned by no region: %w: %w", m.ID, ErrInvalidData, ErrBadPlacement)
		}

		// STANDABLE INCLUDES UNCOVERED at load too (issue #1753): the same
		// standing fact Setup and Join ask, at the load door — load is the
		// trust boundary for the blob, and a member saved onto a footprint's
		// centre is a state no save of this build can produce, however it
		// came to be. Refused before a live encounter is returned, by the
		// same centre-covered fold every placement question asks.
		if prop, covered := f.standingBlocks(cell); covered {
			return nil, fmt.Errorf("load encounter: member %q cell [%g,%g] is covered by placed prop %q: %w: %w",
				m.ID, cell.X, cell.Y, prop, ErrInvalidData, ErrBadPlacement)
		}

		if err := validateAppearanceRef(m.AppearanceRef); err != nil {
			return nil, fmt.Errorf("load encounter: member %q: %w: %w", m.ID, ErrInvalidData, err)
		}
		if err := validateDefaultActivityRef(m.DefaultActivityRef); err != nil {
			return nil, fmt.Errorf("load encounter: member %q: %w: %w", m.ID, ErrInvalidData, err)
		}
		channels, err := materialChannelsFromData(m.MaterialChannels)
		if err != nil {
			return nil, fmt.Errorf("load encounter: member %q: %w: %w", m.ID, ErrInvalidData, err)
		}
		memberChannels[m.ID] = channels

		// A faction this field does not have, or a mind in the wrong
		// faction, is the SAME refusal Setup and Join make — a blob that
		// names a side the dungeon never declared was edited.
		if err := f.validateMemberFaction(m.ID, m.Kind, m.Faction); err != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
		}

		// And an answer table this build could not roll is refused here for
		// the same reason: LoadEncounter is the trust boundary for a blob
		// somebody edited, and an unknown outcome key would otherwise sit in
		// the run looking authored until a player finally spoke to it.
		if len(m.Table) != 0 || m.Recipe != nil || m.Machine != nil {
			return nil, fmt.Errorf("load encounter: member %q needs canonical behaviors, not retired machine/table data: %w", m.ID, ErrInvalidData)
		}

		// And its lines, for the table's reason, by the same two refusals
		// Setup and Join make (option.go).
		options, err := f.loadOptions(m.ID, m.Options)
		if err != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
		}
		memberOptions[m.ID] = options
	}

	// The reserve (rpg-project#375, reserve.go): every entry is a member the
	// run could hold — an id nobody else on the roster or in the reserve
	// has, a monster, a standable cell to arrive at, a faction this field
	// has, records it declares, and a predicate that can hold — the SAME
	// refusals Setup and Join make for a member with an Arrives.
	reserveTriggers := make([]Trigger, len(data.Reserve))
	reserveOptions := make([][]Option, len(data.Reserve))
	reserveChannels := make([][]MaterialChannelAdjustment, len(data.Reserve))
	for i, r := range data.Reserve {
		if r.ID == "" {
			return nil, fmt.Errorf("load encounter: reserve %d has no id: %w: %w", i, ErrInvalidData, ErrNoMember)
		}
		if seenIDs[r.ID] {
			return nil, fmt.Errorf("load encounter: reserve %q is also a member, or reserved twice: %w: %w",
				r.ID, ErrInvalidData, ErrDuplicateMember)
		}
		seenIDs[r.ID] = true
		if eqerr := validateEquipment(fmt.Sprintf("reserve %q", r.ID), r.Equipment); eqerr != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, eqerr)
		}
		cell := spatial.Position{X: r.Cell.X, Y: r.Cell.Y}
		if !isIntegralHexCell(cell) {
			return nil, fmt.Errorf("load encounter: reserve %q cell is not an integral axial cell: %w: %w",
				r.ID, ErrInvalidData, ErrBadPlacement)
		}
		if !f.isStandable(cell) {
			return nil, fmt.Errorf("load encounter: reserve %q cell %s: %w: %w",
				r.ID, f.notStandable(cell), ErrInvalidData, ErrBadPlacement)
		}
		// And UNCOVERED, the same standing fact the arrival will ask when the
		// predicate holds (reserve.go) — a reserved seat inside a placed
		// footprint is a run that can never seat the waiter, refused at the
		// load door rather than at the first arrival attempt.
		if prop, covered := f.standingBlocks(cell); covered {
			return nil, fmt.Errorf("load encounter: reserve %q cell [%g,%g] is covered by placed prop %q: %w: %w",
				r.ID, cell.X, cell.Y, prop, ErrInvalidData, ErrBadPlacement)
		}
		channels, err := materialChannelsFromData(r.MaterialChannels)
		if err != nil {
			return nil, fmt.Errorf("load encounter: reserve %q: %w: %w", r.ID, ErrInvalidData, err)
		}
		reserveChannels[i] = channels
		if err := validateMemberFacts(memberFacts{
			ID:                 r.ID,
			MaterialChannels:   channels,
			AppearanceRef:      r.AppearanceRef,
			DefaultActivityRef: r.DefaultActivityRef,
			Facing:             r.Facing,
			Table:              tableFromData(r.Table),
			Machine:            r.Recipe,
			Behaviors:          behaviorInputOf(r.Behaviors),
			BlockingStates:     r.BlockingStates,
			Outcomes:           r.Outcomes,
			RoleOutcomes:       r.RoleOutcomes,
			Senders:            senders,
		}); err != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, err)
		}
		options, err := f.loadOptions(r.ID, r.Options)
		if err != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, err)
		}
		reserveOptions[i] = options
		if err := f.validateMemberFaction(r.ID, r.Kind, r.Faction); err != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, err)
		}
		for _, id := range r.Holds {
			if _, declared := f.intelByID[id]; !declared {
				return nil, fmt.Errorf("load encounter: reserve %q holds intel %q: %w: %w", r.ID, id, ErrInvalidData, ErrNoIntel)
			}
		}
		t, err := triggerFromData(r.Arrives)
		if err != nil {
			return nil, fmt.Errorf("load encounter: reserve %q arrives: %w: %w", r.ID, ErrInvalidData, err)
		}
		if err := f.validateArrival(r.ID, r.Kind, t); err != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, err)
		}
		reserveTriggers[i] = t
	}

	// A TriggerReachedPosition ending must name a reachable cell — the SAME
	// shared validator Setup uses (#929 T3 Opus round F5;
	// validateEndingTriggers' doc comment), fed the wire endings resolved to
	// their runtime Trigger via endingTriggerFromData — the SAME conversion
	// the "Restore declared endings" construction below reuses, so the
	// switch on ed.Kind exists exactly once, not twice.
	endingInputsForValidation := make([]EndingInput, len(data.Endings))
	for i, ed := range data.Endings {
		endingInputsForValidation[i] = EndingInput{
			Key: ed.Key, Trigger: endingTriggerFromData(ed), If: endingIfFromData(ed), Result: ed.Outcome,
		}
	}
	if err := validateEndingTriggers(f, endingInputsForValidation); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// The persisted knowledge must be knowledge this field can mint: a
	// concealment it declares, or a fact it mentions. A world key on a field
	// that hides nothing and has learned nothing is a shape this build never
	// writes — an edited blob, refused by name.
	var worldFacts, heldFacts []journalEntry
	if data.Journal != nil {
		worldFacts, heldFacts = splitJournal(data.Journal)
		if !fieldConcealed && len(data.Journal.Facts) == 0 {
			return nil, fmt.Errorf(
				"load encounter: blob carries an empty journal but the field declares no concealment: %w", ErrInvalidData)
		}
		// The roster's and the reserve's own authored facts count as
		// mintable too — see mintedFactIDs. Both lists, because a member
		// waiting to arrive carries the same authored fact it will carry
		// when it stands on the floor.
		taught := make([]FactID, 0, len(data.Members)+len(data.Reserve))
		for _, m := range data.Members {
			taught = append(taught, taughtFactsOf(m.Behaviors)...)
			taught = append(taught, taughtOptionFactsOf(m.Options)...)
		}
		for _, r := range data.Reserve {
			taught = append(taught, taughtFactsOf(r.Behaviors)...)
			taught = append(taught, taughtOptionFactsOf(r.Options)...)
		}
		mintable := mintedFactIDs(f, triggersOf(endingInputsForValidation), taught)
		if err = validateWorldFacts(
			worldFacts, f, mintable, turnablePairsOf(f), data.EverMembers,
		); err != nil {
			return nil, fmt.Errorf("load encounter: %w", err)
		}
	}

	// Outcome members must reference rooms that exist with in-bounds
	// positions (design R9 — the outcome list was wholly unvalidated,
	// T6 review M5), and an abandoned outcome with members still
	// present is unreachable (abandonment means the membership emptied).
	if data.Outcome != nil {
		if data.Outcome.Ending == "abandoned" && len(data.Members) > 0 {
			return nil, fmt.Errorf("load encounter: abandoned outcome with members present: %w", ErrInvalidData)
		}
		for _, om := range data.Outcome.Members {
			// A missing cell is how the pre-#1068 dialect announces itself:
			// that blob's "position" key lands nowhere on today's shape, so
			// the field arrives absent rather than wrong (MemberOutcomeData's
			// doc comment). Checked FIRST, so the older mistake is named as
			// itself instead of surfacing as an out-of-bounds (0,0).
			if om.Cell == nil {
				return nil, fmt.Errorf("load encounter: outcome member %q has no cell — a room-local outcome from before rpg-toolkit#1068, recreate the save: %w: %w", om.ID, ErrInvalidData, ErrBadPlacement)
			}
			// Where they finished has to be floor — the SAME question, asked
			// the SAME way, as for a live member above. This used to be an
			// inline third implementation of region ownership, checking the
			// cell against the region NAMED BESIDE IT in the blob; with the
			// region derived rather than stored there is nothing to
			// cross-check, only somewhere to be (rpg-toolkit#1108).
			if !f.isStandable(spatial.Position{X: om.Cell.X, Y: om.Cell.Y}) {
				return nil, fmt.Errorf("load encounter: outcome member %q cell is owned by no region: %w: %w", om.ID, ErrInvalidData, ErrBadPlacement)
			}
			// And UNCOVERED, the same standing fact the live member check asks
			// (issue #1753): a finished position inside a footprint's centre
			// is a state this build's own steps and arrivals cannot have
			// produced, refused at the load door like the rest.
			if prop, covered := f.standingBlocks(spatial.Position{X: om.Cell.X, Y: om.Cell.Y}); covered {
				return nil, fmt.Errorf("load encounter: outcome member %q cell [%g,%g] is covered by placed prop %q: %w: %w",
					om.ID, om.Cell.X, om.Cell.Y, prop, ErrInvalidData, ErrBadPlacement)
			}
		}
	}

	// Validate everMembers contains all current members
	for _, m := range data.Members {
		found := false
		for _, em := range data.EverMembers {
			if em == m.ID {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("load encounter: member %q missing from ever_members: %w: %w", m.ID, ErrInvalidData, ErrBadMember)
		}
	}

	// Leaf validation via loaders (delegated — they own their rules).
	// Load ONCE and keep the results: a second call with a discarded
	// error was a needless crash path (T6 review, item 8).
	loadedClock, err := clock.LoadTick(data.Clock)
	if err != nil {
		return nil, fmt.Errorf("load encounter clock: %w: %w", ErrInvalidData, err)
	}

	var loadedBubbles []*clock.Turn
	if len(data.Bubbles) > 0 && len(data.Initiative) == 0 {
		return nil, fmt.Errorf("load encounter: a fight saved without its initiative totals: %w", ErrSavedByOlderVersion)
	}
	if len(data.Initiative) != len(data.Bubbles) {
		return nil, fmt.Errorf("load encounter: %d initiative entries for %d bubbles: %w",
			len(data.Initiative), len(data.Bubbles), ErrInvalidData)
	}
	if len(data.Bubbles) > 0 {
		loadedBubbles = make([]*clock.Turn, 0, len(data.Bubbles))
		for i := range data.Bubbles {
			// An idle bubble has no meaning in a blob: a bubble exists only
			// while a fight does, and every verb that can empty one prunes it
			// in the same call (dropBubbleIfIdle) — this module never writes
			// this shape, so reading it means the blob was edited.
			if len(data.Bubbles[i].Order) == 0 {
				return nil, fmt.Errorf("load encounter bubble %d: idle bubble persisted: %w", i, ErrInvalidData)
			}
			b, berr := clock.LoadTurn(data.Bubbles[i])
			if berr != nil {
				return nil, fmt.Errorf("load encounter bubble %d: %w: %w", i, ErrInvalidData, berr)
			}
			loadedBubbles = append(loadedBubbles, b)
		}
	}
	loadedTotals := make(map[*clock.Turn]map[MemberID]int, len(loadedBubbles))

	// R6 — an entity belongs to at most one clock. Validated HERE rather than
	// trusted, because this is the trust boundary for persisted bytes: a blob
	// placing someone in two clocks at once would make ClockOf's answer depend
	// on iteration order, and the whole point of reaching a bubble through a
	// member is that the lookup is a function.
	// Only members may be on a clock, and no member may be on two.
	//
	// The membership half is not decoration. A non-member on the world clock
	// accrues budget on every Advance forever; a non-member in a bubble order
	// can be reported as Active, so ClockOf would answer a real member's
	// question by naming somebody who is not in the encounter. Neither
	// announces itself — the encounter simply runs with a passenger. LoadTick
	// rejects some of these incidentally (a budget above the high-water mark),
	// which is exactly the kind of accidental coverage that reads as a
	// guarantee: a ghost with budget 0 sails through, and a bubble made
	// entirely of non-members loaded clean before this check existed.
	isMember := make(map[core.EntityID]struct{}, len(data.Members))
	for _, m := range data.Members {
		isMember[m.ID] = struct{}{}
	}

	onAClock := make(map[core.EntityID]struct{})
	tickMembers, err := loadedClock.Members()
	if err != nil {
		return nil, fmt.Errorf("load encounter clock members: %w: %w", ErrInvalidData, err)
	}
	for _, id := range tickMembers {
		if _, ok := isMember[id]; !ok {
			return nil, fmt.Errorf(
				"load encounter clock: %q is on the world clock but is not a member: %w",
				id, ErrInvalidData)
		}
		onAClock[id] = struct{}{}
	}
	for i, b := range loadedBubbles {
		order, oerr := b.Order()
		if oerr != nil {
			return nil, fmt.Errorf("load encounter bubble %d order: %w: %w", i, ErrInvalidData, oerr)
		}
		for _, id := range order {
			if _, ok := isMember[id]; !ok {
				return nil, fmt.Errorf(
					"load encounter bubble %d: %q is in the order but is not a member: %w",
					i, id, ErrInvalidData)
			}
			if _, dup := onAClock[id]; dup {
				return nil, fmt.Errorf(
					"load encounter bubble %d: %q is on more than one clock: %w",
					i, id, ErrInvalidData)
			}
			onAClock[id] = struct{}{}
		}
		inOrder := make(map[MemberID]bool, len(order))
		for _, id := range order {
			inOrder[MemberID(id)] = true
		}
		for id := range data.Initiative[i].Totals {
			if !inOrder[id] {
				return nil, fmt.Errorf(
					"load encounter bubble %d: an initiative total for %q, who is not in the order: %w",
					i, id, ErrInvalidData)
			}
		}
		kept := make(map[MemberID]int, len(data.Initiative[i].Totals))
		for id, total := range data.Initiative[i].Totals {
			kept[id] = total
		}
		loadedTotals[b] = kept
	}

	// The pause, validated before anything is constructed (R5) and against
	// the roster just indexed. Reject, never crash — this is the trust
	// boundary for bytes no version of this module may have written. Note
	// what it deliberately does NOT check: see validatePause.
	if err = validatePause(data.Pause, isMember); err != nil {
		return nil, err
	}
	if data.Pause != nil && data.Outcome != nil {
		return nil, fmt.Errorf(
			"load encounter pause %q: the encounter is already closed: %w",
			data.Pause.Member, ErrInvalidData)
	}

	if err = requirePerceptionSubjects(data.PerceptionSubjects); err != nil {
		return nil, err
	}
	if err = refuseRoomLocalSightings(data.Perception, f.isThing); err != nil {
		return nil, err
	}

	loadedIntel, err := perception.Load(data.Perception)
	if err != nil {
		return nil, fmt.Errorf("load encounter intel: %w: %w", ErrInvalidData, err)
	}

	loadedLog, err := record.LoadLog(data.Log, record.WithIDSource(input.IDs))
	if err != nil {
		return nil, fmt.Errorf("load encounter log: %w: %w", ErrInvalidData, err)
	}

	// THE PARTY'S SHARING DIAL (sharing.go): the same rule Setup asks.
	if err := validateSharing(data.Sharing); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}
	savedLines := make([][]Option, 0, len(memberOptions)+len(reserveOptions))
	for _, id := range slices.Sorted(maps.Keys(memberOptions)) {
		savedLines = append(savedLines, memberOptions[id])
	}
	savedLines = append(savedLines, reserveOptions...)
	savedNotes := make([]map[string][]Consequence, 0, len(data.Members)+len(data.Reserve))
	for _, m := range data.Members {
		savedNotes = append(savedNotes, notesOf(m.Outcomes, m.RoleOutcomes)...)
	}
	for _, r := range data.Reserve {
		savedNotes = append(savedNotes, notesOf(r.Outcomes, r.RoleOutcomes)...)
	}
	granted := grantedTopics(savedNotes, savedLines...)
	if err := checkTopicValues(granted); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}
	for _, id := range slices.Sorted(maps.Keys(memberOptions)) {
		if err := validateOptionTopics(granted, memberOptions[id]); err != nil {
			return nil, fmt.Errorf("load encounter: member %s: %w: %w", id, ErrInvalidData, err)
		}
		if err := f.checkGrantTargets("member "+string(id), memberOptions[id], false); err != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
		}
	}
	for i, options := range reserveOptions {
		if err := validateOptionTopics(granted, options); err != nil {
			return nil, fmt.Errorf("load encounter: reserve %d: %w: %w", i, ErrInvalidData, err)
		}
	}
	if err := validatePropTopics(granted, f); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// All validated; now reconstruct via the same path Setup uses. THE ONE
	// WORLD's journal is built with the struct, not later: the percept
	// rebuild below reaches Atlas, which folds it, so a nil here would be a
	// panic on the load path rather than an empty answer.
	world := newEncounterWorld()
	e := &Encounter{
		senders:             senders,
		visibleCacheEntries: visibleCacheBound,
		discovery:           copyDiscoveryStates(data.Discovery),
		sneakVerdicts:       copySneakVerdicts(data.SneakVerdicts),
		sightSweeps:         copySightSweeps(data.SightSweeps),
		given:               givenFromData(data.Given),
		// THE LAST LOOK IS THE SAVED HIGH-WATER (rpg-project#762): a verb
		// ends with a look, so the reading a blob was saved at is the one
		// every current sighting in it is known true at. Derived, not stored.
		lastLook:      uint64(data.Clock.HighWater),
		sightAreas:    sightAreasFromData(data.SightAreas),
		members:       make(map[MemberID]*memberRecord),
		everMembers:   make(map[MemberID]bool),
		initiative:    input.Initiative,
		participation: input.Participation,
		sight:         input.Sight,
		equipment:     input.Equipment,
		conditions:    input.Conditions,
		sheets:        input.Sheets,
		driver:        input.Driver,
		roller:        input.Roller,
		striker:       input.Striker,
		disengager:    input.Disengager,
		dasher:        input.Dasher,
		activator:     input.Activator,
		mover:         input.Mover,
		announcer:     input.Announcer,
		endings:       nil,
		retention:     normalizeRetention(data.Retention),
		gameStatuses:  cloneGameStatuses(data.GameStatuses),
		logFloor:      logFloorOf(data.Log),
		field:         f,
		site:          site,
		world:         world,
		holdings:      newHoldings(world.log),
		granted:       granted,
		sharing:       data.Sharing,
	}

	// Compile the field into the canvas — the SAME compileCanvas
	// NewEncounter runs, on the SAME already-validated field, so a reloaded
	// encounter's map is built by one implementation rather than a mirrored
	// second one (#929 T2's shared-validator lesson, applied to
	// construction).
	e.doors, e.doorsByID = doorRecordsFrom(doorInputs)

	// The concealment capabilities, held exactly when the field declares a
	// concealment; the world exists either way (world.go).
	if fieldConcealed {
		e.witness = input.Witness
	}
	// Held whenever supplied, as at Setup: a sneaker's Stealth roll asks it on
	// any field (sneak.go).
	e.checkResolver = input.CheckResolver

	// The graph is reseeded from the field (construction truth) once the
	// roster and endings are known below, and the persisted facts are replayed
	// into the one journal further down. Load-act-save, no migration: an
	// absent journal on a concealed field is a run where nothing has happened
	// yet.

	// The journal replayed — see EncounterData.Journal. Every fact goes back
	// in the ONE stored order, knowledge and holdings interleaved as they
	// happened. This is also the ONE restore of "who has what": nothing
	// re-seeds [MemberInput.Holds] here, because the journal already holds
	// whatever is left of it after however much looting happened.
	if data.Journal != nil {
		if err = validateHoldingsFacts(heldFacts, f, data.EverMembers); err != nil {
			return nil, fmt.Errorf("load encounter: %w", err)
		}
		if err = replayJournal(e.world, data.Journal); err != nil {
			return nil, fmt.Errorf("load encounter: %w", err)
		}
	}

	// The reserve's two halves must agree (reserve.go): a member the blob
	// still holds in reserve cannot also have arrived — the journal would say
	// it came and the reserve would say it is waiting, and a fold cannot
	// serve both.
	if data.Journal != nil {
		for _, fd := range data.Journal.Facts {
			id, _, ok := parseArrived(fd.Kind)
			if !ok || journal.EntityID(fd.Subject) != memberSubject(MemberID(id)) {
				continue
			}
			for _, r := range data.Reserve {
				if r.ID == MemberID(id) {
					return nil, fmt.Errorf("load encounter: reserve %q has already arrived (%s): %w", id, fd.Kind, ErrInvalidData)
				}
			}
		}
	}

	// The canvas, with every prop that has arrived from reserve standing
	// where it landed — folded from the facts just replayed — and every prop
	// still waiting kept off it (reserve.go).
	// The field's own reader for the placed contributors, attached before
	// anything measures one (rpg-toolkit#1854, [field.holdings]).
	f.attachHoldings(e.holdings)
	e.canvas, err = f.compileCanvas(e.doors, e.holdings.arrivedProps())
	if err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// Load leaf state (constructors always succeed after validation)
	e.clock = loadedClock
	e.bubbles = loadedBubbles
	e.initiativeTotals = loadedTotals
	e.landed = wakeBeatsFrom(data.Landed)
	e.intelLog = loadedIntel
	e.story = loadedLog

	// Restore presence before registering any bodies. PlaceEntity still checks
	// terrain and props, but memberBlocks sees an empty roster throughout:
	// a reaction may have interrupted a legal crossing on an ally's cell.
	// Once registered, those same entities enforce blocking on fresh arrivals.
	for _, m := range data.Members {
		entity := e.newMemberEntity(m.ID, m.Kind)

		if err = e.canvas.PlaceEntity(entity, spatial.Position{X: m.Cell.X, Y: m.Cell.Y}); err != nil {
			return nil, fmt.Errorf("load encounter member placement: %w: %w: %w", ErrInvalidData, ErrBadPlacement, err)
		}
	}
	for _, m := range data.Members {
		member := &memberRecord{
			ID:                 m.ID,
			Kind:               m.Kind,
			Name:               m.Name,
			AppearanceRef:      m.AppearanceRef,
			DefaultActivityRef: m.DefaultActivityRef,
			MaterialChannels:   cloneMaterialChannels(memberChannels[m.ID]),
			Options:            memberOptions[m.ID],
			Table:              tableFromData(m.Table),
			Temper:             temperFromData(m.Temper),
			PaceCells:          m.Pace,
			Facing:             seedFacing(m.Facing),
			Sneaking:           m.Sneaking,
			Dwell:              dwellFromData(m.Dwell),
			Clock:              m.Clock,
			TableHash:          maps.Clone(m.TableHash),
			BlocksMovement:     m.BlocksMovement,
			Faction:            m.Faction,
			Equipment:          cloneEquipment(m.Equipment),
		}
		if rerr := e.useBehaviors(member, nil, m.Behaviors, m.BlockingStates); rerr != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, rerr)
		}
		if perr := e.loadPosts(member, m.Posts); perr != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, perr)
		}
		if perr := e.useStateOutcomes(member, m.Outcomes, m.RoleOutcomes); perr != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, perr)
		}
		e.members[m.ID] = member
		e.everMembers[m.ID] = true

	}

	// Put every member on a clock that is not already on one.
	//
	// This is what makes the field retrofittable with no migration. A blob
	// written before members were tracked on the world clock has an empty
	// budget map and no bubbles, so every member lands here and goes to the
	// world clock — which is exactly what such an encounter meant. A blob
	// written after carries its own membership and this loop finds nothing to
	// do. Deriving the default rather than storing a flag is deliberate: a
	// migration nobody runs is a migration that silently did not happen.
	for _, m := range data.Members {
		if _, ok := onAClock[core.EntityID(m.ID)]; ok {
			continue
		}
		if _, cerr := e.clock.Join(&clock.JoinInput{ID: core.EntityID(m.ID)}); cerr != nil {
			return nil, fmt.Errorf("load encounter member %q world clock: %w: %w", m.ID, ErrInvalidData, cerr)
		}
	}

	// Restore the full ever-members set (exited members keep Story access)
	for _, em := range data.EverMembers {
		e.everMembers[em] = true
	}

	// Restore the reserve exactly as it was — facts kept, nothing placed,
	// deciders re-attached from the same map the roster's come from
	// (reserve.go). Validated above, before construction began (R5).
	for i, r := range data.Reserve {
		rm := &reservedMember{
			record: memberRecord{
				ID:                 r.ID,
				Kind:               r.Kind,
				Name:               r.Name,
				AppearanceRef:      r.AppearanceRef,
				DefaultActivityRef: r.DefaultActivityRef,
				MaterialChannels:   cloneMaterialChannels(reserveChannels[i]),
				Options:            reserveOptions[i],
				Table:              tableFromData(r.Table),
				Temper:             undealtTemperFromData(r.Temper),
				Facing:             seedFacing(r.Facing),
				BlocksMovement:     r.BlocksMovement,
				Faction:            r.Faction,
				Equipment:          cloneEquipment(r.Equipment),
			},
			at:      spatial.Position{X: r.Cell.X, Y: r.Cell.Y},
			holds:   append([]IntelID(nil), r.Holds...),
			arrives: reserveTriggers[i],
		}
		if rerr := e.useBehaviors(&rm.record, nil, r.Behaviors, r.BlockingStates); rerr != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, rerr)
		}
		if perr := e.loadPosts(&rm.record, r.Posts); perr != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, perr)
		}
		if perr := e.useStateOutcomes(&rm.record, r.Outcomes, r.RoleOutcomes); perr != nil {
			return nil, fmt.Errorf("load encounter: reserve: %w: %w", ErrInvalidData, perr)
		}
		e.reserveMember(rm)
	}

	// Restore declared endings — endingTriggerFromData is the SAME conversion
	// the ending-trigger validation above already ran, and compileEndings is
	// the SAME projection Setup runs, so a reloaded encounter's endings fire on
	// the cells the original's did.
	e.endings = compileEndings(endingInputsForValidation, f)

	// The graph, declared from the field, the restored roster and the
	// endings (world.go) — the same declaration Setup makes.
	if err = e.buildWorld(); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}

	// Who is due and who listens, derived from every restored blob
	// (machine.go) — never stored, rebuilt here as the field rebuilds its
	// placement index.
	if err = e.rebuildWake(); err != nil {
		return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
	}
	// The status timers, armed from the saved record (status_lapse.go).
	if err = e.restoreLapses(data.Lapses); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}
	if err = e.restoreRollWindows(data.RollWindows); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}

	// The pause, restored exactly as it was stored — validated above, before
	// construction began (R5). The bubble and the member record it needs are
	// re-derived on resume from the roster this load has just rebuilt, which
	// is why neither is in the blob. Its converter parses the cause, which
	// validation above already proved parses; the arm is kept rather than
	// discarded so neither half can start lying by silence.
	e.pause, err = pauseFrom(data.Pause)
	if err != nil && !errors.Is(err, errNoPause) {
		return nil, err
	}
	// The claim belongs to the restored pause. Validate it before accepting
	// the loaded world, not after Resume has already executed held movement.
	if e.pause != nil && e.pause.turn != nil && e.pause.turn.behavior != nil {
		work := e.pause.turn.behavior
		if work.Kind != BehaviorArrival || e.pause.turn.afterStrike {
			return nil, fmt.Errorf("load encounter: held behavior must be an arrival: %w", ErrInvalidData)
		}
		if err := e.members[e.pause.member].behaviors.validateWork(work); err != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
		}
	}

	// Restore outcome if present
	if data.Outcome != nil {
		// THE RESULT IS THE DECLARED ENDING'S, read back from it rather than
		// stored beside it (rpg-project#716), so the two cannot disagree.
		outcome := &Outcome{
			Ending:  data.Outcome.Ending,
			Result:  e.resultOf(data.Outcome.Ending),
			At:      data.Outcome.At,
			Members: make([]MemberOutcome, len(data.Outcome.Members)),
		}
		for i, m := range data.Outcome.Members {
			cell := spatial.Position{X: m.Cell.X, Y: m.Cell.Y}
			region, _ := f.regionOf(cell)
			outcome.Members[i] = MemberOutcome{
				ID: m.ID,
				// The region is DERIVED from the cell, through the same
				// lookup every live read uses (rpg-toolkit#1108). Ownership
				// was checked for every outcome cell before construction
				// began (R5), so this cannot come back empty.
				Region: region,
				// The cell is stored and returned in the frame it was
				// reported in — no re-derivation, so a reloaded outcome and
				// the one the host already saw cannot disagree. Non-nil by
				// R5: every cell was checked before construction began.
				Position: cell,
			}
		}
		e.outcome = outcome
	}

	// Presence pierces AT LOAD too, for a still-open encounter: an occupant
	// of hidden floor must not wait for the first refresh-bearing verb to
	// know the floor under their feet — the one reachable case is a blob
	// whose occupant arrives here with no occupancy fact (see
	// sweepOccupancy). A no-op on every blob this build wrote, so the
	// byte-identical round-trip holds; on such a blob it writes the fact and
	// the recipient's reveal beat, which the next save persists.
	if e.outcome == nil {
		if err := e.sweepOccupancy(uint64(e.clock.ToData().HighWater)); err != nil {
			return nil, fmt.Errorf("load encounter: %w: %w", ErrInvalidData, err)
		}
	}

	if err := e.validateDiscoveryStates(); err != nil {
		return nil, err
	}
	if err := e.validateSneaking(); err != nil {
		return nil, fmt.Errorf("load encounter: %w", err)
	}
	return e, nil
}

// triggersOf is the triggers of a list of ending inputs, in order.
func triggersOf(endings []EndingInput) []Trigger {
	out := make([]Trigger, 0, len(endings))
	for _, ei := range endings {
		out = append(out, ei.Trigger)
	}
	return out
}

// endingTriggerFromData converts one persisted ending's Kind/At/Member into
// its runtime Trigger. Shared by two call sites in
// LoadEncounter above — the ending-trigger validation (which needs it
// early, right after roomGrids exists, so validateEndingTriggers has
// something to check) and the "Restore declared endings" construction
// (which needs it again, once construction is safe to begin, R5) — ONE
// conversion, not two copies of the same switch (#929 T3 Opus round F5).
// ed.Kind is already guaranteed to be one of the kinds triggerFromData
// resolves by the key/kind checks earlier in LoadEncounter, a
// "reached_position" ed.At is already guaranteed non-nil there, and a
// "stance" names two factions — every precondition checked before this is
// ever called, so the error triggerFromData returns is structurally
// unreachable here and a nil trigger is the honest answer to a caller that
// skipped those checks.
func endingTriggerFromData(ed EndingData) Trigger {
	t, err := triggerFromData(ed.triggerData())
	if err != nil {
		return nil
	}
	return t
}

// endingIfFromData is a persisted ending's `if`, or nil when it has none.
// Its kind was refused earlier in LoadEncounter if this build does not
// write it, for [endingTriggerFromData]'s reason.
func endingIfFromData(ed EndingData) Trigger {
	if ed.If == nil {
		return nil
	}
	t, err := triggerFromData(*ed.If)
	if err != nil {
		return nil
	}
	return t
}

// refuseRoomLocalSightings validates persisted sight testimony owned by this
// composition, including rejecting the room-local dialect rpg-toolkit#1044
// replaced.
//
// Intel round-trips payloads as opaque bytes and carries no version — that is
// the leaf's whole contract, and it means nothing beneath this composition can
// notice that stored bytes now mean something different. A sighting written
// before sight payloads went dungeon-absolute carries a "room" key beside a
// room-LOCAL cell; decoded through today's location codec it becomes an absolute
// cell in some other room entirely, or in no room at all, and the load reports
// success. Load never re-derives sight (see the reconstruction below — the
// outcomes are already in intel), so nothing downstream corrects it either.
//
// Kirk's ruling, 2026-08-17: fail loudly, no migration. The only blobs in
// existence are dev and workbench saves, so a stale one is refused by name and
// recreated rather than silently reinterpreted.
//
// It reads the persisted holdings through [perception.Data.Intel], which is
// the store's own Data verbatim — perception states that in its charter
// rather than hiding it, because hiding persistence would cost more than
// admitting it. This is the one place the composition still looks at those
// shapes (rpg-toolkit#1691), and it never NAMES one: the subject key's type
// is inferred and the channel converts, so the admission stays an admission
// rather than turning back into an import.
func refuseRoomLocalSightings(data perception.Data, isThing func(PropID) bool) error {
	// Sorted, so a blob holding several stale sightings names the same one on
	// every run — a rejection that moves under map iteration is a rejection
	// nobody can write a test against.
	observers := slices.Sorted(maps.Keys(data.Intel.Holdings))

	for _, observer := range observers {
		subjects := slices.Sorted(maps.Keys(data.Intel.Holdings[observer]))
		// A THING THAT KEEPS NOTES (rpg-project#1409) is an observer too: a
		// prop of this field holding named topics only. A sighting is a
		// member's, so a thing holding one, or a thing this field does not
		// have, is refused like any other identity nobody could have written.
		if id, thing := subjectID(observer, propSubjectKind); thing {
			if !isThing(PropID(id)) {
				return fmt.Errorf("invalid observation identity %q: no such prop: %w", observer, ErrInvalidData)
			}
			for _, subject := range subjects {
				if _, sighted := data.Intel.Holdings[observer][subject][""]; sighted {
					return fmt.Errorf("invalid observation identity %q: a thing keeps notes, never sightings: %w", observer, ErrInvalidData)
				}
			}
			continue
		}
		if _, ok := subjectID(observer, memberSubjectKind); !ok {
			return fmt.Errorf("invalid observation identity %q: %w", observer, ErrInvalidData)
		}

		for _, subject := range subjects {
			// Sightings live on the default topic only (mind/perception rule
			// 12). A named topic's payload is testimony of another kind — a
			// recognition, never a prop or door observation — so decoding it
			// here would refuse a valid blob. A subject held only on named
			// topics has no sighting to check.
			holding, sighted := data.Intel.Holdings[observer][subject][""]
			if !sighted {
				continue
			}
			if perception.Channel(holding.Channel) != perception.Sight {
				continue
			}
			if id, prop := subjectID(core.EntityID(subject), propSubjectKind); prop {
				observation, err := decodePropObservation(holding.Payload)
				if err != nil {
					return err
				}
				if observation.id() != string(id) || (observation.ObservedEmpty && len(holding.CurrentVia) > 0) {
					return fmt.Errorf("invalid prop observation %q: %w", subject, ErrInvalidData)
				}
				continue
			}
			if id, door := subjectID(core.EntityID(subject), doorSubjectKind); door {
				var observation DoorData
				if err := json.Unmarshal(holding.Payload, &observation); err != nil {
					return fmt.Errorf("invalid door observation %q: %w", subject, ErrInvalidData)
				}
				if observation.ID != string(id) {
					return fmt.Errorf("door observation identity %q: %w", subject, ErrInvalidData)
				}
				if _, err := doorStateFromData(observation.ID, observation.State, observation.Lock); err != nil {
					return fmt.Errorf("door observation: %w: %w", ErrInvalidData, err)
				}
				continue
			}
			if _, member := subjectID(core.EntityID(subject), memberSubjectKind); !member {
				return fmt.Errorf("invalid sight subject %q: %w", subject, ErrInvalidData)
			}
			// Check the old room-bearing dialect first so stale saves receive the
			// established migration guidance; all other malformed sight bytes are
			// rejected by the strict location codec below.
			var peek map[string]json.RawMessage
			if err := json.Unmarshal(holding.Payload, &peek); err == nil {
				// PRESENCE of the key, not its value. Decoding "room" into a
				// typed field would let a null through as absent and a non-string
				// through as unparseable (raised by Copilot on #1072, and both
				// loaded clean before this) — and since this composition is the
				// only writer of sight payloads, a payload naming a room AT ALL
				// is not one it wrote today, whatever the name decodes to.
				if room, named := peek["room"]; named {
					return fmt.Errorf(
						"load encounter intel: %q's sighting of %q names a room (%s) — a room-local sight payload from before rpg-toolkit#1044, recreate the save: %w",
						observer, subject, room, ErrInvalidData)
				}
			}

			location, ok := DecodeSightTestimony(holding.Payload)
			if !ok {
				return fmt.Errorf(
					"load encounter sight location: %q's sighting of %q is malformed: %w",
					observer, subject, ErrInvalidData)
			}
			if location.State == LocationUnknown && len(holding.CurrentVia) > 0 {
				return fmt.Errorf(
					"load encounter sight location: %q's sighting of %q is unknown but current: %w",
					observer, subject, ErrInvalidData)
			}
			// A LOST MEMORY IS NEVER A SIGHTING BEING MADE (rpg-project#668
			// R3): fresh sight replaces it, so one still sustained is a blob
			// nobody wrote.
			if location.State == LocationLost && len(holding.CurrentVia) > 0 {
				return fmt.Errorf(
					"load encounter sight location: %q's sighting of %q is lost but current: %w",
					observer, subject, ErrInvalidData)
			}
		}
	}
	return nil
}

// fieldInputFrom converts the wire field back into the construction input —
// the ONLY place LoadEncounter resolves the wire-only concerns that do not
// exist on [FieldInput] itself: the room-chain tombstones, the void and
// orientation words, and a REQUIRED pointer that is absent (a region's
// lighting block or its intensity, a prop's blocking answers). Everything
// else a field can get wrong is compileField's, for both seams.
func fieldInputFrom(fd FieldData) (FieldInput, error) {
	// The tombstones, checked before anything is built — see
	// FieldData.Rooms for why a rename alone would be the wrong message.
	if len(fd.Rooms) > 0 || len(fd.Connections) > 0 {
		return FieldInput{}, fmt.Errorf(
			"field carries rooms/connections, the room-chain dialect this build does not speak: "+
				"a field is regions, props, walls and doors now (rpg-project#256), recreate the save: %w", ErrNoField)
	}

	// What the space between the regions does to a sightline, and which way
	// the hexes point, resolved from the words the blob carries. Refused by
	// name when absent or unknown — a guess here would load a party into a
	// dungeon whose walls the host never authored (rpg-toolkit#1116; the
	// standing no-migration precedent, #1053/#1068).
	void, err := voidFromData(fd.Canvas.Void)
	if err != nil {
		return FieldInput{}, err
	}
	orientation, err := orientationFromData(fd.Canvas.Orientation)
	if err != nil {
		return FieldInput{}, err
	}

	in := FieldInput{
		Canvas:  CanvasInput{Void: void, Orientation: orientation},
		Regions: make([]RegionInput, len(fd.Regions)),
	}

	// The retired flags, checked before anything is built — see
	// [RegionData.Concealed] for why a rename alone would be the wrong
	// message.
	for _, rd := range fd.Regions {
		if len(rd.Concealed) > 0 {
			return FieldInput{}, fmt.Errorf(
				"region %q carries `concealed`, the flag this build does not speak: hiding is a concealment "+
					"listing the region's cells now (rpg-project#490), recreate the save: %w", rd.ID, ErrNoField)
		}
	}

	for i, rd := range fd.Regions {
		if rd.Lighting == nil {
			return FieldInput{}, fmt.Errorf("region %q: %w", rd.ID, ErrRegionLightingMissing)
		}
		if rd.Lighting.Intensity == nil {
			return FieldInput{}, fmt.Errorf(
				"region %q lighting block does not say its intensity (regions[].lighting.intensity): %w",
				rd.ID, ErrNoField)
		}
		cells := make([]spatial.Position, len(rd.Cells))
		for j, c := range rd.Cells {
			cells[j] = spatial.Position{X: c.X, Y: c.Y}
		}
		in.Regions[i] = RegionInput{
			ID: rd.ID, Name: rd.Name, Cells: cells, Archetype: rd.Archetype,
			Lighting: &Lighting{Intensity: *rd.Lighting.Intensity},
			Ground:   regionGroundFromData(rd.Ground),
		}
	}

	for _, cd := range fd.Concealments {
		c := ConcealmentInput{
			ID:     cd.ID,
			Checks: approachesFromData(cd.Checks),
			Notice: approachesFromData(cd.Notice),
			Doors:  append([]DoorID(nil), cd.Doors...),
			Props:  append([]PropID(nil), cd.Props...),
		}
		if cd.Attempts != nil {
			c.Attempts = &DiscoveryPolicyInput{
				MaxAttempts: &cd.Attempts.MaxAttempts,
				ResetHexes:  &cd.Attempts.ResetHexes,
			}
		}
		for _, at := range cd.Cells {
			c.Cells = append(c.Cells, spatial.Position{X: at.X, Y: at.Y})
		}
		in.Concealments = append(in.Concealments, c)
	}

	for _, sd := range fd.Scenery {
		in.Scenery = append(in.Scenery, spatial.Position{X: sd.X, Y: sd.Y})
	}

	for _, sd := range fd.Sealed {
		in.Sealed = append(in.Sealed, spatial.Position{X: sd.X, Y: sd.Y})
	}

	for _, sd := range fd.Segments {
		seg := SegmentInput{
			Name:   sd.Name,
			From:   AxialPointF{Q: sd.From.Q, R: sd.From.R},
			To:     AxialPointF{Q: sd.To.Q, R: sd.To.R},
			Height: sd.Height,
		}
		for _, c := range sd.Footprint {
			seg.Footprint = append(seg.Footprint, spatial.Position{X: c.X, Y: c.Y})
		}
		seg.DoorIDs = append(seg.DoorIDs, sd.DoorIDs...)
		in.Segments = append(in.Segments, seg)
	}

	for _, swd := range fd.StructuralWalls {
		channels, err := materialChannelsFromData(swd.MaterialChannels)
		if err != nil {
			return FieldInput{}, fmt.Errorf("structural wall %q: %w", swd.ID, err)
		}
		w := StructuralWallInput{
			MaterialChannels:  cloneMaterialChannels(channels),
			ID:                swd.ID,
			Ref:               swd.Ref,
			From:              spatial.Point{X: swd.From.X, Y: swd.From.Y},
			To:                spatial.Point{X: swd.To.X, Y: swd.To.Y},
			Height:            swd.Height,
			Thickness:         swd.Thickness,
			Elevation:         swd.Elevation,
			MaterialOverrides: materialOverridesFromData(swd.MaterialOverrides),
			FaceFinishes:      wallFaceFinishesFromData(swd.FaceFinishes),
			Sections:          wallSectionsFromData(swd.Sections),
		}
		for _, sod := range swd.Openings {
			o := StructuralOpeningInput{ID: sod.ID, Position: sod.Position, Width: sod.Width}
			if sod.Door != nil {
				var presentation *DoorFramePresentation
				if sod.Door.FramePresentation != nil {
					decoded, err := doorFramePresentationFromData(*sod.Door.FramePresentation)
					if err != nil {
						return FieldInput{}, fmt.Errorf("structural wall %q opening %q: %w", swd.ID, sod.ID, err)
					}
					presentation = &decoded
				}
				o.Door = &StructuralDoorBindingInput{
					FramePresentation: presentation,
					PlacedID:          sod.Door.PlacedID,
					DoorID:            sod.Door.DoorID,
					Ref:               sod.Door.Ref,
					From:              spatial.Point{X: sod.Door.From.X, Y: sod.Door.From.Y},
					To:                spatial.Point{X: sod.Door.To.X, Y: sod.Door.To.Y},
				}
			}
			w.Openings = append(w.Openings, o)
		}
		in.StructuralWalls = append(in.StructuralWalls, w)
	}

	for _, p := range fd.PropPresentations {
		presentation, err := propPresentationFromData(p)
		if err != nil {
			return FieldInput{}, fmt.Errorf("prop presentation %q: %w", p.ID, err)
		}
		in.PropPresentations = append(in.PropPresentations, presentation)
	}
	for _, pd := range fd.Props {
		// REQUIRED at load, both of them, by name. A persisted prop that
		// does not say what it blocks is a blob from before this module
		// asked — loading it under a guess would put a party in a room
		// whose blockers the host never authored (PropData).
		if pd.BlocksMovement == nil {
			return FieldInput{}, fmt.Errorf("prop %q does not say whether it blocks_movement: %w", pd.Ref, ErrNoField)
		}
		if pd.BlocksLineOfSight == nil {
			return FieldInput{}, fmt.Errorf("prop %q does not say whether it blocks_line_of_sight: %w", pd.Ref, ErrNoField)
		}
		blocksMovement, blocksSight := *pd.BlocksMovement, *pd.BlocksLineOfSight
		prop := PropInput{
			ID:                pd.ID,
			Holdable:          pd.Holdable,
			Holds:             append([]IntelID(nil), pd.Holds...),
			Ref:               pd.Ref,
			At:                spatial.Position{X: pd.At.X, Y: pd.At.Y},
			BlocksMovement:    &blocksMovement,
			BlocksLineOfSight: &blocksSight,
			Facing:            pd.Facing,
			Offset:            pd.Offset,
		}
		if pd.Arrives != nil {
			t, err := triggerFromData(*pd.Arrives)
			if err != nil {
				return FieldInput{}, fmt.Errorf("prop %q arrives: %w", pd.Ref, err)
			}
			prop.Arrives = t
		}
		options, err := optionsFromData(pd.Options)
		if err != nil {
			return FieldInput{}, fmt.Errorf("prop %q: %w: %w", pd.Ref, err, ErrNoField)
		}
		prop.Options = options
		in.Props = append(in.Props, prop)
	}

	for _, ppd := range fd.Placed {
		placed := PlacedPropInput{
			ID:                ppd.ID,
			Placement:         placementFromData(ppd.Placement),
			BlocksMovement:    ppd.BlocksMovement,
			BlocksLineOfSight: ppd.BlocksLineOfSight,
			Holdable:          ppd.Holdable,
			Holds:             append([]IntelID(nil), ppd.Holds...),
			Item:              cloneItem(ppd.Item),
		}
		if ppd.Arrives != nil {
			t, err := triggerFromData(*ppd.Arrives)
			if err != nil {
				return FieldInput{}, fmt.Errorf("prop %q arrives: %w", ppd.ID, err)
			}
			placed.Arrives = t
		}
		options, err := optionsFromData(ppd.Options)
		if err != nil {
			return FieldInput{}, fmt.Errorf("prop %q: %w: %w", ppd.ID, err, ErrNoField)
		}
		placed.Options = options
		in.Placed = append(in.Placed, placed)
	}

	for _, ed := range fd.Exits {
		in.Exits = append(in.Exits, FieldExit{ID: ed.ID, At: spatial.Position{X: ed.At.X, Y: ed.At.Y}})
	}

	if fd.Start != nil {
		in.Start = &FieldStart{
			At:     spatial.Position{X: fd.Start.At.X, Y: fd.Start.At.Y},
			Facing: fd.Start.Facing,
		}
	}

	for _, rd := range fd.Intel {
		in.Intel = append(in.Intel, IntelRecord{
			ID: rd.ID, Reveals: RevealTargets{Concealment: rd.Concealment, Fact: rd.Fact},
		})
	}

	for _, fa := range fd.Factions {
		in.Factions = append(in.Factions, FactionInput(fa))
	}

	for i, dd := range fd.Dispositions {
		if len(dd.Between) != 2 {
			return FieldInput{}, fmt.Errorf("dispositions[%d] names %d factions, and a disposition is between two: %w",
				i, len(dd.Between), ErrNoFaction)
		}
		d := DispositionInput{Between: [2]FactionID{dd.Between[0], dd.Between[1]}, Stance: Stance(dd.Stance)}
		if dd.Until != nil && len(dd.Steps) > 0 {
			return FieldInput{}, fmt.Errorf("dispositions[%d] carries both an until and steps, and an until is one or the "+
				"other: %w", i, ErrNoFaction)
		}
		if dd.Until != nil {
			t, err := triggerFromData(*dd.Until)
			if err != nil {
				return FieldInput{}, fmt.Errorf("dispositions[%d] until: %w", i, err)
			}
			d.Until = []UntilStep{{When: t, Then: Stance(dd.Then)}}
		}
		for j, sd := range dd.Steps {
			t, err := triggerFromData(sd.When)
			if err != nil {
				return FieldInput{}, fmt.Errorf("dispositions[%d] until[%d]: %w", i, j, err)
			}
			d.Until = append(d.Until, UntilStep{When: t, Then: Stance(sd.Then)})
		}
		in.Dispositions = append(in.Dispositions, d)
	}

	for _, wd := range fd.Walls {
		in.Walls = append(in.Walls, WallInput{
			Boundary: spatial.Boundary{
				From:              spatial.Position{X: wd.From.X, Y: wd.From.Y},
				To:                spatial.Position{X: wd.To.X, Y: wd.To.Y},
				BlocksMovement:    wd.BlocksMovement,
				BlocksLineOfSight: wd.BlocksLineOfSight,
			},
			Height: wd.Height,
		})
	}

	return in, nil
}

// copyInt is a pointer to a copy of what p points at, nil for nil.
func copyInt(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p

	return &v
}
