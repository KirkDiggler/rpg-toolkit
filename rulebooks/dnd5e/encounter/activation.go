// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// ActivationIdentity names the rulebook ability that was activated. Ref and
// Name are required catalog facts carried as primitives; encounter validates
// their presence without interpreting what they mean.
type ActivationIdentity struct {
	Ref  string
	Name string
}

// ActivationResultKind names one closed result shape an activation may record.
type ActivationResultKind string

const (
	// ResultHealingApplied records actual healing after the owning sheet has
	// applied any rulebook clamp.
	ResultHealingApplied ActivationResultKind = "healing-applied"

	// ResultStabilized records instantaneous stabilization supplied by the
	// rulebook, without implying healing or a rolled death save.
	ResultStabilized ActivationResultKind = "stabilized"

	// ResultStatusGiven records a status given to a member.
	ResultStatusGiven ActivationResultKind = "status-given"

	// ResultStatusEnded records a status ended on a member.
	ResultStatusEnded ActivationResultKind = "status-ended"

	// ResultCapacityGranted records rulebook-authored capacity granted to a
	// member, such as additional movement.
	ResultCapacityGranted ActivationResultKind = "capacity-granted"

	// ResultDamageApplied records damage actually taken after the owning
	// sheet has applied any rulebook clamp.
	//
	// It is SHAPED EXACTLY LIKE healing and validated by the same law, down
	// to the required calculation whose Total equals Requested — a cantrip's
	// 1d4 is the same kind of fact as a Second Wind's 1d10, and the player is
	// owed the face either way. It lives with the other result kinds rather
	// than in the cast's own file because a result is a result: a feature
	// that deals damage records it through [Encounter.RecordActivation] and a
	// spell that deals damage records it through [Encounter.RecordCast],
	// through this one closed family.
	ResultDamageApplied ActivationResultKind = "damage-applied"

	// ResultMoved records a creature MOVED BY SOMETHING — pushed, pulled,
	// routed — with how far it actually went and what stopped it short.
	//
	// It is the projection of an imposed move, and it is a result rather than
	// a movement beat for the same reason damage is a result rather than a
	// damage beat: the walk itself already narrated every cell
	// ([Encounter.Direct], whose beats carry the cause), and THIS is the
	// cast's own account of what its effect achieved. A reader of the cast
	// should not have to correlate movement beats by hand to learn that the
	// blast moved somebody one cell instead of two.
	//
	// The distance and the blocker are the two facts a table asks for, and
	// they are exactly what [DirectOutput] returns. A zero distance is a real
	// outcome — a creature pinned against a wall is pushed nowhere — so it is
	// recorded rather than treated as nothing having happened.
	ResultMoved ActivationResultKind = "moved"
)

// StatusKey identifies one held status independent of who holds it: the
// status's canonical ref and the link it is held under.
//
// Link is the record this copy of the status is held under — a status's
// link, as the rulebook writes it (`cast:<act>/application/0`, a caster's
// `<caster>/concentration`, an area's told digest). It names no entity: who
// gave the status travels as a result's Giver. It is exact identity: empty
// names only a status held under no link and is never a wildcard.
//
// It is the one spelling of that pair in this module. [StatusAddress] embeds
// it to name a status on a member, and a [SeenStatus] carries it for what a
// sighted member was seen holding. Bare strings: this module learns no
// status ref and reads no link (law C1).
type StatusKey struct {
	StatusRef string `json:"status_ref"`
	Link      string `json:"link"`
}

// StatusAddress is the exact neutral identity of one status on one member:
// the member plus the [StatusKey]. The key's fields are promoted, so
// address.StatusRef and address.Link read directly, and the JSON is
// member_id, status_ref, link.
type StatusAddress struct {
	MemberID MemberID `json:"member_id"`
	StatusKey
}

// StabilizationDetail carries the authoritative life-state transition, unchanged
// hit points and resulting death-save progress. Before and After are required
// rulebook vocabulary, not encounter-owned enums. All values are carried verbatim;
// eligibility, counter resets and the meaning of stability belong to the rulebook.
// There is no roll or HP restoration in this result shape.
type StabilizationDetail struct {
	Before            string `json:"before"`
	After             string `json:"after"`
	HitPoints         int    `json:"hit_points"`
	Successes         int    `json:"successes"`
	Failures          int    `json:"failures"`
	SuccessesNeeded   int    `json:"successes_needed"`
	FailuresRemaining int    `json:"failures_remaining"`
	Stabilized        bool   `json:"stabilized"`
	Dead              bool   `json:"dead"`
}

