// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// MemberKind categorizes whether a member is a player, a monster, or a
// placed world NPC.
type MemberKind string

const (
	// KindPlayer indicates a player-controlled member.
	KindPlayer MemberKind = "player"

	// KindMonster indicates a monster member.
	KindMonster MemberKind = "monster"

	// KindWorld indicates a placed, non-combatant world NPC (rpg-toolkit#1404).
	//
	// Carries no content of its own — no ref, no capabilities, no policy.
	// Placed with exactly the same bare facts any member is (ID, Name,
	// Position); the actual NPC
	// content a KindWorld member was spawned from lives at the session
	// layer, keyed by member ID, exactly parallel to how a monster's sheet
	// never crosses into this package either.
	//
	// Being non-combatant is not a policy this package reads — it is
	// structural. A KindWorld member is in no faction ([factionOf] answers
	// none), so classify's pair loop (trigger.go), which asks the faction
	// graph whether two members are opposed, never pairs it with anybody and
	// it never enters the engaged set; the world clock's thinkers are
	// filtered to KindMonster explicitly. A KindWorld member needs no case
	// added anywhere in either to be excluded — it already is, by
	// construction.
	KindWorld MemberKind = "world"
)

// MemberID is an alias for core.EntityID used for clarity in member contexts.
type MemberID = core.EntityID

// FactionID names a faction — WHO FIGHTS WHOM (rpg-project#375, the hold-out
// design §2). An author's word, carried verbatim like a region id: the wire
// shows it on the roster, and a scenario binds it by name.
//
// An alias rather than a defined type, matching [RegionID] and [PropID]: an
// id at this seam is a string the author wrote, and the composition carries
// it without interpreting it.
type FactionID = string

// The two RESERVED factions (design R4). Neither is ever declared in a file:
// `party` is the players' side, and `monsters` is where every monster the
// author did not put anywhere else already is. Between them, and only between
// them, this composition still means exactly what it meant before factions
// existed — see [FieldInput.Dispositions] for the defaults that keep every
// existing dungeon unchanged.
const (
	// FactionParty is the players' side. A player member with no
	// [MemberInput.Faction] is in it.
	FactionParty FactionID = "party"

	// FactionMonsters is the unauthored monsters' side. A monster member
	// with no [MemberInput.Faction] is in it.
	FactionMonsters FactionID = "monsters"
)

// Stance is one faction's posture toward another: the closed set a
// disposition may declare, and the value a pair's stance folds to.
type Stance string

const (
	// StanceHostile means the two factions fight on sight.
	StanceHostile Stance = "hostile"

	// StanceNeutral means neither fights the other — "not hostile", which
	// is also what a hostile pair becomes once its `until` holds (design
	// R2).
	StanceNeutral Stance = "neutral"

	// StanceAllied means the two stand together. Authorable as a declared
	// stance, and reachable through an `until` whose [DispositionInput.Then]
	// names it (rpg-project#717): a fact the party earned makes a faction the
	// party's side.
	StanceAllied Stance = "allied"

	// StanceNone means the pair has NO SIDE toward each other: one of them
	// is in no faction, which a world NPC is (rpg-project#520, R5). It is a
	// KNOWN answer, never "unknown" and never neutral, and it is never
	// authorable — a disposition or a stance trigger naming it is refused,
	// because it describes a member, not a posture between two sides.
	// [Encounter.StanceBetween], [Encounter.BelievedStance] and
	// [ObservedContextPair.Stance] report it; it is the one encoding of no
	// side.
	StanceNone Stance = "none"
)

// FactionInput declares one faction the dungeon authored (design §2).
//
// A faction is a name members belong to and dispositions are declared
// between. It carries one optional fact of its own: the MIND, the member the
// faction knows through — "the faction knows what its mind knows" (R3, Kirk
// 2026-09-05: "at a faction level it makes sense").
type FactionInput struct {
	// ID names the faction. REQUIRED non-empty and unique; the reserved
	// [FactionParty] is refused (ErrNoFaction) — the players' side is not
	// something an author declares. [FactionMonsters] MAY be declared, which
	// is how the unauthored monsters' side is given a mind.
	ID FactionID

	// Mind is the member whose knowledge is the faction's — the hub word
	// spreads through. Optional: a faction of one has its sole member as its
	// mind, and a faction with no mind cannot learn, so an `until` naming a
	// fact never holds for it (design §3.9 — a consequence, not a loss).
	//
	// A MEMBER ID, validated when that member ENTERS THE RUN rather than at
	// construction, because the authored roster is not how monsters get in:
	// the host spawns each one through [Encounter.Join], so the mind may not
	// exist yet when the field is compiled. A member joining under a mind's
	// id must join that faction (ErrNoFaction otherwise).
	Mind MemberID
}

// DispositionInput declares how two factions stand to each other, and the
// predicate that changes it (design §2).
type DispositionInput struct {
	// Between is the pair, UNORDERED: {raiders, party} and {party, raiders}
	// are one disposition, and declaring both is refused (ErrNoFaction).
	// Each must be a declared faction or one of the two reserved ones.
	Between [2]FactionID

	// Stance is the declared posture, one of the closed [Stance] set.
	Stance Stance

	// Until is what TURNS the pair: a list of steps, each a predicate and
	// the stance it turns the pair to ([UntilStep]), and the FIRST STEP THAT
	// HOLDS WINS when the pair is asked (rpg-project#717, ruled 2026-10-29:
	// "turning hostile on recognition and waiting for the captain's turn to
	// change our disposition sound like good ideas"). Empty means the stance
	// is static. One step is the spelling every file had before the list:
	// it turns the pair to the other of hostile and neutral unless it names
	// a [UntilStep.Then] (rpg-project#493, R1).
	//
	// A LIST OF MORE THAN ONE STEP TURNS ON FACTS ONLY in this build
	// (ErrNoFaction otherwise). A fact step is the pair's mind's knowledge,
	// and the graph orders minds' knowledge by the list; a round, a fall or
	// another pair's stance is a public turn, ordered by stance and after
	// every fact, so in a list it could not keep its place. One step of any
	// form is legal as it always was.
	//
	// An allied pair's steps each name a Then (ErrNoFaction otherwise): an
	// allied pair has nothing to become unless the author names where it
	// goes. What is NOT authored is the aggression law (R3): a neutral pair
	// somebody attacks across turns hostile whether or not it has an until,
	// and a pair its own until turned neutral turns hostile again if the
	// truce is then broken.
	Until []UntilStep
}

// UntilStep is one step of a disposition's [DispositionInput.Until]: a
// predicate, and the stance the pair turns to while it holds and no earlier
// step does.
type UntilStep struct {
	// When is the predicate, one of the sealed [Trigger] forms endings
	// already use: `{ fact: x }` is a [TriggerFact], `{ down: chief }` a
	// [TriggerMemberDown], `{ round: 6 }` a [TriggerRound], and `{ stance:
	// [a, b], is: neutral }` a [TriggerStance]. A fact step is judged on the
	// AUDIENCE grain — the faction's mind knows it — where the same predicate
	// on an ending is judged on the truth grain (design R5). REQUIRED.
	When Trigger

	// Then is the stance the pair turns to (rpg-project#717): one of the
	// closed [Stance] set, and never the pair's declared Stance. Empty is the
	// default, the other of hostile and neutral, so every disposition written
	// before Then existed turns as it did. `then: allied` is how a recruited
	// faction becomes the party's side.
	Then Stance
}

// Lighting is a region's light level, carried through the composition unread
// (rpg-project#256).
//
// ONE FIELD TODAY, a block so later fields land beside it without reshaping
// anything. What an intensity MEANS for sight — bright, dim, dark, darkvision
// — is a rule, and rules live in the rulebook: this composition stores the
// number, reports it on the [Atlas], and never branches on it, exactly as it
// carries a prop's Ref. It lands on the REGION
// rather than the canvas because light is a fact about an area, not about the
// space between areas (closes rpg-toolkit#1113 by relocation).
type Lighting struct {
	// Intensity is the light level in [0,1]: 0 is no light, 1 is full light.
	// Refused outside that range at construction (ErrNoField).
	Intensity float64
}

// RegionInput is one named set of cells — the only thing that makes OWNED
// floor (rpg-project#256).
//
// # The regions are the floor that belongs to somebody
//
// There is no room, no rectangle, no anchor and no connection any more. A
// region lists the cells it owns, absolute, and the field's floor is the union
// of every region's cells plus [FieldInput.Scenery], the cells that belong to
// nobody (rpg-project#360); every other cell on the canvas is void. Only a
// region's cells are STANDABLE, and only a region's cells carry lighting and
// an archetype — those are what having an owner means. A cell in
// two regions is refused (W2, ErrRegionOverlap), a region with no cells is
// refused (ErrRegionEmpty), and there is no other floor.
//
// This replaces [RoomInput]'s Width x Height rectangle plus Origin, and
// [ConnectionInput] with it. A rectangle-plus-anchor was the room CHAIN's
// vocabulary: it could only say "a box, here", and the seam between two boxes
// had to be walled by generating edges the author never wrote. A connection
// was the chain's way of naming the one edge it left out. With the floor
// painted cell by cell, a wall is an edge somebody drew and a doorway is two
// adjacent floor cells with a [DoorInput] on the edge between them — which is
// what they always were on the canvas (rpg-toolkit#1106).
//
// # Every cell is an absolute offset pair
//
// Cells are authored as offset [col,row] under [CanvasInput.Orientation] and
// converted ONCE, at construction, through [HexCellAt] — the one conversion in
// this package. No caller ever adds an origin, and the room-local → absolute
// seam (rpg-toolkit#1139) ceases to exist rather than getting fixed. Every cell
// a VERB reports or accepts is absolute and axial.
//
// # What a region carries, and what it may not decide
//
// Archetype and Lighting are per-area world facts, carried unread. An
// ARCHETYPE NEVER DECIDES MECHANICS — not the start, not blocking, not sight,
// not intensity. v1's archetype chose where the party stood, which is the
// rpg-toolkit#1033 trap (a word about what a room is FOR silently deciding
// geometry), and it is the reason that dialect was deleted. Both are REQUIRED
// and neither has a default, for #1033's reason in the other direction: a
// region the assets cannot dress and a region whose light nobody stated are
// both facts this module may not invent.
type RegionInput struct {
	// ID is the region's unique identifier, and the name [Encounter.RegionAt]
	// answers with.
	ID string

	// Name is the region's display name — "The Hall" — carried verbatim and
	// never read here. Optional.
	Name string

	// Cells is every cell this region owns, as authored offset [col,row]
	// pairs under the field's orientation. REQUIRED non-empty. Integral,
	// within ±maxAnchorCoord, and no cell may appear twice here or in any
	// other region.
	Cells []spatial.Position

	// Archetype is the presentation profile the assets resolve for this
	// region — "crypt" — REQUIRED non-empty, carried unread, and NEVER a
	// mechanic. See the type's doc comment.
	Archetype string

	// Lighting is the region's light level. REQUIRED: a nil pointer is
	// refused at construction (ErrRegionLightingMissing), and there is no
	// default.
	Lighting *Lighting

	// Ground is optional appearance; paint cells are owned authored offsets.
	// It is captured, never interpreted as a movement or visibility rule.
	Ground *RegionGround

	// A REGION NO LONGER SAYS WHETHER IT IS HIDDEN (rpg-project#490). It
	// carried `Concealed bool` until the concealment primitive landed, and
	// what replaced it is [FieldInput.Concealments] — a concealment listing
	// the region's cells hides exactly what the flag hid, and hides doors
	// and props beside them, which the flag could not.
}

