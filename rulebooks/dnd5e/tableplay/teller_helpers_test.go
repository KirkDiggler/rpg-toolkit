// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// scriptTeller answers each guard's tellings from a script and records every
// telling as handed, numbers copied before anything can change them.
type scriptTeller struct {
	// answers is, per guard and moment, the answers in order: one per ask, the
	// last repeated when always is set, none after that.
	answers map[string]map[tableplay.Moment][]string
	always  bool
	err     error
	// whenClosed is what a guard answers instead when the scripted answer is
	// not open now (as a host that reads Telling.Open does); empty answers
	// the scripted one anyway.
	whenClosed string
	// failAt makes the teller return err at that moment.
	failAt tableplay.Moment

	tellings []tableplay.Telling
	asked    map[string]map[tableplay.Moment]int
}

// answering is a teller whose one guard answers a moment with one answer, every
// time.
func answering(guard string, moment tableplay.Moment, answer string) *scriptTeller {
	return &scriptTeller{
		answers: map[string]map[tableplay.Moment][]string{guard: {moment: {answer}}},
		always:  true,
	}
}

// and adds an answer to a moment for a guard, every time.
func (t *scriptTeller) and(guard string, moment tableplay.Moment, answer string) *scriptTeller {
	if t.answers[guard] == nil {
		t.answers[guard] = map[tableplay.Moment][]string{}
	}
	t.answers[guard][moment] = []string{answer}

	return t
}

// reading makes the teller answer honestWhenClosed whenever its scripted
// answer is closed.
func (t *scriptTeller) reading(instead string) *scriptTeller {
	t.whenClosed = instead

	return t
}

func (t *scriptTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	copied := *in
	copied.Numbers = maps.Clone(in.Numbers)
	t.tellings = append(t.tellings, copied)
	if t.err != nil && (t.failAt == "" || t.failAt == in.Moment) {
		return nil, t.err
	}
	if t.asked == nil {
		t.asked = map[string]map[tableplay.Moment]int{}
	}
	if t.asked[in.Member] == nil {
		t.asked[in.Member] = map[tableplay.Moment]int{}
	}
	n := t.asked[in.Member][in.Moment]
	t.asked[in.Member][in.Moment]++
	list := t.answers[in.Member][in.Moment]
	var answer string
	switch {
	case n < len(list):
		answer = list[n]
	case t.always && len(list) > 0:
		answer = list[len(list)-1]
	}
	if answer != "" && t.whenClosed != "" && in.Asks && !tableplay.AnswerOpen(json.RawMessage(answer), in.Numbers) {
		answer = t.whenClosed
	}
	if answer == "" {
		return &tableplay.Told{}, nil
	}

	return &tableplay.Told{Answer: json.RawMessage(answer)}, nil
}

// tellingsOf is the recorded tellings of a guard at a moment, in order.
func (t *scriptTeller) tellingsOf(guard string, moment tableplay.Moment) []tableplay.Telling {
	var out []tableplay.Telling
	for _, in := range t.tellings {
		if in.Member == guard && in.Moment == moment {
			out = append(out, in)
		}
	}

	return out
}

// countingRoller rolls threes and counts the rolls it was asked for.
type countingRoller struct{ calls int }

func (r *countingRoller) RollN(c context.Context, count, size int) ([]int, error) {
	r.calls++

	return threes{}.RollN(c, count, size)
}
