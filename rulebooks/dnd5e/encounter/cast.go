// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// BeatCast is the "beat" value of the story beat this composition appends when
// somebody casts a spell.
//
// It is a SECOND beat rather than a widening of the activated beat, for the
// reason a spell is not a feature: the activated beat names an ability, and
// the two travel to the client as different bodies with different refs. A
// player reading their own log is owed "you cast Vicious Mockery", not "you
// activated it".
const BeatCast = "cast"

// BeatCastMissed records a cast that did not reach one named recipient.
// Whether it missed is supplied by resolution; this record carries no aim,
// actual position, invented roll, or explanation inferred from the world.
const BeatCastMissed = "cast_missed"

// BeatCastWarded records a cast that a Sanctuary-style ward stopped before
// it reached one named recipient: the CASTER's own failed save against the
// warding caster's DC, not a fact about the recipient at all.
const BeatCastWarded = "cast_warded"

// BeatSaved is the "beat" value for a recorded saving throw, whether told
// on its own by [Encounter.TellSaved] or as part of a cast or concentration.
//
// It is its own beat and not a reuse of the death save's, whose every other
// field — stabilized, dead, hp restored, the continuation — would read zero on
// an ordinary save and lie about what happened. What a save is, is a roll, a
// DC and an answer.
const BeatSaved = "saved"

// BeatConcentrationEnded is the "beat" value of the story beat this
// composition appends when a member's concentration on a spell ends.
//
// It is its own beat rather than an inference from the status-ended
// results that follow it, for two reasons the log makes obvious. Three of the
// break's reasons — a duration running out, the fight ending, the spell's own
// children being spent — produce no roll and no check, so there is nothing
// else in the train that could be read as the break. And the removals land on
// OTHER members' sheets, where a reader with no break beat in front of them
// sees statuses dropping off strangers for no stated cause.
//
// There is no "concentration started" beat, deliberately: the cast beat
// already is one.
const BeatConcentrationEnded = "concentration_ended"

// ConcentrationBreak is one concentration that ended as a consequence of the
// interaction being recorded — the caster, the spell they lose, why it broke,
// the check they failed if there was one, and the statuses stripped from the
// board when it went.
//
// IT RIDES THE INTERACTION THAT CAUSED IT rather than arriving through a
// record verb of its own. A concentration break is not something that happens
// on its own account: it happens because somebody was hit, or cast again, or
// the fight ended. Recording it separately would put the break in the story at
// whatever clock reading the second call happened to reach, next to none of
// the beats that explain it, and a reader scrolling their own log would find
// "your spell ended" with the blow that ended it somewhere else entirely.
// Carried here, one hit produces one train — struck, saved,
// concentration_ended, and one status-ended per address — in the order
// the rulebook produced them, appended by the call the caller already makes.
type ConcentrationBreak struct {
	// Caster is the member who was concentrating and now is not. Must be a
	// current member.
	Caster MemberID

	// Spell is the spell that ends. Required: a break beat that cannot say
	// what was lost is not a beat anybody can read.
	Spell SpellIdentity

	// Reason is why it ended, in the rulebook's own words — "damage",
	// "recast", "duration", "combat_end", "spell_ended", "caster_down".
	//
	// CHECKED FOR PRESENCE, NOT FOR MEANING, and a plain string rather than a
	// closed enum here, for the same C1 reason [ActivationResult.DamageType]
	// is one: the vocabulary belongs to the rulebook this module cannot
	// import. Required, because a break with no stated cause is the exact
	// thing this beat exists to prevent.
	Reason string

	// Description is why it ended in the rules' words, a clause that reads
	// after "<Spell> ended: " ("its holder failed to keep concentrating"),
	// carried as given onto the concentration-ended beat and never read
	// here (C1). Optional: empty writes no key.
	Description string

	// Save is the check the caster failed to keep the spell, or nil when the
	// break was ungated.
	//
	// NIL IS THE HONEST ZERO, the same as [RecordCastInput.Save]. A caster
	// dropped to zero hit points loses concentration with no roll at all, and
	// so does one whose spell simply ran out of duration — a save beat reading
	// 0 against DC 0 beside either would say a roll happened that never did.
	Save *CastSave

	// Removed are the statuses the ending spell took off the board, in the
	// order the rulebook stripped them, one per address it was holding. Each
	// must be a [ResultStatusEnded] — they go out as the same
	// activation-result beat every other removal in this module uses, because
	// a status removed by a broken concentration and a status removed by
	// anything else are the same fact in the story.
	//
	// Empty is legal and means the spell was holding nothing when it broke.
	Removed []ActivationResult
}

// ConcentrationCheck is a concentration the caster KEPT — the check they were
// asked for and made, with nothing following it.
//
// IT EXISTS BECAUSE A ROLL THAT CHANGED NOTHING STILL HAPPENED. A bard hit for
// 9 who makes the DC 10 rolled a d20 at the table, and a record that carried
// only [ConcentrationBreak] would show the blow and no check at all — the
// player rolled and their own log did not say so. That is the record failing
// to tell the truth on the day it was written, and the failure is silent,
// which is the worst kind: nothing is missing that anybody can point at.
//
// # It is a second shape rather than a Save field that sometimes breaks things
//
// The two are disjoint by construction and the refusal below enforces it. A
// check that HELD is one of these; a check that FAILED rides the break it
// caused, in [ConcentrationBreak.Save]. The alternative on offer — one list of
// every check, with breaks following it — reads tidier and is worse, because
// it separates a failed check from the break it explains. With two members
// checking in one interaction the story would read save, save, ended,
// removals, and a reader would have to work out which of the two rolls was the
// one that lost the spell. Keeping the failed check ON its break is what makes
// every break's beats contiguous, which is the whole reason these beats ride
// the interaction at all.
//
// So the question "which list does this save go in" has exactly one answer for
// any save, and it is not a matter of taste: did the spell survive.
type ConcentrationCheck struct {
	// Spell is the spell the caster kept. Required, the same as a break's:
	// a check beat that cannot say what was at stake is not readable.
	Spell SpellIdentity

	// Save is the check, and its Saver is the concentrating caster.
	//
	// THERE IS NO SEPARATE CASTER FIELD, deliberately. The saver of a
	// concentration check IS the caster — nobody else can roll to keep
	// somebody's spell up — so a second field naming them would be a field
	// that can disagree with this one, and a zero value that lies the day
	// they do.
	//
	// Succeeded must be true. A failed concentration check ends the spell, so
	// one recorded here as having changed nothing is either a rule that did
	// not run or a break that lost its removals on the way, and both are
	// worth failing loudly for rather than writing down.
	Save CastSave
}

