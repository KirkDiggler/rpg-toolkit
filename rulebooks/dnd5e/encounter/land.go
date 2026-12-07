// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// ErrBadLanding is returned when a sender's moment cannot be landed: an
// unknown sender, a moment that sender does not declare, a creature or a
// subject that is not a member, a notice the sender does not hand, or a
// landing already in progress. Nothing was rolled and nothing was written.
var ErrBadLanding = errors.New("encounter: moment cannot be landed")

// ErrCannotStep is returned, beside [ErrBadLanding], when the creature a moment
// lands on cannot step: he is down, or in a fight and off the world's clock.
// It tells a host "he cannot act" from a landing that was malformed (an unknown
// sender, a moment the sender does not declare, a creature that is no member),
// which are [ErrBadLanding] alone. Nothing was rolled or written.
var ErrCannotStep = errors.New("encounter: the creature cannot step")

// LandInput is one moment a sender lands on one creature.
type LandInput struct {
	// Creature is who the moment lands on; Sender and Moment say whose it is.
	Creature MemberID
	Sender   SenderName
	Moment   machine.Beat

	// About is who the moment is about; empty for nobody. A step's `noted:`
	// guard reads what he has noted about this one.
	About MemberID

	// Notices are numbers the sender hands him for this landing only, added to
	// his own view, never in place of it. Each name must be one the sender
	// declares ([Sender.Notices]).
	Notices map[string]int

	// Die is the sender's die. Required only when a row is eligible.
	Die dice.Roller

	// Audience is who is told what this landing writes: the state change and
	// the answered entry. Nil is the record only (rpg-project#1583, G3).
	Audience []MemberID
}

// LandOutput is what his machine picked, unread.
type LandOutput struct {
	// Answered is false when nothing was picked: no routine listens, the
	// firing step picks nothing, or no row was open.
	Answered bool

	// Answer is the picked row's answer exactly as the sender wrote it; nil
	// when Answered is false. The encounter has not read it, and has carried
	// nothing out.
	Answer json.RawMessage
}

// senderLanding is the state of a landing in progress.
type senderLanding struct{ audience []MemberID }

// landingAudience is who a state change is told to: the landing's audience
// while one is in progress, else the world's.
func (e *Encounter) landingAudience(world []MemberID) []MemberID {
	if e.landing != nil {
		return e.landing.audience
	}
	return world
}

