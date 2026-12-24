// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import "errors"

var (
	// ErrNilInput indicates a caller defect: Resolve was handed no input at all.
	ErrNilInput = errors.New("resolution: nil input")

	// ErrNoRoller indicates an interaction given no dice.
	//
	// It used to default to real randomness, which made a missing capability
	// look like a working one and put untestable rolls into results that
	// seemed fine. Refused at the door instead.
	ErrNoRoller = errors.New("resolution: no roller")

	// ErrNoMachine indicates an interaction with nothing to resolve. Distinct
	// from a machine that finishes immediately, which is legal.
	ErrNoMachine = errors.New("resolution: no machine")

	// ErrBadParticipant indicates a participant that is not one sheet: neither
	// a character nor a monster, both at once, or sharing an ID with another.
	ErrBadParticipant = errors.New("resolution: bad participant")

	// ErrBadStep indicates a step this package did not construct, or one it has
	// no case for. Sealed vocabularies are only sealed if the driver says so.
	ErrBadStep = errors.New("resolution: unrecognized step")

	// ErrBadFrozen indicates a suspended machine's stored state cannot be
	// trusted: a blob this build did not write, a d20 outside 1-20, or a total
	// that is not the roll plus the bonus. Refused before the world is loaded
	// and before anything is charged — repairing it would resolve an attack
	// nobody rolled.
	ErrBadFrozen = errors.New("resolution: frozen machine state is unusable")

	// ErrStalePause refuses frozen state this build did not write: a header
	// whose version is not [PauseVersion], or a blob written before the header
	// existed. Refused before anything loads or is charged. There is no
	// migration — a table mid-pause across a deploy loses that window.
	ErrStalePause = errors.New("resolution: frozen pause was written by another build")

	// ErrNotOffered indicates an offer this build cannot pose or an answer it
	// did not pose. Both are the shelf being named: one window, to the member
	// whose d20 was just rolled, and the two answers it carries.
	ErrNotOffered = errors.New("resolution: offer cannot be posed or answered")

	// ErrNoSaver indicates a saving throw naming a participant that was not
	// passed in. Silently rolling without the saver's modifier would be a
	// wrong answer wearing a right one's clothes.
	ErrNoSaver = errors.New("resolution: saver is not a participant")

	// ErrBadGate indicates a save gate that does not describe a save anyone
	// could make — no ability to roll, no DC source, a DC nobody can fail. The
	// declaration is content, so this is content being wrong rather than a
	// caller being wrong, and it says which.
	ErrBadGate = errors.New("resolution: invalid save gate")

	// ErrBadWorld indicates world data this package cannot make sense of — a
	// member placed in a room the field does not contain, or a position the
	// room refuses. The world is the caller's to hand over intact.
	ErrBadWorld = errors.New("resolution: world data is unusable")

	// ErrBadAction indicates an invalid or unsupported shared action definition.
	ErrBadAction = errors.New("resolution: invalid action definition")

	// ErrNoStatusKeeperSheet indicates a giver-kept status whose giver has
	// no character or monster sheet in the cast. GiveStatus wraps it beside
	// ErrBadAction; another kind of bad giving does not match it.
	ErrNoStatusKeeperSheet = errors.New("no sheet to keep it on")

	// ErrBadBoundary indicates a boundary set this package cannot announce:
	// empty, a crossing with no subject, or a kind this build has no topic
	// for. The last is the load-bearing one — the composition's boundary
	// kinds and this package's topic table are the same set by
	// construction, so a kind added on one side is REFUSED here rather than
	// silently published as nothing.
	ErrBadBoundary = errors.New("resolution: invalid boundary set")

	// ErrOutOfRange indicates a valid action whose target lies beyond what it
	// reaches: an attack's delivery, a cast's or a heal's range, or a known
	// creature the caster cannot aim at — no believed point within range on a
	// clear line, or a target displaced from it under [StaleTargetRefuse]. One
	// sentinel for every such refusal; which word the host shows for which
	// verb is the host's.
	ErrOutOfRange = errors.New("resolution: target is out of range")

	// ErrBadAttack indicates an attack cannot be resolved from its shared
	// definition, such as damage notation the dice parser refuses or a roller
	// that does not return a requested pair.
	ErrBadAttack = errors.New("resolution: unreadable attack")

	// ErrConflictingOffers indicates two attack offers for one swing, such as a
	// monk's Martial Arts and Shillelagh on the club in that hand. The player
	// owes a pick, so the host reads it as a precondition the player can
	// satisfy, never as an unreadable attack.
	ErrConflictingOffers = errors.New("resolution: competing attack offers for one swing")

	// ErrNoCombatant indicates a strike naming somebody who was not passed in.
	ErrNoCombatant = errors.New("resolution: combatant is not a participant")

	// ErrBadCost indicates a cost that does not describe a price anybody could
	// be charged — one that names no payer, or one whose profile is keyed to a
	// currency no ledger holds. Refused at the door before the world is loaded.
	//
	// Kept distinct from [ErrCannotPay] on purpose, and this is the whole reason
	// there are two: A MALFORMED PROFILE MUST NOT REACH A PLAYER AS "OUT OF
	// ACTIONS". One is content or wiring being wrong and wants a developer; the
	// other is an actor who spent what they had and wants a different verb. A
	// single sentinel would send the first one looking at the wrong sheet.
	ErrBadCost = errors.New("resolution: invalid cost")

	// ErrNoPayer indicates a cost naming somebody this cast cannot charge: an
	// ID that was not passed in, or a monster's cast, which is not priced at
	// the door yet. A monster named in an ordinary cost is a payer, and one that
	// cannot afford the price is [ErrCannotPay] (changed 2026-11-26,
	// rpg-project#1131).
	ErrNoPayer = errors.New("resolution: payer has no ledger in this cast")

	// ErrCannotPay indicates an actor who cannot afford what they declared: no
	// economy to spend from, not enough of a currency, or a precondition the
	// ledger does not hold. The gate's own refusal is wrapped rather than
	// replaced, so which currency ran out survives the crossing.
	ErrCannotPay = errors.New("resolution: cost cannot be paid")

	// ErrBadEquip indicates an equipment change the sheet cannot make: no slot
	// named, an item the character does not carry, or a slot the item cannot
	// occupy. The rulebook's own error is wrapped rather than replaced.
	//
	// Kept distinct from [ErrCannotPay] for [ErrBadCost]'s reason, and from
	// character.ErrArmorInFight, which is a refusal of a change that would be
	// legal outside a fight and passes through [Equip] under its own name.
	ErrBadEquip = errors.New("resolution: invalid equipment change")

	// ErrBadMovement indicates a step nobody could announce: no mover, a step
	// that goes nowhere, or a missing capability. Wiring being wrong, never a
	// rule saying no — a member who may not walk is refused by the composition
	// long before a step reaches this package.
	//
	// A MOVEMENT WITH NO WAY TO RESOLVE A REACTION IS MALFORMED, not free.
	// Accepting one would publish triggers and drop them on the floor, which is
	// the exact defect this machine exists to undo: an opportunity attack that
	// fires into nothing looks identical to one that never fired.
	ErrBadMovement = errors.New("resolution: invalid movement")

	// ErrBadActivation indicates an activation nobody could run: no member, no
	// ability ref or an unusable one, a member who is not in the cast, a
	// monster (whose abilities are driven rather than declared), or a target
	// that was never passed in. Content or wiring being wrong.
	//
	// Kept distinct from [ErrActivationRefused] for [ErrBadCost]'s reason, and
	// it is the same failure wearing a different hat: A MALFORMED ACTIVATION
	// MUST NOT REACH A PLAYER AS "YOU ARE ALREADY RAGING". One wants a
	// developer; the other wants the player to pick a different verb.
	ErrBadActivation = errors.New("resolution: invalid activation")

	// ErrActivationRefused indicates an ability that could have run and said
	// no: the slot is spent, the charges are gone, the barbarian is already
	// raging, the fighter is at full hit points.
	//
	// It exists because the sheet does not raise one. Character.ActivateAbility
	// answers every refusal as (output{Success:false}, nil) — a SUCCESSFUL call
	// carrying a false — so without this the interaction would finish, report
	// Done, and save dirty sheets for something that never happened. The
	// ability's own words are wrapped rather than replaced, so "no rage charges
	// remaining" survives the crossing the way a shortfall's currency does.
	ErrActivationRefused = errors.New("resolution: ability refused to activate")

	// ErrBadCheck indicates an ability check nobody could make: an empty
	// approach list, a route with no difficulty, or a route naming an
	// identifier the rulebook has neither skill nor ability for. The
	// declaration is content, so this is content or wiring being wrong rather
	// than a failed roll — a malformed route must not reach a player as "you
	// didn't find anything".
	ErrBadCheck = errors.New("resolution: invalid check")

	// ErrRecurrenceUnsupported indicates a gate asking for a repeat save this
	// package cannot yet run. Refusing is the point: treating "save again at
	// the end of each of your turns" as a single save would produce a
	// paralysis nobody ever shakes off, and it would look like it worked.
	ErrRecurrenceUnsupported = errors.New("resolution: save gate recurrence not supported yet")

	// ErrWardUnreadable indicates a Sanctuary ward that carries no save DC —
	// one stored before wards kept the DC they were cast with. The strike or
	// cast it would have warded is refused rather than let through, because
	// the only number left to roll against is zero: an automatic success that
	// would turn an old record into no ward at all. A ward never looks up its
	// caster, so a caster who has left the interaction is not this error.
	ErrWardUnreadable = errors.New("resolution: sanctuary ward's save DC cannot be read")

	// ErrNoGame refuses a call in which a participant holds statuses and no
	// [status.Game] was given: a saved status is only its id and what filled
	// its holes, and only the game says what it is. Until R13 a call with no
	// game takes the legacy path and its statuses are carried untouched, so
	// this refuses only a door that reads nothing but statuses; at R13 it
	// returns as a hard refusal.
	ErrNoGame = errors.New("resolution: statuses are held and no game was given")

	// ErrLegacyHeld refuses a door that reads statuses when a participant
	// still carries a condition blob: the door would silently ignore it. The
	// error names the participant and the blob's ref. Until R13 a call with a
	// condition takes the legacy path, so this refuses only a door that reads
	// nothing but statuses; at R13 it returns as a hard refusal.
	ErrLegacyHeld = errors.New("resolution: a statuses door met a condition blob")

	// ErrStatusesUnheard refuses a door still on the condition path when a
	// participant holds statuses: the door would silently ignore them. Unused
	// until R13: until then held statuses on the legacy path are a shadow,
	// carried untouched; at R13 it returns as a hard refusal.
	ErrStatusesUnheard = errors.New("resolution: a condition door met held statuses")
)