// PropInput is one thing standing in a room that is not a creature: a pillar,
// a coffin, an altar, a bank of candles.
//
// IT SAYS WHAT IT IS AND WHAT IT DOES, and until rpg-toolkit#1128 it said
// neither. A room's contents were bare cells called occluders, and the module
// decided their behaviour for them: every one blocked line of sight, none
// blocked movement, both hardcoded. That is the inverse of nearly everything a
// dungeon contains. Measured before the fix, on a chamber with a coffin across
// the middle: a member stood INSIDE the coffin, stepped out through its far
// side, and could not see the wight beyond it. A pillar you can walk through is
// not a pillar.
//
// # The ref is opaque, and that is the point
//
// [PropInput.Ref] is content's word for what this is — "dnd5e:props:pillar" —
// and nothing in this module ever reads it. It exists so the map can say WHICH
// thing is where: the multi-room census (rpg-project#227) recorded that "a
// pillar and a statue are the same cell", and a client that cannot tell them
// apart cannot draw the room. Behaviour comes from the two flags, never from
// the ref; a module that switched on ref strings would be holding a fact about
// a world, which is the overreach [Void]'s doc comment is about.
//
// # Both answers are required, neither is defaulted
//
// The flags are pointers because a prop must SAY what it does. This is
// rpg-toolkit#1033's capabilities-supplied-never-defaulted law, and [Void]'s
// own argument applied one type over: a nil pointer is obviously absent, where
// a false bool is a legal-looking answer nobody wrote. All four combinations
// are real content, so there is no combination the zero value could safely
// stand for:
//
//   - both — a pillar, a statue: go round it, cannot see past it.
//   - movement only — the reference tomb's coffin, a low altar: seen over,
//     not walked through. Authored `blocks_los: false`.
//   - sight only — a curtain, a fog bank: walked through blind.
//   - neither — candles, a rug: present, drawn, in nobody's way.
//
// The old top-level encounter module's authoring dialect carries the same two
// flags as pointers (dungeonspec's ObstacleEntry) with a documented nil-means-
// true default. The default is what this drops: a blocker nobody declared is a
// wall nobody drew.
//
// # What a movement-blocking prop denies
//
// A PLACE TO STAND, not a path. [Encounter.Step] deliberately does not check
// adjacency — that is a rule about walking and it lives with the walk
// ([StepOutput.Doors]' doc comment) — so a step is a placement question, and a
// solid prop refuses to be stood on (ErrBadPlacement). A seam that walks a path
// cell by cell asks once per cell and gets the wall it expects. A prop is not a
// [spatial.Boundary]: a wall is an edge BETWEEN cells and stops a crossing, a
// prop occupies a cell and stops an arrival.
//
// # Sight, and why one prop is not a wall
//
// A LONE PROP BLOCKS NOBODY even with BlocksLineOfSight set, and that is
// spatial v0.9.1's rule rather than this module's: sight is a LANE, blocked
// only when the direct lane and every lane from a neighbour closer to the
// target are obstructed, so a viewer leans around a single occupied cell
// exactly as they would at the table (testwalls_test.go's own finding, and
// rpg-toolkit#1022 behind it). Occluding ENTITIES can be leaned around;
// boundary EDGES cannot. So a prop that must genuinely stop a sightline needs
// width — or it wants to be a wall.
type PropInput struct {
	// ID is the author's name for this placement (rpg-project#368, design
	// P2). Optional and, like Ref, never interpreted: a prop nothing binds
	// to and nobody can pick up needs no name, and the empty string carries
	// forward to [AtlasProp.ID] as the fact that it has none.
	//
	// REQUIRED WHEN Holdable, refused at construction otherwise (ErrNoField).
	// Two things name a prop by id and both say it out loud: a scenario
	// binds an artifact by id, and the `held` beat says which thing was
	// picked up. A holdable prop with no id would be advertised to every client
	// as something anybody can pick up while no [HoldInput] could ever name
	// it — an offer with nothing behind it. dungeonspec refuses it at the
	// file and [compileField] refuses it again here, so a host assembling a
	// field by hand cannot produce one either.
	ID PropID

	// Holds is the intel records this prop carries, by record id
	// (rpg-project#372, design R6). Optional; omitted means it carries none.
	//
	// CONSTRUCTION TRUTH, and it STAYS WITH THE PROP. Picking the prop up
	// applies its records to whoever holds it (copies, as intel always
	// does), and the prop keeps them — so a scroll handed on, or dropped and
	// picked up by somebody else, teaches the next holder too. That is the
	// hold-out's letter with nothing added: the paper does not stop saying
	// what it says because somebody read it.
	//
	// A prop with records is why intel does not need a fight to test (R6,
	// Kirk walking): "if we want to test the intel we need to be able to
	// place it on a few things — not the hardest monster to kill in the
	// game."
	//
	// A record this field does not declare is refused at construction
	// (ErrNoIntel). A prop that carries records need NOT be [Holdable] —
	// authoring one that nobody can pick up is inert, not an error.
	Holds []IntelID

	// Holdable is whether a member can pick this prop up (design §5).
	// Optional, and FALSE IS THE HONEST ZERO VALUE here — unlike the two
	// blocking flags below, which are pointers because all four of their
	// combinations are real content. There is only one thing "said nothing
	// about holdable" can mean: a thing nobody declared holdable stays
	// scenery, which is what every prop that existed before this field did.
	Holdable bool

	// Ref is content's identifier for this thing, e.g.
	// "dnd5e:props:pillar". REQUIRED and never inspected here — see the
	// type's doc comment.
	Ref string

	// At is where it stands: an ABSOLUTE authored offset [col,row] pair under
	// the field's orientation, converted once at construction. Must be an
	// integral cell that some region owns — a prop is a cell OF the floor
	// (ErrBadPlacement otherwise), and two props may not share one.
	At spatial.Position

	// BlocksMovement is whether a member can end a step on this cell.
	// REQUIRED — a nil pointer is refused at construction (ErrNoField), and
	// there is no default. See the type's doc comment.
	BlocksMovement *bool

	// BlocksLineOfSight is whether a sightline is obstructed by it — subject
	// to the lane rule, so one cell of it obstructs nothing on its own.
	// REQUIRED, for the same reason and with the same refusal.
	BlocksLineOfSight *bool

	// Facing is the authored direction this prop faces, one of the EIGHT
	// true-compass names — n|ne|e|se|s|sw|w|nw — valid under BOTH hex
	// orientations (rpg-project#272 superseded #261's orientation-scoped
	// six-name sets: compass directions live in world space). Optional: ""
	// means the asset's own default facing. dungeonspec validates the word;
	// THIS MODULE NEVER DOES, and never turns it into an angle — angle math
	// is a render concern, not this module's (ADR-0040's spirit that the
	// wire/model names facts and the client derives pixels). Not a pointer,
	// unlike the two flags above: a prop's facing is a presentational fact
	// rather than a required answer, so "said nothing" and "said the
	// default" are the same by design.
	Facing string

	// Offset is an authored visual displacement: [x,y] within-cell nudge
	// fractions of the cell size, each in [-0.5, 0.5], plus a THIRD
	// component — height above the floor in the same cell-size unit, in
	// [0, 3] and deliberately not bound to its siblings' planar clamp
	// (rpg-project#272: "height should be able to gun higher than the 5
	// ticks we allow on x and y"). Optional: the zero value means centered
	// on the floor, which omitting the field also means — the two are the
	// same fact by design, for Facing's reason. VISUAL ONLY (Kirk,
	// rpg-project#261: "offset is visual only, agreed") — a prop still
	// occupies its whole cell for [Encounter.Step] and for sight; this
	// field never reaches Sight, Standing, or the turn loop, the same law
	// Facing follows.
	Offset [3]float64

	// Arrives is the predicate that brings this prop into the run
	// (rpg-project#375, the hold-out design §3.7, R6). Nil — the zero value,
	// and every prop authored before arrivals existed — means the prop is on
	// the floor from the first frame, exactly as it always was.
	//
	// A PROP WITH A PREDICATE IS IN RESERVE. It is field STRUCTURE — the
	// author placed it, At is where it will stand — and until the predicate
	// holds it is nowhere: not on the canvas, so it blocks nothing; in no
	// atlas, for any member; not [Holdable], however it was authored, and
	// [Encounter.Hold] refuses it exactly as it refuses an id that names
	// nothing (the probe law — a refusal that said "not yet" would confirm a
	// thing nobody can see). The never-authored yardstick governs: a run with
	// this prop in reserve projects byte-identically to one where it was never
	// written, until it arrives.
	//
	// When the predicate holds it is placed at At — or at the nearest free
	// cell of At's region when something stands there — with an
	// `arrived:<id>@<cell>` fact and an `arrived` beat to everyone; from then
	// on it is an ordinary prop, held and dropped like any other. The fact is
	// the whole record of its arrival: nothing stores "arrived" beside it, and
	// a reload folds the same answer from the same fact.
	//
	// A [Trigger], the predicate grammar endings and dispositions already
	// speak: `{ round: 6 }` is a [TriggerRound], `{ down: chief }` a
	// [TriggerMemberDown], `{ fact: x }` a [TriggerFact] (TRUTH grain here —
	// anyone in the run knows it), `{ stance: ... }` a [TriggerStance].
	// Refused at construction when it can never hold (ErrNoField), by the
	// same liveness rule an ending meets.
	Arrives Trigger

	// Options is the lines a character can say to this prop — "Examine the
	// altar." — each with its check and what is answered on either verdict
	// ([Option], rpg-project#569). Optional; nil means nobody can address
	// it. A prop answers with no temperament and lands no deed, and none of
	// its rows may `flee` ([Encounter.Speak]).
	//
	// REQUIRES AN ID, refused at construction otherwise (ErrNoField): a line
	// is spoken to a prop by its id.
	Options []Option
}

// WallInput is one authored wall: the crossing it blocks, plus the
// presentational facts the crossing carries. The mechanics half is the
// embedded [spatial.Boundary] — spatial stays the layer that knows what a
// boundary DOES, and deliberately never learns what one looks like
// (rpg-project#273: height is visual-only by ruling, so it lives here at the
// composition, the same layering call that put Facing and Offset on
// [PropInput] rather than on a spatial type).
type WallInput struct {
	// Boundary is the crossing itself: endpoints in the AUTHORED offset
	// frame, plus what it blocks. See [FieldInput.Walls] for the frame and
	// adjacency contract.
	spatial.Boundary

	// Height is the authored wall-height MULTIPLIER of the standard
	// rendered wall height, in [1, 3] when authored — raise-only by ruling
	// (rpg-project#273: "I am looking to raise the walls not lower them").
	// 0 means not authored: a reader renders the standard height, exactly
	// as if 1.0 were written — the two are the same fact by design, and
	// nothing may multiply by the raw value. dungeonspec validates the
	// bounds; this module carries the number unread, VISUAL ONLY: height
	// never reaches Sight or movement — a wall cannot be seen past at any
	// height (Kirk's ruling, rpg-project#274).
	Height float64
}

// AxialPointF is a point in FRACTIONAL axial coordinates: the frame every
// cell on this map already lives in, with the halves a wall endpoint needs.
//
// The unit a wall's shape crosses the seam in (rpg-project#360, design §5.2).
// A client's axial-to-world formula already accepts fractions, so no second
// basis and no world unit ever leaves the compiler — the two hex bugs this
// workspace has paid for (rpg-toolkit#1141, #1150) were both a second reading
// of one basis, and there is deliberately no second reading here.
type AxialPointF struct {
	// Q and R are the axial coordinates, which may be halves: a wall ends at
	// a side midpoint or a centre, and a side midpoint is exactly half a step
	// from the centre it belongs to.
	//
	// Tagged lowercase to match [spatial.Position] and everything else that
	// crosses a beat payload, so a reveal's segments decode into the session
	// mirror's own types the way its props and boundaries already do.
	Q float64 `json:"q"`
	R float64 `json:"r"`
}

// SegmentInput is one authored wall AS THE LINE IT IS: two ends, a height, the
// floor it stands on, and the doors that open in it.
//
// PRESENTATION, AND THE COMPILER'S ANSWER TO IT. [FieldInput.Walls] is the
// mechanical truth — the crossings nobody may take — and this is the same wall
// as a thing to draw. Both are derived from one authored line by the compiler,
// which is what makes it impossible for them to disagree; before this the
// client chained crossings back into runs under a straightness tolerance, and
// a rendering constant decided where one wall ended and the next began.
//
// This module reads Height and Footprint and DRAWS NOTHING. It carries no
// geometry of its own and never will: a hex is embedded in the plane in
// exactly one place, the authoring compiler (design C9).
type SegmentInput struct {
	// Name is the author's word for the wall, carried unread.
	Name string

	// From and To are the wall's two ends, in fractional axial.
	From, To AxialPointF

	// Height is the authored wall-height multiplier, 0 for not authored —
	// [WallInput.Height]'s contract exactly, at the scale the author wrote it.
	Height float64

	// Footprint is every floor cell the wall passes through, in absolute
	// authored offset [col,row] cells, in order along the wall.
	//
	// WHAT IT IS FOR: deciding whether the wall is presented at all — a wall
	// every one of whose cells is hidden from a recipient is withheld with the
	// room it stands in. Presenting a wall adds none of these cells to the
	// recipient's atlas (fog-of-war R9, superseding design C18's footing):
	// they arrive only as that recipient's sight learns them.
	Footprint []spatial.Position

	// DoorIDs is every door standing in this wall, in crossing order.
	// Carried so a door's masquerade can take the height of the wall it hides
	// in rather than guess at a neighbour's.
	DoorIDs []DoorID
}

