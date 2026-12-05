// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// ErrNoAnswer is what [Encounter.AnswerNow] returns when the creature has no
// answer under the key: no rows at all, or none eligible. It wraps
// [behavior.ErrSilent], and a caller treats it as "no answer". This composition
// never fills one in: what a caller does without an answer is the caller's.
var ErrNoAnswer = fmt.Errorf("encounter: the creature has no answer under that key: %w", behavior.ErrSilent)

// AnswerNowInput is the question [Encounter.AnswerNow] answers.
type AnswerNowInput struct {
	// Creature is the member whose answer table is asked.
	Creature MemberID

	// Key is the trigger asked under, [AnswerTable] for how a seat plays.
	Key AnswerKey

	// Die is the CALLER's die. The encounter rolls nothing itself: a caller
	// that already holds a verb's dice hands the same ones through.
	Die dice.Roller

	// Numbers are the numbers the asker hands this ask, by name: what a row's
	// `number` condition reads (rpg-project#1569). THIS ASK'S ONLY: they are
	// never stored, never saved and never read by another pick, so a `time`
	// pick or a spoken answer holds none and a `number` row there is false.
	// The encounter knows no name's meaning; a blank name is refused.
	Numbers map[string]int
}

// AnswerNowOutput is the picked row's word and what it names.
type AnswerNowOutput struct {
	// Word is the picked row's word as an author writes it ("play").
	Word string

	// Value is what the word names: the way, for `play`.
	Value string
}

// AnswerNow picks from the creature's answer table under a key, with the
// caller's die, and TELLS NOBODY: the same pick as an answer to a spoken line,
// without its told beat and without anything the pick would do. The one thing
// it writes is a record-only `answered` beat (an empty audience), so the
// author's record shows what was chosen; no member's story holds it.
//
// IT ADDS NO BEHAVIOUR OF ITS OWN. A creature with no rows under the key, or
// none eligible, is [ErrNoAnswer]; the caller decides what no answer means.
// The creature's rows are those its bound behaviors carry under the key, in the
// order they are bound. Weights, conditions and nested groups work exactly as
// for a spoken answer:
// the pick is [behavior.Pick], read with the creature's temperament and facts.
func (e *Encounter) AnswerNow(in *AnswerNowInput) (*AnswerNowOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("answer now: %w", ErrNilInput)
	}
	if in.Die == nil {
		return nil, fmt.Errorf("answer now: a die is required: %w", ErrNilInput)
	}
	// IT ANSWERS ONE KEY. Any other key would pick a row nothing acts on and
	// write a beat saying it did, so it is refused before the pick.
	if in.Key != AnswerTable {
		return nil, fmt.Errorf("answer now: this door answers the %q key, and %q was asked: %w",
			AnswerTable, in.Key, ErrBadAnswer)
	}
	creature, ok := e.members[in.Creature]
	if !ok {
		return nil, fmt.Errorf("answer now: %q is not a member of this encounter: %w", in.Creature, ErrNotMember)
	}
	for name := range in.Numbers {
		if name == "" {
			return nil, fmt.Errorf("answer now: a handed number has no name: %w", ErrBadAnswer)
		}
	}
	rows, sources, err := answerRows(creature, in.Key)
	if err != nil {
		return nil, fmt.Errorf("answer now: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("answer now: %w", noRowsReason(creature, in.Creature, in.Key, sources))
	}
	facts, err := e.factsFor(in.Creature)
	if err != nil {
		return nil, fmt.Errorf("answer now: %w", err)
	}
	facts.Numbers = maps.Clone(in.Numbers)
	chosen, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: in.Key, Table: Table{in.Key: rows}, Temper: creature.Temper, Facts: facts, Die: in.Die,
	})
	if err != nil {
		if errors.Is(err, behavior.ErrSilent) {
			return nil, fmt.Errorf("answer now: creature %q has %d %q row(s), and none is eligible now: %w",
				in.Creature, len(rows), in.Key, ErrNoAnswer)
		}
		return nil, fmt.Errorf("answer now: %w", err)
	}

	at := uint64(e.clock.ToData().HighWater)
	// THE SYMBOLS FIRST, as for any answer: the rows are described before the
	// first pick that indexes them. Both beats are record-only.
	if err := e.describeTableFrom(in.Creature, "", in.Key, rows, creature.Temper, at, sources); err != nil {
		return nil, fmt.Errorf("answer now: %w", err)
	}
	by := answeredBy{creature: in.Creature, numbers: in.Numbers}
	if source, ok := sourceOf(sources, chosen.Entry); ok {
		by.source = &source
	}
	body := answeredBeatBody(by, chosen)
	if err := e.appendAnsweredPayload(body, nil, at); err != nil {
		return nil, err
	}

	return &AnswerNowOutput{Word: answerWord(chosen.Answer), Value: valueOf(chosen.Answer)}, nil
}

