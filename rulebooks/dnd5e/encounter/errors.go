// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import "errors"

var (
	ErrStrikePaused = errors.New("encounter: strike paused")

	// ErrAnnouncePaused is what an [Announcer] returns, wrapped or bare, when
	// a hearing of the boundaries it was handed stopped to ask somebody (a
	// turn-end save a status offers its die on): the host holds that
	// hearing's window, and the rest of the crossings it was handed, until
	// the answer. It is NOT a malfunction: the encounter keeps a
	// [PauseBoundary] and the verb that crossed the boundary succeeds with
	// nothing after the crossing done — no member is driven, no world
	// creature is woken, every later crossing waits — until
	// [Encounter.Resume].
	ErrAnnouncePaused = errors.New("encounter: a boundary's hearing paused")
	// ErrNilInput is returned when a nil *XxxInput is passed to an operation.
	// Indicates a caller defect.
	ErrNilInput = errors.New("encounter: nil input")

	// ErrNoMember is returned when no member was given: an EMPTY member id, or
	// an EMPTY member list where the verb needs at least one. A non-empty id
	// naming nobody here is [ErrNotMember], at every door; a member id the
	// roster already holds is [ErrDuplicateMember]; a member that cannot be
	// seated as authored is [ErrBadMember]. One meaning per refusal, so a
	// caller can switch on it.
	ErrNoMember = errors.New("encounter: no member given")

	// ErrDuplicateMember is returned when a member id is already present: a
	// Setup or Board naming one id twice, a Join naming a member who is in the
	// encounter, or a stored blob listing one twice.
	ErrDuplicateMember = errors.New("encounter: member already present")

	// ErrBadMember is returned when a member cannot be seated as authored: a
	// check or appearance that is defective, an arrival predicate that cannot
	// be kept, a world NPC asked to hold a seat in a fight, or a stored member
	// missing from the roster's history. The id is non-empty and not a
	// duplicate; the member's facts are what is wrong.
	ErrBadMember = errors.New("encounter: member cannot be seated")

	// ErrBadFacing is returned for a facing that is not one: a stated bearing
	// outside [0, 360) or not finite, or a compass word that is not one of the
	// eight (rpg-project#582, sneaking design R13). A member stated with one
	// is refused with ErrBadMember beside it; a stored one with
	// ErrInvalidData beside it.
	ErrBadFacing = errors.New("encounter: not a facing")

	// ErrNotMember is returned when an entity is not a member of this encounter.
	ErrNotMember = errors.New("encounter: not a member")

	// ErrNotATarget is returned when a verb points an ATTACK at a member
	// that cannot be one (rpg-project#493, R4): a world NPC, which is what a
	// `dnd5e:npcs:*` ref becomes when it is placed.
	//
	// FAIL CLOSED AT THE VERB, before anything is appended. A merchant is
	// placed with no ref, no capabilities and no policy of its own
	// ([KindWorld]); it has no table to fight with, no faction to be on and
	// no side for a stance to be about, so an attack on one resolves into a
	// creature the whole composition is built to leave out. A camp that can
	// be provoked is authored as a MONSTER with a neutral disposition, and
	// the refusal says so.
	ErrNotATarget = errors.New("encounter: not a target")

	// ErrNoRegion is returned when [Encounter.MembersIn] is asked about a
	// region the field does not have. An EMPTY region is an ordinary answer —
	// "nobody has reached the tomb yet" is a fact worth reporting — so a
	// mistyped region name must not be able to say it (rpg-toolkit#1108).
	ErrNoRegion = errors.New("encounter: no such region")

	// ErrNoEnding is returned when Setup or Load is called with zero
	// endings, a declared ending's key is empty or one of the reserved
	// "abandoned"/"party_defeated" keys, a declared ending's key duplicates
	// an earlier one in
	// the same input (#929 hardening round E — an unvalidated duplicate
	// lets declaration order silently shadow a later ending, e.g. a
	// reached_position twin permanently hiding an external ending), End
	// is called with an undeclared key or one whose Trigger is not
	// TriggerExternal, or a TriggerReachedPosition ending names an
	// unknown room or an unreachable position (#929 T3 Opus round F5,
	// checked identically at Setup and Load — see
	// validateEndingTriggers), or — Load-only, since these are wire-
	// format/persisted-state concerns with no Setup analogue —
	// EndingData names an unrecognized Kind string, a reached_position
	// EndingData is missing its Room or Position, or a persisted Outcome
	// names an ending key that was never declared (these three used to
	// carry only ErrInvalidData, #929 hardening round F). An encounter
	// that cannot end — whether it declares zero endings or one that can
	// never fire — is a liveness hole.
	ErrNoEnding = errors.New("encounter: no such ending")

	// ErrClosed is returned when a mutating verb (action, event, exit, etc.)
	// is called on a closed encounter. A closed encounter has an Outcome.
	//
	// ONE KIND IS EXEMPT: [Encounter.RecordTrain] accepts
	// [OutcomeExperienceGained] on a closed encounter, because the fall that
	// pays the party can be the fall that ends the run. The reasoning, and
	// why it does not open the door any wider, is at that refusal site.
	ErrClosed = errors.New("encounter: encounter closed")

	// ErrNoField is returned when the field as a whole cannot be built
	// (rpg-project#256): no regions at all; a region with an empty or
	// duplicate ID, a non-integral or out-of-range cell (maxAnchorCoord), or
	// a lighting intensity outside [0,1]; more cells than maxFieldCells across
	// the field; a prop with no ref, with either blocking answer left unsaid
	// (rpg-toolkit#1128 — [PropInput]), on a non-integral cell, or sharing a
	// cell with another prop; a wall listed twice; a placed footprint
	// contributor (issue #1753) with no or duplicated id — against placed or
	// cell prop ids alike — or a placement that is missing, non-finite,
	// non-positive or beyond any representable field coordinate; or — Load-
	// only — a blob carrying the retired `rooms` / `connections` keys
	// (FieldData.Rooms), or a region whose lighting block omits its
	// intensity. The region defects with a sentinel of their own
	// (ErrRegionEmpty, ErrRegionOverlap, ErrRegionArchetypeMissing,
	// ErrRegionLightingMissing) and the edge defects (ErrEdgeNotAdjacent,
	// ErrEdgeOffFloor) carry that sentinel instead.
	//
	// Checked identically at Setup and Load: LoadEncounter converts the blob
	// back into a [FieldInput] and routes it through the SAME compileField
	// Setup uses, so the two seams cannot drift on these checks by
	// construction, not just by convention. The shared validator's own
	// messages carry no verb prefix — NewEncounter and LoadEncounter each
	// wrap their own ("newencounter:" / "load encounter:") at the call site.
	//
	// And when the field does not say what its VOID is (rpg-toolkit#1116) or
	// which way its hexes point (rpg-toolkit#1127) — at Setup, a nil
	// [CanvasInput.Void] or [CanvasInput.Orientation]; at Load, a blob whose
	// canvas says nothing or carries a word this build does not know. Field
	// construction DATA, which is what this sentinel is for; the capability
	// sentinels (ErrNoSight, ErrNoParticipation) are for injected behaviour, not
	// world facts. Both messages name the declaration and the two are worded
	// apart, because "never declared" and "declared something I do not know"
	// send whoever reads them to different places — see [Void] and
	// voidFromData.
	ErrNoField = errors.New("encounter: no field")

	// ErrBadPlacement is returned when a placement or position is bad in
	// a way runtime spatial state can catch (not declaration-time
	// validation — that's ErrNoField and the region/edge sentinels): a room or entity
	// lookup miss, a position out of bounds or (hex) non-integral, a
	// a prop placed on a cell no region owns, or an actual
	// underlying spatial-package call (PlaceEntity, MoveEntity,
	// RegisterBoundary, RemoveEntity) failing. Only the LAST class wraps an
	// underlying spatial error — most call sites (moveMember's own
	// integrality check, Pump's snapshot lookups, Join's and Exit's own
	// lookups) reject before ever reaching spatial, with nothing beneath
	// ErrBadPlacement to wrap.
	//
	// It is also what a WALL answers with. Since rpg-toolkit#1106 the thing
	// that stops a step between two chambers is a movement-blocking boundary
	// on the canvas, refused by spatial's own MoveEntity — where it used to be
	// the absence of a doorway in a connection list, refused with a sentinel
	// of its own (ErrNoCrossing, deleted with the concept). "There is no way
	// through" and "that is not a cell you can stand on" stopped being
	// different kinds of answer when walls became geometry.
	//
	// VOID IS NOT FLOOR carries the same error: the canvas spans the field's
	// bounding box, so a cell can be on the map and still belong to no
	// authored chamber, and stepping or joining onto one is refused here.
	//
	// Also covers LoadEncounter's member and outcome-member checks, which
	// mirror NewEncounter's identical member checks and used to carry only
	// ErrInvalidData (#929 hardening round F) — plus a MISSING cell on either,
	// which has no Setup analogue for the same structural reason
	// RoomData.Origin's absence does not: a cell is a plain value in memory
	// and a pointer on the wire, so only Load can tell a blob that omitted it
	// (the room-local dialects from before #1068 and #1106) from one that
	// declared (0,0).
	ErrBadPlacement = errors.New("encounter: bad placement")

	// ErrBadReach is returned for a negative reach or range at every door
	// that takes one: [Encounter.MembersWithin], [Encounter.Route] (a
	// negative budget), [Encounter.Hold], [Encounter.Loot],
	// [Encounter.Interact] and [Encounter.BelievedAim]. It also refuses a
	// direction that has none: [Encounter.MembersCovered] aimed at its own
	// anchor, and a Route line whose anchor stands on the mover.
	//
	// REFUSED RATHER THAN ANSWERED EMPTY, though answering empty would be
	// arithmetically honest: no distance is less than a negative number, so a
	// backwards footprint catches nobody either way. But "nobody was standing
	// there" and "you asked a question that cannot have an answer" are
	// different facts, and a caller that converted feet to cells and came out
	// below zero has content that is wrong. Returning the same empty roster a
	// real miss returns would hide that, and a spell would quietly do nothing
	// for the rest of its life.
	//
	// Zero is NOT refused: a zero reach is the origin cell alone, which is a
	// footprint somebody could mean.
	ErrBadReach = errors.New("encounter: negative reach")

	// ErrRegionEmpty is returned when a region declares no cells
	// (rpg-project#256). A region IS its cells — the floor is nothing but
	// their union — so one with none is not a small room, it is a name with
	// nothing under it, and an author who wrote it meant to paint something.
	ErrRegionEmpty = errors.New("encounter: region has no cells")

	// ErrRegionOverlap is returned when a cell is claimed twice: by two
	// regions, twice by one (W2 — regions never overlap), by both a region
	// and [FieldInput.Scenery], or twice by the scenery. Ownership has to be
	// unique for [Encounter.RegionAt] to be an answer rather than a guess,
	// and a cell painted twice is the one defect the builder's repaint can
	// produce without noticing.
	//
	// Scenery is the same defect at one remove (rpg-project#360): "nobody
	// owns this cell" is an ANSWER, so a cell that is both a region's and
	// nobody's is a cell with two of them.
	ErrRegionOverlap = errors.New("encounter: regions overlap")

	// ErrRegionArchetypeMissing is returned when a region carries no
	// archetype. An archetype is a presentation ref the assets resolve —
	// "crypt", "cavern" — carried unread by this composition and NEVER a
	// mechanic (rpg-project#256 ruling: v1's archetype chose the party's
	// start, which is the #1033 trap). It is still REQUIRED: a region with no
	// archetype is a region the assets cannot dress, and there is no default.
	ErrRegionArchetypeMissing = errors.New("encounter: region has no archetype")

	// ErrRegionLightingMissing is returned when a region carries no lighting
	// block. Lighting is a per-region world fact carried through the
	// composition unread (how an intensity becomes obscurement is a rule and
	// lives in the rulebook), and it is REQUIRED for rpg-toolkit#1033's
	// reason: a nil meaning "full light" or "no light" would be this module
	// deciding a fact about a world it is not allowed to know.
	ErrRegionLightingMissing = errors.New("encounter: region has no lighting")

	// ErrEdgeNotAdjacent is returned when an authored edge — a wall in
	// [FieldInput.Walls] or a door's [DoorEdge] — joins two cells that are
	// not neighbours under the field's orientation. An edge is a crossing
	// between adjacent cells and nothing else; "which cells are adjacent" is
	// spatial's answer under the declared layout, never a pair of offsets to
	// hardcode, and the same [col,row] pair is adjacent under one
	// orientation and not the other.
	ErrEdgeNotAdjacent = errors.New("encounter: edge joins cells that are not adjacent")

	// ErrEdgeOffFloor is returned when a wall's endpoint is a cell that is not
	// floor — neither a region's nor [FieldInput.Scenery]'s. The envelope is
	// implied, never written: a crossing from floor into void is a crossing
	// nobody can make, and [Void] already says whether sight crosses it, so a
	// wall drawn along the field's rim has nothing to stand on and is refused
	// rather than silently dropped.
	//
	// SCENERY IS SOMETHING TO STAND ON (rpg-project#360). A wall may run
	// along a strip nobody walks; what it may not do is stand in the void.
	ErrEdgeOffFloor = errors.New("encounter: edge endpoint is not floor")

	// ErrDoorEdgeOffFloor is returned when a door's endpoint is a cell that is
	// not floor — ErrEdgeOffFloor's rule for a door (#880: a door hanging in
	// the void is a wall drawn across nothing), scenery included as floor.
	// Wrapped together with ErrBadDoor, so a caller may match either.
	ErrDoorEdgeOffFloor = errors.New("encounter: door edge endpoint is not floor")

	// ErrInBubble is returned when a verb requires its member NOT be in a
	// running bubble and they are: Form names a member already in a fight
	// (rejected, never silently merged — merging is a Merge-verb decision
	// that arrives with multiple bubbles), or Form is called while this
	// encounter's one allowed bubble is already running (#963 policy: one
	// bubble per encounter, so fights stay linear and the party stays
	// together).
	//
	// NOT Step's own refusal for a mid-fight member any more
	// (rpg-toolkit#1169): the active member of a bubble moves through
	// Step exactly as a free-roaming member does. This package does not
	// price or spend movement — there is no CapacityMovement use
	// anywhere in encounter. session.Move is the caller responsible for
	// paying before it calls Step; that pricing is a follow-up PR, not
	// this one. What a bubble member still cannot do is free-roam OUT of
	// the fight — Transfer still refuses ClockTurn for a member already
	// in one — and what a NON-active bubble member cannot do is move at
	// all, which is ErrNotActive's refusal, not this one.
	//
	// AND A REST (rpg-project#542): [Encounter.RecordRest] refuses a member
	// in a fight with this, before anything is written. A fight prices its
	// own time by the round; an hour inside one is not a thing it can mean.
	ErrInBubble = errors.New("encounter: already in a bubble")

	// ErrSeen indicates a sneak declared in a watcher's sight: a watcher
	// holds the mover live or has the mover's cell in its zone (sneaking R10
	// as amended by the-world-runs R11, rpg-project#768). It arrives as a
	// [SeenError] naming the watchers; nothing changed, nothing was rolled
	// or written.
	ErrSeen = errors.New("encounter: seen")

	// ErrNoBubble is returned when a verb requires a running bubble and
	// finds none: Transfer names ClockTurn while no fight is running, or
	// Transfer-to-world, EndTurn, or Dissolve names a member who is on the
	// world clock — there is no bubble to leave, act in, or dissolve.
	ErrNoBubble = errors.New("encounter: no bubble")

	// ErrNotActive is returned when a verb requires its member to be the
	// CURRENT active member of their bubble and they are not: EndTurn
	// naming someone whose turn it is not, or (rpg-toolkit#1169) Step
	// asked to move a bubble member who is not the one the clock is
	// waiting on.
	//
	// TWO VERBS SHARE THIS REFUSAL, which is why it is named at all. Before
	// Step could ever produce it, EndTurn's identical rejection reached a
	// caller unnamed — play/clock's own ErrNotActive, surfacing through
	// this package's exported signatures with no translation (a real S2
	// gap, closed here rather than left for a second caller to rediscover).
	// The leaf sentinel does not cross this boundary any more than any
	// other leaf's does: this is the one a host matches on.
	ErrNotActive = errors.New("encounter: not the active member")

	// ErrBadClock is returned when TransferInput.To names neither
	// ClockWorld nor ClockTurn. Direction is load-bearing on a transfer —
	// inferring it from the member's current clock would make the verb a
	// toggle, and a toggle applied to stale state silently moves somebody
	// the WRONG way instead of failing.
	ErrBadClock = errors.New("encounter: unknown clock kind")

	// ErrInvalidData is returned when LoadEncounter rejects the input data.
	ErrInvalidData = errors.New("encounter: invalid encounter data")

	// ErrTrimmed is returned by Story when the requested resume point has
	// already been trimmed out of the retention window — the caller asked to
	// continue from a sequence the log no longer holds.
	//
	// This is a REJECTION, never a short answer. A caller resuming from a
	// known sequence is asserting "I already have everything below this";
	// silently returning only what survives would look identical to a
	// complete answer and would leave a permanent hole in that caller's
	// view of the story. Rejecting tells it to resync from scratch.
	//
	// AfterSeq == 0 never produces this error: zero means "I have nothing,
	// send what you have," which is always answerable. The distinction is
	// between a first load and a reconnect (#937).
	ErrTrimmed = errors.New("encounter: story range trimmed")

	// ErrBadSince reports a [ToCheckpointInput.Since] past the story's
	// NextSeq: a store cannot hold beats the encounter never wrote.
	ErrBadSince = errors.New("encounter: checkpoint since past the story")

	// ErrMissingPiece reports a [JoinPieces] input without one of the
	// pieces every rest has: the head, the roster, knowledge or the
	// journal. The error names which. A store that lost a piece must
	// refuse the checkpoint rather than load a world missing a shape.
	ErrMissingPiece = errors.New("encounter: checkpoint piece missing")

	// ErrBadPiece reports a [JoinPieces] piece that does not decode, a key
	// that names no piece, a member piece holding another member, or an
	// observer piece holding nothing. The error names the piece.
	ErrBadPiece = errors.New("encounter: bad checkpoint piece")

	// ErrRestCarriesRecord reports a rest handed to [SplitPieces], or a head
	// handed to [JoinPieces], whose log carries entries or audiences. The
	// record lives in the store's segments ([ToCheckpointOutput.Appended]);
	// a piece carrying it would rewrite the record on every save.
	ErrRestCarriesRecord = errors.New("encounter: checkpoint rest carries the record")

	// ErrVerbInFlight reports a [Encounter.Rebind] asked while a verb is
	// still running on the encounter: an act is open, or a driven turn or a
	// world round is in progress. Capabilities are swapped only between
	// verbs, where nothing holds the old ones.
	ErrVerbInFlight = errors.New("encounter: a verb is in flight")

	// ErrNoInitiative indicates Setup was given no InitiativeRoller. Trigger
	// detection runs from first light, so every encounter needs one — refused
	// at construction rather than at the moment a fight would have started.
	ErrNoInitiative = errors.New("encounter: no initiative roller")

	// ErrNoParticipation indicates Setup or Load was given no Participation
	// capability. The consult runs from first light, so every encounter needs
	// one — refused at construction rather than at the moment a body would
	// have started a fight.
	ErrNoParticipation = errors.New("encounter: no participation capability")

	// ErrNoSight indicates this module was not told, usably, how far somebody
	// can see. Three ways to earn it: Setup or Load was given no Sight
	// capability; the capability answered without covering a member it was
	// asked about; or it answered with a negative distance. All three are the
	// same defect seen from different sides — a sight range this module would
	// have to invent, which rpg-toolkit#1033 forbids it to do.
	ErrNoSight = errors.New("encounter: no sight capability")

	// ErrNoEquipment indicates this module was not told, usably, what somebody is
	// holding. Two ways to earn it: Setup or Load was given no Equipment
	// capability; or the capability answered without covering a member it was
	// asked about. Both are the same defect seen from different sides — a pair of
	// hands this module would have to invent, which rpg-toolkit#1033 forbids it
	// to do.
	//
	// A nil answer for a member does NOT earn this. That is the capability saying
	// the member has no hands to observe, which is a fact and not a gap — see
	// [Equipment] for why "nothing to observe" and "observed empty" are two
	// different claims that must not collapse.
	ErrNoEquipment = errors.New("encounter: no equipment capability")

	// ErrNoHeldStatuses indicates this module was not told, usably, what
	// statuses somebody holds: the capability answered without covering a
	// member it was asked about. (An Equipment value without [HeldStatuses] no
	// longer compiles at Setup or Load — rpg-toolkit#1958.) A nil
	// answer for a member does NOT earn this — that is "nothing to observe",
	// see [StatusSet].
	ErrNoHeldStatuses = errors.New("encounter: no held statuses capability")

	// ErrNoSheets indicates this module was not told, usably, how a member
	// moves and what it can attack with. Two ways to earn it: Setup or Load was
	// given no [Sheets] capability; or the capability answered without covering
	// a member it was asked about. Both are the same defect seen from different
	// sides — a speed and a reach this module would have to invent, which
	// rpg-toolkit#1033 forbids it to do.
	ErrNoSheets = errors.New("encounter: no sheets capability")

	// ErrNoCheckResolver indicates Setup or Load was given a field carrying
	// concealed structure and no CheckResolver capability. A concealed door
	// exists to be searched for, and this module refuses to roll the find
	// itself exactly as it refuses to know who is standing or how far anyone
	// sees (rpg-toolkit#1033). Refused at the door; never guarded at the use
	// site, and never defaulted. A field with NO concealment needs no
	// resolver, and supplying one there is harmless and unread.
	ErrNoCheckResolver = errors.New("encounter: no check resolver capability")

	// ErrNoWitness indicates Setup or Load was given a field carrying
	// concealed structure and no Witness capability. Perceiving a concealed
	// door standing open is what reveals it, and who perceives is the host's
	// light-and-sight truth — a rule this module may not invent
	// (rpg-toolkit#1033). Same door, same law as ErrNoCheckResolver.
	ErrNoWitness = errors.New("encounter: no witness capability")

	// ErrNoTurnDriver indicates Setup or Load was given no Driver
	// capability. A member with no player can land on a fight's clock — a
	// turn ending, or a fight forming with an unplayed member first in
	// initiative — and this module refuses to guess what they do, exactly as
	// it refuses to guess who is standing or how far anyone sees
	// (rpg-toolkit#1033, rpg-toolkit#1162). Never defaulted: see ADR-0043 for
	// why this differs from Decider, which IS optional.
	ErrNoTurnDriver = errors.New("encounter: no turn driver capability")

	// ErrNoPlayerInBubble indicates a bubble was asked to drive its unplayed
	// members forward and found no KindPlayer member in it at all.
	//
	// Defensive rather than reachable through any documented path: a bubble
	// forms on contact that includes a player (rpg-toolkit#964). Since
	// rpg-project#569 (D0) classify pairs opposed members of any kind, so two
	// hostile monster factions can make contact with each other — and with no
	// player in that contact it is NO FORMATION, not this error: the pair
	// stays on the world clock until a player makes contact with either side,
	// and then the fight forms with the pair in it. A fight nobody plays has
	// no driver, so a player-free fight should still not exist. Refused loudly
	// here rather than looping driveMonsterTurns forever or silently ending
	// every member's turn with nobody left to hand the clock to, in case that
	// invariant is ever broken elsewhere.
	ErrNoPlayerInBubble = errors.New("encounter: bubble has no player to end on")

	// ErrBadTurnOutcome indicates a Driver returned a TurnIntent this
	// version of the module does not recognise — a value outside the sealed
	// Pass/Attack/Move/Routed vocabulary.
	//
	// Unreachable from any driver outside this package today: TurnIntent is
	// sealed on an unexported method, so nothing outside encounter can
	// construct a value satisfying it other than these four. It exists for
	// the same reason ErrBadRepository exists beside ErrNotFound — a defect
	// this module can detect should say so by name rather than proceed on a
	// value it does not understand, the day a fifth TurnIntent case is added
	// here and some call site is not updated to handle it.
	ErrBadTurnOutcome = errors.New("encounter: turn driver returned an unrecognised intent")

	// ErrNoStriker indicates Setup or Load was given no Striker capability.
	// A member with no player can be handed an Attack intent the moment a
	// fight forms — a turn ending, or a fight forming with an unplayed
	// member first in initiative — and this module refuses to guess how a
	// strike resolves, exactly as it refuses to guess who is standing, how
	// far anyone sees, or what an unplayed member does at all
	// (rpg-toolkit#1033, rpg-toolkit#1162, rpg-project#254). Never
	// defaulted: a Striker that silently did nothing would let a monster's
	// turn end without the swing its driver decided on ever landing.
	ErrNoStriker = errors.New("encounter: no striker capability")

	// ErrRefusingStriker is what [RefusingStriker.Strike] always returns:
	// a driven turn reached a Striker built for a construction-only world
	// (rpg-api's placement probes, a template's own acceptance test) — a
	// host bug, since nothing should ever call EndTurn/form against such a
	// world, not a legal outcome any caller is meant to recover from.
	ErrRefusingStriker = errors.New("encounter: RefusingStriker: a driven turn reached a construction-only world")

	// ErrNoMover indicates Setup or Load was given no Mover capability. A
	// member with no player can be handed a Move intent the moment a fight
	// forms, and a step is not the inert thing it looks like: something may
	// be waiting to react to it (rpg-project#316). This module refuses to
	// guess what a step provokes for exactly the reason it refuses to guess
	// how a strike resolves. Never defaulted: a Mover that silently did
	// nothing would put every walk back to being unobservable, which is the
	// state this capability exists to end — and it would do it invisibly,
	// because a walk with nothing watching it looks identical to a walk
	// nothing wanted to react to.
	ErrNoMover = errors.New("encounter: no mover capability")

	// ErrRefusingMover is what [RefusingMover.Move] always returns: a driven
	// turn walked in a world built only to be inspected — the exact twin of
	// [ErrRefusingStriker], and a host bug for the identical reason.
	ErrRefusingMover = errors.New("encounter: RefusingMover: a driven turn reached a construction-only world")

	// ErrNoAnnouncer is what both constructors return when no Announcer was
	// supplied. Every clock advance crosses boundaries — a turn ending, a
	// fight forming — and this module refuses to guess what one MEANS to a
	// status, exactly as it refuses to guess how a strike resolves or
	// what an unplayed member does. Never defaulted: an Announcer that
	// silently did nothing would let every turn-scoped status live
	// forever, which is precisely the bug this capability closed
	// (rpg-project#294).
	ErrNoAnnouncer = errors.New("encounter: no announcer capability")

	// ErrRefusingAnnouncer is what [RefusingAnnouncer.Announce] always
	// returns: a clock advanced on a world built only to be inspected. A
	// host bug — nothing should reach EndTurn or form against such a
	// world — not a legal outcome any caller is meant to recover from.
	ErrRefusingAnnouncer = errors.New("encounter: RefusingAnnouncer: a clock advanced on a construction-only world")

	// ErrRefusingInitiative is what the InitiativeRoller [RefusingCapabilities]
	// installs always returns: a fight tried to form in a world being
	// compiled, not played. A host bug — the compiled world's zero sight forms
	// no fight, and a session supplies its own roller at load.
	ErrRefusingInitiative = errors.New("encounter: compile-only InitiativeRoller: a fight formed in a world being compiled, not played")

	// ErrRefusingParticipation is what the Participation [RefusingCapabilities]
	// installs returns when asked about any member: a compiled world has
	// nobody in it, and claiming a member conscious and in contact would be an
	// answer nobody observed. A host that places members supplies its own
	// Standing.
	ErrRefusingParticipation = errors.New("encounter: compile-only Participation: asked about members of a world being compiled, not played")

	// ErrRefusingSheets is what the [Sheets] that [RefusingCapabilities]
	// installs returns when asked about any member: a world compiled or
	// previewed has no sheets behind its members, and a speed or a reach would
	// be an answer nobody read off a sheet. A host that paces, budgets or
	// drives a member supplies its own Sheets.
	ErrRefusingSheets = errors.New("encounter: compile-only Sheets: asked about members of a world being compiled, not played")

	// ErrRefusingDriver is what [RefusingDriver.Act] always returns: a turn
	// was driven on a world [RefusingCapabilities] compiled or previewed. A host
	// bug, the twin of [ErrRefusingStriker], not an outcome to recover
	// from.
	ErrRefusingDriver = errors.New("encounter: RefusingDriver: a turn was driven on a world loaded only to be inspected")

	// ErrRefusingCheckResolver is what the CheckResolver [RefusingCapabilities]
	// installs always returns: an authored check was rolled against a world
	// still being compiled, not played. A host bug — a check is rolled only
	// by a played world — not an outcome to recover from.
	ErrRefusingCheckResolver = errors.New("encounter: compile-only CheckResolver: a check was rolled against a world being compiled, not played")

	// ErrRefusingWitness is what [RefusingWitness.Perceivers] always returns:
	// somebody asked who perceives a door of a world whose host has no honest
	// answer. A host bug, not an outcome to recover from.
	ErrRefusingWitness = errors.New("encounter: RefusingWitness: asked who perceives a door in a world nobody plays")

	// ErrNoDissolveMilestone is a leaf that reported dissolving a bubble and
	// then did not say so in its milestones. An INVARIANT of play/clock, not a
	// caller mistake and not recoverable: combatEndBoundaries reads the round a
	// fight ended on out of that milestone, and there is no honest value to
	// substitute for it.
	//
	// Loud rather than empty on purpose. Returning no boundaries would end
	// fights that expire nothing, which is indistinguishable from the state
	// combat end was already in before rpg-project#295 and is exactly how it
	// stayed there.
	ErrNoDissolveMilestone = errors.New("encounter: bubble dissolved without a dissolved milestone")

	// ErrBadIntent indicates a Driver returned a syntactically valid
	// TurnIntent this composition cannot execute: an Attack naming a target
	// that is not currently Seen, not Standing, or out of the named
	// action's reach; an Attack naming an action Ref that is not among the
	// member's own [MonsterView.Actions]; or a Move whose path this member
	// cannot afford against its remaining movement budget.
	//
	// NOT A DRIVER MALFUNCTION (compare the plain Go error [Driver.Act]
	// itself can return, which aborts the caller's whole verb). A bad
	// intent is a bad DECISION, not a broken driver: it simply ends this
	// member's turn exactly as [Pass] would, and the caller's own verb
	// (EndTurn, form) still succeeds — see [Encounter.driveMonsterTurns]'s
	// own doc for why this asymmetry is deliberate (rpg-project#254).
	ErrBadIntent = errors.New("encounter: turn driver returned an intent this composition cannot execute")

	// ErrReadOnly indicates an attempt to write to the map through the
	// read-only view [Encounter.Canvas] hands out.
	ErrReadOnly = errors.New("encounter: the canvas is read-only")

	// ErrNoDoor is returned when a verb names a door the field does not have,
	// or names none at all (rpg-toolkit#1123).
	//
	// Separate from ErrBadDoor the way ErrNoRegion is separate from
	// ErrNoField: this is a caller asking about something that is not there,
	// where ErrBadDoor is a field that could not be built.
	ErrNoDoor = errors.New("encounter: no such door")

	// ErrNoConcealment is a concealment this field does not declare, named
	// by something that needs one — an intel record's `reveals`
	// (rpg-project#490, R7).
	//
	// Separate from ErrBadConcealment the way ErrNoDoor is separate from
	// ErrBadDoor: this is a declaration pointing at something that is not
	// there, where ErrBadConcealment is a concealment that could not be
	// built.
	ErrNoConcealment = errors.New("encounter: no such concealment")

	// ErrBadConcealment is a concealment that cannot be part of a field
	// (rpg-project#490): an empty or duplicated id, no checks at all, an
	// authored `notice` with nothing to beat, an approach at a DC of zero, a
	// cell that is not floor this field has, a concealment that hides
	// nothing — and the three overlaps, each naming BOTH declarations,
	// because a cell, a door or a prop belongs to at most one secret (R4)
	// and an author looking at one of them needs to be told which other one
	// it collides with.
	//
	// A door it names that the field does not declare is ErrNoDoor, for
	// ErrNoConcealment's reason one noun over: the concealment is fine and
	// the thing it points at is missing.
	ErrBadConcealment = errors.New("encounter: bad concealment")

	// ErrNoExit is a way out that is not one: an authored exit with no id,
	// two exits sharing one, an exit standing where nobody's feet can go,
	// or a verb naming an exit this field does not declare
	// (rpg-project#368). An exit nobody can stand on is a run nobody can
	// leave, which is ErrNoEnding's liveness hole reached from the outside.
	ErrNoExit = errors.New("encounter: no such exit")

	// ErrNoIntel is an intel record this field does not declare, or one it
	// declares badly: no id, an id twice, or a record that says nothing it
	// reveals (rpg-project#372). Also the refusal for a member seeded
	// holding a record that does not exist — knowledge the author thinks
	// they placed and did not.
	ErrNoIntel = errors.New("encounter: no such intel record")

	// ErrNoFaction is a faction this field does not declare, or one it
	// declares badly (rpg-project#375): no id, an id twice, the reserved
	// `party` declared, a disposition naming a faction that is not there or
	// a pair of one, two dispositions for one pair, an until on a stance
	// that is not hostile, an until that can never hold, or a member — at
	// construction or on arrival — naming a faction that does not exist, or
	// joining under a faction's mind id into some other faction.
	ErrNoFaction = errors.New("encounter: no such faction")

	// ErrNoProp is a prop this field does not have, named by a verb that
	// needs one — [Encounter.Hold]'s target, or an ending's item.
	//
	// A PROBE ANSWERS NOTHING (the law slice 1 set for doors): inside space
	// the asker cannot see, "no such prop" and "not holdable" are the SAME
	// refusal, so a guessed id cannot map the room somebody has not found.
	// A visible pillar refuses by name, because there is no secret in it.
	ErrNoProp = errors.New("encounter: no such prop")

	// ErrNotHoldable is a prop nobody declared holdable, reached by
	// [Encounter.Hold]. A thing nobody said could be picked up stays
	// scenery — the same "no default" law [PropInput]'s two blocking flags
	// follow, applied to a fact with only one honest zero value.
	ErrNotHoldable = errors.New("encounter: prop is not holdable")

	// ErrNotAnItem is a placed prop that is no item, reached by
	// [Encounter.Loot]: a thing the member can see and that nobody wrote as
	// something to be taken. An ORDINARY refusal, as [ErrNotHoldable] is for
	// [Encounter.Hold] and for its reason: it is asked only of a prop the
	// looter can see, so there is no secret in the answer.
	ErrNotAnItem = errors.New("encounter: prop is not an item")

	// ErrAlreadyHeld is a prop that has already left the floor. Somebody is
	// carrying it, or carried it out; either way it is not there to pick up.
	ErrAlreadyHeld = errors.New("encounter: prop is already held")

	// ErrNotDown is a member who is still standing, reached by
	// [Encounter.Loot]. An ORDINARY refusal, deliberately: the body is
	// visible and whether it is down is not a secret, so this says what it
	// means rather than hiding behind a probe-proof answer the way the
	// prop refusals above do.
	ErrNotDown = errors.New("encounter: member is not down")

	// ErrMemberDown is a creature that is down, reached by [Encounter.Speak]
	// when a line is said to it (rpg-project#718). A fallen leader carries
	// its faction's lines like every member, and it answers none of them. An
	// ORDINARY refusal, [ErrNotDown]'s twin: the body is visible and whether
	// it is down is no secret.
	ErrMemberDown = errors.New("encounter: member is down")

	// ErrBadDoor is returned when a door cannot be part of a field
	// (rpg-toolkit#1123): an empty or duplicated ID, no edges at all, a
	// missing state (required, never defaulted — see [DoorState]), a lock
	// nothing has to beat, an edge whose cells are the same or not adjacent or
	// not integral, an edge endpoint that is not floor (#880: a door hanging
	// in the void is a wall drawn across nothing), the same crossing named
	// twice by one door, one crossing claimed by two doors — which could not
	// then have one state, which is the whole design — or a crossing where a
	// room already drew a wall.
	//
	// Also what a verb answers when a door is asked to do something its state
	// has already done: opening an open door, closing a shut one, or unlocking
	// one that is not locked. The honest answer to asking for something that
	// has happened is not silent success — [Encounter.Dissolve]'s ErrNoBubble
	// makes the same call.
	ErrBadDoor = errors.New("encounter: bad door")

	// ErrLocked is returned when [Encounter.OpenDoor] is asked to open a
	// locked door. The message names the door and the DC that has to be
	// beaten; [Encounter.Unlock] is the way through.
	//
	// A refusal rather than the old stack's silent success. Over there
	// OpenDoor deliberately does NOT gate on Locked, leaving the gate to the
	// orchestrator (encounter/data.go's DoorData doc) — which is the
	// looks-like-it-worked shape this composition has spent several slices
	// deleting.
	ErrLocked = errors.New("encounter: door is locked")

	// ErrDoorShut is returned when a step's travel crosses a door that is
	// merely closed — shut but not locked (a locked one refuses with
	// [ErrLocked], naming its DC). Distinct from [ErrBadPlacement] so a
	// fiction beat and a client bug stop sharing one sentinel
	// (rpg-toolkit#1135): the cell is real and the way is shut, and a
	// caller told "bad placement" for a shut door goes looking for
	// arithmetic that is fine.
	ErrDoorShut = errors.New("encounter: door is shut")

	// ErrBodyInTheWay is a step stopped by a body that blocks: a creature in
	// a blocking state, one declared [MemberInput.BlocksMovement], a hostile,
	// or a post holding the crossing (rpg-project#836, #852). Distinct from
	// [ErrBadPlacement] for [ErrDoorShut]'s reason: the cell is real and
	// somebody stands in it. A driven walk stops at one silently. A player's
	// [Encounter.Step] does not return it: since rpg-project#842 a body stop
	// is a bump, answered with [StepOutput.Stopped].
	ErrBodyInTheWay = errors.New("encounter: a body is in the way")

	// ErrDoorHeld is a door a post holds against an actor (rpg-project#835
	// R7): a holder not allied with it, in a holding state, up and on a post
	// cell. Its [*DoorHeldError]'s public reason names the holder the actor
	// sees, else "someone"; [Encounter.DoorHeldFor] reads it. OpenDoor,
	// CloseDoor and Unlock do not return it: since rpg-project#842 the
	// attempt is a bump, answered with the output's Refused.
	ErrDoorHeld = errors.New("encounter: the door is held")

	// ErrOutOfRange is returned when Interact's target stands farther than
	// the configured range (default: adjacent, one cell) from the actor.
	ErrOutOfRange = errors.New("encounter: target out of range")

	// ErrUnwitnessed is returned when [Encounter.Speak]'s target did
	// not witness the actor: the target is not in [Encounter.witnessesOf]
	// of the actor's cell, so nothing it could be told happened in front of
	// it. THE OTHER DIRECTION FROM ErrNotVisible, deliberately its own
	// sentinel — a threat has to be seen BY the one being threatened, and
	// sight range is per member, so "I can see you" and "you can see me"
	// are two different answers and a caller narrating the refusal needs
	// the right one.
	ErrUnwitnessed = errors.New("encounter: target did not witness the actor")

	// ErrNoOption is returned when [Encounter.Speak] names an option the
	// target does not carry, or one whose `requires` does not hold for the
	// speaker (rpg-project#569, R1/R2/R9). ONE SENTINEL FOR BOTH, on the
	// probe law's reason: a line the speaker was never offered and a line
	// that does not exist are the same thing from where they stand, and
	// telling them apart would confirm to a stale client a line the author
	// hid behind a fact it has not learned. It is also what a creature with
	// no options at all answers — a creature nobody wrote a line for cannot
	// be spoken to.
	ErrNoOption = errors.New("encounter: no such option for this speaker")

	// ErrStaleOption is returned when a line said to a creature is sent back
	// with a revision that is not the revision of what that creature has noted
	// about the speaker now (rpg-project#1365; a reply with no revision is
	// judged as things are now). The reply is refused with nothing spent or
	// rolled, and NEVER re-read against what the creature has noted now: the
	// same line can carry different stakes from different notes. The caller
	// refreshes the offer.
	ErrStaleOption = errors.New("encounter: the conversation moved on since the line was offered")

	// ErrLineWeighed is returned when a checked line is said, or asked through
	// any door a line is said through, while another member's roll on the
	// same line is waiting and the line was said to the creature (or prop)
	// asked, or to one who caught its words (rollscene.go). The sentence names
	// who said it. The line is offered again when that window closes.
	ErrLineWeighed = errors.New("encounter: that line is being weighed")

	// ErrLockWorked is returned when [Encounter.Unlock], or a roll window
	// opened for a door, is asked of a lock another member is already working:
	// a roll on its Unlock waits. The sentence names who is at it. The lock is
	// offered again when that window closes.
	ErrLockWorked = errors.New("encounter: that lock is being worked")

	// ErrNoRollWindow is returned when a verb is asked to land a verdict in a
	// roll window's scene ([SpeakInput.RollWindow], [InteractInput.RollWindow],
	// [UnlockInput.RollWindow]) and no open record of that window stands, or
	// the record is of another line than the one the verb was handed, or
	// when a roll window to be read or closed is not open.
	ErrNoRollWindow = errors.New("encounter: no such open roll window for this line")

	// ErrNoRoller is returned when a verb that has to roll was handed no
	// die. Supplied, never defaulted — resolution.CheckInput.Roller's
	// standing reason, applied to the world's own answer roll: a silent
	// default puts untestable randomness into a result that looks fine, and
	// R1 (rpg-project#457) says this roll is shown to the table.
	ErrNoRoller = errors.New("encounter: no roller supplied")

	// ErrBadAnswer is returned when a member's authored answer table is
	// one this composition could not roll: an outcome key it does not know,
	// or an entry weighing less than 1 (answer.go, rpg-project#458).
	//
	// REFUSED AT THE DOOR THE MEMBER CAME IN THROUGH — Setup, Join or a
	// persisted blob — rather than when a player finally speaks to it. A
	// table that can never fire is a misconfiguration, and discovering it
	// mid-verb turns an authoring mistake into an internal error on
	// somebody's turn.
	ErrBadAnswer = errors.New("encounter: answer table cannot be rolled")

	// ErrAttackOffTurn is returned when a [Driver] answers a round of the
	// WORLD clock with an [Attack] (rpg-project#465, design §2).
	//
	// AN ERROR, NOT A SKIPPED INTENT, which is what separates it from
	// [ErrBadIntent]. An enemy in reach on the world clock is a fight sight
	// that has already formed, so there is no world in which this is a
	// decision a creature could legitimately make — and passing quietly
	// would leave an author's `attack:` entry looking like it fired and did
	// nothing.
	ErrAttackOffTurn = errors.New("encounter: attack off the turn clock")

	// ErrBadTemper is returned when a faction's authored temperament mix
	// cannot be dealt: a share below 1, which can never come up, or a word
	// in the mix that nothing says the meaning of (table.go,
	// rpg-project#465).
	//
	// THE PROFILES ARE THE CALLER'S TO SUPPLY. The three words are rulebook
	// content and this module cannot import the rulebook (C1), so a mix
	// naming a word with no profile beside it is refused at the door the
	// member came in through rather than dealt and silently applied as a
	// soldier.
	ErrBadTemper = errors.New("encounter: temperament mix cannot be dealt")

	// ErrNotVisible is returned when Interact's target is not in the
	// actor's current sight — a target once seen but not seen now refuses
	// identically to one never seen at all, the same "current, not held"
	// rule contactBetween and unawareOfOpposition already apply.
	ErrNotVisible = errors.New("encounter: target not visible")

	// ErrStepPaused is what a [Mover] returns from Move to say a PLAYER is
	// being asked about this step and it must not be taken yet. See
	// [StepPausedError] for the detail type that carries who was asked, and
	// [Encounter.Resume] for how the paused turn continues.
	//
	// NOT A MALFUNCTION. Every other error out of Move aborts the caller's
	// whole verb (see [Mover.Move]); this one is news — the composition
	// stores the rest of the turn, appends a [BeatWindowOpened] beat, and
	// returns having changed nothing it cannot resume from.
	ErrStepPaused = errors.New("encounter: step paused: a reactor is being asked")

	// ErrTurnPaused refuses a verb that cannot run while a turn is paused
	// mid-walk: [Encounter.EndTurn] for anybody, and [Encounter.Step] for
	// the paused member. The fight's clock is mid-step and the answer to
	// "whose turn is it" is not yet settled, so advancing it would strand
	// the stored remainder.
	//
	// DELIBERATELY MINIMAL. This composition does not police its own whole
	// verb surface while paused — the host's own freeze does that, and a
	// second, partial copy of that policy here would be a second thing to
	// keep true. These two are the ones that would corrupt the remainder
	// rather than merely race it.
	ErrTurnPaused = errors.New("encounter: a turn is paused mid-walk")

	// ErrNotPaused is what [Encounter.Resume] returns when nothing is
	// paused. Resuming nothing is a caller defect, not a no-op: a host that
	// reaches it has lost track of which half of the pose/answer pair it is
	// in, and a silent success would hide that.
	ErrNotPaused = errors.New("encounter: nothing is paused")

	// ErrStalePause is what [LoadEncounter] returns for a stored [PauseData]
	// whose Version is not [PauseVersion]: another build wrote it, and this
	// one will not resume onto a shape it cannot vouch for. It is asked
	// before any other check on the pause, so a stale pause is refused as
	// stale rather than as whichever field happened to disagree. Pre-release,
	// a table paused across a deploy loses that pause (one pause envelope,
	// ruling E5).
	ErrStalePause = errors.New("encounter: stored pause was written by another build")

	// ErrSavedByOlderVersion is what [LoadEncounter] returns for a saved
	// game whose lines carry a grant this build no longer reads: a status
	// grant with no receiver, saved before a status effect always said who
	// receives it (rpg-project#990). ITS TEXT IS A PLAYER'S SENTENCE, the
	// whole of what a host should show: the game cannot be loaded, start a
	// new one. Why is a developer's, in the error it rides beside
	// ([ErrInvalidData], [ErrBadMember]) and on [StatusGrant.To]. No
	// default and no migration: pre-release, a game saved across such a
	// change is started again.
	ErrSavedByOlderVersion = errors.New("this game was saved by an older version of the game and can no longer be loaded; start a new game")

	// ErrUnsupportedPolicy is what [Encounter.Route] returns for any
	// [MovePolicy] that is neither [MoveLine] nor [MoveAway] — including the
	// zero value, which is not a default.
	//
	// A CLOSED SWITCH FAILING CLOSED. Two policies exist, because a policy
	// arrives with the thing that carries it out: the line came with
	// Thunderwave and away came with Dissonant Whispers, and nothing has yet
	// paid for "toward". This refusal is what makes that honest: the wrong
	// answer here is not an error but an EMPTY PATH, which reads as "there was
	// nowhere to go" and is indistinguishable from a creature pinned against a
	// wall (rpg-project#430, the directed-movement design §3).
	//
	// Away makes that distinction load-bearing rather than theoretical: a
	// pinned rout is a real, ordinary outcome with an empty path of its own,
	// and the sentence in [RouteOutput.StoppedBy] is the only thing separating
	// the two.
	ErrUnsupportedPolicy = errors.New("encounter: no such move policy")

	// ErrNoCause is what [Encounter.Direct] returns for a directed move that
	// names no effect, and what a driven turn returns for a [Routed] intent
	// that names none.
	//
	// The cause is what makes a push legible. Every movement beat says a
	// creature is somewhere else now; only the cause says something MOVED
	// them, and an observer who cannot tell a shove from a stride has been
	// told something false by omission. Intel is testimony, so the thing an
	// observer is entitled to be wrong about must at least have been recorded
	// correctly first.
	ErrNoCause = errors.New("encounter: a move somebody else decided names no cause")

	// ErrBadMoveKind is a walk that names a [MoveKind] its site cannot carry
	// (rpg-project#825, design R1): a directive that names no kind, or names
	// own (a directive is somebody else's decision, so it is compelled or
	// displaced, and a directive that forgot to say which is a bug, not a
	// default); a [Routed] turn that names displaced (a turn walks on its own
	// legs); or a stored word this build does not write.
	ErrBadMoveKind = errors.New("encounter: a walk names a move kind its site cannot carry")

	// ErrBadCornered is a [Routed] turn whose [Routed.Cornered] names an
	// answer this composition does not carry out ([CorneredStand],
	// [CorneredDodge], or the zero value). The same malformed-intent class as
	// an unknown [MoveKind]: it aborts the caller's verb rather than ending
	// the turn, because no view could have made it a decision.
	ErrBadCornered = errors.New("encounter: a compelled walk names a cornered answer nobody carries out")
)