// ActivationResult carries one result from a successful activation using only
// primitives this composition can persist without importing the root D&D event
// types that own the rule meaning.
//
// Every kind names a recipient: status kinds require Address while the
// others require Target. Damage also requires DamageType, which every other
// kind refuses. Healing and damage also require Ref and Name,
// carry the amount/requested/HP facts, and require a non-nil
// [RollCalculation] whose Total equals Requested — the roll trace IS the
// roll record, so one without it is not writable. Status-given requires
// Address and Name. Status-ended requires Address, Name, and Reason.
// Capacity-granted
// requires Description. Moved requires Target, Ref and Name, and carries the
// distance and the blocker. Fields outside a kind's shape — including a
// calculation on any non-healing/non-damage kind — are refused rather than silently
// discarded.
// Stabilized requires Target, Ref, Name and Stabilization; it refuses roll,
// healing, status and movement fields. Every other kind refuses Stabilization.
// Detail is optional on status-given and refused on every other kind.
// Giver and Given are optional on status-given and status-ended
// and refused on every other kind. Origin and Deepened are optional on
// status-given and refused on every other kind. Description is optional on
// status-ended (why it ended, in words).
//
// Numeric values are rulebook facts. Encounter validates the calculation's
// internal arithmetic and its pairing with Requested, and never checks or
// recomputes the rulebook's clamp: Amount, Before, and After are preserved
// exactly as supplied.
type ActivationResult struct {
	Kind ActivationResultKind

	// Target is the recipient for non-status results. Status results use
	// Address so member, status ref, and exact link cannot drift.
	Target  MemberID
	Address *StatusAddress
	Ref     string
	Name    string

	// Stabilization is required only for ResultStabilized. A pointer separates
	// absent detail from meaningful zero HP and cleared counters.
	Stabilization *StabilizationDetail

	Amount    int
	Requested int
	Before    int
	After     int

	// Calculation carries the sourced dice, ordered rerolls, modifiers, and
	// authoritative total behind a healing's or a damage's roll. Required for
	// ResultHealingApplied and ResultDamageApplied with Calculation.Total ==
	// Requested; forbidden on every other kind.
	Calculation *RollCalculation

	// DamageType is the rulebook damage type carried as the rulebook's own
	// primitive — "psychic" for Vicious Mockery. Required for
	// ResultDamageApplied and forbidden on every other kind.
	//
	// ONE TYPE FOR THE WHOLE RESULT, not one per component. Every damage this
	// stack deals today comes out of a single pool, and a per-component type
	// would be a shape invented for a use case nobody has: future-proofing
	// goes both ways, and the wrong guess is as expensive as no guess. A
	// spell that deals two types deals them as two results.
	DamageType string

	// Detail is the status instance's own detail. Optional on
	// ResultStatusGiven, forbidden on every other kind. It is free text
	// the rulebook wrote, carried unread; empty writes no key.
	Detail string

	// Giver is who gave the status a status result names, beside its
	// Address: the address's source is the record a telling names (a
	// status's link, "cast:<act>/application/0"), so who did it travels on
	// its own and no reader parses a link. Optional on
	// ResultStatusGiven and ResultStatusEnded, forbidden on every
	// other kind; carried unread, and empty writes no key.
	Giver string

	// Given is what the status a status result names was given with,
	// as a sighting row carries it ([SeenStatus.Given]): beside the
	// address, not in it, for the reason given there. It tells apart two
	// copies one member holds at one address (the animated armor's poison
	// and psychic immunity, no source; one link giving one status twice), so
	// a removal says which copy ended. Optional on ResultStatusGiven and
	// ResultStatusEnded, forbidden on every other kind; opaque here, and
	// empty writes no key.
	Given string

	// Origin is what gave the status a [ResultStatusGiven] names, and
	// Deepened is how deep the copy its recipient already held now runs.
	// Optional on ResultStatusGiven, forbidden on every other kind. Each is
	// a pointer so absent tells the truth: a nil Origin is an origin not
	// said, never "nothing gave it", and a nil Deepened is a giving that
	// put a copy on. Both are carried unread ([ResultOrigin],
	// [ResultDeepened]).
	Origin   *ResultOrigin
	Deepened *ResultDeepened

	// Description is the result's words. Required for
	// ResultCapacityGranted. Optional on ResultStatusEnded, where it is
	// why the status ended, in the words the rulebook wrote beside the
	// Reason id; it is shown as given and never branched on, and empty
	// writes no key. Forbidden on every other kind.
	Description string
	Reason      string

	// Moved is how many cells the creature actually travelled, and StoppedBy
	// is the phrase naming what ended the move short of what was paid for —
	// both exactly as [DirectOutput] reports them. Required shape for
	// [ResultMoved] and forbidden on every other kind.
	//
	// NEITHER IS REQUIRED TO BE NON-ZERO, and both zeros mean something. A
	// distance of zero is a creature pushed nowhere, which happens whenever
	// the fold refuses the very first cell. An empty StoppedBy is a move that
	// went the whole way and hit nothing, which is why the beat omits the key
	// rather than writing a blank one: a reader asking what got in the way
	// should find no answer rather than an empty one.
	Moved     int
	StoppedBy string
}

