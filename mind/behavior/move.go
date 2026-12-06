// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package behavior

import (
	"errors"
	"fmt"
)

// move.go is A TABLE MOVE: the words a row carries when it answers what a
// creature does at a table game (rpg-project#1562, ruling 21).
//
// THE WORDS ARE DATA HERE, AS EVERY WORD IS. This module carries them and
// checks only their shape: it has no idea what a die, a face, a score or a
// cup is, and never reads a number it is given. The rulebook that owns the
// game turns a move into what is kept, turned or watched.
//
// ONE ROW CAN SAY SEVERAL OF THEM (`turn` then `keep`): they are the parts of
// one move, so a row that carries a [Move] still carries one outcome word.

// ErrBadMove is returned for a [Move] that says nothing, or says a part twice
// or with a number that cannot mean anything.
var ErrBadMove = errors.New("behavior: bad table move")

// Move is what a row does at a table game: keep some dice, turn one, or
// decide whether to watch. At least one part is set.
type Move struct {
	// Keep says which dice are kept. Nil keeps nothing by this row.
	Keep *Keep `json:",omitempty"`

	// Turn is the word for how a die is turned (`worst`: the worst die to
	// the best face). Opaque here. Empty turns nothing.
	Turn string `json:",omitempty"`

	// Watch says whether to watch the hand: a pointer, because `false` is an
	// answer and nil is none.
	Watch *bool `json:",omitempty"`
}

// Keep is the dice a move keeps: EXACTLY ONE of its three parts is set.
type Keep struct {
	// Best keeps the best N dice showing.
	Best int `json:",omitempty"`

	// BestScores keeps every die that scores as much as the Kth best score.
	BestScores int `json:",omitempty"`

	// Faces keeps every die showing one of these faces.
	Faces []int `json:",omitempty"`
}

// validate refuses a move that is empty or whose keep names no rule, or more
// than one, or a count below 1, or a face list holding no face.
func (m *Move) validate() error {
	if m.Keep == nil && m.Turn == "" && m.Watch == nil {
		return fmt.Errorf("a move says nothing: write `keep`, `turn` or `watch`: %w", ErrBadMove)
	}
	if m.Keep == nil {
		return nil
	}
	parts := 0
	if m.Keep.Best != 0 {
		parts++
	}
	if m.Keep.BestScores != 0 {
		parts++
	}
	if m.Keep.Faces != nil {
		parts++
	}
	switch {
	case parts != 1:
		return fmt.Errorf("`keep` names %d rules; it names exactly one of `best`, `best_scores` or `faces`: %w",
			parts, ErrBadMove)
	case m.Keep.Best < 0, m.Keep.BestScores < 0:
		return fmt.Errorf("`keep` counts dice: %d is below 1: %w", min(m.Keep.Best, m.Keep.BestScores), ErrBadMove)
	case m.Keep.Faces != nil && len(m.Keep.Faces) == 0:
		return fmt.Errorf("`keep` `faces` names no face: %w", ErrBadMove)
	}

	return nil
}
