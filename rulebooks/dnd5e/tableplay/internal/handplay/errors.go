// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay

import (
	"errors"
	"fmt"
)

// Sentinel errors are the package's error vocabulary. Errors from play/game and
// play/pieces are wrapped, not replaced, and stay reachable with errors.Is.
var (
	// ErrNilInput reports a nil *XxxInput.
	ErrNilInput = errors.New("nil input")
	// ErrBadRules reports rules that contradict themselves or the leaves; the
	// message names the field.
	ErrBadRules = errors.New("invalid rules")
	// ErrInvalidData reports saved state no verb could have produced.
	ErrInvalidData = errors.New("invalid data")
	// ErrKeepTooFew reports a move that took fewer pieces than its rule needs.
	ErrKeepTooFew = errors.New("kept too few")
	// ErrBadAmount reports coins that cannot be moved: below 1, or more than the
	// pot holds; the message names the numbers.
	ErrBadAmount = errors.New("bad amount")
	// ErrBadScore reports a score that cannot be changed for the player: one the
	// game does not define, a shared one, or a player not in the hand; the
	// message says which.
	ErrBadScore = errors.New("bad score")
	// ErrNotNow reports a verb the table is not ready for: no hand open, a hand
	// open where none may be, or a wait the game is not on.
	ErrNotNow = errors.New("not now")
)

func badRules(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBadRules, fmt.Sprintf(format, args...))
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidData, fmt.Sprintf(format, args...))
}

func notNow(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrNotNow, fmt.Sprintf(format, args...))
}