// ResultOrigin is what gave a status, as the rules tell it: Kind and ID are
// the rules' own origin (a kind such as a ref, a prop or a member, and its id,
// verbatim), and Link is the link of the held copy whose step gave it, so a
// giving an ending made pairs with that ending's result (its address's
// StatusRef and Link). Link is empty when a door gave it, or when the status
// that gave it is held under no link.
//
// Encounter reads none of it (law C1): it requires Kind and ID, because a
// half-said origin is a defect, and carries all three unread.
type ResultOrigin struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Link string `json:"link,omitempty"`
}

// ResultDeepened is what a giving did to a copy its recipient already held,
// when the status deepens rather than stacking: the counted resource the
// rules named and the count before and after the giving. Before equal to
// After is a giving at the copy's ceiling, which changed nothing.
//
// Resource is required: a deepening that names nothing it counted is a
// defect. Before and After are always written, so 0 is a stated 0 and never a
// missing key. Encounter holds no rule about the numbers (law C1).
type ResultDeepened struct {
	Resource string `json:"resource"`
	Before   int    `json:"before"`
	After    int    `json:"after"`
}

// RecordActivationInput is one successful activation transaction: the actor
// and ability, an optional selected target, and zero or more results in the
// exact synchronous order the rulebook produced them.
type RecordActivationInput struct {
	Actor               MemberID
	Target              MemberID
	Ability             ActivationIdentity
	Results             []ActivationResult
	Save                *CastSave
	ConcentrationChecks []ConcentrationCheck
	ConcentrationBreaks []ConcentrationBreak

	// Check is the check the activation made, or nil. Told as a [BeatChecked]
	// right after the activated beat, to the audience it states
	// ([ActivationCheck.ToldTo]).
	Check *ActivationCheck
}

// RecordActivationOutput reports where every transaction beat landed and any
// intel changes produced while noticing post-transaction consequences.
type RecordActivationOutput struct {
	Seqs        []uint64
	IntelDeltas map[MemberID]*IntelDelta
}

type preparedActivationBeat struct {
	payload  []byte
	subjects []MemberID

	// told is the beat's whole audience when fixedAudience is true, and empty
	// then means no viewer. A rulebook that states who hears a beat sets
	// both; every other construction leaves them zero and the default policy
	// ([Encounter.audienceFor]) answers.
	told          []MemberID
	fixedAudience bool

	// tableSeats, when set, tells the beat to these seats and to everyone who
	// sees one of them at the moment it is appended
	// ([Encounter.tableAudience]). Never set with fixedAudience.
	tableSeats []MemberID
}

type activatedPayload struct {
	Beat    string                    `json:"beat"`
	Actor   MemberID                  `json:"actor"`
	Ability activationIdentityPayload `json:"ability"`
	Target  MemberID                  `json:"target,omitempty"`
}

