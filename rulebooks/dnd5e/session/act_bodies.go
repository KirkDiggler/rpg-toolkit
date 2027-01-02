// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// act_bodies.go is THE FAMILY BODIES (R16, R17, R26, Laws 6, 7, 10): what each
// act says, field by field. Every field's comment names the beat payload key
// it is read from; act_family.go is where they are read.
//
// THE OUTCOME LIVES INSIDE THE ACT (Law 6). A swing says hit, miss or warded
// in its own body; a line carries its answer; a cast carries each target's
// result. A change of standing the act caused — a fall, a broken
// concentration — is its own state entry under the same act id, because it
// happened to somebody else.

// WalkStep is one cell of a walk.
type WalkStep struct {
	// Cell is where the step landed (moved `position`).
	Cell spatial.Position
	// Doors are the doors the step went through (moved `doors`).
	Doors []string
}

// WalkAct is a walk: consecutive moved beats of one mover under one act.
type WalkAct struct {
	// Mover is who walked (moved `member`).
	Mover Party
	// Path is the walk's cells in order. A walk's later segment starts at
	// the cell its earlier segment left the mover on.
	Path []WalkStep
	// Cause is what moved them, when something did (moved `cause`).
	Cause string
	// Kind is how the body moved (rpg-project#825, design R1): own,
	// compelled or displaced. A walk segment never mixes kinds.
	Kind MoveKind `json:"kind"`
	// Forced is DEPRECATED: a mirror of Kind == [MoveDisplaced], kept for
	// readers that do not know Kind. Read Kind.
	Forced bool `json:"forced"`
}

// MoveKind is how a body moved on a walk: its own walk, its legs under
// somebody else's order, or moved without its legs. The same three words the
// encounter writes on a moved beat.
type MoveKind string

const (
	// MoveOwn is a walk the creature chose.
	MoveOwn MoveKind = "own"
	// MoveCompelled is the creature's own legs under somebody else's order
	// (Command, Dissonant Whispers): it walks, and it provokes.
	MoveCompelled MoveKind = "compelled"
	// MoveDisplaced is a body moved without its legs (Thunderwave): it never
	// provokes.
	MoveDisplaced MoveKind = "displaced"
)

// AttackOutcome is how a swing ended.
type AttackOutcome string

const (
	// AttackHit is a struck beat.
	AttackHit AttackOutcome = "hit"
	// AttackMiss is a missed beat.
	AttackMiss AttackOutcome = "miss"
	// AttackWarded is a warded beat: a ward stopped the swing before a roll.
	AttackWarded AttackOutcome = "warded"
)

// WardSave is the save a ward forced on an attacker.
type WardSave struct {
	// Source is the warding creature (warded `warded.source`).
	Source Party
	// Ability is the save's ability (warded `warded.save.ability`).
	Ability string
	// Roll is the save (warded `warded.save.roll`, `total`, `dc`,
	// `succeeded`, `calculation`).
	Roll Roll
}

// AttackAct is one swing, with its outcome (Law 6).
type AttackAct struct {
	// By is the attacker (outcome `actor`).
	By Party
	// To is the target (outcome `targets[0]`).
	To Party
	// Attack is what swung (outcome `attack`).
	Attack AttackRef
	// Outcome is hit, miss or warded, from the beat's name.
	Outcome AttackOutcome
	// Critical is a critical hit (struck `critical`).
	Critical bool
	// Damage is the damage dealt (struck `amount`).
	Damage int
	// DamageComponents are the damage's parts (struck `damage_components`).
	DamageComponents []DamageComponent
	// Roll is the attack roll (outcome `roll`, `total`, `against`,
	// `calculation`). Nil on a warded swing, which rolled nothing.
	Roll *Roll
	// Ward is the save the ward forced (warded `warded`). Nil otherwise.
	Ward *WardSave
	// Sequence is the multiattack the swing was inside (outcome `sequence`).
	Sequence *SequenceRef
	// Reaction is the reaction the swing was, for a reaction entry (outcome
	// `reaction`). Nil on an ordinary swing.
	Reaction *ReactionRef
	// PresentationID is the swing's shared-dice token (outcome
	// `presentation_id`).
	PresentationID string
}

// CastOutcome is how a cast ended for one target.
type CastOutcome string

const (
	// CastMissed is a cast_missed beat.
	CastMissed CastOutcome = "miss"
	// CastWarded is a cast_warded beat.
	CastWarded CastOutcome = "warded"
	// CastSaved is a saved beat whose save succeeded.
	CastSaved CastOutcome = "saved"
	// CastFailed is a saved beat whose save failed.
	CastFailed CastOutcome = "failed"
)

// CastResult is one target's result of a cast.
type CastResult struct {
	// Target is who the result is about (cast_missed and cast_warded
	// `target`, saved `saver`).
	Target Party
	// Outcome is the result.
	Outcome CastOutcome
	// Ability is the save's or ward's ability (`ability`).
	Ability string
	// Save is the save or ward roll (`roll`, `total`, `dc`, `succeeded`,
	// `calculation`). Nil on a miss.
	Save *Roll
	// Source is the warding creature on a warded result (cast_warded
	// `source`).
	Source Party
}

// CastAct is a cast: the cast beat and the result beats that follow it.
type CastAct struct {
	// By is the caster (cast `actor`).
	By Party
	// Spell is what was cast (cast `spell`).
	Spell SpellRef
	// Targets are the cast's targets (cast `target` or `targets`).
	Targets []Party
	// Results are each target's result, in record order.
	Results []CastResult
}