// FieldInput describes the map: what the canvas declares, the regions that
// make its floor, and the props, walls and doors standing on it
// (rpg-project#256).
type FieldInput struct {
	// Canvas is what this field DECLARES about the map its regions paint:
	// what the space between them does to a sightline, and which way its
	// hexes point. Both REQUIRED: see [Void] and [Orientation] for why this
	// module is not allowed to pick either (rpg-toolkit#1116, #1127).
	Canvas CanvasInput

	// Regions are the named cell sets whose union is the OWNED floor.
	// REQUIRED non-empty. See [RegionInput].
	Regions []RegionInput

	// Scenery is floor nobody stands on: absolute authored offset [col,row]
	// cells that belong to no region (rpg-project#360, wall-geometry design
	// §1.4). Optional; omitted means none.
	//
	// A CELL CARRIES TWO FACTS, AND THIS IS WHAT SPLITS THEM. Before scenery
	// the region mask answered everything at once — who owns this cell, is it
	// floor, may a wall stand on it, does a sightline stop here, may somebody
	// stand here. Scenery has the second, third and fourth without the first
	// and the fifth:
	//
	//   - FLOOR is [FieldInput.Regions] ∪ Scenery. A wall's endpoint may be
	//     scenery, a door's edge may cross it, a prop may sit on it, and it
	//     is in [Atlas.Cells].
	//   - STANDABLE is the regions alone. A member seat, a step and an
	//     ending's trigger cell are all refused on scenery exactly as they
	//     are refused in the void.
	//   - OWNER decides meaning — lighting, archetype — and scenery has
	//     none, so it carries no light of its own. Whether a cell is HIDDEN
	//     is no longer an owner's answer at all: a [ConcealmentInput] may
	//     list a scenery cell exactly as it may list an owned one.
	//   - TRANSPARENT REGARDLESS of [CanvasInput.Void]: scenery is floor, and
	//     the void declaration is about the space BETWEEN the floor.
	//
	// Refused when a cell is not a representable integral cell, is listed
	// twice, or is already a region's (ErrRegionOverlap — ownership has to be
	// unique for [Encounter.RegionAt] to be an answer rather than a guess,
	// and "no owner" is an answer too).
	Scenery []spatial.Position

	// Props are the things standing on the floor that are not creatures, in
	// absolute authored cells. Optional. See [PropInput].
	Props []PropInput

	// Placed are the authored footprint placements: named rectangles in the
	// CANONICAL spatial plane — feet, not authored cells — whose movement
	// and sight facts are independent of any cell they cover (issue #1753).
	// Optional; omitted means none, and a field without them answers exactly
	// as every field did before the list existed.
	//
	// NOT ANCHORED. A footprint carries no cell it sits on and no fake
	// entity: standing is centre contact, crossing is segment interior, and
	// the geometry is measured in the plane [FeetPerCell] names. The
	// conversion from the portable source frame happens at the construction
	// boundary (dungeonspec); no second authored pose exists here.
	//
	// Refused when an id is empty, duplicated (among placed or against a
	// cell [PropInput.ID]), or the placement is missing, non-finite,
	// non-positive or unrepresentable (ErrNoField). A footprint needs NO
	// floor: it may overhang the void, and sight keeps the parts of it the
	// painted mask does not cover.
	Placed []PlacedPropInput

	// Walls are the authored edges between adjacent floor cells that block
	// movement and sight, with both endpoints as absolute authored offset
	// [col,row] pairs (rpg-project#256 moved these up from the room, where
	// they were room-local and compiled through an origin).
	//
	// WHICH CELLS ARE ADJACENT IS THE GRID'S ANSWER under the declared
	// orientation, not a pair of offsets to hardcode: in the authored frame
	// the neighbours of a cell STAGGER with the row's or column's parity, so
	// the same pair is a crossing under one layout and not the other. Refused
	// when the endpoints are not adjacent (ErrEdgeNotAdjacent), when either is
	// not floor (ErrEdgeOffFloor — the envelope is implied, never written), or
	// when the same edge is listed twice.
	//
	// Endpoint ORDER is not carried: spatial normalizes an undirected pair on
	// registration, so From and To describe the same edge either way round.
	Walls []WallInput

	// Segments are the authored walls as LINES, one per wall the author drew,
	// for a reader that draws them. Optional and inert: nothing in this module
	// decides anything from a segment except what a masquerade's height is and
	// which floor a presented wall stands on. See [SegmentInput].
	Segments []SegmentInput

	// StructuralWalls are the authored structural walls (rpg-project#169): one
	// canonical line with its assembled dimensions and its openings, each
	// opening optionally bound to an existing footprint door. Optional and
	// inert to the mechanics — the blocking contributors are still [Walls],
	// [Placed] and [Doors] — this is the fixed layout a host draws and the
	// projection filters. See [StructuralWallInput].
	//
	// IT IS NOT A SECOND AUTHORED POSE. A wall's [StructuralWallInput.ID] is
	// the raw identity of its placed presence entry, a bound door's endpoints
	// are resolved by the source compiler from its owning opening, and no
	// transform, asset or catalog reference reaches a rule. Nil when the field
	// declares none, which is every field authored before this noun existed.
	StructuralWalls []StructuralWallInput

	// PropPresentations are immutable authored appearance definitions. A row
	// may bind an existing prop identity or name nonblocking decorative scenery;
	// neither appearance nor lack of a blocker grants interaction permission.
	PropPresentations []PropPresentation

	// Sealed is every cell some wall leaves too little of to stand on: a cell
	// that KEEPS ITS OWNER and loses its feet (rpg-project#360, design C10).
	// Absolute authored offset [col,row] cells. Optional; omitted means none.
	//
	// DERIVED BY THE COMPILER AND CARRIED, never recomputed here. The rule is
	// an area fraction of a hex clipped by half-planes, which is geometry, and
	// geometry lives in exactly one place (design C9). What this module needs
	// is the answer, and this is the answer.
	//
	// Every cell listed must be a region's: scenery is unstandable already,
	// and a second list saying so would be a second thing to be wrong.
	Sealed []spatial.Position

	// Doors are the doors standing in this field's crossings — each a set of
	// edges sharing one state (rpg-toolkit#1123), with edges in ABSOLUTE
	// AXIAL cells (the shape [HexCellAt] produces — a door's edge is the one
	// input here a caller converts, and [DoorEdge]'s doc says why). Optional:
	// a field with no doors is an ordinary field, and every opening in it is
	// simply a gap nobody can shut. A door edge need not sit on a region
	// seam; a door inside a region is legal.
	Doors []DoorInput

	// Intel is this field's authored knowledge records — the table a
	// holding is resolved through (rpg-project#372, design §3). Optional;
	// omitted means the dungeon declares none.
	//
	// CONSTRUCTION TRUTH, like the doors: what a record reveals never
	// changes during a run, and WHO HOLDS IT is the journal's business
	// (holdings.go). That split is the whole point of the indirection — a
	// holding names a record, and the record is looked up when it changes
	// hands, so the same fact kind serves a door today and whatever
	// [RevealTargets] grows tomorrow without a single stored fact changing
	// shape.
	Intel []IntelRecord

	// Concealments are the things this field hides, and the checks that
	// find them (rpg-project#490, concealment.go). Optional; omitted means
	// the dungeon hides nothing, which is what every field with neither of
	// the two retired flags was.
	//
	// THE ONLY THING IN A FIELD THAT SAYS "HIDDEN". A region no longer
	// carries a flag and neither does a door; a cell, a door or a prop is
	// hidden by belonging to one of these, and belongs to at most one.
	// [CheckResolver] and [Witness] are REQUIRED at construction exactly
	// when this list is non-empty.
	Concealments []ConcealmentInput

	// Exits are the authored ways out of this field (rpg-project#368,
	// design §3.1). Optional; omitted means none, and a field with none
	// behaves exactly as every field did before this list existed —
	// [Encounter.Exit] is still a departure, it simply happens nowhere in
	// particular.
	//
	// STRUCTURE, NOT SCENARIO. A dungeon has ways out whatever the party is
	// there for, so this sits beside the regions and the doors rather than
	// inside an ending. What an exit MEANS is a scenario's business: an
	// ending naming one ([TriggerExitedHolding]) is how "leaving here counts
	// as winning" gets said, and nothing here decides that.
	//
	// The party's START is deliberately not one of these. Nothing is
	// defaulted (rpg-toolkit#1033), and a dungeon whose entrance is also its
	// way out authors that in one line.
	Exits []FieldExit

	// Places are the authored places (places.go): stretches of floor that
	// hold a status while they stand, opened at launch or by a row or a
	// state. Optional; omitted means none.
	Places []PlaceInput `json:"Places,omitempty"`

	// Start is where the party comes in and which way they face
	// (rpg-project#374). OPTIONAL, and a nil is the honest answer for a
	// field nobody authored one for — a zero-valued start would claim the
	// party arrives at [0,0] looking nowhere, which is a fact about a
	// dungeon rather than the absence of one. See [FieldStart].
	Start *FieldStart

	// Factions are the factions this dungeon authored (rpg-project#375).
	// Optional; omitted means none — every member is in one of the two
	// reserved factions, which is exactly what every dungeon was before
	// factions existed. See [FactionInput].
	Factions []FactionInput

	// Dispositions are the declared stances between factions, one per
	// unordered pair. Optional. Every pair the author did NOT declare has a
	// DEFAULT, and the defaults are what keep today's dungeons unchanged
	// (design §2): `party` and `monsters` are mutually hostile; every faction
	// is allied with itself; a declared faction with no disposition toward
	// `party` is hostile to it; declared factions are neutral to each other
	// and to `monsters`. See [DispositionInput].
	Dispositions []DispositionInput

	// Sharing is the party's sharing dial (sharing.go, rpg-project#935):
	// how much of a party friend's perception a player is shown. Optional;
	// empty is unmarked, which runs as [DefaultSharing], shared view.
	// CARRIED HERE and NOT SITE DATA: never in the site's hash, persisted as
	// the run's ([EncounterData.Sharing]).
	// Any word outside [Sharings] is refused with [ErrUnknownSharing];
	// [SharingKnowledge] is carried, and a host refuses to launch a run with
	// it ([LaunchableSharing]). Inert: no audience is decided by it.
	Sharing Sharing
}

// IntelID is the author's name for one intel record — [IntelRecord.ID].
type IntelID = string

// IntelRecord is one authored piece of knowledge: an id, and what learning it
// reveals.
//
// # Why knowledge is a record and not a door id
//
// Until rpg-project#372 a member simply held a door id, which made "what does
// knowing this tell you" a question with exactly one possible answer forever.
// A record puts one indirection in the middle, and that indirection is what
// lets a DM author knowledge as a THING: a record can be held by two
// monsters, grow a body to read, or reveal something that is not a door, and
// none of those touch the fact that says who holds it.
//
// Carried and never interpreted beyond [RevealTargets]' own fields — this
// composition cannot import the rulebook (C1), and what a door MEANS is not
// its business either way.
type IntelRecord struct {
	// ID names the record. REQUIRED non-empty and unique within the field —
	// refused at construction (ErrNoIntel), because a holding names a record
	// by id and an ambiguous one has no answer.
	ID IntelID

	// Reveals is what learning this record tells you. REQUIRED to name
	// something — a record that reveals nothing is one an author started and
	// did not finish, and it is refused rather than carried as a holding
	// that does nothing.
	Reveals RevealTargets
}