type activationIdentityPayload struct {
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

type activationResultPayload struct {
	Beat   string      `json:"beat"`
	Actor  MemberID    `json:"actor"`
	Result interface{} `json:"result"`
}

type healingAppliedPayload struct {
	Kind        ActivationResultKind `json:"kind"`
	Target      MemberID             `json:"target"`
	Amount      int                  `json:"amount"`
	Requested   int                  `json:"requested"`
	Before      int                  `json:"before"`
	After       int                  `json:"after"`
	Calculation *RollCalculation     `json:"calculation"`
	Ref         string               `json:"ref"`
	Name        string               `json:"name"`
}

type stabilizedPayload struct {
	Kind          ActivationResultKind `json:"kind"`
	Target        MemberID             `json:"target"`
	Ref           string               `json:"ref"`
	Name          string               `json:"name"`
	Stabilization StabilizationDetail  `json:"stabilization"`
}

type damageAppliedPayload struct {
	Kind        ActivationResultKind `json:"kind"`
	Target      MemberID             `json:"target"`
	Amount      int                  `json:"amount"`
	Requested   int                  `json:"requested"`
	Before      int                  `json:"before"`
	After       int                  `json:"after"`
	Calculation *RollCalculation     `json:"calculation"`
	Ref         string               `json:"ref"`
	Name        string               `json:"name"`
	DamageType  string               `json:"damage_type"`
}

type statusGivenPayload struct {
	Kind   ActivationResultKind `json:"kind"`
	Target MemberID             `json:"target"`
	Ref    string               `json:"ref"`
	Name   string               `json:"name"`
	Link   string               `json:"link,omitempty"`
	Detail string               `json:"detail,omitempty"`
	Giver  string               `json:"giver,omitempty"`
	Given  string               `json:"given,omitempty"`

	// Origin and Deepened are omitted when not said: a reader finds no
	// key, never an empty origin or a zero count standing for one.
	Origin   *ResultOrigin   `json:"origin,omitempty"`
	Deepened *ResultDeepened `json:"deepened,omitempty"`
}

type statusEndedPayload struct {
	Kind   ActivationResultKind `json:"kind"`
	Target MemberID             `json:"target"`
	Ref    string               `json:"ref"`
	Name   string               `json:"name"`
	Link   string               `json:"link,omitempty"`
	Reason string               `json:"reason"`
	Giver  string               `json:"giver,omitempty"`
	Given  string               `json:"given,omitempty"`

	// Description is why it ended, in words; omitted when none were given.
	Description string `json:"description,omitempty"`
}

type movedPayload struct {
	Kind   ActivationResultKind `json:"kind"`
	Target MemberID             `json:"target"`
	Ref    string               `json:"ref"`
	Name   string               `json:"name"`

	// Moved is never omitted: zero cells is a creature pushed nowhere, and a
	// beat that dropped the number would read as a push that never happened.
	// StoppedBy is omitted when nothing stopped it — see [ActivationResult.Moved].
	Moved     int    `json:"moved"`
	StoppedBy string `json:"stopped_by,omitempty"`
}

type capacityGrantedPayload struct {
	Kind        ActivationResultKind `json:"kind"`
	Target      MemberID             `json:"target"`
	Description string               `json:"description"`
}

// RecordActivation tells one activation as a train of one: its activated beat,
// its optional checked beat ([BeatChecked], told to the audience the check
// states), its optional save beat, one activation-result beat per result in result
// order, then its concentration checks and breaks, then the one standing
// consult, the observed-standing refresh and the actor's world-action price.
// It is [Encounter.RecordTrain] with a single [TrainUnit], and nothing else:
// the append-and-notice body is [Encounter.appendTrainAndNotice], the only one.
// A landing that tells more than one unit calls RecordTrain directly.
//
// Every beat is a subjectBeat tagged "outcome". The activation honestly names
// the actor and optional selected target as subjects; each result names the
// actor and affected target. audienceFor currently sends both classes to the
// full roster under the pinned pre-v1 policy. This verb neither reads intel nor
// adds activation-specific visibility.
//
// The entire input and every payload are validated before the first append, so
// an input rejection cannot leave a partial transaction in the story. A
// noticeDown error leaves the complete transaction appended in memory and
// returns no output; doc.go's caller rule applies: discard the encounter
// unsaved.
//
// Errors: ErrNilInput, ErrClosed, ErrNoMember (empty actor or result target),
// ErrNotMember (unknown actor, selected target or result target), ErrInvalidData (missing
// ability identity, unknown result kind, a missing/forbidden kind field, or a
// healing whose calculation is absent, structurally inconsistent, or whose
// Total does not equal the requested healing), an append error, or anything
// the Standing capability returns from noticeDown. A malformed check is
// refused as [Encounter.prepareCheckedBeat] says: ErrNoMember or ErrNotMember
// for its checker or a watcher, ErrInvalidData for everything else.
func (e *Encounter) RecordActivation(in *RecordActivationInput) (*RecordActivationOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("record activation: %w", ErrNilInput)
	}
	out, err := e.RecordTrain(&RecordTrainInput{Units: []TrainUnit{{Activation: in}}})
	if err != nil {
		return nil, err
	}
	landed := out.Units[0]
	seqs := append([]uint64{landed.Seq}, landed.FollowUpSeqs...)
	return &RecordActivationOutput{Seqs: seqs, IntelDeltas: out.IntelDeltas}, nil
}

