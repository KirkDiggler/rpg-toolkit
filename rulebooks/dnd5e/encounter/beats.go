// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// The "beat" values of the story beats this composition writes for its own
// verbs. A reader maps these constants, never a string literal, so a rename
// here fails to compile at every reader instead of quietly producing a beat
// nobody recognises (rpg-project#539, "What a verb settles").
//
// Not every beat is here. A beat whose kind belongs beside its verb is
// declared there ([BeatCast], [BeatSighted], [BeatAnswered], ...), and the
// outcome beats a rulebook hands [Encounter.RecordTrain] carry their [OutcomeKind]
// ([OutcomeStruck], [OutcomeDown], ...) as the beat.
const (
	// BeatSceneOpened is the first beat of every encounter: the scene its
	// members open on.
	BeatSceneOpened = "scene-opened"

	// BeatSceneContent records what a run is a run of (rpg-project#1001),
	// right after [BeatSceneOpened]: the compiled site's hash ([SiteHash]),
	// the content's hash when the host carries one ([SetupInput.Content]),
	// the content's key when the host names one ([SetupInput.Key]), and
	// this engine's module version when the build knows it. A reader
	// compares two runs' content hashes only when their `engine` matches;
	// otherwise it says "saved under another engine", since one file
	// compiles to other content under another engine. RECORD-ONLY:
	// its audience is empty, so no member's story changes; the run's
	// record (the host's diagnostic stream) carries it.
	BeatSceneContent = "scene_content"

	// BeatJoined records a member joining the encounter.
	BeatJoined = "joined"

	// BeatJoinedAt records the cell a member entered the encounter at
	// (rpg-project#1001): at setup, after [BeatSceneContent], for every
	// member it was given; on a [Encounter.Join], right after its
	// [BeatJoined]. RECORD-ONLY: its audience is empty, so a
	// player learns no member's start cell from it, while the run's record
	// carries it for the studio's watch.
	BeatJoinedAt = "joined_at"

	// BeatExited records a member leaving the encounter.
	BeatExited = "exited"

	// BeatMoved records one executed step.
	BeatMoved = "moved"

	// BeatTick records the world clock advancing a round.
	BeatTick = "tick"

	// BeatState records a creature's machine entering a state
	// (rpg-project#766 S3): the member, the state it left, the state it
	// entered and the transition's reason. The default recipe has one state
	// and never lands one.
	BeatState = "state"

	// BeatRoleState records a creature's OTHER role entering a state
	// (rpg-project#1001): a machine beside its body's (investigate beside
	// patrol), with the role's instance id and its recipe, besides what a
	// [BeatState] says. Its own tag, so a reader that takes every
	// [BeatState] as the body's is not told a second role's state as the
	// body's; and its audience is the creature alone, so a player's stream,
	// which hears every body state, is not told the role a guard keeps.
	BeatRoleState = "role_state"

	// BeatWakeCut records a raise that reached the bound on the beats one pass
	// matches (rpg-project#766 S4, design §2): how many it matched and how
	// many it dropped. No shipped content comes near it.
	BeatWakeCut = "wake-cut"

	// BeatStatusLandingCut records, record only, a status given while a
	// creature's machine was answering a status landing (rpg-project#1656): it
	// is applied as always and lands no further moment in that verb, so its
	// holder's machine receives the change at its next step. The record names
	// the `status` and `member`.
	BeatStatusLandingCut = "status-landing-cut"

	// BeatTurnEnded records a fight's turn passing to the next member.
	BeatTurnEnded = "turn-ended"

	// BeatFightStarted records a fight forming: the members of its turn
	// order. The composition's own word is a bubble forming.
	BeatFightStarted = "bubble-formed"

	// BeatFightEnded records a fight ending: its members and its cause
	// ([DissolveKind]). Read by [Encounter.Settlement] as a [FightEnded].
	BeatFightEnded = "bubble-dissolved"

	// BeatTransferred records a member moving between clocks.
	BeatTransferred = "transferred"

	// BeatEnded records the encounter closing on an ending.
	BeatEnded = "ended"

	// BeatActivated records a member activating an ability.
	BeatActivated = "activated"

	// BeatActivationResult records one result of an activation, a cast, or
	// an area's membership: a condition applied or removed.
	BeatActivationResult = "activation-result"

	// BeatDoor records a door changing state.
	BeatDoor = "door"

	// BeatInteracted records a member interacting with a prop.
	BeatInteracted = "interacted"

	// BeatLooted records a member looting a downed member.
	BeatLooted = "looted"

	// BeatTaken records one item a member took off a body they looted
	// (rpg-project#850). It is told to the looter ALONE, after the `looted`
	// beat, which never says what moved. Its payload: `member` (the looter),
	// `item` (the item's id), `name` and `from` (the body).
	BeatTaken = "taken"

	// BeatGiven records one thing a landed row gave its speaker (rpg-project#1451):
	// an item or an amount of coins. Record-only, told to the one given it alone,
	// as [BeatTaken] is. Its payload: `member`, and `item` (the item's id) and
	// `name`, or `coins` (the amount as written).
	BeatGiven = "given"

	// BeatHandedOver records one thing a landed row took from its speaker
	// (rpg-project#1470): an item or an amount of coins they handed over.
	// Record-only, told to the one who handed it over alone, as [BeatGiven] is;
	// the opposite direction to [BeatTaken], which is a thing a member took off a
	// body. Its payload: `member`, and `item` (the item's id) and `name`, or
	// `coins` (the amount as written).
	BeatHandedOver = "handed_over"

	// BeatHeld records a member taking up a holdable prop.
	BeatHeld = "held"

	// BeatDropped records a member putting a held prop down.
	BeatDropped = "dropped"

	// BeatStance records the stance between two factions turning.
	BeatStance = "stance"

	// BeatArrived records a reserve member arriving on the field.
	BeatArrived = "arrived"

	// BeatEquipmentChanged records one item moving through one equipment
	// slot, one way ([EquipDraw] or [EquipStow]). A swap is two of these, the
	// stow then the draw, on one correlation ([Encounter.RecordEquip]).
	BeatEquipmentChanged = "equipment-changed"

	// BeatBarred records a player's attempt stopped by a body
	// (rpg-project#842, the guard holds the gate R2, R7): a step refused by
	// a member's cell or by a crossing its post holds, or a door verb a
	// post holds. Its payload names the mover, the barrier (the body in the
	// way, or the nearest holder the mover sees, else the nearest holder),
	// and for a step the cell it was refused into (his own cell, or the far
	// cell of a held crossing), for a door verb the door and the verb
	// (`open`, `close`, `unlock`) and no cell. The
	// barrier hears it at once ([Encounter.bump]); walls, doors, fields and
	// driven walks never write one.
	BeatBarred = "barred"

	// BeatRested records a member resting: the kind of rest and what it
	// restored ([Encounter.RecordRest]).
	BeatRested = "rested"

	// BeatTableStep is the beat word an [OutcomeTableStep] is recorded under,
	// the same string as the kind. Tagged `outcome`, told to every current
	// member; its payload is `actor`, `table`, `step` and `data`.
	BeatTableStep = "table_step"
)