// RevealTargets is what an intel record tells whoever learns it.
//
// ONE FIELD PER USE CASE, exactly one set. Today that is a concealment and a
// fact. A location, a lock's approach, a camp's disposition — each is a field
// here, and each arrives WITH the use case that wants it and never ahead of
// it (design R5).
//
// A STRUCT RATHER THAN AN OPEN MAP, deliberately: a target this build does
// not understand is a record nothing can apply, and carrying one hopefully
// would mean a dungeon that loads and a secret that never reveals. Refused
// at the door instead.
type RevealTargets struct {
	// Concealment is the secret this record gives away, or empty. Must name
	// a concealment this field declares — refused at construction
	// (ErrNoConcealment).
	//
	// THIS USED TO BE `Door` (rpg-project#490, R7). A record reveals the
	// VAULT, not the hinge: "this is what `reveals: { door }` was reaching
	// for, and it is no longer about doors — it reveals the cells and
	// everything hidden with them." A door that no concealment holds is a
	// door anyone can already see, and a record about one told nobody
	// anything; the target moved to the noun that can be a secret rather
	// than staying on the one that merely used to carry the flag.
	Concealment ConcealmentID

	// Fact is the fact this record reveals, or empty (rpg-project#375, the
	// hold-out design §2) — the second key, arrived with its use case: a
	// letter that says the party saved the Wiseman.
	//
	// A PLAIN STRING, DECLARED BY MENTION. A fact has no structure of its
	// own: it is a token a disposition's `until` and a record's `reveals`
	// agree on, and learning it writes `known:fact:<id>` for the learner.
	// A record may reveal a fact no disposition waits for — the dungeon
	// allows it and the scenario refuses it (R8) — so nothing here checks
	// that anybody cares.
	//
	// The json tag is for dungeonspec's committed pictures only, which
	// marshal this struct as it stands: omitted when empty, so every record
	// authored before facts existed pictures byte-identically.
	Fact FactID `json:"Fact,omitempty"`
}

// FactID names a fact — a plain string, declared by mention (see
// [RevealTargets.Fact]).
type FactID = string

// FieldExit is one authored way out: an id and the cell a member has to be
// standing on for [Encounter.Exit] to count as leaving through it.
//
// # Why this is not called ExitInput
//
// Every other member of [FieldInput] is an `Input` — [RegionInput],
// [PropInput], [WallInput], [DoorInput]. This one is not, because
// [ExitInput] is already the Exit VERB's input and has been since long
// before a field had exits. Two unrelated things under one name is the
// collision this package refuses everywhere else (see [doorEntityID] on
// prefixing two id namespaces rather than trusting them not to collide), so
// the authored fact takes a different word rather than the verb giving up
// its own.
type FieldExit struct {
	// ID names this exit. REQUIRED non-empty and unique within the field:
	// an ending names an exit by id, and an ambiguous one has no answer.
	// Refused at construction (ErrNoExit).
	ID ExitID

	// At is the cell somebody stands on to leave through it: an ABSOLUTE
	// authored offset [col,row] pair, converted once at construction through
	// the same [HexCellAt] every other authored cell goes through.
	//
	// Must be STANDABLE — a cell some region owns, not scenery and not
	// sealed. An exit nobody can stand on is a run nobody can leave, which
	// is [ErrNoEnding]'s own liveness argument about a trigger cell applied
	// to the cell the trigger is about. Refused at construction (ErrNoExit).
	At spatial.Position
}

// FieldStart is where the party comes in, and which way they are looking when
// they get there (rpg-project#374).
//
// PRESENTATION, AND ONLY PRESENTATION. Nothing in this composition reads it:
// it gates no movement, no sight and no verb, and no member is placed from it
// — a host reads the compiled seat list for that. It rides the field so that
// a client drawing the map can open the camera the way the author meant,
// which is the whole of what it is for.
//
// It is on the FIELD rather than beside it for [FieldExit]'s reason: it is a
// fact about the building, so it belongs with the building and survives a
// save. A start kept only on the compiled spec would be lost the moment the
// dungeon was stored, and a live session's map could never answer for it.
type FieldStart struct {
	// At is the cell the party arrives on: an ABSOLUTE authored offset
	// [col,row] pair, converted once at construction through the same
	// [HexCellAt] every other authored cell goes through.
	At spatial.Position

	// Facing is the direction they are looking, one of the eight
	// true-compass names — n|ne|e|se|s|sw|w|nw (rpg-project#272). Empty
	// means the author stated none.
	//
	// CARRIED VERBATIM AND NEVER INTERPRETED, exactly as [PropInput.Facing]
	// is: the word is the authoring dialect's to validate, this module's to
	// pass through, and the client's to turn into an angle. A composition
	// that re-checked the vocabulary would be a second place it could drift
	// from the first.
	Facing string
}

// MemberInput describes a member being placed into the encounter AT
// CONSTRUCTION — Setup's roster, and Load's restored one.
//
// Authored, so its cell is an authored one: an absolute offset [col,row] pair
// under the field's orientation, converted once at construction through the
// same [HexCellAt] every region cell goes through. There is no room to name
// (rpg-project#256): which region holds the member is derived from the cell.
//
// ENTRY MID-SCENE IS A DIFFERENT SHAPE. A member walking in during play is not
// being authored; they arrive at a cell on the map, and [JoinInput] takes that
// cell directly, absolute and axial (rpg-toolkit#1101). Construction data and
// play data have different shapes for a reason, and this is the construction
// one.
type MemberInput struct {
	// PrivateDiscoveries is the player's audience preference.
	PrivateDiscoveries bool
	// ID is the member's unique identifier.
	ID MemberID

	// Kind is the member's category (player or monster).
	Kind MemberKind

	// Name is the member's display name — "skeleton-1", not a ref or an id
	// (rpg-toolkit#1137). Optional: a caller that leaves it empty gets a
	// member this composition can still place and reference exactly as
	// before this field existed; the empty string simply carries forward to
	// [Member.Name]. Supplying one is the author's business, not this
	// composition's to invent.
	Name string

	// AppearanceRef is optional opaque visual content, captured into sight
	// testimony rather than delivered from live member state. It decides no rule.
	AppearanceRef string

	// DefaultActivityRef is an optional authored presentation default, captured
	// with sight. It is not the current animation phase and decides no rule.
	DefaultActivityRef string

	// MaterialChannels is optional authored channel intent, captured with sight.
	// It carries no source resources, illumination or rule meaning.
	MaterialChannels []MaterialChannelAdjustment

	// Position is the member's starting cell: an ABSOLUTE authored offset
	// [col,row] pair, which must be floor — a cell some region owns
	// (ErrBadPlacement otherwise).
	Position spatial.Position

	// Facing is the way the member faces when it is placed: a bearing in
	// degrees, 0 is map north, clockwise, in [0, 360) (rpg-project#582,
	// sneaking design R13). Nil means nobody stated one, and the member faces
	// [UnstatedFacing], 180 — a rules bearing, because cones read it. A
	// compiled placement's authored word arrives here already lowered through
	// [FacingFromCompass]. Outside [0, 360) is refused ([ErrBadFacing] beside
	// ErrBadMember). After the seed the engine writes it (facing.go).
	Facing *float64

	// Speed, sight, actions and targeting are NOT here (rpg-project#538).
	// They are the member's sheet's, asked at the moment they are used —
	// speed, actions and targeting through [Sheets], sight through [Sight] —
	// and this composition holds no copy to go stale.

	// Options is the lines a character can say to this member
	// ([dungeonspec.PlaceSpec.Options], rpg-project#569): each one's line,
	// its check, what it waits on, and what is answered on either verdict
	// ([Option]). Nil when the author wrote none, and nil MEANS SOMETHING:
	// the creature cannot be spoken to at all (R2). There is no derived
	// default behind it — this composition carries the checks and never
	// reads a DC (C1).
	//
	// IT REPLACED TWO FIELDS. `Intimidate` and `Persuade` priced two verbs
	// and the answer lived on the table under four verb-keyed keys; an
	// option is the line and its answer together, and the deed a beaten one
	// lands is its skill's ([Encounter.Speak]).
	//
	// VALIDATED AT THIS DOOR ([validateOptions]), and a `holds` requirement
	// against the compiled field (ErrBadMember either way).
	Options []Option

	// Table is this member's whole policy — what it does, keyed by what
	// happened ([Table], rpg-project#465). ALREADY LAYERED by the caller:
	// the rulebook's default for its kind under the author's orders on its
	// faction under the author's orders on the placement ([Layer]). Nil when
	// nothing anywhere authored one, which is a creature that answers
	// nothing and holds when it has time.
	//
	// IT REPLACED TWO THINGS. `Answers` said what a creature did about a
	// social verdict and `Mind` named a preset that decided everything else;
	// two surfaces for one question, one of them a black box a streamer
	// could not open. There is no second shape beside this one — a dual
	// representation is the thing this repo bans.
	//
	// VALIDATED AT THIS DOOR ([validateTable]): a trigger key this build
	// does not roll, an entry weighing less than 1, a word under a key it is
	// not legal on, or a malformed `when` is [ErrBadAnswer] here rather than
	// an internal error on somebody's turn.
	Table Table

	// Machine is this member's authored recipe (rpg-project#766 S4, design
	// §4): the states it can be in, what each listens for and which key of
	// [MemberInput.Table] each picks. ALREADY LAYERED by the caller, like the
	// table (placement over faction, nearest wins wholesale). Nil runs the
	// default recipe, `watch: on time, pick time`, which is the world turn
	// every creature with a table has always had.
	//
	// VALIDATED AT THIS DOOR ([compileRecipe]): a beat, a fact or a state
	// the vocabulary does not have, a scope on a beat that has none, and a
	// pick of a key no table may carry are [ErrBadMember]. A recipe on a
	// member with no table is refused too: the machine is the table's
	// skeleton, and with no table there is nothing for it to pick.
	Machine *machine.Recipe

	// Behaviors is the canonical ordered policy. Table/Machine inputs are
	// unsupported and refused rather than imported into another runner.
	Behaviors *BehaviorInput

	// Temper is the temperament loading this member's die: the word and the
	// percent profile that word means, or a faction's MIX for this
	// composition to deal one from at the door ([Temper], design §3).
	//
	// THE PROFILE IS THE CALLER'S TO FILL. The words are rulebook content
	// and this module cannot import the rulebook (C1). The zero value is a
	// soldier — every factor 100 — so a member nobody gave a temperament to
	// and one authored `temper: soldier` are the same creature, which is
	// what "zero values tell the truth" means here.
	Temper Temper

	// BlocksMovement says whether this member refuses a later arrival on
	// its cell (rpg-toolkit#1434) — a bare fact: this composition carries it and never asks
	// what kind of member set it or why. False (the zero value) is legal
	// and means what it always has for a player or monster: no member kind
	// blocked movement before this field existed, and none does now unless
	// its caller opts in.
	BlocksMovement bool

	// BlockingStates names the states of [MemberInput.Machine] in which this
	// member's body blocks (rpg-project#836, the guard holds the gate): a
	// creature posted to hold a cell blocks exactly while its current state is
	// one of these, and stands aside the moment a transition takes it to one
	// that is not. Empty means the body blocks as [MemberInput.BlocksMovement]
	// says, whatever machine it runs, which is every member before this field
	// existed. Non-empty, it is the whole answer and BlocksMovement is not
	// asked.
	//
	// READ FROM THE STATE, NEVER STORED BESIDE IT: the fold, the canvas, the
	// board and what an observer sees all ask the current state, so a
	// transition opens or closes the cell in the beat it fires. The names are
	// the encounter's binding onto a recipe the machine knows nothing about
	// (a recipe state carries only its transitions).
	//
	// VALIDATED AT THIS DOOR: a name the recipe does not declare, or any name
	// on a member with no authored recipe, is [ErrBadMember].
	BlockingStates []string

	// Posts names, by state of [MemberInput.Machine], the post that state
	// holds (rpg-project#852, post.go): the door whose opening a holder in
	// that state bars to every mover not allied with it, while it is up and
	// stands on one of the post's cells. Empty [Post.Cells] means the cell
	// the member is placed at. Nil holds no passage, which is every member
	// before posts existed. A post's settings ([Post.Against], [Post.Pass],
	// rpg-project#857) say which way it bars and which fact walks through.
	//
	// VALIDATED AT THIS DOOR: a state the recipe does not declare, posts on
	// a member with no authored recipe, a door this field does not have, a
	// cell that is not floor, a direction that is not one of the three
	// words, or a direction whose door has no one side per crossing, is
	// [ErrBadMember].
	Posts map[string]Post

	// Outcomes names, by state of the body machine, the consequences done
	// once each time a step enters that state (rpg-project#989): the one kind
	// is [Consequence.Recognize], the creature itself noting a topic about
	// the one the beat names. Nil does nothing, which is every member before
	// outcomes existed. The first state, entered by nothing at setup, does
	// nothing.
	//
	// VALIDATED AT THIS DOOR ([validateStateOutcomes]): see its refusals;
	// each is [ErrBadMember].
	Outcomes map[string][]Consequence

	// RoleOutcomes is what a creature's OTHER routines give on entering their
	// states (rpg-project#989, slice 8n): by the routine's instance id, then by
	// its state, each list done exactly as [MemberInput.Outcomes] is, beside
	// the routine that moves the creature. The body's own outcomes stay in
	// Outcomes. Nil gives nothing.
	//
	// VALIDATED AT THIS DOOR ([validateRoleOutcomes]): a routine the creature
	// does not run, the body, or any refusal [validateStateOutcomes] has for a
	// routine's recipe, each naming the routine; each is [ErrBadMember].
	RoleOutcomes map[string]map[string][]Consequence

	// Holds is the intel records this member carries, by record id
	// (rpg-project#372, design §3) — the author's placement, seeded at
	// construction as holdings nobody but the engine ever sees. Optional;
	// omitted means they carry nothing.
	//
	// SETUP ONLY, AND DELIBERATELY. This is a SEED, not a running answer:
	// [Encounter.Loot] moves intel off a body, so re-seeding it at Load
	// would hand the captain back what somebody already looted. After
	// construction the holdings journal is the one answer to "who has what"
	// (design P5), it persists with the encounter, and [LoadEncounter]
	// replays it rather than re-reading this field — which is why
	// [MemberData] has no counterpart to it.
	//
	// NEVER PROJECTED, ANYWHERE (design P3). No atlas, no percept, no beat
	// and no output says who carries intel, because the affordance must not
	// answer the question it exists to ask: Loot is offered on EVERY body,
	// and a body with nothing to give has to be indistinguishable from the
	// one that has everything. See holdings.go, the only file that reads
	// these facts.
	//
	// A record this field does not declare is refused at construction
	// (ErrNoIntel). What the record reveals is NOT asked here — that is read
	// when the holding changes hands, which is the whole reason a holding
	// names a record rather than a door ([IntelRecord]).
	Holds []IntelID

	// HoldsProps is the holdable props this member starts the run holding
	// (rpg-project#1494): in its hands from the first moment and on no map, with
	// no beat, written as the same two facts a pick-up writes. A prop of this
	// field that is holdable, does not say `arrives:` and is held by no one
	// else; a thing has one holder. Refused for a party member, whose starting
	// things are not this field's to say. Setup only, as [MemberInput.Holds] is:
	// the journal is the answer after it.
	HoldsProps []PropID

	// Equipment is the custom items this member has equipped, each as its
	// author wrote it, carried unread ([ItemGrant], rpg-project#850).
	// Optional; omitted means none.
	//
	// KEPT, NEVER READ, IN THIS VERSION. Construction refuses a grant with no
	// id, a block that is not a JSON object, or one id twice on one member
	// (ErrBadMember), and keeps the rest on the member's record so the next
	// slice's verbs can read it. It SURVIVES a save ([MemberData.Equipment])
	// because, unlike [MemberInput.Holds], it is not a seed the journal
	// replays: it is a fact about the member, and nothing else holds it. It
	// is not a holding (a holding is something in a pair of hands) and no
	// atlas, percept, beat or output says it.
	Equipment []ItemGrant `json:"Equipment,omitempty"`

	// Faction is the faction this member belongs to (rpg-project#375).
	// Optional: EMPTY MEANS THE DEFAULT FOR THE KIND — a player is in
	// [FactionParty], a monster in [FactionMonsters], and a world NPC in no
	// faction at all (it is never a side; rpg-toolkit#1404). Hand-carried
	// by the host the way Holds is, from the placement's own `faction`.
	//
	// Must name a declared faction or a reserved one; refused otherwise
	// (ErrNoFaction). What belonging MEANS is the graph's business: a
	// `belongs-to` edge from this member to the faction, folded by every
	// side reader (design §3.1).
	Faction FactionID

	// Arrives is the predicate that brings this member into the run
	// (rpg-project#375, the hold-out design §3.7, R6). Nil — the zero value —
	// means the member is placed at Position from the first frame, exactly as
	// every member always was. Hand-carried by the host the way Faction and
	// Holds are, from the placement's own `arrives`.
	//
	// A MEMBER WITH A PREDICATE IS IN RESERVE, not on the roster: no cell, no
	// clock, no turn, in no pair, in no fight, in no beat's audience, absent
	// from every projection for every member — [Encounter.Members],
	// [Encounter.AtlasFor], [Encounter.Story], [Encounter.ClockOf] all answer
	// as though it were never authored (the never-authored yardstick). Its
	// facts — Name, BlocksMovement, Faction, Holds and its policy — are kept
	// for the day it arrives, and Position is where
	// it arrives: it must be standable, refused otherwise (ErrBadPlacement),
	// exactly as a seat is.
	//
	// When the predicate holds the member enters the run the way a joiner
	// does — placed at Position, or at the nearest free standable cell of
	// Position's region when something stands there; on the world clock; its
	// records seeded; the graph redeclared — with an `arrived:<id>@<cell>`
	// fact and an `arrived` beat to everyone, and the same verb's sight
	// refresh forms or joins a fight as for anyone walking into view. From
	// then on it is an ordinary member and this predicate is spent: nothing
	// stores "arrived" beside the fact.
	//
	// MONSTERS ONLY. A player has no reserve to wait in and a world NPC is
	// placed by its own lane; either with a predicate is refused
	// (ErrBadMember). Refused too when the predicate can never hold
	// (ErrBadMember) — a round counted from 0, a fact with no name, a stance
	// the pair can never reach, or this member waiting for its own fall.
	Arrives Trigger
}