// SpellIdentity names a rulebook spell by its opaque catalog facts. A cast
// requires both Ref and Name; [Encounter.TellSaved] uses the same shape for
// the source that asked for the save and requires only Name.
//
// It mirrors [ActivationIdentity] field for field and is deliberately NOT the
// same type: a spell ref and an ability ref are different catalog namespaces
// (dnd5e:spells: against dnd5e:features:), they travel to the client as
// different messages, and a call site that reads Spell: SpellIdentity{...}
// says what it is doing.
type SpellIdentity struct {
	Ref  string
	Name string
}

// CastSave describes a saving throw: who rolled, what they rolled with, the
// d20 and the number it reached, the DC it was against, and whether it beat
// it. Casts, concentration and [Encounter.TellSaved] share this shape.
//
// THE ANSWER IS A BOOL and not an outcome word, because a save has exactly two
// answers. Half-on-success, and every other partial, is a property of what the
// spell then delivers — which is the result beats' business, not this one's.
type CastSave struct {
	// Saver is the member who rolled. Must be a member of this encounter.
	Saver MemberID `json:"saver"`

	// Ability is the rulebook ability the save was made with, carried as the
	// rulebook's own primitive — "wisdom" for Vicious Mockery. Required:
	// a save against nothing is not a save the table can read.
	Ability string `json:"ability"`

	// Roll is the d20 as rolled and Total the number it reached after the
	// saver's modifiers.
	Roll  int `json:"roll"`
	Total int `json:"total"`

	// DC is the number the total was against.
	DC int `json:"dc"`

	// Calculation is the authoritative sourced arithmetic. Roll and Total are
	// retained summaries and must agree with its d20 component and total.
	Calculation *RollCalculation `json:"calculation,omitempty"`

	// Succeeded is the rulebook's ruling. Encounter records it without
	// recomputing success policy from Total and DC.
	Succeeded bool `json:"succeeded"`
}

// CastTargetResult is one member named by a cast, the save they rolled when
// gated, and the effects delivered to that target transaction. Results may
// name another recipient (for example the caster); caller target order remains
// the ordering authority.
type CastTargetResult struct {
	// Attack is the ordinary struck/missed outcome delivered by this spell.
	// Its actor, target, and source must agree with the enclosing cast.
	Attack *RecordInput
	Target MemberID
	// Missed is a supplied delivery outcome, mutually exclusive with Save,
	// Results, and Warded. False preserves the existing save/effect
	// recording path.
	Missed bool
	Save   *CastSave
	// Warded is set when a Sanctuary-style ward on THIS target stopped the
	// cast before any save or effect ran against them — mutually exclusive
	// with Missed, Save, and Results. Nil is the ordinary, unwarded case.
	Warded  *WardedDetail
	Results []ActivationResult
	// Untold is set when the caster cannot perceive this target (resolution's
	// Unperceived, sampled for the caster when it cast). Its deed lands exactly
	// as any target's does: the aggression law turns its faction, its own mind
	// holds the attack when it saw it, and its sheet change is recorded. What
	// watchers are told leaves it out: the cast beat neither names nor counts
	// it, no watcher's mind holds a deed naming it, and its save and results
	// are told to it alone, after every told beat of the cast, so what
	// everyone else is told reads exactly as a cast without it
	// (rpg-project#1949, Kirk's ruling 22a; the first slice of
	// rpg-toolkit#940). An untold target carries only a save and results: a
	// miss, a ward or an attack roll is the caster's own roll against it, and
	// is refused with Untold.
	Untold bool
}

// RecordCastInput is one cast transaction: one caster, one spell, and an
// ordered target-result list of RECIPIENTS.
//
// # A self cast is not an empty list, it is a list naming the caster
//
// Every entry carries the effects delivered to it, and this input has no
// caster-side results lane, so an effect can only be recorded against a target
// entry. combat/actions.CastProfile.Validate refuses a cast that declares
// neither damage nor a delivered status, so every cast this build can
// resolve delivers something to somebody — and for a self-targeted profile
// that somebody is the caster, which resolution names as the one recipient
// rather than a sentinel (see newCast). An empty MemberID is refused below,
// and refused after the sheet writes are already durable, which is why the
// naming happens upstream instead of being papered over here.
//
// Empty Targets is therefore unreachable for the casts that exist today. It is
// deliberately still ACCEPTED rather than refused, because it becomes reachable
// the moment an area cast catches nobody: a thunderclap with no creature in
// range pays its action, delivers nothing, and should record honestly.
type RecordCastInput struct {
	Actor   MemberID
	Spell   SpellIdentity
	Targets []CastTargetResult

	// ConcentrationBreaks are the concentrations this cast ended, in the order
	// the rulebook ended them. Their beats are appended after the cast's own,
	// so the whole break reads inside the cast that caused it.
	//
	// A cast breaks concentration two ways and both arrive here: the caster
	// casting a second concentration spell drops the first, and a cast that
	// deals damage can break somebody else's. Empty is the ordinary case.
	ConcentrationBreaks []ConcentrationBreak

	// ConcentrationChecks are the concentrations this cast tested and did NOT
	// break, in the order they were rolled. Their saved beats are appended
	// before any break's, so a reader sees every check this cast asked for.
	ConcentrationChecks []ConcentrationCheck

	// Pushes are the creatures this cast shoves, each along the cells the
	// caller already routed ([Encounter.Route]), in the order they walk.
	// Every one is walked as [Encounter.Direct] walks a displacement: it
	// provokes nobody, keeps its facing, and every moved beat names the spell
	// as its cause.
	//
	// A PUSH IS PART OF THE CAST LANDING (rpg-project#785 R3, #831), so it
	// walks inside this verb: after the cast's own beats, before the deed
	// lands. The deed is where a hostile cast from free roam turns the pair,
	// forms the fight and plays its first turns, and a fight formed before the
	// shove fights from the cells the blast threw everybody out of. Inside a
	// fight nothing takes a turn between the two, so the story reads the same
	// on both clocks: the thunder, the slide, then whatever the deed sets off.
	//
	// A push that PROVOKES (a flee) is not one of these. It can stop to ask a
	// player about a step, and a held walk cannot sit in the middle of a
	// landing this verb finishes before it returns; the caller walks it after,
	// through [Encounter.Direct]. Empty is the ordinary case.
	Pushes []CastPush
}