// valueOf is what a row's word names: the way a `play` row plays. Empty for a
// word that names nothing.
func valueOf(entry Answer) string {
	if entry.Play != "" {
		return entry.Play
	}

	return ""
}

// answerSource is where a run of the joined rows came from: the routine
// (bound instance), the state it was in when asked, and the list it answered
// from. From is the first joined row's index and Count how many rows it holds.
type answerSource struct {
	Routine string
	State   string
	List    AnswerKey
	// Named says the state named this list (a play list); false is the
	// instance's own list of the ask's key, as before states could name one.
	Named bool
	From  int
	Count int
}

// sourceOf is the source holding the joined row at index.
func sourceOf(sources []answerSource, index int) (answerSource, bool) {
	for _, s := range sources {
		if index >= s.From && index < s.From+s.Count {
			return s, true
		}
	}

	return answerSource{}, false
}

// answerRows is the creature's rows under a key, and where each run came from.
// Each bound instance answers from the list its CURRENT state names for the key
// ([machine.State.Answers]); a state that names none answers from the
// instance's list of the key itself, as it did before a state could name one.
// The runs are joined in bind order, so a creature with one policy answers from
// its table and one with several answers from all of them, each by its own
// state. A creature bound to none has none.
func answerRows(m *memberRecord, key AnswerKey) ([]Answer, []answerSource, error) {
	if m.behaviors == nil {
		return nil, nil, nil
	}
	var rows []Answer
	var sources []answerSource
	for _, bound := range m.behaviors.input.Instances {
		current, err := m.behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: bound.Instance.ID})
		if err != nil {
			return nil, nil, fmt.Errorf("the routine %q has no state to answer from: %w", bound.Instance.ID, err)
		}
		list, named, state := key, false, current.State
		if want := bound.Instance.Recipe.States[state].Answers[string(key)]; want != "" {
			list, named = AnswerKey(want), true
		}
		run := bound.Instance.Table[list]
		sources = append(sources, answerSource{
			Routine: bound.Instance.ID, State: state, List: list, Named: named, From: len(rows), Count: len(run),
		})
		rows = append(rows, run...)
	}

	return rows, sources, nil
}

// noRowsReason says why a creature has no rows under a key, each cause in its
// own words, every one an [ErrNoAnswer].
func noRowsReason(m *memberRecord, id MemberID, key AnswerKey, sources []answerSource) error {
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return fmt.Errorf("creature %q is bound to no behavior: %w", id, ErrNoAnswer)
	}
	// A STATE THAT NAMED A LIST says which: the creature has rows under the key,
	// but not in the list its state answers from.
	for _, source := range sources {
		if source.Named && source.Count == 0 {
			return fmt.Errorf("creature %q, in the state %q of %q, answers %q from the list %q, which holds no row: %w",
				id, source.State, source.Routine, key, source.List, ErrNoAnswer)
		}
	}

	return fmt.Errorf("creature %q is bound to %d behavior(s), and none has a %q row: %w",
		id, len(m.behaviors.input.Instances), key, ErrNoAnswer)
}