// ActionView is a static fact about one action a member can take — an
// encounter-owned primitive, the same species as [Member.Name] and
// [AttackIdentity.DamageType]: this composition carries it and never
// interprets it, per C1 (this module's go.mod cannot import the rulebook,
// so it cannot know what a Ref like "dnd5e:weapons:shortbow" means, or
// what a Kind string like "melee" means).
type ActionView struct {
	// Ref identifies this authored action to its eventual consumer. Opaque here.
	Ref core.Ref

	// Name is this action's display name — "Shortsword", "Bite" — carried
	// forward from the rulebook's own authoring, exactly as [Member.Name]
	// is.
	Name string

	// RangeFeet is the action delivery's maximum legal distance in FEET:
	// melee reach or a ranged delivery's long/maximum range. A cell is 5 feet;
	// the one comparison against grid distance converts once via [CellsFromFeet].
	RangeFeet int

	// Kind is this action's category, in the rulebook's own words —
	// "melee", "ranged", "unarmed" — opaque to this composition and never
	// branched on here, the same [AttackIdentity.DamageType] precedent
	// Name already follows.
	Kind string
}

// memberFacts is the static half of a member, in the one shape every door
// validates it through: Setup's roster, Join's arrival and a persisted
// reserve entry all carry the same facts and must refuse the same defects.
//
// A STRUCT RATHER THAN POSITIONAL ARGUMENTS, so a fact added to every door
// is one field here rather than a parameter at every call site.
type memberFacts struct {
	ID                 MemberID
	AppearanceRef      string
	DefaultActivityRef string
	MaterialChannels   []MaterialChannelAdjustment
	Facing             *float64
	Options            []Option
	Table              Table
	Machine            *machine.Recipe
	Behaviors          *BehaviorInput
	BlockingStates     []string
	Posts              map[string]Post
	Outcomes           map[string][]Consequence
	RoleOutcomes       map[string]map[string][]Consequence

	// Senders is who the build knows ([newSenderSet]); nil is the world only.
	Senders SenderSet
}

// validateMemberFacts refuses a defective authored check or table. Callers ask
// it BEFORE any mutation — see [Encounter.Join]'s own call for why that
// ordering matters there specifically. The feet-denominated facts it once
// refused here (Copilot, PR #1187) are the sheet's now and refused where they
// are asked ([Encounter.sheetsNow]).
func validateMemberFacts(in memberFacts) error {
	if err := validateAppearanceRef(in.AppearanceRef); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateDefaultActivityRef(in.DefaultActivityRef); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateMaterialChannels(in.MaterialChannels); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateFacing(in.Facing); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	// A line nobody could speak is refused at the door, never when a player
	// finally picks it (option.go). NO OPTIONS IS NOT A DEFECT: that is
	// every creature nobody wrote a line for.
	if err := validateCreatureOptions(in.Options); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if len(in.Table) != 0 || in.Machine != nil {
		return fmt.Errorf("member %s: use canonical behaviors, not Table/Machine: %w", in.ID, ErrBadMember)
	}
	bound, err := newBehaviorRuntimeFor(in.Behaviors, nil, in.Senders, in.ID)
	if err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateBlockingStates(bound.bodyRecipe(), in.BlockingStates); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validatePostStates(bound.bodyRecipe(), in.Posts); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateStateOutcomesWith(bound.bodyRecipe(), in.Outcomes, in.Senders.namingMoments()); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}
	if err := validateRoleOutcomes(bound, in.RoleOutcomes, in.Senders.namingMoments()); err != nil {
		return fmt.Errorf("member %s: %w: %w", in.ID, err, ErrBadMember)
	}

	return nil
}

// Trigger is an interface for ending conditions.
type Trigger interface {
	isTrigger()
}

// TriggerReachedPosition fires when a member reaches a specific cell.
//
// Authored alongside the regions (see [MemberInput]): the pair is an absolute
// authored offset cell, compiled at construction to the one absolute axial
// cell an arrival is compared against.
type TriggerReachedPosition struct {
	// Position is the target cell, an ABSOLUTE authored offset [col,row]
	// pair. Must be floor (ErrNoEnding otherwise — an ending nobody can reach
	// is a liveness hole).
	Position spatial.Position

	// Member is the target member ID (empty = any player member).
	// This v1 resolution means: if empty, the ending fires when ANY player
	// member (not monster) reaches the position.
	Member MemberID
}

// isTrigger marks TriggerReachedPosition as a Trigger.
func (t TriggerReachedPosition) isTrigger() {}

// TriggerMemberDown fires when a named member's standing reaches down.
//
// Declared like every ending and evaluated at the one place the composition
// notices a body — [Encounter.noticeDown] — AFTER the bubble logic there: a
// boss death both dissolves the fight (rpg-toolkit#959 fork (c), untouched)
// and closes the encounter, in that order, so the run ends on the world
// clock and the beat order a client reads is down → bubble-dissolved →
// ended (Kirk's ruling, rpg-project#269 §6.6).
//
// "Boss" is a content word and it is not here: dungeonspec authors the flag,
// the host turns it into one of these naming the member it spawns, and this
// composition only knows "this member's death ends things"
// (rpg-project#269 §6.1).
type TriggerMemberDown struct {
	// Member is the member whose fall fires the ending. REQUIRED — an empty
	// filter is refused at construction (ErrNoEnding) rather than given
	// latent semantics. "Any player member down" and "every player member
	// down" are different endings — first blood versus a party wipe — and
	// choosing between them belongs to the wave that brings death saves,
	// not to a default nobody declares today.
	Member MemberID
}

// isTrigger marks TriggerMemberDown as a Trigger.
func (t TriggerMemberDown) isTrigger() {}

// TriggerExternal fires when the external caller requests it.
type TriggerExternal struct{}

// isTrigger marks TriggerExternal as a Trigger.
func (t TriggerExternal) isTrigger() {}

