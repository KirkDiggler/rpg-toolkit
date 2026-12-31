// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
)

// checked.go is A CHECK AN ACTIVATION MADE (rpg-project#2028): the roll a
// rulebook made inside one activation — a Hide's Stealth, a Medicine check at a
// dying ally's side — told as its own beat in the activation's train, between
// the activated beat and what the check caused.
//
// THIS MODULE KNOWS NO SKILL. The skill is an opaque word, the pass and every
// verdict are the rulebook's rulings recorded as given (never recomputed from
// a total and a DC, [CastSave]'s rule), and who should read the number is the
// caller's to state ([CheckAudience]). What this module adds is the one thing
// it owns: who holds whom. A verdict names its watcher only to a checker who
// holds that watcher live ([Encounter.nameIfHeld], the law [BeatSnuck] keeps).

// BeatChecked is the "beat" value of the story beat that records a check an
// activation made: `{checker, skill, roll, total, calculation, dc | verdicts,
// passed}`. Appended right after [BeatActivated], before any save or result
// beat, so a reader sees the roll before what it caused. Its audience is
// [ActivationCheck.ToldTo].
//
// A verdict against a watcher the checker holds live reads
// `{watcher, dc, beaten}`; a verdict against one she does not is not told at
// all. Even a bare entry would tell her how many creatures she cannot see
// judged her and where each falls in the rulebook's order, which are facts
// about them; passed is everything she is owed. The record keeps the full
// verdicts for the host. So a failed check whose every told verdict is beaten
// lets her infer that something she cannot see caught her: intended, as at
// the table.
//
// EXPORTED BECAUSE A DECODER READS IT.
const BeatChecked = "checked"

// CheckAudience is who a check's beat is told to, as the caller states it. The
// audience belongs to the USE, not to the check: a Hide's Stealth is the
// hider's alone, a Medicine check at an ally's side is the table's. This
// module allows exactly the two answers below and refuses every other value,
// the empty one included: an unstated audience must not fall through to
// everyone.
type CheckAudience string

const (
	// CheckToldChecker tells the beat to the checker alone. The only audience
	// a check against watchers ([ActivationCheck.Verdicts]) may have.
	CheckToldChecker CheckAudience = "checker"

	// CheckToldTable tells the beat under the default policy
	// ([Encounter.audienceFor]) with the checker as its subject — the policy
	// every activation beat has. A table check carries one DC and no
	// verdicts: a verdict names a creature, and the table is not owed the
	// names of creatures only some of it can see.
	CheckToldTable CheckAudience = "table"
)

// ActivationCheck is one check an activation made, as the rulebook rolled and
// ruled it. Carried on [RecordActivationInput.Check].
//
// It is against EXACTLY ONE of a fixed DC (a lock's, a dying creature's 10) or
// a list of watchers each with its own DC (a Hide against every watcher's
// passive Perception).
type ActivationCheck struct {
	// Checker is the member who rolled. Required, and it must be the
	// activation's actor: an activation tells its own actor's check.
	Checker MemberID

	// Skill is the rulebook's word for what was checked ("stealth"). Opaque:
	// required, matched by nobody here.
	Skill string

	// ToldTo is who reads the beat. Required; see [CheckAudience].
	ToldTo CheckAudience

	// Roll is the d20 as rolled and Total the number it reached. Both must
	// agree with Calculation, which is required — the same law a save's roll
	// keeps.
	Roll        int
	Total       int
	Calculation *RollCalculation

	// DC is the fixed number the total was against. Set exactly when
	// Verdicts is empty.
	DC int

	// Verdicts is the check against each watcher, in the rulebook's order.
	// Set exactly when DC is zero; never with [CheckToldTable].
	Verdicts []CheckVerdict

	// Passed is the rulebook's ruling on the check as a whole. Recorded as
	// given, never recomputed.
	Passed bool
}

// CheckVerdict is a check against one watcher.
type CheckVerdict struct {
	// Watcher is the member the check was against. Required, a member, never
	// the checker, never twice in one check.
	Watcher MemberID

	// DC is the number the watcher set, at least 1.
	DC int

	// Beaten is the rulebook's ruling: true when the checker beat this
	// watcher. Recorded as given, never recomputed.
	Beaten bool
}

type checkedPayload struct {
	Beat        string                  `json:"beat"`
	Checker     MemberID                `json:"checker"`
	Skill       string                  `json:"skill"`
	Roll        int                     `json:"roll"`
	Total       int                     `json:"total"`
	Calculation *RollCalculation        `json:"calculation"`
	DC          int                     `json:"dc,omitempty"`
	Verdicts    []checkedVerdictPayload `json:"verdicts,omitempty"`
	Passed      bool                    `json:"passed"`
}

// checkedVerdictPayload is a verdict as the checker reads it: a watcher she
// holds live, named with its DC. A verdict against one she cannot see is not
// told.
type checkedVerdictPayload struct {
	Watcher MemberID `json:"watcher,omitempty"`
	DC      int      `json:"dc,omitempty"`
	Beaten  bool     `json:"beaten"`
}