// prepareActivation validates and marshals the complete transaction before the
// caller appends any of it. It is the validation/mutation boundary for
// RecordActivation, not merely a convenience split.
func (e *Encounter) prepareActivation(in *RecordActivationInput) ([]preparedActivationBeat, error) {
	if in == nil {
		return nil, fmt.Errorf("record activation: %w", ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("record activation: %w", ErrClosed)
	}
	if in.Actor == "" {
		return nil, fmt.Errorf("record activation: actor: %w", ErrNoMember)
	}
	if _, ok := e.members[in.Actor]; !ok {
		return nil, fmt.Errorf("record activation: actor %q: %w", in.Actor, ErrNotMember)
	}
	if in.Target != "" {
		if _, ok := e.members[in.Target]; !ok {
			return nil, fmt.Errorf("record activation: target %q: %w", in.Target, ErrNotMember)
		}
	}
	if in.Ability.Ref == "" {
		return nil, fmt.Errorf("record activation: ability ref: %w", ErrInvalidData)
	}
	if in.Ability.Name == "" {
		return nil, fmt.Errorf("record activation: ability name: %w", ErrInvalidData)
	}

	activationBytes, err := json.Marshal(activatedPayload{
		Beat:  BeatActivated,
		Actor: in.Actor,
		Ability: activationIdentityPayload{
			Ref:  in.Ability.Ref,
			Name: in.Ability.Name,
		},
		Target: in.Target,
	})
	if err != nil {
		return nil, fmt.Errorf("record activation: activated payload: %w", err)
	}
	activationSubjects := []MemberID{in.Actor}
	if in.Target != "" {
		activationSubjects = append(activationSubjects, in.Target)
	}
	follow, err := e.prepareActivationFollowUps("record activation", activationFollowUps{
		Actor: in.Actor, Ability: in.Ability, Results: in.Results, Save: in.Save,
		ConcentrationChecks: in.ConcentrationChecks, ConcentrationBreaks: in.ConcentrationBreaks,
	})
	if err != nil {
		return nil, err
	}
	prepared := make([]preparedActivationBeat, 0, len(follow)+2)
	prepared = append(prepared, preparedActivationBeat{
		payload:  activationBytes,
		subjects: activationSubjects,
	})
	if in.Check != nil {
		checked, checkErr := e.prepareCheckedBeat("record activation", in.Actor, in.Check)
		if checkErr != nil {
			return nil, checkErr
		}
		prepared = append(prepared, checked)
	}
	return append(prepared, follow...), nil
}

// activationFollowUps is what an activation tells behind its activated
// beat: the actor and ability they belong to, the save, the results, and
// the concentration checks and breaks.
type activationFollowUps struct {
	Actor               MemberID
	Ability             ActivationIdentity
	Results             []ActivationResult
	Save                *CastSave
	ConcentrationChecks []ConcentrationCheck
	ConcentrationBreaks []ConcentrationBreak
}

// prepareActivationFollowUps validates and marshals in's beats, in the
// order an activation tells them behind its activated beat: the save beat,
// one activation-result beat per result, the concentration checks, then the
// breaks. It is shared by [Encounter.RecordActivation] and
// [Encounter.TellActivationResults], so the same results land as the same
// beats either way. verb names the caller in every refusal.
func (e *Encounter) prepareActivationFollowUps(verb string, in activationFollowUps) ([]preparedActivationBeat, error) {
	prepared := make([]preparedActivationBeat, 0, len(in.Results)+1)
	if in.Save != nil {
		savedBytes, subjects, saveErr := e.prepareSaveBeat(verb, in.Actor, in.Save, spellIdentityPayload{Ref: in.Ability.Ref, Name: in.Ability.Name})
		if saveErr != nil {
			return nil, saveErr
		}
		prepared = append(prepared, preparedActivationBeat{payload: savedBytes, subjects: subjects})
	}

	for i, result := range in.Results {
		resultPayload, validationErr := e.prepareActivationResult(verb, i, result)
		if validationErr != nil {
			return nil, validationErr
		}
		resultBytes, marshalErr := json.Marshal(activationResultPayload{
			Beat:   BeatActivationResult,
			Actor:  in.Actor,
			Result: resultPayload,
		})
		if marshalErr != nil {
			return nil, fmt.Errorf("%s: result %d payload: %w", verb, i, marshalErr)
		}
		prepared = append(prepared, preparedActivationBeat{
			payload:  resultBytes,
			subjects: []MemberID{in.Actor, activationResultTarget(result)},
		})
	}

	checks, err := e.prepareConcentrationChecks(verb, in.Actor, in.ConcentrationChecks)
	if err != nil {
		return nil, err
	}
	breaks, err := e.prepareConcentrationBreaks(verb, in.Actor, in.ConcentrationBreaks)
	if err != nil {
		return nil, err
	}
	prepared = append(prepared, checks...)
	prepared = append(prepared, breaks...)

	return prepared, nil
}

// TellActivationResultsInput is what an activation told in an earlier call
// goes on to do in this one: the actor and ability it belongs to, and the
// save, results and concentration it brings, with
// [RecordActivationInput]'s meaning for each.
type TellActivationResultsInput struct {
	// Actor is the earlier activation's actor. Must be a current member.
	Actor MemberID
	// Ability is the earlier activation's ability; its Ref and Name are
	// required, and the save beat names it as the activation's does.
	Ability             ActivationIdentity
	Results             []ActivationResult
	Save                *CastSave
	ConcentrationChecks []ConcentrationCheck
	ConcentrationBreaks []ConcentrationBreak
}

// TellActivationResultsOutput reports where every beat landed, in append
// order, and any intel changes produced while noticing their consequences.
type TellActivationResultsOutput struct {
	Seqs        []uint64
	IntelDeltas map[MemberID]*IntelDelta
}

// TellActivationResults tells an activation's results with no activated
// beat: the beats [Encounter.RecordActivation] appends behind its activated
// beat (the save, one activation-result beat per result, the concentration
// checks, then the breaks), the same beats with the same payloads and the
// same audience, so a client groups them under the activation told before.
//
// A host uses it when results land in a later call than the activation
// they belong to: an activation taken and told in a call that then paused
// (a reaction's save waiting on the saver's own offer), whose save and
// damage land at the resume. Recording them with RecordActivation would
// tell the activation twice. It is not for an activation whose results
// land in the call it is taken in.
//
// Like [Encounter.TellConcentration], it shares the train's append-and-
// consult body with no unit beat: the world notices what it told once,
// and no world-action price is charged, since the activation's own call
// paid it.
//
// Errors: [ErrNilInput]; [ErrClosed]; [ErrNoMember] or [ErrNotMember] for
// the actor; [ErrInvalidData] for an ability with no ref or name, or
// nothing to tell; whatever the shared preparation refuses, under the verb
// name "tell activation results". Every refusal runs before anything is
// appended.
func (e *Encounter) TellActivationResults(in *TellActivationResultsInput) (*TellActivationResultsOutput, error) {
	const verb = "tell activation results"
	if in == nil {
		return nil, fmt.Errorf("%s: %w", verb, ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("%s: %w", verb, ErrClosed)
	}
	if in.Actor == "" {
		return nil, fmt.Errorf("%s: actor: %w", verb, ErrNoMember)
	}
	if _, ok := e.members[in.Actor]; !ok {
		return nil, fmt.Errorf("%s: actor %q: %w", verb, in.Actor, ErrNotMember)
	}
	if in.Ability.Ref == "" {
		return nil, fmt.Errorf("%s: ability ref: %w", verb, ErrInvalidData)
	}
	if in.Ability.Name == "" {
		return nil, fmt.Errorf("%s: ability name: %w", verb, ErrInvalidData)
	}
	if in.Save == nil && len(in.Results) == 0 && len(in.ConcentrationChecks) == 0 && len(in.ConcentrationBreaks) == 0 {
		return nil, fmt.Errorf("%s: nothing to tell: %w", verb, ErrInvalidData)
	}
	beats, err := e.prepareActivationFollowUps(verb, activationFollowUps{
		Actor: in.Actor, Ability: in.Ability, Results: in.Results, Save: in.Save,
		ConcentrationChecks: in.ConcentrationChecks, ConcentrationBreaks: in.ConcentrationBreaks,
	})
	if err != nil {
		return nil, err
	}
	landed, intelDeltas, err := e.appendTrainAndNotice(verb, []preparedUnit{{beats: beats}})
	if err != nil {
		return nil, err
	}
	return &TellActivationResultsOutput{Seqs: landed[0].FollowUpSeqs, IntelDeltas: intelDeltas}, nil
}

// prepareActivationResult validates one result and returns the payload shape
// its kind marshals as. verb names the caller in every refusal — "record
// activation" or "record cast" — because a spell's damage refused under the
// activation's name would send the reader to the wrong door.
func (e *Encounter) prepareActivationResult(
	verb string, index int, result ActivationResult,
) (interface{}, error) {
	switch result.Kind {
	case ResultHealingApplied, ResultDamageApplied, ResultStabilized,
		ResultStatusGiven, ResultStatusEnded, ResultCapacityGranted, ResultMoved:
	default:
		return nil, fmt.Errorf("%s: result %d kind %q: %w", verb, index, result.Kind, ErrInvalidData)
	}

	target := activationResultTarget(result)
	if target == "" {
		return nil, fmt.Errorf("%s: result %d target: %w", verb, index, ErrNoMember)
	}
	if _, ok := e.members[target]; !ok {
		return nil, fmt.Errorf("%s: result %d target %q: %w", verb, index, target, ErrNotMember)
	}
	// ONE GUARD RATHER THAN AN ARM APIECE. A damage type belongs to exactly
	// one kind, so the refusal is stated once, before the switch, and a kind
	// added later cannot quietly start accepting one by forgetting to say no.
	if result.Kind != ResultDamageApplied && result.DamageType != "" {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "damage type")
	}
	if result.Kind != ResultStabilized && result.Stabilization != nil {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "stabilization")
	}
	if result.Kind != ResultStatusGiven && result.Detail != "" {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "detail")
	}
	if result.Kind != ResultStatusGiven && result.Kind != ResultStatusEnded && result.Address != nil {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "status address")
	}
	if result.Kind != ResultStatusGiven && result.Kind != ResultStatusEnded && result.Giver != "" {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "giver")
	}
	if result.Kind != ResultStatusGiven && result.Kind != ResultStatusEnded && result.Given != "" {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "given")
	}
	if result.Kind != ResultStatusGiven && result.Origin != nil {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "origin")
	}
	if result.Kind != ResultStatusGiven && result.Deepened != nil {
		return nil, forbiddenActivationResultField(verb, index, result.Kind, "deepened")
	}
	// THE SAME GUARD POINTED THE OTHER WAY, and it is the half that is easy to
	// forget. Every kind but Moved refuses the move facts, stated once here so
	// a kind added later cannot quietly start accepting one — and so a damage
	// result somebody filled a distance into is refused rather than having the
	// number dropped on the floor, which would make a push vanish out of a
	// story that reported it.
	if result.Kind != ResultMoved {
		if field := moveFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
	}

	switch result.Kind {
	case ResultStabilized:
		if err := requireActivationIdentity(verb, index, result); err != nil {
			return nil, err
		}
		if result.Stabilization == nil || result.Stabilization.Before == "" || result.Stabilization.After == "" {
			return nil, fmt.Errorf("%s: result %d %s requires stabilization with before/after state: %w",
				verb, index, result.Kind, ErrInvalidData)
		}
		if field := rollFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
		if result.Description != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "description")
		}
		if result.Reason != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "reason")
		}
		return stabilizedPayload{
			Kind: result.Kind, Target: result.Target, Ref: result.Ref, Name: result.Name,
			Stabilization: *result.Stabilization,
		}, nil

	case ResultHealingApplied, ResultDamageApplied:
		if err := requireActivationIdentity(verb, index, result); err != nil {
			return nil, err
		}
		if result.Calculation == nil {
			return nil, fmt.Errorf(
				"%s: result %d %s requires a calculation: %w",
				verb, index, result.Kind, ErrInvalidData,
			)
		}
		if calcErr := ValidateRollCalculation(result.Calculation); calcErr != nil {
			return nil, fmt.Errorf(
				"%s: result %d %s calculation: %v: %w",
				verb, index, result.Kind, calcErr, ErrInvalidData,
			)
		}
		if result.Calculation.Total != result.Requested {
			return nil, fmt.Errorf(
				"%s: result %d %s calculation total %d does not equal the requested %d: %w",
				verb, index, result.Kind, result.Calculation.Total, result.Requested, ErrInvalidData,
			)
		}
		if result.Description != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "description")
		}
		if result.Reason != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "reason")
		}
		if result.Kind == ResultDamageApplied {
			if result.DamageType == "" {
				return nil, fmt.Errorf(
					"%s: result %d %s damage type: %w", verb, index, result.Kind, ErrInvalidData,
				)
			}
			return damageAppliedPayload{
				Kind: result.Kind, Target: result.Target,
				Amount: result.Amount, Requested: result.Requested,
				Before: result.Before, After: result.After,
				Calculation: result.Calculation,
				Ref:         result.Ref, Name: result.Name,
				DamageType: result.DamageType,
			}, nil
		}
		return healingAppliedPayload{
			Kind: result.Kind, Target: result.Target,
			Amount: result.Amount, Requested: result.Requested,
			Before: result.Before, After: result.After,
			Calculation: result.Calculation,
			Ref:         result.Ref, Name: result.Name,
		}, nil

	case ResultStatusGiven:
		if err := validateStatusResult(verb, index, result); err != nil {
			return nil, err
		}
		if field := rollFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
		if result.Description != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "description")
		}
		if result.Reason != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "reason")
		}
		if err := validateResultCause(verb, index, result); err != nil {
			return nil, err
		}
		return statusGivenPayload{
			Kind: result.Kind, Target: result.Address.MemberID,
			Ref: result.Address.StatusRef, Name: result.Name, Link: result.Address.Link,
			Detail: result.Detail, Giver: result.Giver, Given: result.Given,
			Origin: result.Origin, Deepened: result.Deepened,
		}, nil

	case ResultStatusEnded:
		if err := validateStatusResult(verb, index, result); err != nil {
			return nil, err
		}
		if result.Reason == "" {
			return nil, fmt.Errorf("%s: result %d %s reason: %w", verb, index, result.Kind, ErrInvalidData)
		}
		if field := rollFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
		// WORDS ALLOWED, NOT YET REQUIRED (rpg-project#2059). Every caller
		// that tells an ending today, this module's own area membership
		// among them, has no words to hand in; requiring them here would
		// refuse every ending until the rulebook words every reason.
		return statusEndedPayload{
			Kind: result.Kind, Target: result.Address.MemberID,
			Ref: result.Address.StatusRef, Name: result.Name,
			Link: result.Address.Link, Reason: result.Reason,
			Giver: result.Giver, Given: result.Given,
			Description: result.Description,
		}, nil

	case ResultMoved:
		if err := requireActivationIdentity(verb, index, result); err != nil {
			return nil, err
		}
		if field := rollFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
		if result.Description != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "description")
		}
		if result.Reason != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "reason")
		}
		return movedPayload{
			Kind: result.Kind, Target: result.Target,
			Ref: result.Ref, Name: result.Name,
			Moved: result.Moved, StoppedBy: result.StoppedBy,
		}, nil

	case ResultCapacityGranted:
		if result.Description == "" {
			return nil, fmt.Errorf("%s: result %d %s description: %w", verb, index, result.Kind, ErrInvalidData)
		}
		if result.Ref != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "ref")
		}
		if result.Name != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "name")
		}
		if field := rollFactsActivationResultField(result); field != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, field)
		}
		if result.Reason != "" {
			return nil, forbiddenActivationResultField(verb, index, result.Kind, "reason")
		}
		return capacityGrantedPayload{
			Kind: result.Kind, Target: result.Target, Description: result.Description,
		}, nil
	}

	panic("unreachable activation result kind")
}