// TriggerExitedHolding fires when a member standing on Exit's cell declares
// [Encounter.Exit] while holding Item (rpg-project#368, design §6, ruled R6
// and R7).
//
// # Explicit, never on arrival
//
// The player says when. An arrival filter on [TriggerReachedPosition] would
// have been the smaller change — one field, evaluated where arrivals already
// are — and it was rejected for what it does at the table: nobody's run
// should end because the carrier stepped on a cell while retreating to help
// a friend. Kirk, ruling it: "explicit."
//
// # Evaluated after the departure beat
//
// In the one place a departure is noticed, AFTER the beat that narrates it,
// so the record reads "left through the front gate with the heirloom" and
// then "ended" — the same cause-then-effect ordering [Encounter.refreshSight]
// states for every verb.
//
// # What a departure from anywhere else does
//
// It DROPS (design R9). A carrier who leaves from any cell but this one drops
// the holding where they stood, and it reappears there as a holdable prop for
// everybody. Otherwise a carrier who quits through the lobby — or simply
// disconnects — takes the only win out of the run with them. That rule lives
// with [Encounter.Exit] rather than here, because it holds whether or not any
// ending names the item.
type TriggerExitedHolding struct {
	// Exit is the authored exit whose cell the member must be standing on.
	// REQUIRED, and must name a [FieldExit] this field declares — refused at
	// construction (ErrNoEnding), for the reason a ReachedPosition ending
	// naming an unreachable cell is: an ending that can never fire is a
	// liveness hole.
	Exit ExitID

	// Item is the prop that must be held. REQUIRED, and must name a prop
	// this field declares as [PropInput.Holdable] — refused at construction
	// (ErrNoEnding). A prop nobody can pick up can never be held, so an
	// ending waiting for somebody to hold one is the same dead ending.
	Item PropID
}

// isTrigger marks TriggerExitedHolding as a Trigger.
func (t TriggerExitedHolding) isTrigger() {}

// TriggerLeft fires when the party has LEFT by an exit (rpg-project#716,
// ruled 2026-10-29: "walk out the front door to end"): the last standing
// party member declares [Encounter.Exit] standing on Exit's cell.
//
// # The last one out
//
// One player stepping through the door does not end a run their friends are
// still playing ("last one out ends it"). The ending is judged after each
// departure beat, where [TriggerExitedHolding] is judged, and it holds only
// when no STANDING player member remains inside. A member who is down does
// not keep the run open: a body left behind is part of how the run went, not
// somebody still playing it.
//
// # Only an ending waits for it
//
// Leaving is something the party does once, at the end, so a disposition's
// `until`, an arrival and an option's `requires` cannot name it; each is
// refused at construction. The outcome of leaving is the ending's [EndingInput.If]
// and [EndingInput.Result], judged at that moment.
type TriggerLeft struct {
	// Exit is the authored way out the party leaves by. REQUIRED, and must
	// name a [FieldExit] this field declares (ErrNoEnding otherwise).
	Exit ExitID
}

// isTrigger marks TriggerLeft as a Trigger.
func (t TriggerLeft) isTrigger() {}

// EndingResult is what an ending means for the party: [ResultSuccess] or
// [ResultFailure], or empty for an ending that says neither (every ending
// authored before results existed).
type EndingResult string

const (
	// ResultSuccess is an ending the party won.
	ResultSuccess EndingResult = "success"

	// ResultFailure is an ending the party lost.
	ResultFailure EndingResult = "failure"
)

// TriggerRound fires when any fight in the run starts round N
// (rpg-project#375, the hold-out design §2 — `{ round: N }`).
//
// THE FIGHT'S OWN CLOCK, never the world's (R9): rounds exist only inside a
// bubble, so outside any fight this never holds, and it is evaluated at the
// one place a round is noticed — the RoundStarted milestone a turn ending
// crosses. A fight that formed and reached round N fires it; a run with no
// fight never does. The world clock stays postponed.
type TriggerRound struct {
	// Round is the round to reach, at least 1 — refused at construction
	// otherwise (ErrNoEnding): a predicate on round 0 is one nothing can
	// start.
	Round int
}

// isTrigger marks TriggerRound as a Trigger.
func (t TriggerRound) isTrigger() {}

// TriggerFact fires when a fact is known (rpg-project#375, design §2 —
// `{ fact: <id> }`).
//
// TWO GRAINS, ONE SPELLING (R5). On an ending or an arrival the question is
// the TRUTH grain — the fact exists in the run's journal, learned by anyone —
// and it is evaluated at the fact append. On a disposition's `until` the
// same predicate is judged on the AUDIENCE grain: the faction's MIND knows
// it, and nobody else's knowledge counts (R3 — a scout who reads the letter
// flips nothing).
type TriggerFact struct {
	// Fact is the fact id. REQUIRED non-empty (ErrNoEnding).
	Fact FactID
}

// isTrigger marks TriggerFact as a Trigger.
func (t TriggerFact) isTrigger() {}

// TriggerStance fires when a pair's stance folds to a value
// (rpg-project#375, design §2 — `{ stance: [a, b], is: neutral }`).
//
// This is what a hold-out's win IS: `scenarios.hold-out.convince: raiders`
// is sugar for an ending on `{ stance: { between: [raiders, party], is: neutral } }`.
// Evaluated in the fold after a flip — the one place a stance changes —
// and refused at construction when the pair can never reach that stance
// (ErrNoEnding): an allied pair never turns neutral, a static hostile pair
// never turns, and a stance the pair already holds from the start is one
// no change can fire.
type TriggerStance struct {
	// Between is the pair, unordered. Both must be declared or reserved
	// factions.
	Between [2]FactionID

	// Stance is the value the pair's stance must fold to.
	Stance Stance
}

// isTrigger marks TriggerStance as a Trigger.
func (t TriggerStance) isTrigger() {}

// EndingInput describes a declared encounter ending.
type EndingInput struct {
	// Key is the unique ending identifier.
	Key string

	// Trigger defines when this ending fires.
	Trigger Trigger

	// If is a condition that must also hold, read as world truth at the
	// moment Trigger fires: a [TriggerMemberDown] (the member is down now), a
	// [TriggerFact] (anybody in the run has learned it) or a [TriggerStance]
	// (the pair stands so now). Nil always holds. Legal only beside a
	// [TriggerLeft] (rpg-project#716): "king taken care of? yes? success."
	// When it does not hold the ending does not fire, and the next declared
	// ending is asked, so a `left` with an `if` and a plain `left` after it
	// are the two answers to one departure.
	//
	// OMITTED WHEN EMPTY, with Result, so a compiled world whose endings
	// name neither marshals exactly as it did before they existed.
	If Trigger `json:",omitempty"`

	// Result is what this ending means for the party. REQUIRED beside a
	// [TriggerLeft] (a run the party walked out of was won or lost), optional
	// otherwise; one of [ResultSuccess] and [ResultFailure]. Carried onto
	// [Outcome.Result] when the ending fires.
	Result EndingResult `json:",omitempty"`
}

// SetupInput contains all information needed to construct an encounter.
type SetupInput struct {
	// Senders are the senders a list may answer to besides the world
	// ([BoundBehavior.Lists]). Optional: none is the world only. Each is
	// refused unless it names itself, is not the world, is not repeated and
	// has wording for its rows ([ErrBadSender]).
	Senders []Sender

	// Key is the content's own key as the host names it (a dungeon's key),
	// written on [BeatSceneContent] so a run's record says what it is a run
	// of. Optional: empty writes none.
	Key string

	// Content is the hash of the content this run is of
	// (`dungeonspec.Compiled.ContentHash`), written on [BeatSceneContent]
	// beside the site's hash: the site hash names the geometry, this names
	// everything an author wrote. Carried in rather than computed here
	// because the content (the creatures, their lines and machines) joins
	// the run after setup. TAKEN ON TRUST: the engine cannot recompute it,
	// so a host that passes the hash of other content is not detected.
	// Optional: empty writes none.
	Content ContentHash

	// Field describes the spatial layout.
	Field FieldInput

	// Members are the initial roster.
	Members []MemberInput

	// Endings are the declared ways the encounter can close.
	Endings []EndingInput

	// Capabilities is every capability the encounter asks of its host; see
	// [Capabilities] for each member's contract. [NewEncounter] refuses a
	// missing one with that member's sentinel, and a missing CheckResolver or
	// Witness exactly when Field declares a [ConcealmentInput]. The promoted
	// Validate checks the capabilities only, not the whole input.
	Capabilities

	// Retention is how many story beats the encounter keeps. Older beats are
	// trimmed at the storage boundary — when ToData snapshots the encounter —
	// so a blob does not grow without bound, a save does not rewrite the
	// whole history, and a verb's own beats always survive the verb that
	// minted them however many it minted (#1381).
	//
	// Zero selects DefaultRetention. RetentionUnbounded disables trimming —
	// appropriate for verified-transcript scenes, which are asserting on the
	// story itself rather than on the retention policy.
	//
	// The default is deliberately small, and that is a test strategy rather
	// than a storage economy: a generous window means the full-resync path
	// almost never runs and stays unexercised until a real player's
	// connection drops. A small one makes resync the common path, so the
	// expensive branch is the well-trodden one (#937).
	//
	// Retention persists with the encounter, so a reloaded encounter keeps
	// the policy it was built with.
	Retention int

	// GameStatuses are the statuses only a game gives, a table's failed drink:
	// no row or state of the site gives them, so nothing else carries their
	// block. Each is the SAME StatusGrant a row's apply_status carries, without
	// a receiver or a time (the member and the end are the game's), and the host
	// finds it through the one walk that finds a row's. Saved with the run as
	// [EncounterData.GameStatuses], omitted when empty (rpg-project#1658).
	GameStatuses []StatusGrant

	// IDs is where the story's wire ids and the acts' v2 ids draw their
	// time and entropy ([record.IDSource], act.go). Optional: nil is the
	// record's default, the wall clock and crypto/rand. The composition
	// holds no randomness of its own (C8); a caller that pins exact bytes
	// supplies a fixed source.
	IDs record.IDSource

	// Sites resolves the compiled site the field compiles to, keyed by its
	// content hash (site.go, rpg-project#879 S5). Optional: nil is
	// [DefaultSites], the process-wide in-process provider. The same content
	// set up twice is one site.
	Sites SiteProvider
}

// ViewInput is used to query a member's current percepts.
type ViewInput struct {
	// Member is the observer's ID.
	Member MemberID
}

// StoryInput is used to query a member's story entries from a given sequence
// number onward.
type StoryInput struct {
	// Audience is the member requesting their story.
	Audience MemberID

	// AfterSeq is the INCLUSIVE lower bound: the returned entries begin AT this
	// sequence, not after it. Zero means "from the beginning of what is
	// retained" and is always answerable.
	//
	// The name predates the behaviour and is now misleading — it is passed
	// straight through as record.SliceFor's FromSeq, which is inclusive. A
	// caller who read the old wording and passed its last-seen sequence to
	// resume would receive that entry a second time, and under retention could
	// also draw an unexpected ErrTrimmed at the boundary. Documented rather
	// than renamed because the rename is a breaking change to a shipped field;
	// it belongs in the next deliberate break (Copilot, PR #939).
	//
	// To resume after entry N, pass N+1.
	AfterSeq uint64

	// WholeActs widens the slice back so every act it touches is whole: when
	// an entry at or after AfterSeq carries an [ActTag] whose act also has
	// entries for this audience before AfterSeq, the slice begins at the
	// audience's first retained entry of the earliest such act, and holds
	// every entry for this audience from there on. Without one, the slice
	// is exactly what AfterSeq alone returns.
	//
	// It is the read a fold of one verb's delta needs: an act outlives a
	// call (a walk held by a reaction window, a continuation), and a fold
	// that numbers an act's segments or continues its walk reads what came
	// before in the same act. It copies the delta and those acts, never the
	// story before them, so what it copies follows the verb, not the record.
	//
	// An act opened inside the delta cannot reach before it (an act's id is
	// minted before its first beat, from the record's own increasing id
	// space), so only an act REOPENED by the delta — one whose id sorts below
	// the record's entry at AfterSeq-1 — is looked up, and only that lookup
	// scans the whole record. A verb that continues nothing pays no scan
	// beyond the plain slice's. Ignored when AfterSeq is zero: the slice is
	// already whole.
	WholeActs bool
}