// Land lands one moment of a registered sender on a creature. His machine
// steps (transitions fire, his state may change) and the firing step may pick
// one row from a list that answers to that sender; the row's answer comes
// back unread, and the sender carries it out by its own rules.
//
// WHEN TWO OF HIS ROUTINES LISTEN FOR THE MOMENT, the composer's first answers
// (the order they were bound) and the other's progress is kept; one landing
// yields one answer. THE ANSWER IS THE SAME JSON VALUE the sender wrote, not
// its bytes: whitespace is compacted when the row is seated, before Land.
//
// LAND EXECUTES NOTHING IN THE WORLD: it opens no act, spends no clock, moves
// nobody and rolls only the die it is handed, and only when a row is
// eligible. The creature's facts are [Encounter.viewFacts], the one view of
// what he knows every door reads, with the landing's notices added to it and
// never in place of it.
//
// A creature the world would not step is refused: one down, and one in a fight
// (off the world's clock).
//
// Every landing writes a record-only decide trace saying which way it went
// (answered, no open row, no step picked, no routine); the sender is told only
// whether there was an answer.
//
// Errors: [ErrBadLanding] for a refusal before anything is rolled or written
// ([ErrCannotStep] too, when the creature is down or in a fight);
// [ErrNoRoller] when a row is eligible and no die was handed.
func (e *Encounter) Land(in *LandInput) (*LandOutput, error) {
	sender, bm, err := e.checkLanding(in)
	if err != nil {
		return nil, err
	}
	m := e.members[in.Creature]
	now := uint64(e.clock.ToData().HighWater) //nolint:gosec // the world round is never negative
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return &LandOutput{}, e.traceLanding(m, in, now, landNoRoutine, nil)
	}
	facts, err := e.viewFacts(m)
	if err != nil {
		return nil, fmt.Errorf("land: %w", err)
	}
	facts.Numbers = maps.Clone(facts.Numbers)
	if facts.Numbers == nil && len(in.Notices) > 0 {
		facts.Numbers = map[string]int{}
	}
	maps.Copy(facts.Numbers, in.Notices)

	var die behavior.Die
	if in.Die != nil {
		die = in.Die
	}
	mo := moment{sender: in.Sender, on: in.Moment, event: wakeEv{Subject: in.About}, now: now, about: in.About,
		picks: bm.Picks, stepStands: bm.StepStands, notices: maps.Clone(in.Notices)}
	e.landing = &senderLanding{audience: slices.Clone(in.Audience)}
	defer func() { e.landing = nil }()
	got, err := e.landMoment(m, mo, &landWith{facts: facts, temper: m.Temper, die: die,
		judge: sender, answer: true})
	if err != nil {
		return nil, fmt.Errorf("land: %w", err)
	}
	switch {
	case got.pick != nil && got.pick.Entry < 0:
		return &LandOutput{}, e.traceLanding(m, in, now, landNoOpenRow, got.outcomes)
	case got.pick == nil:
		return &LandOutput{}, e.traceLanding(m, in, now, landNoStep, got.outcomes)
	}
	if err := e.writeLandedAnswer(m, in, sender, got, now); err != nil {
		return nil, err
	}
	if err := e.traceLanding(m, in, now, landAnswered, got.outcomes); err != nil {
		return nil, err
	}

	return &LandOutput{Answered: true, Answer: slices.Clone(got.pick.Answer.Host)}, nil
}

// checkLanding refuses a landing that cannot happen, before anything is
// rolled or written.
func (e *Encounter) checkLanding(in *LandInput) (Sender, BeatWord, error) {
	if in == nil {
		return nil, BeatWord{}, ErrNilInput
	}
	sender, known := e.senders[in.Sender]
	if !known || in.Sender == SenderWorld {
		return nil, BeatWord{}, fmt.Errorf("land: %q is not a sender this encounter was given (the world lands its own moments): %w", in.Sender, ErrBadLanding)
	}
	bm, declared := momentOf(sender, string(in.Moment))
	if !declared {
		return nil, BeatWord{}, fmt.Errorf("land: %q is not a moment of the sender %q: %w", in.Moment, in.Sender, ErrBadLanding)
	}
	if _, ok := e.members[in.Creature]; !ok {
		return nil, BeatWord{}, fmt.Errorf("land: creature %q: %w: %w", in.Creature, ErrNotMember, ErrBadLanding)
	}
	if in.About != "" {
		if _, ok := e.members[in.About]; !ok {
			return nil, BeatWord{}, fmt.Errorf("land: the moment is about %q: %w: %w", in.About, ErrNotMember, ErrBadLanding)
		}
	}
	for name := range in.Notices {
		if strings.TrimSpace(name) == "" {
			return nil, BeatWord{}, fmt.Errorf("land: a notice has no name: %w", ErrBadLanding)
		}
		if !slices.Contains(sender.Notices(), name) {
			return nil, BeatWord{}, fmt.Errorf("land: %q is not a number the sender %q hands: %w", name, in.Sender, ErrBadLanding)
		}
	}
	if e.landing != nil {
		return nil, BeatWord{}, fmt.Errorf("land: a landing is already in progress: %w", ErrBadLanding)
	}
	// THE WORLD'S OWN RULE for whose machine steps: one off the world's clock
	// (in a fight) or down does not step, so a sender's moment does not step
	// him either ([Encounter.reactAsOpportunity]).
	on, err := e.onWorldClock(in.Creature)
	if err != nil {
		return nil, BeatWord{}, fmt.Errorf("land: %w", err)
	}
	if !on {
		return nil, BeatWord{}, fmt.Errorf("land: creature %q is in a fight, off the world's clock, so his machine does not step: %w: %w", in.Creature, ErrCannotStep, ErrBadLanding)
	}
	down, err := e.downNow()
	if err != nil {
		return nil, BeatWord{}, fmt.Errorf("land: %w", err)
	}
	if down[in.Creature] {
		return nil, BeatWord{}, fmt.Errorf("land: creature %q is down, so his machine does not step: %w: %w", in.Creature, ErrCannotStep, ErrBadLanding)
	}

	return sender, bm, nil
}