func activationResultTarget(result ActivationResult) MemberID {
	if result.Address != nil {
		return result.Address.MemberID
	}
	return result.Target
}

func validateStatusResult(verb string, index int, result ActivationResult) error {
	if result.Address == nil {
		return fmt.Errorf("%s: result %d %s address: %w", verb, index, result.Kind, ErrInvalidData)
	}
	if result.Target != "" {
		return forbiddenActivationResultField(verb, index, result.Kind, "target outside address")
	}
	if result.Ref != "" {
		return forbiddenActivationResultField(verb, index, result.Kind, "ref outside address")
	}
	if result.Address.StatusRef == "" {
		return fmt.Errorf("%s: result %d %s status ref: %w", verb, index, result.Kind, ErrInvalidData)
	}
	if _, err := core.ParseString(result.Address.StatusRef); err != nil {
		return fmt.Errorf("%s: result %d %s status ref %q: %v: %w",
			verb, index, result.Kind, result.Address.StatusRef, err, ErrInvalidData)
	}
	if result.Name == "" {
		return fmt.Errorf("%s: result %d %s name: %w", verb, index, result.Kind, ErrInvalidData)
	}
	return nil
}

// validateResultCause refuses a half-said cause on a giving: an origin with
// no kind or no id, or a deepening that names no resource. Either absent is
// allowed and means not said.
func validateResultCause(verb string, index int, result ActivationResult) error {
	if o := result.Origin; o != nil {
		if o.Kind == "" {
			return fmt.Errorf("%s: result %d %s origin kind: %w", verb, index, result.Kind, ErrInvalidData)
		}
		if o.ID == "" {
			return fmt.Errorf("%s: result %d %s origin id: %w", verb, index, result.Kind, ErrInvalidData)
		}
	}
	if d := result.Deepened; d != nil && d.Resource == "" {
		return fmt.Errorf("%s: result %d %s deepened resource: %w", verb, index, result.Kind, ErrInvalidData)
	}
	return nil
}