// SaveResult is a saving throw (saved), either inside an activation or as
// its own act row when no open cast or activation absorbs it.
type SaveResult struct {
	// Saver is who saved (saved `saver`).
	Saver Party
	// Ability is the save's ability (saved `ability`).
	Ability string
	// Source is what forced it (saved `source`).
	Source SpellRef
	// Roll is the save (saved `roll`, `total`, `dc`, `succeeded`,
	// `calculation`).
	Roll Roll
}

// Stabilization is a stabilized result's detail (activation-result
// `result.stabilization`).
type Stabilization struct {
	Before, After                      string
	HitPoints                          int
	Successes, Failures                int
	SuccessesNeeded, FailuresRemaining int
	Stabilized, Dead                   bool
}

// ActivationResult is one result of an activation (activation-result
// `result`).
type ActivationResult struct {
	// Kind is the result's kind (`result.kind`).
	Kind string
	// Target is who it landed on (`result.target`).
	Target Party
	// Ref and Name are the result's source identity (`result.ref`,
	// `result.name`).
	Ref, Name string
	// Giver is who gave a status result's status (`result.giver`): the
	// entity it came from, a caster, a creature or the holder itself, as the
	// rules report it; empty when the giving named nobody. Two copies of one
	// status from two casters (two Banes) are told apart by it.
	Giver string
	// Link is the record a status result's status is held under
	// (`result.link`, the status's link, "cast:<act>/application/0"):
	// an opaque key naming the giving, never an entity and never parsed.
	Link string
	// Amount, Requested, Before, After are a healing's or a damage's numbers
	// (`result.amount`, `requested`, `before`, `after`).
	Amount, Requested, Before, After int
	// Roll is a healing's or a damage's roll (`result.calculation`).
	Roll *Roll
	// DamageType is a damage's type (`result.damage_type`).
	DamageType string
	// Detail is a status's own detail (`result.detail`).
	Detail string
	// Description is a granted capacity (`result.description`).
	Description string
	// Moved and StoppedBy are a push's distance and what stopped it
	// (`result.moved`, `result.stopped_by`).
	Moved     int
	StoppedBy string
	// Stabilization is a stabilized result's detail (`result.stabilization`).
	Stabilization *Stabilization
	// Origin is what gave a status-given result's status (`result.origin`),
	// nil when the record said none; Deepened is how deep the copy its
	// recipient already held now runs (`result.deepened`), nil for a giving
	// that put a copy on.
	Origin   *ResultOrigin
	Deepened *ResultDeepened
}

// ResultOrigin is what gave a status (`result.origin`): the rules' origin
// kind and id ("ref", "dnd5e:features:frenzy"), verbatim, and Link, the
// record of the held copy whose step gave it ("" for a door's giving), so a
// giving an ending made pairs with that ending. Opaque: shown, never parsed.
type ResultOrigin struct {
	Kind, ID, Link string
}

// ResultDeepened is what a giving did to a copy its recipient already held
// (`result.deepened`): the resource counted and the count before and after.
// Before equal to After is a giving at the copy's ceiling.
type ResultDeepened struct {
	Resource      string
	Before, After int
}

// ActivateAct is an activation: the activated beat and its results. An
// ended status is not a result here — it is a state entry under the
// same act.
type ActivateAct struct {
	// By is who activated (activated `actor`).
	By Party
	// Ability is what was activated (activated `ability`).
	Ability AbilityRef
	// Target is the selected target (activated `target`), the zero Party
	// when none was selected.
	Target Party
	// Results are the activation's results in record order
	// (activation-result `result`).
	Results []ActivationResult
	// Saves are the saves the activation forced (saved).
	Saves []SaveResult
	// Check is the check the activation made (checked), nil when it made
	// none or its recipient was not told it. Who is told a check is the
	// encounter's ruling ([encounter.CheckAudience]); the fold derives none.
	Check *ActivationCheck
}

// ActivationCheck is a check an activation made, as its recipient was told it
// (checked, rpg-project#2028): the roll and the rulebook's rulings, recorded as
// given and never recomputed.
type ActivationCheck struct {
	// By is who rolled (checked `checker`).
	By Party
	// Skill is the rulebook's word for what was checked (checked `skill`).
	Skill string
	// Roll is the check (checked `roll`, `total`, `calculation`). Against
	// and Beaten are the DC and the pass when the check stood against one
	// DC (checked `dc`, `passed`); nil against watchers, whose numbers are
	// each verdict's own.
	Roll *Roll
	// Verdicts are the check against each watcher the recipient was told
	// of (checked `verdicts`), in the rulebook's order. A watcher the
	// checker cannot see is not told, so is not here.
	Verdicts []CheckVerdict
	// Passed is the rulebook's ruling on the check as a whole (checked
	// `passed`).
	Passed bool
}

// CheckVerdict is a check against one watcher (a checked `verdicts` entry).
type CheckVerdict struct {
	// Watcher is the watcher the check was against (`watcher`).
	Watcher Party
	// DC is the number the watcher set (`dc`).
	DC int
	// Beaten is the rulebook's ruling that the checker beat it (`beaten`).
	Beaten bool
}

