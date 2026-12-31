// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// SwingRefusal is which refusal an attacker's own statuses refuse a swing
// with, on this seam's closed set (resolution's [resolution.RefusalKind],
// rpg-toolkit#3253), for a caller to branch on without reading words.
type SwingRefusal string

const (
	// SwingRefusedConflict is statuses that disagree over the swing: the
	// pick is the player's ([resolution.RefusedConflict]).
	SwingRefusedConflict SwingRefusal = "conflict"
	// SwingRefusedNoNumber is a status reading a number its holder does not
	// have ([resolution.RefusedNoNumber]).
	SwingRefusedNoNumber SwingRefusal = "no_number"
	// SwingRefusedCannotAnswer is a status whose answer depends on a fact the
	// attack does not carry ([resolution.RefusedCannotAnswer]).
	SwingRefusedCannotAnswer SwingRefusal = "cannot_answer"
)

// SwingRefusals is every [SwingRefusal], in the order declared: one for each
// of resolution's refusal kinds ([resolution.RefusalKinds]), which this
// list is pinned against. Each call returns a new slice.
func SwingRefusals() []SwingRefusal {
	return []SwingRefusal{SwingRefusedConflict, SwingRefusedNoNumber, SwingRefusedCannotAnswer}
}

// SwingRefusedError is an attack the attacker's own statuses refuse, as
// resolution tells it: which refusal it is, and its words, the rulebook's
// ([resolution.RefusalWords] over the refusing steps). Session builds no
// words of its own. A caller branches on Kind, never on the words.
type SwingRefusedError struct {
	// Kind is which refusal it is.
	Kind SwingRefusal
	// Words is the refusal as a player reads it.
	Words string
}

// Error is the refusal in the rulebook's words.
func (e *SwingRefusedError) Error() string { return e.Words }

// swingRefused is resolution's refused steps and kind as a
// [SwingRefusedError], or nil when no step refuses.
//
// Errors: [ErrInvalidWorld] for a kind this seam has no word for, or a
// refusal that names no kind.
func swingRefused(steps []resolution.RefusedStep, kind resolution.RefusalKind) error {
	if len(steps) == 0 {
		return nil
	}
	out := &SwingRefusedError{Words: resolution.RefusalWords(steps)}
	switch kind {
	case resolution.RefusedConflict:
		out.Kind = SwingRefusedConflict
	case resolution.RefusedNoNumber:
		out.Kind = SwingRefusedNoNumber
	case resolution.RefusedCannotAnswer:
		out.Kind = SwingRefusedCannotAnswer
	default:
		return fmt.Errorf("%w: a refused swing of kind %q (%s)", ErrInvalidWorld, kind, out.Words)
	}
	return out
}