// prepareCheckedBeat validates check for an activation by actor and returns
// its prepared beat.
//
// Whom the checker holds live is read here, before the first append of the
// train, and that is the moment the beat is told: a train refreshes no sight
// between its units (the one refresh runs after its last,
// [Encounter.appendTrainAndNotice]), so nothing a train lands before this
// beat can change what the checker holds. It is also the moment the check was
// made — she rolled against the creatures she could see then — and before
// anything the check causes.
func (e *Encounter) prepareCheckedBeat(verb string, actor MemberID, check *ActivationCheck) (preparedActivationBeat, error) {
	if err := e.validateCheck(verb, actor, check); err != nil {
		return preparedActivationBeat{}, err
	}
	payload := checkedPayload{
		Beat: BeatChecked, Checker: check.Checker, Skill: check.Skill,
		Roll: check.Roll, Total: check.Total, Calculation: check.Calculation,
		DC: check.DC, Passed: check.Passed,
	}
	for _, verdict := range check.Verdicts {
		named, err := e.nameIfHeld(check.Checker, verdict.Watcher)
		if err != nil {
			return preparedActivationBeat{}, fmt.Errorf("%s: checked beat: %w", verb, err)
		}
		if named == "" {
			continue // a watcher she cannot see is not told at all
		}
		payload.Verdicts = append(payload.Verdicts,
			checkedVerdictPayload{Watcher: named, DC: verdict.DC, Beaten: verdict.Beaten})
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return preparedActivationBeat{}, fmt.Errorf("%s: checked payload: %w", verb, err)
	}
	beat := preparedActivationBeat{payload: out, subjects: []MemberID{check.Checker}}
	if check.ToldTo == CheckToldChecker {
		beat.told, beat.fixedAudience = []MemberID{check.Checker}, true
	}
	return beat, nil
}

// validateCheck refuses a check this module cannot tell honestly. Membership
// is checked first, so an unknown member reads as one whatever else is wrong.
func (e *Encounter) validateCheck(verb string, actor MemberID, check *ActivationCheck) error {
	if check.Checker == "" {
		return fmt.Errorf("%s: check checker: %w", verb, ErrNoMember)
	}
	if _, ok := e.members[check.Checker]; !ok {
		return fmt.Errorf("%s: check checker %q: %w", verb, check.Checker, ErrNotMember)
	}
	for i, verdict := range check.Verdicts {
		if verdict.Watcher == "" {
			return fmt.Errorf("%s: check verdict %d watcher: %w", verb, i, ErrNoMember)
		}
		if _, ok := e.members[verdict.Watcher]; !ok {
			return fmt.Errorf("%s: check verdict %d watcher %q: %w", verb, i, verdict.Watcher, ErrNotMember)
		}
	}
	if check.Checker != actor {
		return fmt.Errorf("%s: check checker %q is not the actor %q: %w", verb, check.Checker, actor, ErrInvalidData)
	}
	if check.Skill == "" {
		return fmt.Errorf("%s: check skill: %w", verb, ErrInvalidData)
	}
	switch check.ToldTo {
	case CheckToldChecker, CheckToldTable:
	default:
		return fmt.Errorf("%s: check told to %q: %w", verb, check.ToldTo, ErrInvalidData)
	}
	if err := validateRecordedD20(check.Calculation, check.Roll, check.Total); err != nil {
		return fmt.Errorf("%s: check calculation: %v: %w", verb, err, ErrInvalidData)
	}
	switch {
	case check.DC != 0 && len(check.Verdicts) > 0:
		return fmt.Errorf("%s: check has both a dc and verdicts: %w", verb, ErrInvalidData)
	case len(check.Verdicts) == 0 && check.DC < 1:
		// A check against nothing is a field nobody filled in.
		return fmt.Errorf("%s: check dc %d and no verdicts: %w", verb, check.DC, ErrInvalidData)
	case len(check.Verdicts) > 0 && check.ToldTo == CheckToldTable:
		return fmt.Errorf("%s: a check told to the table names no watchers: %w", verb, ErrInvalidData)
	}
	seen := make(map[MemberID]bool, len(check.Verdicts))
	for i, verdict := range check.Verdicts {
		if verdict.DC < 1 {
			return fmt.Errorf("%s: check verdict %d dc %d: %w", verb, i, verdict.DC, ErrInvalidData)
		}
		if verdict.Watcher == check.Checker {
			return fmt.Errorf("%s: check verdict %d: the watcher is the checker: %w", verb, i, ErrInvalidData)
		}
		if seen[verdict.Watcher] {
			return fmt.Errorf("%s: check verdict %d: watcher %q twice: %w", verb, i, verdict.Watcher, ErrInvalidData)
		}
		seen[verdict.Watcher] = true
	}
	return nil
}