// Member represents a member's public read-side data: who they are, and
// where they stand on the dungeon map.
//
// A READ SHAPE, not the stored record. What this composition keeps about a
// member is [memberRecord]; a member's cell is the spatial room's to know,
// and this type is built by asking it. The two were one type until #1040,
// which put a position on the record that the record did not own — the dual
// state this module has paid for before.
type Member struct {
	ID   MemberID
	Kind MemberKind

	// Name is the member's display name — "skeleton-1", not a ref or an id.
	// Carried forward from [JoinInput.Name]/[MemberInput.Name] verbatim;
	// this composition neither invents nor validates it. Empty for a member
	// whose caller never supplied one (rpg-toolkit#1137).
	Name string

	// Region is the named cell set that holds Position — DERIVED, not stored.
	// A member's cell is the canvas's to know and the authored footprints
	// decide which region that cell falls in, so keeping a region label on the
	// record would be a second truth every verb had to move in step with it
	// (rpg-toolkit#1106; the dual state [memberRecord] already warns about, one
	// field over).
	//
	// A member standing in a doorway is in the region whose cell is under their
	// feet, and the member facing them one cell away is in the other — see
	// [Encounter.RegionAt] for why this composition has no unnamed doorway cell
	// to report instead (rpg-toolkit#1108).
	Region RegionID

	// Position is where the member stands, in DUNGEON-ABSOLUTE axial space —
	// the same frame the Atlas draws and every verb takes, so it can be
	// compared with any other coordinate this composition reports without
	// the caller redoing any arithmetic.
	//
	// There is no room-local counterpart, and no bridge to one: the field IS
	// this frame (rpg-toolkit#1106). Region above names the authored region
	// whose cells hold this one.
	Position spatial.Position

	// Facing is the way the member faces now: a bearing in degrees, 0 is map
	// north, clockwise, in [0, 360) (facing.go). The roster's truth, for a
	// host and a rule; what an OBSERVER saw is its sighting's
	// [SightTestimony.Facing], never this.
	Facing float64

	// Temper carries forward [MemberInput.Temper] verbatim — see that
	// field's own doc. It is read by nobody outside this composition; it is
	// on the roster row so a host can show an author what a placement
	// carries, and so a client can say which goblin came out the coward.
	// A member holds no table of its own (rpg-toolkit#3120): its policy is
	// its behaviors.
	//
	// A MEMBER'S OPTIONS ARE NOT ON THE ROSTER ROW. Which lines a creature
	// offers depends on who is asking (R9), so the one read is
	// [Encounter.OptionsFor], asked per speaker — a second, unfiltered copy
	// here would be the read a caller reaches for by mistake.
	Temper Temper

	// BlocksMovement is whether this member's body blocks now: its current
	// state when it has [MemberInput.BlockingStates] (rpg-project#836), else
	// [MemberInput.BlocksMovement]/[JoinInput.BlocksMovement] as declared.
	// The same read the fold and the canvas make, so the row cannot disagree
	// with them.
	BlocksMovement bool

	// Faction is the faction this member belongs to, RESOLVED: the one the
	// caller named, or the kind's default when they named none
	// ([MemberInput.Faction]). Empty only for a world NPC, which is in no
	// faction. The roster row a host shows.
	Faction FactionID
}

// memberRecord is what the composition stores about a member: identity,
// kind, and the static member facts — never anything spatial.
//
// Deliberately NOT their cell — the canvas holds that, and duplicating it here
// would create a second truth that the verbs would have to keep in step. Not
// their room either, as of rpg-toolkit#1106: with one canvas, which authored
// chamber a member stands in is a question the field answers from their cell,
// and the copy this record used to carry had to be mutated by hand on every
// crossing.
//
// Not speed, sight, actions or targeting either, as of rpg-project#538: those
// are the member's sheet's, asked at use through [Sheets] and [Sight]. They
// sat here from rpg-project#254 until then as copies taken at Join that no
// verb refreshed.
type memberRecord struct {
	behaviors          *behaviorRuntime
	ID                 MemberID
	Kind               MemberKind
	Name               string
	AppearanceRef      string
	DefaultActivityRef string
	MaterialChannels   []MaterialChannelAdjustment
	Options            []Option
	Temper             Temper
	BlocksMovement     bool

	// PaceCells is how far this member has walked on the WORLD clock since
	// it last paid a round for it — the remainder of
	// [Encounter.spendWorldPace]'s division, persisted (design §5).
	//
	// ON THE MEMBER, NOT ON THE CLOCK. Pace is per walker: a 30-foot mover
	// and a 40-foot one crossing the same corridor together do not owe the
	// world the same number of rounds, and a counter on the clock would have
	// to be keyed by member anyway. Persisted because a party that walks
	// three cells, saves, reloads and walks three more has walked six.
	PaceCells int

	// Facing is the way this member faces, a bearing (facing.go): seeded at
	// the door, written by every step, by a walk's end on a target and by an
	// attack, and persisted. ON THE RECORD, unlike the cell: the canvas holds
	// where an entity stands and nothing about which way it is turned.
	Facing float64

	// Sneaking is whether this player is sneaking (sneak.go, design R6):
	// set by [Encounter.SetSneaking], cleared by every verb that shows the
	// member and by a fight engaging it, and persisted. Always false for a
	// non-player: a monster never sneaks.
	Sneaking bool

	// Dwell is the waypoint this creature stands at and how many more of its
	// turns it stands there (dwell.go, rpg-project#624), or nil. Set when a
	// patrol walk ends on a waypoint with a wait, spent one per fresh turn,
	// and persisted.
	Dwell *dwell

	// BlockingStates names states of the designated behavior body instance.
	// Validated at every door and persisted with its binding. Empty defers to
	// BlocksMovement. Read through [Encounter.memberBlocks], never copied.
	BlockingStates []string

	// Posts is [MemberInput.Posts], validated against Recipe and the field
	// at every door ([Encounter.usePosts]), every post's cells resolved, and
	// persisted beside it. Read through [Encounter.memberHolds], never
	// copied.
	Posts map[string]Post

	// Outcomes is [MemberInput.Outcomes], validated against Recipe at every
	// door and persisted beside it.
	Outcomes map[string][]Consequence

	// RoleOutcomes is [MemberInput.RoleOutcomes], validated at every door and
	// persisted beside Outcomes.
	RoleOutcomes map[string]map[string][]Consequence

	// Clock names the clock this member is seated on (R5); empty is the
	// world clock. Every member is on the world clock in this slice; S7
	// seats members on an area's own clock. Persisted when not the world.
	Clock string

	// TableHash is the hash of the table this member last described in the
	// record, per scope ([tableScope]: the key, or the option and key), so a
	// [BeatTable] is written only when the table it would describe differs
	// (tablebeat.go, rpg-project#674). Persisted, so a reload describes
	// nothing the record already holds. Nil until the first description.
	TableHash map[string]string

	// Faction is the faction the caller NAMED, or empty for the kind's
	// default — stored as given, never resolved here, so a member in the
	// default faction persists byte-identically to one from before factions
	// existed. [Encounter.factionOf] resolves it on every read.
	Faction FactionID

	// Equipment is [MemberInput.Equipment], deep-copied and persisted
	// ([MemberData.Equipment]). Never read by a verb in this version.
	Equipment []ItemGrant
}

// factionOf resolves a member's faction: the one named, or the kind's default
// (design R4) — [FactionParty] for a player, [FactionMonsters] for a monster,
// and none for a world NPC, which is never a side.
func factionOf(m *memberRecord) FactionID {
	if m.Faction != "" {
		return m.Faction
	}
	switch m.Kind {
	case KindPlayer:
		return FactionParty
	case KindMonster:
		return FactionMonsters
	default:
		return ""
	}
}

// Status represents the encounter's open/closed state.
type Status struct {
	// Open indicates whether the encounter is active.
	Open bool

	// Outcome is the ending, if closed.
	Outcome *Outcome
}

// Outcome is returned when an encounter closes.
type Outcome struct {
	// Ending is the key of the ending that fired.
	Ending string

	// Result is what the ending meant for the party, as its declaration says
	// ([EndingInput.Result]): success, failure, or empty for an ending that
	// declares neither. Derived from the declared ending, never stored apart
	// from it.
	Result EndingResult

	// At is the clock reading when the ending fired.
	At uint64

	// Members are the final positions of all members.
	Members []MemberOutcome
}

// MemberOutcome is where a member stood when the encounter closed.
type MemberOutcome struct {
	// ID is the member's identifier.
	ID MemberID

	// Region is the region they finished in — DERIVED from Position at the
	// moment the encounter closed, exactly as [Member.Region] is, and for the
	// same reason (rpg-toolkit#1108).
	Region RegionID

	// Position is the DUNGEON-ABSOLUTE cell they finished on
	// (rpg-toolkit#1068) — the same frame Member.Position and every beat
	// speak, and since rpg-toolkit#1106 the only frame there is.
	//
	// This was the last room-local report on the surface, and the worst place
	// for one to survive: an outcome is read AFTER the encounter is over, when
	// a host has no roster call and no further beats left to cross-check it
	// against. A party that finished in a room anchored anywhere but the
	// origin was reported at cells belonging to whatever room happens to sit
	// there.
	Position spatial.Position
}

// FormedBubble reports a fight that trigger detection started.
type FormedBubble struct {
	// Order is the initiative order the bubble formed with, first to act
	// first.
	Order []MemberID

	// Surprised names who entered unaware, sorted. A subset of Order.
	Surprised []MemberID

	// Seq is the story sequence of the formation beat.
	Seq uint64
}

// StepInput names who steps and which cell they step to.
type StepInput struct {
	// EndWalk requires a standable destination for a voluntary walk endpoint.
	EndWalk bool

	// Reach is the cells the host measures Speak with ([SpeakInput.Range]).
	// Nothing in this composition reads it any more: a step measured an
	// address with it (rpg-project#923), and no address is left.
	Reach int

	// Member is the ID of the member stepping.
	Member MemberID

	// To is the destination cell, DUNGEON-ABSOLUTE — the same frame the Atlas
	// draws, a Member's Position reports, and every movement beat speaks.
	//
	// A cell, not a room and a cell. Whether this one is inside the stepper's
	// current room or through a doorway is decided here rather than by the
	// caller, which is the whole point of the verb (rpg-toolkit#1059).
	To spatial.Position
}

// CrossedDoor is one door a step went through, and the state it was in.
type CrossedDoor struct {
	// ID is the door's identifier.
	ID DoorID

	// State is the state it was in when the step passed through it.
	State DoorStateKind
}

// StepStop is a step stopped by a body ([StepOutput.Stopped]).
type StepStop struct {
	// Barrier is the body in the way: the member on the cell, or, for a held
	// crossing, the nearest holder the mover sees, else the nearest holder.
	// It is the one member the [BeatBarred] beat landed on.
	Barrier MemberID

	// Cell is the cell the step was aimed at, where it was stopped.
	Cell spatial.Position

	// Reason is the public sentence the mover is told: "<name> stands in the
	// way" or "<name> bars the way" for a body the mover sees, "someone ..."
	// for one it does not.
	Reason string
}