// DeathSaveAct is one death save (death_save `death_save`).
type DeathSaveAct struct {
	// By is who rolled (death_save `actor`).
	By Party
	// Roll is the save (`death_save.roll`, `calculation`).
	Roll *Roll
	// Outcome is the save's outcome (`death_save.outcome`).
	Outcome string
	// The tallies, as the beat states them (`death_save.successes_added`,
	// `failures_added`, `successes`, `failures`, `successes_needed`,
	// `failures_remaining`).
	SuccessesAdded, FailuresAdded      int
	Successes, Failures                int
	SuccessesNeeded, FailuresRemaining int
	// Stabilized, Dead, Recovered are where it left them
	// (`death_save.stabilized`, `dead`, `recovered`).
	Stabilized, Dead, Recovered bool
	// HPRestored is hit points a natural 20 restored
	// (`death_save.hp_restored`).
	HPRestored int
	// Continuation is what the save does to the turn
	// (`death_save.continuation`).
	Continuation string
	// PresentationID is the save's shared-dice token
	// (`death_save.presentation_id`).
	PresentationID string
}

// TableStepAct is one step at a game table (table_step).
type TableStepAct struct {
	// By is the seat that acted.
	By Party
	// Table is the table's id.
	Table string
	// Step is what happened, and the whole table after it.
	Step tableplay.Step
	// Roll is the watch roll (a watched step), the cheat roll (a turned step) or
	// the saver's own working (a save_working step), as the shared Roll, built by
	// rollOf from the step's calculation. Nil on every other step: a spotted step
	// carries no roll.
	Roll *Roll
}

// LootAct names the source of a loot, not what the looter took (looted).
type LootAct struct {
	// By is the looter (looted `member`).
	By Party
	// From is the body as a member (looted `target`) or the placed thing
	// as a prop (looted `prop`).
	From Party
}

// HoldAct is a prop taken in hand (held).
type HoldAct struct {
	// By is the holder (held `holder`).
	By Party
	// Prop is what was taken (held `prop`).
	Prop Party
	// From is who handed it over (held `from`), the zero Party for a pick-up
	// (rpg-project#1448): a thing taken from the floor has no giver, and a
	// thing a creature or a member handed over does. Left out of the JSON when
	// zero, so every reader of a hold act that has never seen it meets none.
	From Party `json:"From,omitzero"`
}

// DropAct is a prop put down (dropped).
type DropAct struct {
	// By is who dropped it (dropped `member`).
	By Party
	// Prop is what was dropped (dropped `prop`).
	Prop Party
	// Cell is where it landed (dropped `position`).
	Cell spatial.Position
}

// DoorAct is a door changing (door).
type DoorAct struct {
	// By is who changed it (door `actor`), the zero Party for an
	// unattributed change.
	By Party
	// Door is the door (door `door`).
	Door string
	// State is what it is now (door `state`).
	State string
	// Roll is an unlock attempt's check (door `total`, `dc`, `beaten`,
	// `calculation`). Nil for an open or a close, and for a door a KEY opened
	// (rpg-project#1448): no die was rolled.
	Roll *Roll
	// Key is the item that opened the door's lock (door `applied.key`), empty
	// for any other change. Left out of the JSON when empty, so every reader
	// of a door act that has never seen a key meets none.
	Key string `json:"Key,omitempty"`
}

// BarredAct is a player's attempt stopped by a body (barred,
// rpg-project#842, the guard holds the gate R2 and R7): a step refused by a
// member's cell or by a crossing its post holds, or a door verb a post
// holds. His answer (his line, a state he entered) folds as its own
// pieces.
//
// NOT SCOPED AS `heard`. A `heard` beat goes to its listener alone. The
// barred beat's machine match is on the barrier alone, but its record entry
// is a subject beat with the encounter's roster-wide audience, so every
// member's stream receives this act. The session copies the record's
// audience and filters nothing.
type BarredAct struct {
	// Mover is who was stopped (barred `mover`).
	Mover Party
	// Barrier is the body in the way (barred `barrier`).
	Barrier Party
	// Cell is the cell a step was refused into (barred `cell`). Nil for a
	// door verb, which names its door instead.
	Cell *spatial.Position
	// Door is the door a door verb was refused at (barred `door`), empty
	// for a step.
	Door string
	// Verb is the door verb refused (barred `verb`: `open`, `close`,
	// `unlock`), empty for a step.
	Verb string
}

// RelocateEnd is which end of a relocation one recipient perceived
// (relocated `end`, rpg-project#925). A closed set a client branches on.
type RelocateEnd string

const (
	// RelocateBoth: the recipient perceived the leaving and the arriving. The
	// mover's own version is always both; a client tells it by Mover being
	// the viewer, never by Words.
	RelocateBoth RelocateEnd = "both"
	// RelocateLeft: the recipient saw the member leave and not where they
	// were set down.
	RelocateLeft RelocateEnd = "left"
	// RelocateArrived: the recipient saw the member arrive and not where they
	// came from.
	RelocateArrived RelocateEnd = "arrived"
)