// The courier's refusals.
var (
	// ErrStatusCannotAnswer refuses a firing at which a held status's
	// answer depends on a fact the event leaves out (law 9): nothing is
	// heard and nothing changes. The error names the holder, the status, the
	// subject and the fact.
	ErrStatusCannotAnswer = errors.New("resolution: a held status cannot answer")

	// ErrAskHearDisagree means the leaf's asking and hearing of one event
	// named different dos, which it promises they never do.
	ErrAskHearDisagree = errors.New("resolution: a held status's asking and hearing disagree")

	// ErrAnswerOutOfPlace refuses an answer a pending test or blow cannot
	// take at the point it has reached, naming the status and the kind.
	ErrAnswerOutOfPlace = errors.New("resolution: a status answered out of place")

	// ErrStepLimit stops an interaction whose statuses carried more steps
	// than the courier allows, naming the holder, the status and the
	// subject of the step past the limit.
	ErrStepLimit = errors.New("resolution: too many steps followed from one interaction")

	// ErrStepNotHere refuses a step the door being run cannot carry, naming
	// the step's kind and where it was asked.
	ErrStepNotHere = errors.New("resolution: a status step cannot be carried here")

	// ErrGivingRefused is a status the game cannot give: a number its
	// resource is sized by, or a hole it fills, that the giving does not
	// supply, or a value of the wrong kind. The interaction is refused; the
	// error names the status, the recipient and what is missing.
	ErrGivingRefused = errors.New("resolution: the status cannot be given")
)
