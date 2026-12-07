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
)

// ErrBadLanding is returned when a sender's moment cannot be landed: an
// unknown sender, a moment that sender does not declare, a creature or a
// subject that is not a member, a notice the sender does not hand, or a
// landing already in progress. Nothing was rolled and nothing was written.
var ErrBadLanding = errors.New("encounter: moment cannot be landed")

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

	// Open is this landing's "is this row open now", asked of a row's answer
	// beside the sender's own [Sender.Open]. Nil: open.
	Open func(answer json.RawMessage) bool

	// CommitWithoutRow is the sender's meaning of "no row" (G2): true commits
	// his step when the list it picks has no open row, false keeps the
	// world's retry rule.
	CommitWithoutRow bool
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
// LAND EXECUTES NOTHING IN THE WORLD: it opens no act, spends no clock, moves
// nobody and rolls only the die it is handed, and only when a row is
// eligible. The creature's facts are [Encounter.factsFor] (one view of what
// he knows, which the next slice makes the single door), with the landing's
// notices added.
//
// Errors: [ErrBadLanding] for a refusal before anything is rolled or written;
// [ErrNoRoller] when a row is eligible and no die was handed.
func (e *Encounter) Land(in *LandInput) (*LandOutput, error) {
	sender, bm, err := e.checkLanding(in)
	if err != nil {
		return nil, err
	}
	m := e.members[in.Creature]
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return &LandOutput{}, nil
	}
	facts, err := e.factsFor(in.Creature)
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
	now := uint64(e.clock.ToData().HighWater) //nolint:gosec // the world round is never negative
	mo := moment{sender: in.Sender, on: in.Moment, event: wakeEv{Subject: in.About}, now: now, about: in.About,
		picks: bm.Picks, notices: maps.Clone(in.Notices)}
	e.landing = &senderLanding{audience: slices.Clone(in.Audience)}
	defer func() { e.landing = nil }()
	got, err := e.landMoment(m, mo, &landWith{facts: facts, temper: m.Temper, die: die,
		judge: landJudge{sender: sender, open: in.Open}, commitWithoutRow: in.CommitWithoutRow, answer: true})
	if err != nil {
		return nil, fmt.Errorf("land: %w", err)
	}
	if got.pick == nil || got.pick.Entry < 0 {
		return &LandOutput{}, nil
	}
	if err := e.writeLandedAnswer(m, in, sender, got, now); err != nil {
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

	return sender, bm, nil
}

// landJudge is the sender's two answers about a candidate row, with this
// landing's own "open now" beside the sender's.
type landJudge struct {
	sender Sender
	open   func(json.RawMessage) bool
}

func (j landJudge) Open(row *behavior.Answer, facts behavior.Facts) bool {
	if !j.sender.Open(row, facts) {
		return false
	}
	return j.open == nil || j.open(slices.Clone(row.Host))
}

func (j landJudge) Kind(row *behavior.Answer) string { return j.sender.Kind(row) }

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