// RelocateAct is a member set down at a place without walking (relocated,
// rpg-project#925): taken away under arrest, say. There is no path; the
// member leaves one cell and is at another. Each recipient is sent only the
// end they perceived, and a recipient who perceived neither is sent nothing.
//
// AN ABSENT END WAS NOT PERCEIVED: From is nil unless the recipient saw the
// leaving, To nil unless they saw the arriving, and neither is ever read as
// the cell (0,0).
type RelocateAct struct {
	// Mover is the member set down (relocated `member`).
	Mover Party
	// From is where they were taken from (relocated `from`), when the
	// recipient saw the leaving.
	From *spatial.Position
	// To is where they were set down (relocated `to`), when the recipient saw
	// the arriving.
	To *spatial.Position
	// Cause is the full ref of what moved them (relocated `cause`), verbatim:
	// a client words it for an observer and never branches a rule on it.
	Cause string
	// Words are the authored words the mover is told (relocated `words`):
	// set in the mover's own version, and at shared view in a version that
	// came through the mover; empty otherwise.
	Words string
	// End is which end this recipient perceived (relocated `end`).
	End RelocateEnd
}

// ShowKind is what a member's own screen is shown (shown `show`).
type ShowKind string

const (
	ShowFadeOut ShowKind = "fade_out" // the screen fades to black
	ShowWords   ShowKind = "words"    // the words are shown
	ShowFadeIn  ShowKind = "fade_in"  // the screen fades back in
)

// ShowAct is something shown on one member's own screen (shown): it fades
// out, shows words, or fades back in. It is told to that member alone and is
// never shared: it is their screen, not something perceived, so nobody sees
// or hears it and it gives nothing.
type ShowAct struct {
	Member Party    // whose screen (shown `member`)
	Show   ShowKind // what it is shown (shown `show`)
	Words  string   // the words, for ShowWords only (shown `words`)
	Cause  string   // the authored thing that shows it (shown `cause`)
}

// InteractAct is a thing done to a prop, as one viewer perceived it
// (interacted, rpg-project#959): seen, not heard. Each part is present only
// when this viewer perceived it.
//
//   - The doer: Prop, Option, Words (the authored `do`), Beaten, and Skill
//     with Roll when the thing was checked.
//   - A witness shown the prop: Prop, and Words (the authored `seen`, empty
//     when the author wrote none: a client words "<name> uses <thing>").
//   - A witness who sees the doer and is not shown the prop: Place, the cell
//     the doer stood on. A hidden thing is never named to one who does not
//     know it.
//
// At shared view a friend is shown the doer's version through them, marked
// in [Perceived.Via].
type InteractAct struct {
	// Actor is who did it (interacted `actor`).
	Actor Party
	// Prop is the thing it was done to (interacted `prop`), the zero Party
	// for a viewer not shown it.
	Prop Party
	// Option is the thing's option id (interacted `option`): the doer's.
	Option string
	// Words are what this viewer is told: the doer's `do` words, or a shown
	// witness's `seen` words (interacted `do`, `seen`).
	Words string
	// Place is where the doer stood (interacted `at`), for a viewer who saw
	// them and was not shown the thing.
	Place *spatial.Position
	// Beaten is the verdict (interacted `beaten`): the doer's, true for a
	// plain thing.
	Beaten *bool
	// Skill and Roll are the check (interacted `skill`, `dc`, `total`,
	// `calculation`), the doer's, when the thing was checked.
	Skill string
	Roll  *Roll
}

// EquipAct is an item drawn or stowed (equipment-changed).
type EquipAct struct {
	// By is whose equipment changed (equipment-changed `member`).
	By Party
	// Slot is the slot (`slot`).
	Slot string
	// Item is the item (`item`).
	Item string
	// Change is draw or stow (`change`).
	Change string
}

// StayAct is a driven word that did nothing, or a player's wait (stayed).
type StayAct struct {
	// Member is who stayed (stayed `member`).
	Member Party
	// Cause is what drove the word (stayed `cause`).
	Cause string
	// Why is the reason nothing happened (stayed `why`).
	Why string
	// Dodged says a cornered compelled walker took the Dodge where it stood
	// (stayed `dodged`, rpg-project#1949 call 21b): its action spent and the
	// dodging status held. False for every other stand.
	Dodged bool
}

// SneakAct is a sneaker's Stealth roll against one watcher (snuck).
type SneakAct struct {
	// By is the sneaker (snuck `member`).
	By Party
	// Watcher is the watcher, when the sneaker sees it (snuck `watcher`).
	Watcher Party
	// Roll is the check (snuck `total`, `dc`, `beaten`, `calculation`).
	Roll *Roll
	// Dimmed is why the watcher noticed less well, when something did
	// (snuck `dimmed`): a place's thin smoke shifting its passive score.
	// Nil when nothing dimmed it.
	Dimmed *Dimmed
}

// Dimmed is why a noticing was harder (a snuck or discovery_checked
// `dimmed`): what dimmed it, and what the rules made of it.
type Dimmed struct {
	// Source is the status that dimmed it, by its ref (`source`): a place's
	// thin smoke.
	Source string
	// Disadvantage is whether the noticer's roll was made at disadvantage
	// (`disadvantage`).
	Disadvantage bool
	// PassiveShift is what the noticer's passive score was shifted by
	// (`passive_shift`); 0 for a rolled noticing.
	PassiveShift int
}

// RestAct is a rest (rested). The concentrations and statuses the rest
// ended are state entries under the same act.
type RestAct struct {
	// By is who rested (rested `member`).
	By Party
	// Kind is short or long (rested `kind`).
	Kind string
	// The numbers, as the beat states them (rested `hit_points_restored`,
	// `hit_points`, `hit_dice_spent`, `hit_dice_returned`,
	// `hit_dice_remaining`).
	HitPointsRestored, HitPoints                    int
	HitDiceSpent, HitDiceReturned, HitDiceRemaining int
	// ResourcesRefilled are the resources refilled
	// (rested `resources_refilled`).
	ResourcesRefilled []string
	// Roll is the hit dice spent (rested `calculation`).
	Roll *Roll
}

