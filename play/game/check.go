// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"
	"strings"
)

// CheckInput is the input to Check.
type CheckInput struct {
	Definition Definition
}

// Check validates a definition against the closed lists (R20) and against
// itself. It returns ErrNilInput; ErrUnknownWord for a step word, test kind,
// winner rule or tie rule outside the lists, the message naming the word and
// listing what may be written; and ErrBadDefinition for a move or score named
// twice, a test that reads no count, a Uses, Sets, Into, Pot, Carry or reaches test
// that names no score, and a Pot, Carry or Into that names a per-player score;
// and for a game with a settle step or a Pot, an empty winner or tie rule,
// naming the missing rule and what may be written. A game with neither may
// leave both empty: it does not settle.
func Check(input *CheckInput) error {
	if input == nil {
		return fmt.Errorf("%w: Check", ErrNilInput)
	}
	d := input.Definition
	scores := map[string]bool{}
	shared := map[string]bool{}
	for _, s := range d.Scores {
		if s.Name == "" {
			return fmt.Errorf("%w: a score has no name", ErrBadDefinition)
		}
		if scores[s.Name] {
			return fmt.Errorf("%w: score %q is named twice", ErrBadDefinition, s.Name)
		}
		scores[s.Name] = true
		shared[s.Name] = !s.PerPlayer
	}
	names := map[string]bool{}
	for _, m := range d.Moves {
		if m.Name == "" {
			return fmt.Errorf("%w: a move has no name", ErrBadDefinition)
		}
		if names[m.Name] {
			return fmt.Errorf("%w: move %q is named twice", ErrBadDefinition, m.Name)
		}
		names[m.Name] = true
		for _, ref := range []struct{ what, name string }{{"uses", m.Uses}, {"sets", m.Sets}} {
			if ref.name != "" && !scores[ref.name] {
				return fmt.Errorf("%w: move %q %s %q, which is no score", ErrBadDefinition, m.Name, ref.what, ref.name)
			}
		}
		if err := checkTests(m.When, scores); err != nil {
			return err
		}
	}
	for _, ref := range []struct{ what, name string }{{"pot", d.Pot}, {"carry", d.Carry}} {
		if ref.name != "" && !scores[ref.name] {
			return fmt.Errorf("%w: the %s is %q, which is no score", ErrBadDefinition, ref.what, ref.name)
		}
		if ref.name != "" && !shared[ref.name] {
			return fmt.Errorf("%w: the %s is %q, which is per player; name a shared score", ErrBadDefinition, ref.what, ref.name)
		}
	}
	if err := checkSteps(d.Steps, scores, shared); err != nil {
		return err
	}
	switch d.Winner {
	case "", WinLowest, WinHighest:
	default:
		return fmt.Errorf("%w: winner rule %q: write %s", ErrUnknownWord, d.Winner, join(WinLowest, WinHighest))
	}
	switch d.Tie {
	case "", TieSplit:
	default:
		return fmt.Errorf("%w: tie rule %q: write %s", ErrUnknownWord, d.Tie, join(TieSplit))
	}
	if hasSettle(d.Steps) || d.Pot != "" {
		if d.Winner == "" {
			return fmt.Errorf("%w: the game settles but has no winner rule: write %s", ErrBadDefinition, join(WinLowest, WinHighest))
		}
		if d.Tie == "" {
			return fmt.Errorf("%w: the game settles but has no tie rule: write %s", ErrBadDefinition, join(TieSplit))
		}
	}
	return nil
}

func hasSettle(steps []Step) bool {
	for _, s := range steps {
		if s.Word == StepSettle || hasSettle(s.Steps) {
			return true
		}
	}
	return false
}

func checkSteps(steps []Step, scores, shared map[string]bool) error {
	for _, s := range steps {
		known := false
		for _, w := range StepWords() {
			known = known || w == s.Word
		}
		if !known {
			return fmt.Errorf("%w: step word %q: write %s", ErrUnknownWord, s.Word, join(StepWords()...))
		}
		if s.Into != "" && !scores[s.Into] {
			return fmt.Errorf("%w: step %q pays into %q, which is no score", ErrBadDefinition, s.Word, s.Into)
		}
		if s.Into != "" && !shared[s.Into] {
			return fmt.Errorf("%w: step %q pays into %q, which is per player; name a shared score", ErrBadDefinition, s.Word, s.Into)
		}
		if err := checkTests(s.Done, scores); err != nil {
			return err
		}
		if err := checkTests(s.Until, scores); err != nil {
			return err
		}
		if err := checkSteps(s.Steps, scores, shared); err != nil {
			return err
		}
	}
	return nil
}

func checkTests(tests []Test, scores map[string]bool) error {
	for _, t := range tests {
		switch t.Kind {
		case TestHolds, TestEmpty, TestNotEmpty:
			if t.Count == "" {
				return fmt.Errorf("%w: test %q names no count", ErrBadDefinition, t.Kind)
			}
		case TestPlayersLeft:
		case TestReaches:
			if !scores[t.Count] {
				return fmt.Errorf("%w: test %q reads %q, which is no score", ErrBadDefinition, t.Kind, t.Count)
			}
		default:
			return fmt.Errorf("%w: test kind %q: write %s", ErrUnknownWord, t.Kind, join(TestKinds()...))
		}
	}
	return nil
}

func join[T ~string](words ...T) string {
	s := make([]string, len(words))
	for i, w := range words {
		s[i] = string(w)
	}
	return strings.Join(s, ", ")
}