// writeLandedAnswer writes the answered entry for a landing's pick: the
// table's symbols (record only), then the pick's arithmetic with the sender,
// the moment and the sender's folded words, told to the landing's audience.
func (e *Encounter) writeLandedAnswer(m *memberRecord, in *LandInput, sender Sender, got landed, at uint64) error {
	chosen := qualifiedPick(got.pick, got.instance)
	bound := m.behaviors.input.Instances[m.behaviors.byID[got.instance]]
	if err := e.describeTable(in.Creature, "", chosen.Key, bound.Instance.Table[got.pick.Key], m.Temper, at); err != nil {
		return fmt.Errorf("land: %w", err)
	}
	state, err := m.behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: got.instance})
	if err != nil {
		return fmt.Errorf("land: %w", err)
	}
	words, err := sender.Words(&RowWordsInput{Row: &got.pick.Answer, Who: "the creature", Actor: "the one who acted"})
	if err != nil {
		return fmt.Errorf("land: %w", err)
	}
	by := answeredBy{creature: in.Creature, numbers: in.Notices, sender: in.Sender, moment: string(in.Moment),
		words: words.Folded, about: in.About,
		source: &answerSource{Routine: got.instance, State: state.State, List: got.pick.Key}}
	if err := e.appendAnsweredPayload(answeredBeatBody(by, chosen), slices.Clone(in.Audience), at); err != nil {
		return fmt.Errorf("land: %w", err)
	}

	return nil
}

// What a landing came to, said in its record-only trace. The sender never
// learns which of the no-answer cases it was: [LandOutput] is a bool and the
// answer.
const (
	landAnswered  = "answered"
	landNoOpenRow = "no_open_row"
	landNoStep    = "no_step_picked"
	landNoRoutine = "no_routine"
)

// traceLanding writes the landing's record-only decide trace, as the world
// writes one for a decision ([Encounter.appendBehaviorDecision]), saying which
// way it went and which sender's moment it was. A creature bound to no routine
// has no configuration to describe, so its trace carries none.
func (e *Encounter) traceLanding(m *memberRecord, in *LandInput, now uint64, result string, outcomes []behavior.InstanceOutcome) error {
	landing := map[string]any{"sender": string(in.Sender), "moment": string(in.Moment), "about": string(in.About), "result": result}
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		payload, err := json.Marshal(map[string]any{"beat": BeatBehaviorDecision, "schema": 1, "member": string(m.ID), //nolint:goconst // the record's own field names
			"operation": behaviorTraceLand, "on": string(in.Moment), "now": now, //nolint:goconst // the record's own field names
			"outcomes": []any{}, "landing": landing})
		if err != nil {
			return fmt.Errorf("land: trace: %w", err)
		}
		if _, err := e.appendBeat(&record.AppendInput{At: now, Tags: map[string]string{"tag": BeatBehaviorDecision}, Payload: payload}); err != nil { //nolint:goconst // the record tag, as everywhere
			return fmt.Errorf("land: trace: %w", err)
		}
		return nil
	}
	_, err := e.appendBehaviorDecision(&behaviorDecisionRecordInput{member: m, landing: landing,
		trace: &behaviorDecisionTrace{on: in.Moment, now: now, operation: behaviorTraceLand, outcomes: outcomes}})
	if err != nil {
		return fmt.Errorf("land: trace: %w", err)
	}
	return nil
}