// TableCandidate is one row a table roll could have landed on (answered
// `candidates`).
type TableCandidate struct {
	Entry, Weight, Percent, Loaded int
}

// Temper is a faction's temperament deal for one creature (tempered).
type Temper struct {
	// Faction is the die's owner (tempered `faction`).
	Faction Party
	// Temper is the dealt word (tempered `temper`).
	Temper string
	// Roll is the deal (tempered `roll`, `of`).
	Roll Roll
}

// ActivityCue is the selected spoken answer's captured presentation intent.
// It owns no timing or gameplay authority; the consumer resolves body support.
type ActivityCue struct {
	// Ref is the provider-owned activity reference captured in the record.
	Ref string
	// Cycles is the positive sustain count, excluding entry and exit.
	Cycles uint32
}

// TableAnswer is a table roll's answer: a creature's or a prop's pick, or a
// temperament deal. It never carries the answer's fact (R10).
type TableAnswer struct {
	// Who answered (answered `creature` as a member or `prop`; tempered
	// `member`).
	Who Party
	// Option is the option answered (answered `option`).
	Option string
	// Key is the table key (answered `key`).
	Key string
	// Word is the outcome word (answered `word`).
	Word string
	// Selector is the outcome's selector word (answered `selector`).
	Selector string
	// Activity is the captured cue, or nil when the answer authored none.
	Activity *ActivityCue
	// Temperament is the temperament column the pick read (answered
	// `temper`).
	Temperament string
	// Entry is the row picked (answered `entry`).
	Entry int
	// Candidates are the rows it could have been (answered `candidates`).
	Candidates []TableCandidate
	// Roll is the table die (answered `roll`, `of`). Nil on a hold with
	// nothing eligible, which rolled nothing.
	Roll *Roll
	// Dealt is a temperament deal (tempered). Nil on a pick.
	Dealt *Temper
	// Narration is a PROP's answer in words (answered `say`, rpg-project#959):
	// the author narrating what the speaker or doer found ("The sigils are
	// the Pale One's…") — a prop has no voice, so its words ride its pick,
	// to exactly whom the encounter sent the pick: the one who said the line
	// or did the thing, and the witnesses shown the prop. Empty on a
	// creature's answer, whose words ride each hearer's [SpeechAct].
	Narration string
}

// StateKind is what a state entry changed.
type StateKind string

const (
	// StateDowned is a fall (down).
	StateDowned StateKind = "downed"
	// StateStance is two factions' stance turning (stance).
	StateStance StateKind = "stance"
	// StateConcentrationEnded is a concentration broken or let go
	// (concentration_ended, and rested `concentration_ended`).
	StateConcentrationEnded StateKind = "concentration_ended"
	// StateStatusEnded is a held status ended (an activation-result of
	// kind status-ended, rested and exited `ended`, ended `ended`).
	StateStatusEnded StateKind = "status_ended"
	// StateExperience is experience paid out (experience_gained).
	StateExperience StateKind = "experience"
	// StateMachine is a creature's machine entering a state (state,
	// rpg-project#766): the reserve marching because the gate is fighting.
	StateMachine StateKind = "machine"
)

// Downed is a fall's detail.
type Downed struct {
	// Kind is the fallen member's kind (down `kind`).
	Kind string
}

// StanceTurn is a stance's detail.
type StanceTurn struct {
	// Between are the two factions (stance `between`).
	Between []Party
	// Stance is the new stance (stance `stance`).
	Stance string
	// Cause is what turned it (stance `cause`).
	Cause string
}

// StatusEnded is an ended held status's detail.
type StatusEnded struct {
	// Ref and Name are the status (`ref`, `name`).
	Ref, Name string
	// Giver is who gave the status that ended (`giver`), as
	// [ActivationResult.Giver]; empty when the giving named nobody.
	Giver string
	// Link is the record it was held under (`link`), as
	// [ActivationResult.Link]: opaque, never an entity.
	Link string
	// Reason is why it ended (`reason`).
	Reason string
	// Description is why it ended in the rulebook's words beside Reason
	// (`description`), empty when the record carries none.
	Description string
}

// ConcentrationEnded is a concentration's end.
type ConcentrationEnded struct {
	// Spell is the spell concentrated on (`spell`).
	Spell SpellRef
	// Reason is why it ended (`reason`).
	Reason string
	// Description is why it ended in the rules' words (`description`), a
	// clause that reads after "<Spell> ended: ", shown as given and never
	// branched on; empty when the break was not worded. It speaks for the
	// hold alone: each status the break took off is its own removal,
	// worded by its own ending.
	Description string
}

// StateChange is a change of standing, under the act that caused it.
type StateChange struct {
	// Party is who changed: the fallen (down `member`), the caster
	// (`caster`), the status's holder, the grant's source
	// (`experience.member`). A stance names no party.
	Party Party
	// Change is what changed.
	Change StateKind
	// Downed is set for StateDowned.
	Downed *Downed
	// Stance is set for StateStance.
	Stance *StanceTurn
	// Concentration is set for StateConcentrationEnded.
	Concentration *ConcentrationEnded
	// Status is set for StateStatusEnded.
	Status *StatusEnded
	// Experience is set for StateExperience: each character's share
	// (experience_gained `experience.grants`).
	Experience []ExperienceGrant
	// Machine is set for StateMachine: the state left, the state entered
	// and why (state `from`, `to`, `reason`).
	Machine *MachineChange
}