// StepOutput reports what the step actually did.
type StepOutput struct {
	// Stepped is the movement, in dungeon-absolute cells at both ends —
	// read straight off the canvas, with no anchor involved at either end.
	Stepped struct {
		Member MemberID
		From   spatial.Position
		To     spatial.Position
	}

	// Doors are the doors this step went through, IN TRAVEL ORDER, or empty
	// when it went through none (rpg-toolkit#1123).
	//
	// A LIST, because a step is not necessarily one cell. [Encounter.Step]
	// deliberately does not check adjacency — that is a rule about walking and
	// it lives with the walk — so a move can legitimately cross several
	// crossings, and a singular field would have picked one of them by
	// accident. The seam that walks a path visits each cell in turn, so in
	// practice this is empty or one long. (Found by Copilot on PR #1125.)
	//
	// EACH CARRIES ITS STATE rather than leaving it implied. Every door here is
	// one the step got through, so today the state reads "open" and could read
	// nothing else — but "the step succeeded, therefore the door was open" is
	// an inference that stops being true the moment a third state arrives
	// (ajar, broken, one-way), and a contract a caller has to re-derive from an
	// implication is one nobody can rely on. #1123 asks for the door's identity
	// AND state; this is both.
	//
	// A step names the DOORS it went through and nothing else. The
	// connection list that used to name an opening beside them was the room
	// chain's vocabulary; on this canvas a doorway is two adjacent floor
	// cells with a door on the edge between them (rpg-project#256).
	Doors []CrossedDoor

	// IntelDeltas maps member IDs to their updated percepts after the step
	// (IntelDelta values from the refreshSight cycle).
	IntelDeltas map[MemberID]*IntelDelta

	// Seq is the sequence number of the recorded movement beat.
	Seq uint64

	// ID is the record id ([record.Entry.ID], a 26-char ULID) of the beat
	// Seq names: the id a stream consumer resumes after (rpg-project#879
	// S1), so a host that answers a walk part way can hand the client the
	// exact point the rest of the story continues from.
	ID string

	// Outcome is the encounter outcome if an ending fired underfoot; nil
	// otherwise.
	Outcome *Outcome

	// Formed is set when this step started a fight. Nil otherwise.
	Formed *FormedBubble

	// Stopped is set when a body stopped the step (rpg-project#842, D5): a
	// member's cell, or a crossing its post holds. The step is answered with
	// output, not an error: nothing moved (Stepped's From and To are both the
	// cell the mover stands on), no pace was spent, Seq (and ID) is the [BeatBarred]
	// beat, and IntelDeltas, Formed and Outcome are what the barrier's answer
	// to the bump produced. Nil for a step that moved. Walls, doors, fields
	// and masked refusals still return a [StepObstructedError].
	Stopped *StepStop

	// Hailed is every creature that hailed the mover in this step from its
	// OWN machine (ownhail.go, rpg-project#1139): a creature whose
	// `approached` step requires a `within` and whose step
	// FIRED (a pick ran or its state changed) for a mover whose step crossed
	// in to that distance in its sight. Nearest first, then by id. Nothing
	// stands afterwards; the creature's answer is in
	// IntelDeltas and Formed with the step's own. Empty when nobody hailed.
	Hailed []MemberID

	// Answered is true when a creature acted from a row of its own on a
	// sighting this step made (rpg-project#989, #1357): a `seen` step that
	// picks. His line, his fact and the fight that follows are in
	// IntelDeltas and Formed. The host drops the walk's remaining legs on
	// it, as it does for Hailed.
	Answered bool
}

// JoinInput names who is arriving and the cell on the map they arrive at.
//
// A CELL, NOT A ROOM AND A CELL (rpg-toolkit#1101). This input used to be a
// [MemberInput] — Setup's own type — so a seam holding an absolute cell had to
// resolve it to a room and a local coordinate before it could hand somebody
// through the door, which was the last room translation left in the session's
// reasoning after rpg-toolkit#1059 made the walk absolute.
//
// The two are separate types now rather than one shared one, because they are
// two different things: Setup AUTHORS a roster in authored cells, and Join
// takes somebody who is already on the map. A second entry VERB was the other
// way to close that gap, and was refused for the reason rpg-toolkit#1059 spent
// two PRs on: two ways in is two places for a rule to land, and eventually one
// of them misses.
type JoinInput struct {
	// PrivateDiscoveries is applied before first sight; run knowledge stays in
	// this encounter rather than coming from the character profile.
	PrivateDiscoveries bool
	// Member is the joining member's unique identifier.
	Member MemberID

	// Kind is the member's category (player or monster).
	Kind MemberKind

	// Name is the member's display name — "skeleton-1", not a ref or an id
	// (rpg-toolkit#1137). Optional, for the same reason [MemberInput.Name]
	// is: the caller who loaded the sheet already knows it (a character's
	// CharacterState.Name, a spawned monster's MonsterState.Name), and this
	// composition only carries it forward for a cold read to project later.
	Name string

	// AppearanceRef carries the same optional visual content as MemberInput.
	AppearanceRef string

	// DefaultActivityRef carries MemberInput's optional presentation default.
	DefaultActivityRef string

	// MaterialChannels carries MemberInput's optional captured visual intent.
	MaterialChannels []MaterialChannelAdjustment

	// Cell is where they arrive, DUNGEON-ABSOLUTE — the same frame the Atlas
	// draws, [Encounter.Step] takes, and a [Member]'s Position reports.
	//
	// A cell no region owns is refused with ErrBadPlacement: void is
	// not floor, and arriving in it is not a placement this composition can
	// make sense of.
	Cell spatial.Position

	// Facing is the way the joiner faces when it arrives — [MemberInput.Facing]
	// under the name Join takes it by: a bearing, nil for [UnstatedFacing]. A
	// party seated at an authored start hands the start's facing here.
	Facing *float64

	// Speed, sight, actions and targeting are not carried in: they are the
	// joiner's sheet's, asked at use (rpg-project#538, [Sheets]).

	// Options, Table and Temper are this joiner's own facts,
	// [MemberInput.Options], [MemberInput.Table] and [MemberInput.Temper]
	// under the names Join takes them by — a monster that arrives mid-run is
	// as talkable-to as one that started there, its lines and table are
	// validated at this door the same way, and a faction mix is dealt here
	// exactly as it is at Setup.
	Options []Option
	Table   Table
	Temper  Temper

	// Behaviors carries canonical materialized policy for this joiner.
	Behaviors *BehaviorInput

	// Machine is [MemberInput.Machine] for a joiner: its authored recipe,
	// validated at this door the same way, or nil for the default.
	Machine *machine.Recipe

	// BlocksMovement — see [MemberInput.BlocksMovement]'s own doc. A joiner
	// arriving mid-scene carries it exactly as an authored one does.
	BlocksMovement bool

	// BlockingStates — see [MemberInput.BlockingStates]'s own doc, validated
	// against [JoinInput.Machine] at this door the same way.
	BlockingStates []string

	// Posts — see [MemberInput.Posts]'s own doc, validated at this door the
	// same way; an empty [Post.Cells] means [JoinInput.Cell].
	Posts map[string]Post

	// Outcomes — see [MemberInput.Outcomes]'s own doc, validated at this door
	// the same way.
	Outcomes map[string][]Consequence

	// RoleOutcomes — see [MemberInput.RoleOutcomes]'s own doc, validated at
	// this door the same way.
	RoleOutcomes map[string]map[string][]Consequence

	// Holds is the intel records this member carries, by record id
	// (rpg-project#372, design §3) — [MemberInput.Holds] for a member who
	// arrives mid-scene instead of being authored into the roster.
	// Optional; omitted means they carry nothing.
	//
	// # Why this field has to exist
	//
	// THE AUTHORED ROSTER IS NOT HOW MONSTERS GET INTO A RUN. The host
	// builds the world empty of members and spawns each one through the
	// seam, which lands here — so a record placed on a monster reached
	// [MemberInput.Holds], which construction reads, and never reached the
	// captain who was spawned. The dungeon would say the captain holds the
	// vault map and the captain would not.
	//
	// # It is the same seed, not a second one
	//
	// Written through the SAME path [MemberInput.Holds] uses — one holdings
	// fact per record on the member — so there is one way intel enters a run
	// and one place it is read (design P5). A record this field does not
	// declare is refused (ErrNoIntel).
	//
	// NEVER PROJECTED, ANYWHERE (design P3): no atlas, no percept, no beat
	// and no output says who carries intel, and the join beat is
	// byte-identical whether a joiner holds every record in the dungeon or
	// none.
	Holds []IntelID

	// HoldsProps is [MemberInput.HoldsProps], for a joiner: the holdable props it
	// holds from the moment it joins (rpg-project#1494). Each must be on the floor
	// now, not held by anyone.
	HoldsProps []PropID

	// Equipment is the custom items this member has equipped —
	// [MemberInput.Equipment] for a member who arrives mid-scene, which is how
	// every placed creature enters a run: each as its author wrote it,
	// carried unread ([ItemGrant], rpg-project#850). Optional; omitted means
	// none. Refused at this door exactly as construction refuses it (a grant
	// with no id, a block that is not a JSON object, one id twice:
	// ErrBadMember), deep-copied onto the member's record, kept while a
	// reserved join waits, saved, and given to a player who loots the body.
	Equipment []ItemGrant `json:"Equipment,omitempty"`

	// Faction is the faction the joiner belongs to — [MemberInput.Faction]
	// for a member who arrives mid-scene, which is how every monster
	// actually enters a run (see Holds above). Optional: empty means the
	// kind's default. Refused before any mutation when it names no faction
	// this field declares (ErrNoFaction).
	Faction FactionID

	// Arrives is the predicate that brings this member into the run —
	// [MemberInput.Arrives] for a member who is spawned mid-scene, which is
	// how every monster actually enters a run (see Holds above). Optional:
	// nil means the joiner is placed at Cell now, as every joiner always was.
	//
	// A JOINER WITH A PREDICATE GOES INTO RESERVE (rpg-project#375, design
	// §3 Spawn: "Content for a reserved monster resolves at launch; the
	// encounter holds the member in reserve"). Cell is where it will arrive,
	// validated standable now; nothing is placed, no clock is joined, no
	// beat is written — a `joined` beat would tell everyone a thing the
	// yardstick says nobody can know — and [JoinOutput.Reserved] says so.
	// Monsters only, refused otherwise (ErrBadMember), as at construction.
	Arrives Trigger
}

// JoinOutput reports the results of a successful join.
type JoinOutput struct {
	// Member is the joined member's read-side data.
	//
	// For a joiner that went into RESERVE (Reserved below) this carries the
	// member's facts and, as Position and Region, the cell it will arrive at
	// — the authored placement, not a place anybody stands. Nothing else
	// about the run says this member exists until it arrives.
	Member Member

	// Reserved is true when the joiner carried an Arrives predicate and went
	// into reserve rather than onto the map (rpg-project#375, design §3.7):
	// Formed and IntelDeltas are nil, Seq is 0 — no beat was written — and
	// the member is absent from every roster, atlas and story until its
	// predicate holds. A host reads this to withhold the member from what it
	// shows, exactly as the encounter does.
	Reserved bool

	// Formed is set when arriving in sight of the other side started a fight.
	// A joiner walks into a scene like anybody else.
	Formed *FormedBubble

	// IntelDeltas maps member IDs to their updated percepts after the join
	// (IntelDelta values from the refreshSight cycle).
	IntelDeltas map[MemberID]*IntelDelta

	// Seq is the sequence number of the recorded join beat.
	Seq uint64

	// Outcome is the encounter outcome if an ending fired during join; nil otherwise.
	Outcome *Outcome
}

// ExitInput contains the member ID of the member exiting.
type ExitInput struct {
	// Member is the ID of the member exiting.
	Member MemberID

	// Ended is every condition the departure took off the board, as the
	// rulebook's leave returned it — the leaver's own, and those a caster's
	// hold lost when the leaver did — in the activation-result shape. Carried
	// on the exit beat (`ended`, omitted when empty) to the exit beat's own
	// audience. Each must be a [ResultConditionRemoved] naming a current
	// member, refused with ErrInvalidData before anything is written.
	Ended []ActivationResult
}

// ExitOutput reports the results of a successful exit.
type ExitOutput struct {
	// Outcome is the exiting member's final placement and holdings.
	Outcome MemberOutcome

	// Carry contains the exiting member's holdings at the time of exit (copy-out).
	Carry []perception.Holding

	// IntelDeltas maps member IDs to their updated percepts after any driven
	// monster turns and remaining-member refresh caused by the exit.
	IntelDeltas map[MemberID]*IntelDelta

	// Seq is the sequence number of the recorded exit beat.
	Seq uint64

	// Closed is the encounter outcome if the encounter auto-closed due to
	// the last member exiting; nil otherwise.
	Closed *Outcome

	// Paused is true when a driven monster's walk stopped mid-step to ask a
	// player whether they react (rpg-project#316 rung 3). The fight is
	// waiting: Next has NOT advanced past the paused member, no further turn
	// will be driven, and the way forward is [Encounter.Resume] once the
	// answer is in. The story's [BeatWindowOpened] beat says who was asked.
	Paused bool
}

// EndInput contains the ending key to fire.
type EndInput struct {
	// Ending is the key of the ending to fire (must be External).
	Ending string

	// Ended is, per member, every condition the ending took off them, as the
	// rulebook returned it, in the activation-result shape. Carried on the
	// ended beat (`ended`, keyed by member, omitted when empty). Every key
	// must be a current member, every removal under a key must name that
	// same member, and each entry must be a [ResultConditionRemoved] —
	// refused with ErrInvalidData before anything is written.
	Ended map[MemberID][]ActivationResult
}

// EndOutput reports the results of a successful ending.
type EndOutput struct {
	// Outcome is the final state of the encounter when closed.
	Outcome Outcome
}
