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
	rows := rowsFor(creature, in.Key)
	if len(rows) == 0 {
		return nil, fmt.Errorf("answer now: %w", noRowsReason(creature, in.Creature, in.Key))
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
	if err := e.describeTable(in.Creature, "", in.Key, rows, creature.Temper, at); err != nil {
		return nil, fmt.Errorf("answer now: %w", err)
	}
	body := answeredBeatBody(answeredBy{creature: in.Creature, numbers: in.Numbers}, chosen)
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

// rowsFor is the creature's rows under a key: those of every behavior it is
// bound to, in the order they are bound, so a creature with one policy answers
// from its table and a creature with several answers from all of them. A
// creature bound to none has none.
func rowsFor(m *memberRecord, key AnswerKey) []Answer {
	if m.behaviors == nil {
		return nil
	}
	var rows []Answer
	for _, bound := range m.behaviors.input.Instances {
		rows = append(rows, bound.Instance.Table[key]...)
	}

	return rows
}

// noRowsReason says why a creature has no rows under a key, each cause in its
// own words, every one an [ErrNoAnswer].
func noRowsReason(m *memberRecord, id MemberID, key AnswerKey) error {
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return fmt.Errorf("creature %q is bound to no behavior: %w", id, ErrNoAnswer)
	}

	return fmt.Errorf("creature %q is bound to %d behavior(s), and none has a %q row: %w",
		id, len(m.behaviors.input.Instances), key, ErrNoAnswer)
}