// MachineChange is a creature's machine entering a state (state): the state
// it left, the state it entered and the transition's reason, as the recipe
// words them (`waiting` → `marching`, "the gate is fighting").
type MachineChange struct {
	// From is the state left (state `from`).
	From string
	// To is the state entered (state `to`).
	To string
	// Reason is the transition's reason (state `reason`).
	Reason string
}

// Sense is how a perception entry was perceived.
type Sense string

const (
	// SenseSight is sight changing (sighted).
	SenseSight Sense = "sight"
	// SenseHearing is a sound (heard).
	SenseHearing Sense = "hearing"
	// SenseDiscovery is a search's check (discovery_checked).
	SenseDiscovery Sense = "discovery"
	// SenseReveal is a secret revealed (concealment_revealed).
	SenseReveal Sense = "reveal"
	// SenseCells is layout learned (cells_revealed, legacy room_revealed).
	SenseCells Sense = "cells"
)

// SightChange is what came into or out of sight (sighted).
type SightChange struct {
	// Gained, Lost, Changed are the members (sighted `gained`, `lost`,
	// `changed`).
	Gained, Lost, Changed []string
	// KnowledgeChanged is the observer's knowledge changing
	// (sighted `knowledge_changed`).
	KnowledgeChanged bool
}

// SpeechAct is one perceiver's version of one spoken thing (rpg-project#934,
// R6), folded from the encounter's `speech` beat: a player's line, a
// creature's answer, a hail, a shout, an overheard word.
//
// AN ABSENT PART WAS NOT PERCEIVED, and nothing is ever filled in by
// inference: no speaker unless seen (R1), no words unless caught (R2), the
// roll only with the words (R3), whom it was said to only if seen (R4).
type SpeechAct struct {
	// Utterance is the utterance id every perceiver's version of the same
	// spoken thing shares (speech `utterance`).
	Utterance string
	// Speaker is who spoke, when this perceiver saw them; the zero Party
	// otherwise (speech `speaker`).
	Speaker Party
	// SpokenTo is who or what it was said to, when this perceiver saw them:
	// a member, or the prop a line was said to (speech `to`, `prop`). The
	// zero Party otherwise.
	SpokenTo Party
	// Words are what was said, when this perceiver caught them; nil
	// otherwise (speech `words`).
	Words *string
	// Option is the line's option id, when the words were caught and they
	// were a character's line (speech `option`).
	Option string
	// Place is where the voice was (speech `place`): always, the speaker's
	// cell whether or not they were seen.
	Place spatial.Position
	// Hops is how many rooms away it was said, when this perceiver did not
	// see the speaker: 0 is their own room. Nil when they saw the speaker
	// (speech `hops`).
	Hops *int
	// Loudness is how loudly it was said: whisper, speak, shout or scream
	// (speech `loudness`).
	Loudness string
	// Skill is the line's skill, and Roll its check, when the words were
	// caught and the line was checked (speech `check`, R3). The roll is the
	// Speaker's when there is one, and "someone's" when there is not.
	Skill string
	Roll  *Roll
	// Fact is the fact the line taught THIS perceiver, when it taught one;
	// only ever with the words (speech `fact`).
	Fact string
}

// Perceived is how an act reached its recipient (rpg-project#934, R6): which
// senses delivered it, and whose. Its own part so other families can carry
// it later, one at a time, when a use calls for it.
type Perceived struct {
	// Senses are the senses that delivered it. A speech's are, in this order
	// when present, sight (the speaker seen) and hearing (the words, or a
	// voice) — at shared view the union over the versions merged. A
	// perception's is its one sense. Empty on another family's act that came
	// through a friend.
	Senses []Sense
	// Via are the party friends whose senses delivered what the recipient's
	// own did not, at shared view (R5, R11, rpg-project#935), by id. Empty
	// when the recipient perceived all of it themself — and always at each
	// their own. A via act is the friend's perception, never the
	// recipient's: a client must not, for instance, patch the recipient's
	// map from it.
	Via []Party
}

// Sound is a sound heard (heard).
type Sound struct {
	// Kind is the sound (heard `kind`): a clang, a crash, a boom. Never a
	// voice — a voice rides a [SpeechAct] (rpg-project#934, R6).
	Kind string
	// Cell is where it came from (heard `position`).
	Cell spatial.Position
	// Hops is how far it carried (heard `hops`).
	Hops int
}

// DiscoveryCheck is a search's check (discovery_checked).
type DiscoveryCheck struct {
	// Ability is the check's ability (discovery_checked `ability`).
	Ability string
	// Roll is the check (`total`, `beaten`, `calculation`).
	Roll *Roll
	// Dimmed is why the search noticed less well, when something did
	// (`dimmed`): the hidden thing standing in thin smoke. Nil when nothing
	// dimmed it.
	Dimmed *Dimmed
}