func requireActivationIdentity(verb string, index int, result ActivationResult) error {
	if result.Ref == "" {
		return fmt.Errorf("%s: result %d %s ref: %w", verb, index, result.Kind, ErrInvalidData)
	}
	if result.Name == "" {
		return fmt.Errorf("%s: result %d %s name: %w", verb, index, result.Kind, ErrInvalidData)
	}
	return nil
}

// rollFactsActivationResultField names the first roll fact a result with no
// roll behind it — every kind but healing and damage — may not carry: the calculation trace, then the healing's numeric
// facts. Calculation is a pointer, so its PRESENCE is what is detected; the
// numeric facts are plain ints, so what is detected (and refused) is a
// NON-ZERO value — a zero is indistinguishable from an absent field here and
// is not refused by these scalar checks.
func rollFactsActivationResultField(result ActivationResult) string {
	if result.Calculation != nil {
		return "calculation"
	}
	switch {
	case result.Amount != 0:
		return "amount"
	case result.Requested != 0:
		return "requested"
	case result.Before != 0:
		return "before"
	case result.After != 0:
		return "after"
	default:
		return ""
	}
}

// moveFactsActivationResultField names the first move fact a result with no
// move behind it — every kind but [ResultMoved] — may not carry.
//
// Both are scalars with meaningful zeros, so what is detected is a NON-ZERO
// value: a zero distance and an empty blocker are indistinguishable from absent
// fields here and are not refused. That is [rollFactsActivationResultField]'s
// own limitation and it is the same trade — the alternative is a pointer per
// fact, which buys a refusal nobody has needed at the cost of every caller
// taking an address.
func moveFactsActivationResultField(result ActivationResult) string {
	switch {
	case result.Moved != 0:
		return "moved"
	case result.StoppedBy != "":
		return "stopped by"
	default:
		return ""
	}
}

func forbiddenActivationResultField(verb string, index int, kind ActivationResultKind, field string) error {
	return fmt.Errorf("%s: result %d %s forbids %s: %w", verb, index, kind, field, ErrInvalidData)
}