// CastPush is one shove a cast imposed: who moves, and the cells they cross.
// An empty Route is a creature pushed nowhere (a wall at its back), already
// told on the cast's own moved result, and walks nothing.
type CastPush struct {
	Mover MemberID
	Route []spatial.Position
}

// RecordCastOutput reports where every transaction beat landed and any intel
// changes produced while noticing post-transaction consequences.
type RecordCastOutput struct {
	Seqs        []uint64
	IntelDeltas map[MemberID]*IntelDelta
}

type castPayload struct {
	Beat    string               `json:"beat"`
	Actor   MemberID             `json:"actor"`
	Spell   spellIdentityPayload `json:"spell"`
	Targets []MemberID           `json:"targets,omitempty"`
}

type spellIdentityPayload struct {
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

type castMissedPayload struct {
	Beat   string               `json:"beat"`
	Actor  MemberID             `json:"actor"`
	Target MemberID             `json:"target"`
	Spell  spellIdentityPayload `json:"spell"`
}

type castWardedPayload struct {
	Beat        string               `json:"beat"`
	Actor       MemberID             `json:"actor"`
	Target      MemberID             `json:"target"`
	Source      MemberID             `json:"source"`
	Spell       spellIdentityPayload `json:"spell"`
	Ability     string               `json:"ability"`
	Roll        int                  `json:"roll"`
	Total       int                  `json:"total"`
	DC          int                  `json:"dc"`
	Calculation *RollCalculation     `json:"calculation,omitempty"`
}

type savedPayload struct {
	Beat        string               `json:"beat"`
	Saver       MemberID             `json:"saver"`
	Ability     string               `json:"ability"`
	Roll        int                  `json:"roll"`
	Total       int                  `json:"total"`
	DC          int                  `json:"dc"`
	Succeeded   bool                 `json:"succeeded"`
	Calculation *RollCalculation     `json:"calculation"`
	Source      spellIdentityPayload `json:"source"`
}

type concentrationEndedPayload struct {
	Beat        string               `json:"beat"`
	Caster      MemberID             `json:"caster"`
	Spell       spellIdentityPayload `json:"spell"`
	Reason      string               `json:"reason"`
	Description string               `json:"description,omitempty"`
}

// RecordCast appends one cast beat naming the ordered target list, then each
// target's miss beat or saved/effect beats before moving to
// the next target. The entire input and every payload are validated before the
// first append, so an input rejection cannot leave a partial transaction in
// the story.
//
// # It is RecordActivation's sibling and reuses its results
//
// The delivered effects go out as the SAME activation-result beat carrying the
// SAME closed result kinds, because a status applied by a spell and a
// status applied by a feature are the same fact in the story and every host
// that already reads one should read the other with no new code. What a spell
// adds is the cast beat ahead of the ordered per-target save/result trains.
//
// # It does not refuse a paused encounter
//
// RecordActivation does not either. A composition's pause is a driven turn's
// remainder — a monster mid-walk — and a cast recorded while one is held is a
// post-roll consequence being narrated, exactly what RecordRollWindow exists
// for. A record verb narrates; only verbs that move the clock refuse a pause
// (see EndTurn's ErrTurnPaused).
//
// AUDIENCE IS EVERYONE for every shape, the pre-v1 full-data rule every
// other beat here keeps, including the save's numbers, BUT AN UNTOLD
// TARGET ([CastTargetResult.Untold], ruling 22a): the cast beat names and
// counts the told targets only, and an untold target's save and results are
// told to it alone, appended after every told beat so what the rest are told
// keeps the seqs and order of a cast without it. Its deed still lands
// ([Encounter.landAttack]), with the testimony on the target alone.
//
// This is "untold for everyone", the first slice of rpg-toolkit#940. When
// per-watcher telling arrives it becomes "untold for those who do not
// perceive it": the flag stays the caller's word for "the caster did not
// perceive this target", and [Encounter.audienceFor] widens the train's
// audience from the target alone to the target and those who perceive it,
// and narrows the cast beat per watcher. Nothing here is thrown away: the
// split of told from untold, the train's place at the end and the deed's
// landing are what that change reads.
//
// noticeDown runs exactly once after all transaction beats, never between
// them, so a damaged member who drops is noticed once for the whole cast.
// Before the world advances, refresh current witnesses of changed standing
// and merge their intel deltas with noticeDown's. An error in either step
// leaves the transaction appended in memory and returns no output; discard
// the encounter unsaved.
//
// Errors: ErrNilInput, ErrClosed, ErrNoMember (empty actor, listed target,
// saver or result target), ErrNotMember (unknown actor, listed target, saver
// or result target), ErrInvalidData (duplicate targets, a target/save mismatch, missing spell
// identity, a save with no ability or authoritative calculation, a roll that
// is not a d20, unknown result kind, a missing/forbidden kind field, or a
// healing or damage whose calculation is absent, structurally inconsistent, or
// whose Total does not equal the requested amount, a push on a member the cast
// did not target), ErrNoCause (pushes under a spell ref that does not parse),
// ErrTurnPaused (pushes while a walk is held), an append error, anything
// [Encounter.Direct] returns for a push, a noticeDown error, or an error
// refreshing observed standing.
//
// # A push walks inside the landing
//
// [RecordCastInput.Pushes] walk after the cast's own beats and before the
// deed, on every clock: the thunder, the slide, then the stance, the fight
// and the world's round a hostile cast from free roam sets off.
func (e *Encounter) RecordCast(in *RecordCastInput) (*RecordCastOutput, error) {
	if err := e.refuseHeldCaster(in); err != nil {
		return nil, err
	}
	prepared, err := e.prepareCast(in)
	if err != nil {
		return nil, err
	}
	cause, err := e.preparePushes(in)
	if err != nil {
		return nil, err
	}
	// WHO PAYS IS ASKED WHERE THE CASTER STOOD WHEN IT CAST (rpg-project#785
	// R1): off every fight, the cast is a deed done on the world clock and
	// moves the world a round, even when its harm has put the caster in a
	// fight by the time the price is charged; inside one, the turn clock
	// prices it, even when it ends that fight.
	free, err := e.onTheWorldClock(in.Actor)
	if err != nil {
		return nil, fmt.Errorf("record cast: %w", err)
	}
	// CASTING SHOWS YOU (sneaking R7).
	e.endSneaking(in.Actor)

	at := uint64(e.clock.ToData().HighWater)
	seqs := make([]uint64, 0, len(prepared))
	for i, beat := range prepared {
		audience := e.audienceFor(subjectBeat, beat.subjects...)
		if beat.fixedAudience {
			audience = beat.told
		}
		appended, appendErr := e.appendBeat(&record.AppendInput{
			At:       at,
			Audience: audience,
			Tags:     map[string]string{"tag": "outcome"},
			Payload:  beat.payload,
		})
		if appendErr != nil {
			return nil, fmt.Errorf("record cast: append beat %d: %w", i, appendErr)
		}
		seqs = append(seqs, appended.Seq)
	}

	// THE SHOVES, before the deed (RecordCastInput.Pushes): the fight a hostile
	// cast forms below forms around the cells the blast left everybody in.
	if err := e.walkCastPushes(in.Pushes, cause); err != nil {
		return nil, fmt.Errorf("record cast: %w", err)
	}

	// PROVOCATION IS THE DELIVERY'S, NOT THE ARM'S (rpg-project#493, R5;
	// [hostileIntent]). Every recipient this cast delivered hostile intent to
	// goes through the one path a swing goes through — the aggression law
	// first, then the `attacked` deed — so a creature hurt by a spell learns
	// it was hurt exactly as one hit by a sword does, whether the spell rolled
	// against it, asked it for a save, or simply hit. In caller order, per
	// recipient, because each names a pair of its own and a cast that catches
	// two factions provokes both.
	harmed := false
	for _, target := range in.Targets {
		harmed = harmed || deliveredDamage(target)
		if !hostileIntent(target) {
			continue
		}
		if err := e.landAttack(in.Actor, []MemberID{target.Target}, false, target.Untold); err != nil {
			return nil, fmt.Errorf("record cast: %w", err)
		}
	}
	// A DAMAGING CAST IS A BOOM (rpg-project#569 R5), ONE PER CAST however
	// many it caught: the noise is the spell going off, at the caster's cell,
	// after every recipient's deed has landed. A cast that hurt nobody makes
	// none — a save shrugged off is a deed the witnesses hold and not a sound.
	if harmed {
		if err := e.makeSound(noiseDamagingCast, in.Actor, at); err != nil {
			return nil, fmt.Errorf("record cast: %w", err)
		}
	}
	participation, intelDeltas, noticeErr := e.noticeDown()
	if noticeErr != nil {
		return nil, fmt.Errorf("record cast: %w", noticeErr)
	}
	// A cast can restore standing without moving anyone. As for RecordTrain,
	// refresh current witnesses before the world takes its turn.
	observed, err := e.refreshChangedStanding(participation)
	if err != nil {
		return nil, fmt.Errorf("record cast observed standing: %w", err)
	}

	// THE WORLD'S PRICE FOR AN ACTION, paid after the outcome has landed and
	// the fight a hostile cast started has formed (design §5, worldtime.go):
	// one round of the world, and the world thinks on it. Nothing at all for
	// a caster that cast inside a fight, where the round is what prices time,
	// nor once an ending the cast fired has closed the story.
	if free && e.outcome == nil {
		if err := e.deedMovesTheWorld(in.Actor); err != nil {
			return nil, err
		}
	}

	return &RecordCastOutput{Seqs: seqs, IntelDeltas: mergeIntelDeltas(intelDeltas, observed)}, nil
}

// preparePushes validates a cast's pushes before the first append, so a push
// this verb would refuse cannot leave half a cast in the story, and answers
// the cause every moved beat names: the spell.
//
// A HELD WALK REFUSES ANY PUSH, as [Encounter.Direct] refuses one: the one
// pause slot is taken, and the table is waiting on its answer. A cast with no
// pushes is still recorded over a pause, as it always was.
func (e *Encounter) preparePushes(in *RecordCastInput) (core.Ref, error) {
	if len(in.Pushes) == 0 {
		return core.Ref{}, nil
	}
	cause, err := core.ParseString(in.Spell.Ref)
	if err != nil {
		return core.Ref{}, fmt.Errorf("record cast: push cause %q: %w: %w", in.Spell.Ref, ErrNoCause, err)
	}
	if e.Paused() {
		return core.Ref{}, fmt.Errorf("record cast: push: %q is already waiting on an answer: %w",
			e.PausedMember(), ErrTurnPaused)
	}
	targets := make(map[MemberID]bool, len(in.Targets))
	for _, target := range in.Targets {
		targets[target.Target] = true
	}
	for i, push := range in.Pushes {
		if push.Mover == "" {
			return core.Ref{}, fmt.Errorf("record cast: push %d: %w", i, ErrNoMember)
		}
		if _, ok := e.members[push.Mover]; !ok {
			return core.Ref{}, fmt.Errorf("record cast: push %d: %q: %w", i, push.Mover, ErrNotMember)
		}
		if !targets[push.Mover] {
			return core.Ref{}, fmt.Errorf("record cast: push %d: %q is not one of the cast's targets: %w",
				i, push.Mover, ErrInvalidData)
		}
	}
	return *cause, nil
}

// walkCastPushes walks a cast's pushes in order through [Encounter.Direct].
//
// context.Background() for clocks.go's reason: no verb on this composition
// accepts a caller context, and the [Mover] seam is the only reader.
//
// A PAUSE IS REFUSED, NOT CARRIED. A displacement provokes nobody, so the
// Mover has nothing to ask about it; a walk that stopped to ask anyway would
// leave a held walk in the middle of a landing that goes on to land a deed and
// may form a fight. The cast beats are already appended by then, so this is
// the caller rule in doc.go: discard the encounter unsaved.
func (e *Encounter) walkCastPushes(pushes []CastPush, cause core.Ref) error {
	for _, push := range pushes {
		walked, err := e.Direct(context.Background(), DirectInput{
			Mover: push.Mover,
			Cause: cause,
			Route: push.Route,
			// A SHOVE, NAMED: the push this verb walks is a displacement
			// (rpg-project#825, design R1). Direct refuses a directive that
			// names no kind, so it is spelled here.
			Kind: MoveDisplaced,
		})
		if err != nil {
			return fmt.Errorf("push %q: %w", push.Mover, err)
		}
		if walked.Paused {
			return fmt.Errorf("push %q stopped to ask about a step that provokes nobody: %w",
				push.Mover, ErrInvalidData)
		}
	}
	return nil
}

// prepareCast validates and marshals the complete transaction before the
// caller appends any of it. It is the validation/mutation boundary for
// RecordCast, not merely a convenience split.
func (e *Encounter) prepareCast(in *RecordCastInput) ([]preparedActivationBeat, error) {
	if in == nil {
		return nil, fmt.Errorf("record cast: %w", ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("record cast: %w", ErrClosed)
	}
	if in.Actor == "" {
		return nil, fmt.Errorf("record cast: actor: %w", ErrNoMember)
	}
	if _, ok := e.members[in.Actor]; !ok {
		return nil, fmt.Errorf("record cast: actor %q: %w", in.Actor, ErrNotMember)
	}
	// targets is the TOLD targets, in caller order: the cast beat every
	// watcher is told names and counts only these ([CastTargetResult.Untold]).
	targets := make([]MemberID, 0, len(in.Targets))
	seenTargets := make(map[MemberID]struct{}, len(in.Targets))
	for i, target := range in.Targets {
		if target.Target == "" {
			return nil, fmt.Errorf("record cast: target %d: %w", i, ErrNoMember)
		}
		if _, ok := e.members[target.Target]; !ok {
			return nil, fmt.Errorf("record cast: target %d %q: %w", i, target.Target, ErrNotMember)
		}
		if _, duplicate := seenTargets[target.Target]; duplicate {
			return nil, fmt.Errorf("record cast: target %d %q is duplicated: %w", i, target.Target, ErrInvalidData)
		}
		// AN NPC IS NOT A TARGET, THROUGH ANY HOSTILE DOOR (rpg-project#493,
		// R4 as the review of #1868 extended it). "Not targetable" was written
		// against the attack arm while a save against a world member was left
		// as its own question — and R5 answered that question by side effect:
		// once a save reaches [Encounter.landAttack], a vendor holds an
		// `attacked` deed against the caster, and a vendor that can be
		// provoked into its own `attacked within 3 -> attack: attacker` rows
		// is the opposite of one that cannot be attacked.
		//
		// So the refusal asks the same question the provocation does
		// ([hostileIntent]), at the verb, before anything is appended. A
		// KINDNESS STILL REACHES A VENDOR: healing the merchant delivers
		// nothing to provoke with, lands no deed, and is none of R4's
		// business.
		if hostileIntent(target) {
			if err := e.attackable(fmt.Sprintf("record cast: target %d", i), target.Target); err != nil {
				return nil, err
			}
		}
		if target.Missed && (target.Save != nil || len(target.Results) != 0 || target.Warded != nil || target.Attack != nil) {
			return nil, fmt.Errorf("record cast: target %d %q missed but carries a save, results, or ward: %w", i, target.Target, ErrInvalidData)
		}
		if target.Warded != nil && (target.Save != nil || len(target.Results) != 0 || target.Attack != nil) {
			return nil, fmt.Errorf("record cast: target %d %q warded but carries a save or results: %w", i, target.Target, ErrInvalidData)
		}
		if target.Untold && (target.Missed || target.Warded != nil || target.Attack != nil) {
			return nil, fmt.Errorf("record cast: target %d %q: an untold target carries only a save and results: "+
				"a miss, a ward or an attack roll is the caster's own roll against it: %w", i, target.Target, ErrInvalidData)
		}
		seenTargets[target.Target] = struct{}{}
		if !target.Untold {
			targets = append(targets, target.Target)
		}
	}
	if in.Spell.Ref == "" {
		return nil, fmt.Errorf("record cast: spell ref: %w", ErrInvalidData)
	}
	if in.Spell.Name == "" {
		return nil, fmt.Errorf("record cast: spell name: %w", ErrInvalidData)
	}
	spell := spellIdentityPayload{Ref: in.Spell.Ref, Name: in.Spell.Name}

	castBytes, err := json.Marshal(castPayload{
		Beat: BeatCast, Actor: in.Actor, Spell: spell, Targets: targets,
	})
	if err != nil {
		return nil, fmt.Errorf("record cast: cast payload: %w", err)
	}
	castSubjects := append([]MemberID{in.Actor}, targets...)

	beatCount := 1
	for _, target := range in.Targets {
		if target.Missed {
			beatCount++
		}
		if target.Save != nil {
			beatCount++
		}
		if target.Warded != nil {
			beatCount++
		}
		beatCount += len(target.Results)
	}
	prepared := make([]preparedActivationBeat, 0, beatCount)
	prepared = append(prepared, preparedActivationBeat{
		payload:  castBytes,
		subjects: castSubjects,
	})
	// AN UNTOLD TARGET'S TRAIN IS TOLD TO IT ALONE, AND LAST: after every
	// beat the watchers are told, concentration's included, so the told beats
	// keep the seqs and the order a cast without it would give them, and no
	// gap opens inside what a watcher reads. The record keeps the train.
	var untold []preparedActivationBeat

	for targetIndex, target := range in.Targets {
		train, trainErr := e.prepareCastTrain(in.Actor, spell, targetIndex, target)
		if trainErr != nil {
			return nil, trainErr
		}
		if !target.Untold {
			prepared = append(prepared, train...)
			continue
		}
		for i := range train {
			train[i].told, train[i].fixedAudience = []MemberID{target.Target}, true
		}
		untold = append(untold, train...)
	}

	checkBeats, checkErr := e.prepareConcentrationChecks("record cast", in.Actor, in.ConcentrationChecks)
	if checkErr != nil {
		return nil, checkErr
	}
	prepared = append(prepared, checkBeats...)

	breakBeats, breakErr := e.prepareConcentrationBreaks("record cast", in.Actor, in.ConcentrationBreaks)
	if breakErr != nil {
		return nil, breakErr
	}
	prepared = append(prepared, breakBeats...)

	return append(prepared, untold...), nil
}

// prepareCastTrain validates and marshals one target's beats: its miss, its
// ward, or its attack, save and results, in that order.
func (e *Encounter) prepareCastTrain(
	actor MemberID, spell spellIdentityPayload, targetIndex int, target CastTargetResult,
) ([]preparedActivationBeat, error) {
	var prepared []preparedActivationBeat
	if target.Missed {
		missBytes, marshalErr := json.Marshal(castMissedPayload{
			Beat: BeatCastMissed, Actor: actor, Target: target.Target, Spell: spell,
		})
		if marshalErr != nil {
			return nil, fmt.Errorf("record cast: target %d miss payload: %w", targetIndex, marshalErr)
		}
		prepared = append(prepared, preparedActivationBeat{
			payload: missBytes, subjects: []MemberID{actor, target.Target},
		})
		return prepared, nil
	}
	if target.Warded != nil {
		wardedBytes, wardedSubjects, wardedErr := e.prepareWardedBeat(
			fmt.Sprintf("record cast: target %d", targetIndex), actor, target.Target, target.Warded, spell,
		)
		if wardedErr != nil {
			return nil, wardedErr
		}
		prepared = append(prepared, preparedActivationBeat{
			payload: wardedBytes, subjects: wardedSubjects,
		})
		return prepared, nil
	}

	if target.Attack != nil {
		attack := target.Attack
		if target.Save != nil || (attack.Kind != OutcomeStruck && attack.Kind != OutcomeMissed) ||
			attack.Actor != actor || len(attack.Targets) != 1 || attack.Targets[0] != target.Target ||
			attack.Attack == nil || attack.Attack.Ref != spell.Ref || attack.Attack.Name != spell.Name ||
			attack.Reaction != nil || len(attack.ConcentrationChecks) != 0 || len(attack.ConcentrationBreaks) != 0 ||
			(attack.Kind == OutcomeMissed && len(target.Results) != 0) {
			return nil, fmt.Errorf("record cast: target %d attack contradicts cast: %w", targetIndex, ErrInvalidData)
		}
		attackBeats, attackErr := e.prepareRecord(attack)
		if attackErr != nil {
			return nil, attackErr
		}
		prepared = append(prepared, attackBeats...)
	}
	if target.Save != nil {
		savedBytes, savedSubjects, saveErr := e.prepareSaveBeat(
			fmt.Sprintf("record cast: target %d", targetIndex), actor, target.Save, spell,
		)
		if saveErr != nil {
			return nil, saveErr
		}
		if target.Save.Saver != target.Target {
			return nil, fmt.Errorf(
				"record cast: target %d %q has save for %q: %w",
				targetIndex, target.Target, target.Save.Saver, ErrInvalidData,
			)
		}
		prepared = append(prepared, preparedActivationBeat{
			payload: savedBytes, subjects: savedSubjects,
		})
	}

	for resultIndex, result := range target.Results {
		resultPayload, validationErr := e.prepareActivationResult(
			fmt.Sprintf("record cast: target %d", targetIndex), resultIndex, result,
		)
		if validationErr != nil {
			return nil, validationErr
		}
		resultBytes, marshalErr := json.Marshal(activationResultPayload{
			Beat: BeatActivationResult, Actor: actor, Result: resultPayload,
		})
		if marshalErr != nil {
			return nil, fmt.Errorf(
				"record cast: target %d result %d payload: %w", targetIndex, resultIndex, marshalErr,
			)
		}
		prepared = append(prepared, preparedActivationBeat{
			payload: resultBytes, subjects: []MemberID{actor, activationResultTarget(result)},
		})
	}
	return prepared, nil
}

// prepareSaveBeat validates one saving throw and marshals its beat. verb names
// the caller in every refusal — "record cast" for a spell's own gate, "record"
// for a concentration check ridden in on a strike — because a save refused
// under the wrong verb's name sends the reader to the wrong door.
func (e *Encounter) prepareSaveBeat(
	verb string, actor MemberID, save *CastSave, spell spellIdentityPayload,
) ([]byte, []MemberID, error) {
	if err := e.validateSaver(verb, save.Saver); err != nil {
		return nil, nil, err
	}
	savedBytes, err := prepareSavePayload(verb, save, spell)
	if err != nil {
		return nil, nil, err
	}
	subjects := []MemberID{actor}
	if save.Saver != actor {
		subjects = append(subjects, save.Saver)
	}
	return savedBytes, subjects, nil
}

// validateSaver checks membership before any other save facts are validated.
func (e *Encounter) validateSaver(verb string, saver MemberID) error {
	if saver == "" {
		return fmt.Errorf("%s: save saver: %w", verb, ErrNoMember)
	}
	if _, ok := e.members[saver]; !ok {
		return fmt.Errorf("%s: save saver %q: %w", verb, saver, ErrNotMember)
	}
	return nil
}

// prepareSavePayload validates the roll for a known saver and marshals its beat.
func prepareSavePayload(verb string, save *CastSave, source spellIdentityPayload) ([]byte, error) {
	if save.Ability == "" {
		return nil, fmt.Errorf("%s: save ability: %w", verb, ErrInvalidData)
	}
	if save.Roll < 1 || save.Roll > 20 {
		// The beat exists so a player can read the save that was made. A d20
		// that does not read 1-20 is not a save anybody rolled.
		return nil, fmt.Errorf("%s: save roll %d is not a d20: %w", verb, save.Roll, ErrInvalidData)
	}
	if save.DC < 1 {
		// A DC of zero is not a difficulty; it is a field nobody filled in.
		return nil, fmt.Errorf("%s: save dc %d: %w", verb, save.DC, ErrInvalidData)
	}
	if err := validateRecordedD20(save.Calculation, save.Roll, save.Total); err != nil {
		return nil, fmt.Errorf("%s: save calculation: %v: %w", verb, err, ErrInvalidData)
	}

	savedBytes, err := json.Marshal(savedPayload{
		Beat:        BeatSaved,
		Saver:       save.Saver,
		Ability:     save.Ability,
		Roll:        save.Roll,
		Total:       save.Total,
		DC:          save.DC,
		Succeeded:   save.Succeeded,
		Calculation: save.Calculation,
		Source:      source,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: saved payload: %w", verb, err)
	}
	return savedBytes, nil
}

// prepareWardedBeat validates and marshals one target's Sanctuary-style
// ward: the CASTER's own failed save against the warding caster's DC.
//
// NOT [Encounter.prepareSaveBeat] REUSED, deliberately: that helper's
// subjects assume the two parties in an ordinary recipient save (the actor
// and whoever saved, [savedPayload]'s own shape), and a ward has three —
// the caster who saved, the target it protected, and the caster who cast
// the ward — so its own subjects list is built here instead.
func (e *Encounter) prepareWardedBeat(
	verb string, actor, target MemberID, warded *WardedDetail, spell spellIdentityPayload,
) ([]byte, []MemberID, error) {
	if err := e.checkWardSource(verb, warded.Source); err != nil {
		return nil, nil, err
	}
	save := warded.Save
	if save.Saver == "" {
		return nil, nil, fmt.Errorf("%s: warded save saver: %w", verb, ErrNoMember)
	}
	// THE INVERSION IS THE WHOLE POINT OF A WARD: an ordinary [CastSave]'s
	// saver is the recipient, but here it is the ACTOR — the one whose
	// attempt the ward is testing, not the one it protects.
	if save.Saver != actor {
		return nil, nil, fmt.Errorf(
			"%s: warded save saver %q must be the actor %q: %w", verb, save.Saver, actor, ErrInvalidData)
	}
	if save.Ability == "" {
		return nil, nil, fmt.Errorf("%s: warded save ability: %w", verb, ErrInvalidData)
	}
	if save.Roll < 1 || save.Roll > 20 {
		return nil, nil, fmt.Errorf("%s: warded save roll %d is not a d20: %w", verb, save.Roll, ErrInvalidData)
	}
	if save.DC < 1 {
		return nil, nil, fmt.Errorf("%s: warded save dc %d: %w", verb, save.DC, ErrInvalidData)
	}
	if save.Succeeded {
		// A ward beat exists because the attempt was stopped. A save that
		// succeeded is not a fact this beat can carry without lying about
		// what happened next — that attempt proceeds through the ordinary
		// Save/Results path instead.
		return nil, nil, fmt.Errorf("%s: warded save succeeded: %w", verb, ErrInvalidData)
	}
	if err := validateRecordedD20(save.Calculation, save.Roll, save.Total); err != nil {
		return nil, nil, fmt.Errorf("%s: warded save calculation: %v: %w", verb, err, ErrInvalidData)
	}

	wardedBytes, err := json.Marshal(castWardedPayload{
		Beat: BeatCastWarded, Actor: actor, Target: target, Source: warded.Source, Spell: spell,
		Ability: save.Ability, Roll: save.Roll, Total: save.Total, DC: save.DC, Calculation: save.Calculation,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("%s: warded payload: %w", verb, err)
	}

	subjects := []MemberID{actor, target}
	if warded.Source != actor && warded.Source != target {
		subjects = append(subjects, warded.Source)
	}
	return wardedBytes, subjects, nil
}

// prepareConcentrationChecks validates and marshals one saved beat per check
// that held. verb names the caller in every refusal.
//
// actor is the member whose interaction asked for the checks, and is a subject
// of each beat for the same reason it is a subject of a break's: the roll
// happened because of what they did.
func (e *Encounter) prepareConcentrationChecks(
	verb string, actor MemberID, checks []ConcentrationCheck,
) ([]preparedActivationBeat, error) {
	if len(checks) == 0 {
		return nil, nil
	}

	prepared := make([]preparedActivationBeat, 0, len(checks))
	for i, check := range checks {
		if check.Spell.Ref == "" {
			return nil, fmt.Errorf("%s: concentration check %d spell ref: %w", verb, i, ErrInvalidData)
		}
		if check.Spell.Name == "" {
			return nil, fmt.Errorf("%s: concentration check %d spell name: %w", verb, i, ErrInvalidData)
		}
		// The one invariant that keeps the two lists disjoint. A failed
		// concentration check ends the spell, so a failure recorded as having
		// changed nothing is a break that went missing — and a missing break
		// is exactly the silent wrong this shape exists to prevent.
		if !check.Save.Succeeded {
			return nil, fmt.Errorf(
				"%s: concentration check %d did not succeed and so is a break, not a check: %w",
				verb, i, ErrInvalidData,
			)
		}

		spell := spellIdentityPayload{Ref: check.Spell.Ref, Name: check.Spell.Name}
		savedBytes, savedSubjects, saveErr := e.prepareSaveBeat(
			fmt.Sprintf("%s: concentration check %d", verb, i), actor, &checks[i].Save, spell,
		)
		if saveErr != nil {
			return nil, saveErr
		}
		prepared = append(prepared, preparedActivationBeat{
			payload:  savedBytes,
			subjects: savedSubjects,
		})
	}

	return prepared, nil
}

// prepareConcentrationBreaks validates and marshals every beat the supplied
// breaks produce, in train order: the failed check if there was one, then the
// break itself, then one status-ended result per address the spell was
// holding. verb names the caller in every refusal.
//
// It marshals and returns rather than appending, so a break refused for a
// missing reason or an unknown caster costs the caller nothing — the whole
// transaction is still validated before its first beat lands, which is the
// property that keeps a rejected input from leaving half a story behind.
//
// actor is the member whose interaction caused the breaks — the striker, or
// the caster of the spell being recorded — and NOT the concentrating member.
// It is a subject of every beat here because the break is a consequence of
// what they did, and a reader following their own log has to be able to see
// what their blow ended.
func (e *Encounter) prepareConcentrationBreaks(
	verb string, actor MemberID, breaks []ConcentrationBreak,
) ([]preparedActivationBeat, error) {
	if len(breaks) == 0 {
		return nil, nil
	}

	prepared := make([]preparedActivationBeat, 0, len(breaks)*2)
	for i, broken := range breaks {
		if broken.Caster == "" {
			return nil, fmt.Errorf("%s: concentration break %d caster: %w", verb, i, ErrNoMember)
		}
		if _, ok := e.members[broken.Caster]; !ok {
			return nil, fmt.Errorf(
				"%s: concentration break %d caster %q: %w", verb, i, broken.Caster, ErrNotMember,
			)
		}
		if broken.Spell.Ref == "" {
			return nil, fmt.Errorf("%s: concentration break %d spell ref: %w", verb, i, ErrInvalidData)
		}
		if broken.Spell.Name == "" {
			return nil, fmt.Errorf("%s: concentration break %d spell name: %w", verb, i, ErrInvalidData)
		}
		if broken.Reason == "" {
			return nil, fmt.Errorf("%s: concentration break %d reason: %w", verb, i, ErrInvalidData)
		}
		spell := spellIdentityPayload{Ref: broken.Spell.Ref, Name: broken.Spell.Name}

		if broken.Save != nil {
			savedBytes, savedSubjects, saveErr := e.prepareSaveBeat(verb, actor, broken.Save, spell)
			if saveErr != nil {
				return nil, saveErr
			}
			prepared = append(prepared, preparedActivationBeat{
				payload:  savedBytes,
				subjects: savedSubjects,
			})
		}

		endedBytes, marshalErr := json.Marshal(concentrationEndedPayload{
			Beat:        BeatConcentrationEnded,
			Caster:      broken.Caster,
			Spell:       spell,
			Reason:      broken.Reason,
			Description: broken.Description,
		})
		if marshalErr != nil {
			return nil, fmt.Errorf("%s: concentration break %d payload: %w", verb, i, marshalErr)
		}
		endedSubjects := []MemberID{actor}
		if broken.Caster != actor {
			endedSubjects = append(endedSubjects, broken.Caster)
		}
		prepared = append(prepared, preparedActivationBeat{
			payload:  endedBytes,
			subjects: endedSubjects,
		})

		for j, removed := range broken.Removed {
			// ONE KIND ONLY. Every other result kind carries something a
			// removal cannot mean — an amount, a description, a fresh
			// status — and a break that could smuggle one in would let a
			// caller write damage into a beat whose whole claim is that
			// nothing was rolled.
			if removed.Kind != ResultStatusEnded {
				return nil, fmt.Errorf(
					"%s: concentration break %d removed %d kind %q: %w",
					verb, i, j, removed.Kind, ErrInvalidData,
				)
			}
			resultPayload, validationErr := e.prepareActivationResult(
				fmt.Sprintf("%s: concentration break %d", verb, i), j, removed,
			)
			if validationErr != nil {
				return nil, validationErr
			}
			resultBytes, resultErr := json.Marshal(activationResultPayload{
				Beat:   BeatActivationResult,
				Actor:  actor,
				Result: resultPayload,
			})
			if resultErr != nil {
				return nil, fmt.Errorf(
					"%s: concentration break %d removed %d payload: %w", verb, i, j, resultErr,
				)
			}
			prepared = append(prepared, preparedActivationBeat{
				payload:  resultBytes,
				subjects: []MemberID{actor, activationResultTarget(removed)},
			})
		}
	}

	return prepared, nil
}

// deliveredDamage reports whether a cast delivered damage to one recipient —
// what makes the cast a boom ([noiseDamagingCast]).
func deliveredDamage(target CastTargetResult) bool {
	for _, result := range target.Results {
		if result.Kind == ResultDamageApplied {
			return true
		}
	}

	return false
}