// SecretRevealed is a concealment's contents, revealed to the observer
// (concealment_revealed).
type SecretRevealed struct {
	// Concealment is the secret (`concealment`).
	Concealment string
	// Cells, Props, Doors, Regions, Boundaries, Segments, Sealed are what it
	// held (`cells`, `props`, `doors`, `regions`, `boundaries`, `segments`,
	// `sealed`).
	Cells      []spatial.Position
	Props      []AtlasProp
	Doors      []RevealedDoor
	Regions    []AtlasRegion
	Boundaries []AtlasBoundary
	Segments   []AtlasSegment
	Sealed     []spatial.Position
	// Structural rows and prop presentations (`structural_walls`,
	// `structural_doors`, `structural_wall_openings_replacements`,
	// `prop_presentations`).
	StructuralWalls                    []AtlasStructuralWall
	StructuralDoors                    []AtlasStructuralDoor
	StructuralWallOpeningsReplacements []StructuralWallOpeningsReplacement
	PropPresentations                  []PropPresentation
}

// CellsLearned is fixed layout the observer newly learned (cells_revealed,
// legacy room_revealed read the same way).
type CellsLearned struct {
	// Regions are the regions' newly known cells (`regions`; a legacy
	// room_revealed's `region`).
	Regions []AtlasRegion
	// Scenery, Props, Boundaries, Segments, Sealed, Doorways, Placed, Exits
	// are the layout (`scenery`, `props`, `boundaries`, `segments`,
	// `sealed`, `doorways`, `placed`, `exits`).
	Scenery    []spatial.Position
	Props      []AtlasProp
	Boundaries []AtlasBoundary
	Segments   []AtlasSegment
	Sealed     []spatial.Position
	Doorways   []AtlasDoorway
	Placed     []AtlasPlacedProp
	Exits      []AtlasExit
	// Structural rows and prop presentations, as SecretRevealed's.
	StructuralWalls                    []AtlasStructuralWall
	StructuralDoors                    []AtlasStructuralDoor
	StructuralWallOpeningsReplacements []StructuralWallOpeningsReplacement
	PropPresentations                  []PropPresentation
}

// Perception is what one observer newly perceived. It is folded from the
// observer's own entries, so it never reaches anybody else.
type Perception struct {
	// Observer is whose perception this is: the recipient's own, or — at
	// shared view, through a friend ([Perceived.Via]) — that friend's. Every
	// field below is relative to the Observer (what they saw gained, how far
	// they heard it, what their map learned). The reader is [Act.Recipient].
	Observer Party
	// Sense is how it was perceived; exactly the matching part is set.
	Sense     Sense
	Sighted   *SightChange
	Heard     *Sound
	Discovery *DiscoveryCheck
	Revealed  *SecretRevealed
	Cells     *CellsLearned
}

// ClockMark is which piece of the table's bookkeeping a clock entry is.
type ClockMark string

const (
	// ClockTick is the world clock advancing (tick).
	ClockTick ClockMark = "tick"
	// ClockTurnEnded is a turn passing (turn-ended).
	ClockTurnEnded ClockMark = "turn_ended"
	// ClockFightFormed is a fight forming (bubble-formed).
	ClockFightFormed ClockMark = "fight_formed"
	// ClockFightDissolved is a fight ending (bubble-dissolved).
	ClockFightDissolved ClockMark = "fight_dissolved"
	// ClockJoined is a member joining (joined).
	ClockJoined ClockMark = "joined"
	// ClockExited is a member leaving (exited).
	ClockExited ClockMark = "exited"
	// ClockArrived is a reserved placement entering (arrived).
	ClockArrived ClockMark = "arrived"
	// ClockSceneOpened is the scene opening (scene-opened).
	ClockSceneOpened ClockMark = "scene_opened"
	// ClockEnded is the run ending (ended).
	ClockEnded ClockMark = "ended"
	// ClockWindowOpened is a step stopping to ask somebody (window_opened).
	ClockWindowOpened ClockMark = "window_opened"
	// ClockRollWindowOpened is a roll stopping to ask its roller
	// (roll_window_opened).
	ClockRollWindowOpened ClockMark = "roll_window_opened"
	// ClockWakeCut is a raise cut short at the bound on the beats one pass
	// matches (wake-cut, rpg-project#766).
	ClockWakeCut ClockMark = "wake_cut"
	// ClockFightJoined is a creature joining a fight under way (transferred,
	// to the turn clock).
	ClockFightJoined ClockMark = "fight_joined"
)

// WakeCut is a raise cut short (wake-cut): how many landed beats the pass
// matched before the bound, and how many it dropped unmatched.
type WakeCut struct {
	// Matched is the beats the pass matched (wake-cut `matched`).
	Matched int
	// Dropped is the beats it dropped unmatched (wake-cut `dropped`).
	Dropped int
}

// TurnPassed is a turn ending (turn-ended).
type TurnPassed struct {
	// Member is whose turn ended (turn-ended `member`).
	Member Party
	// Next is whose turn it is now (turn-ended `next`).
	Next Party
}

// FightFormed is a fight forming (bubble-formed).
type FightFormed struct {
	// Order is the initiative order (bubble-formed `order`).
	Order []Party
	// Surprised are the surprised (bubble-formed `surprised`).
	Surprised []Party
	// Rolls are the initiative rolls behind Order (bubble-formed `rolls`), in
	// the entry's order; empty when nobody rolled.
	Rolls []InitiativeRoll
}

// FightJoined is a creature joining a fight under way (transferred, to the
// turn clock).
type FightJoined struct {
	// Member is who joined.
	Member Party
	// Roll is the joiner's initiative roll; nil when it was placed without one.
	Roll *InitiativeRoll
	// Round is the round the creature joined in (transferred `round`).
	Round int
	// FirstRound is the round of its first turn (transferred `first_round`).
	FirstRound int
}

// InitiativeRoll is one member's roll for its place in a fight's order.
type InitiativeRoll struct {
	// Member is who rolled.
	Member Party
	// Roll is the roll as the fight recorded it.
	Roll *Roll
}

// FightDissolved is a fight ending (bubble-dissolved).
type FightDissolved struct {
	// Members are who it held (bubble-dissolved `members`).
	Members []Party
	// Cause is why it ended (bubble-dissolved `cause`).
	Cause string
}

// Departure is a member leaving (exited). The statuses the departure
// ended are state entries.
type Departure struct {
	// Member is who left (exited `member`).
	Member Party
	// Holding is what left with them (exited `holding`).
	Holding []string
	// Exit is the authored exit they took (exited `exit`).
	Exit string
}

// Arrival is a reserved placement entering (arrived).
type Arrival struct {
	// ID, Kind, Cell are what arrived and where (arrived `id`, `kind`,
	// `cell`).
	ID, Kind string
	Cell     spatial.Position
}

// WindowOffer is one recipient of a window and what it offers (window_opened
// `windows`).
type WindowOffer struct {
	// Audience is who is asked (`audience`).
	Audience Party
	// Reaction is what they may do (`reaction`).
	Reaction ReactionRef
}

// WindowOpened is a step stopping to ask (window_opened).
type WindowOpened struct {
	// Member is the mover (window_opened `member`).
	Member Party
	// From and To are the step asked about (window_opened `from`, `to`).
	From, To spatial.Position
	// Windows are who is asked (window_opened `windows`).
	Windows []WindowOffer
}

// RollWindowOpened is a roll stopping to ask its roller (roll_window_opened).
type RollWindowOpened struct {
	// PresentationID is the roll's shared-dice token (`presentation_id`).
	PresentationID string
	// Audience is the roller (`audience`).
	Audience Party
	// Offer is what they may spend (`offer`).
	Offer ReactionRef
	// Roll is the roll in question (`roll`, `total`, `calculation`).
	// For a paused attack, the matching AttackAct (same nonempty
	// PresentationID) keeps these Terms as an unchanged prefix unless
	// a later effect changes which die was kept. For an additive offer
	// only the suffix is new; declining adds none. Without the window or its terms
	// (older records), the split is unknown. No verdict is given here.
	Roll *Roll
}

// EndingResult is what an ending meant for the party, as the ending that
// fired declares it (encounter `Outcome.Result`, rpg-toolkit#2155). It is
// read from the ended beat, never stored beside the ending; the empty value
// is an ending that states no result.
type EndingResult string

const (
	// ResultSuccess is an ending the party won.
	ResultSuccess EndingResult = "success"
	// ResultFailure is an ending the party lost.
	ResultFailure EndingResult = "failure"
)

// ClockEntry is the table's bookkeeping. A clock entry inside an act carries
// that act's id and closes the act's open segment.
type ClockEntry struct {
	// Mark is which entry this is; exactly the matching part below is set
	// (scene_opened carries none).
	Mark ClockMark
	// Tick is the world clock's reading (tick `tick`).
	Tick uint64
	// Turn is set for ClockTurnEnded.
	Turn *TurnPassed
	// Fight is set for ClockFightFormed.
	Fight *FightFormed
	// Dissolved is set for ClockFightDissolved.
	Dissolved *FightDissolved
	// Member is who joined (joined `member`).
	Member Party
	// Departure is set for ClockExited.
	Departure *Departure
	// Arrival is set for ClockArrived.
	Arrival *Arrival
	// Ending is the ending reached (ended `ending`).
	Ending string
	// Outcome is the result the ending reached declares (ended `outcome`,
	// rpg-project#733): success or failure. Empty for an ending that declares
	// none and for every ended beat written before results existed, so an old
	// run reads no result rather than a guessed one.
	Outcome EndingResult
	// Window is set for ClockWindowOpened.
	Window *WindowOpened
	// RollWindow is set for ClockRollWindowOpened.
	RollWindow *RollWindowOpened
	// WakeCut is set for ClockWakeCut.
	WakeCut *WakeCut
	// Joined is set for ClockFightJoined.
	Joined *FightJoined
}

func (WalkAct) isActBody()      {}
func (TableStepAct) isActBody() {}
func (AttackAct) isActBody()    {}
func (CastAct) isActBody()      {}
func (SaveResult) isActBody()   {}
func (ActivateAct) isActBody()  {}
func (SpeechAct) isActBody()    {}
func (DeathSaveAct) isActBody() {}
func (LootAct) isActBody()      {}
func (HoldAct) isActBody()      {}
func (DropAct) isActBody()      {}
func (DoorAct) isActBody()      {}
func (BarredAct) isActBody()    {}
func (RelocateAct) isActBody()  {}
func (ShowAct) isActBody()      {}
func (InteractAct) isActBody()  {}
func (EquipAct) isActBody()     {}
func (StayAct) isActBody()      {}
func (SneakAct) isActBody()     {}
func (RestAct) isActBody()      {}
func (TableAnswer) isActBody()  {}
func (StateChange) isActBody()  {}
func (Perception) isActBody()   {}
func (ClockEntry) isActBody()   {}
