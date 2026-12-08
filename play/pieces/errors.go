// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import "errors"

// Sentinel errors are the module's error vocabulary. Every returned error
// wraps exactly one of these; callers dispatch with errors.Is.
var (
	// ErrNilInput reports a nil *XxxInput (R3).
	ErrNilInput = errors.New("nil input")
	// ErrBadRules reports a Rules value that breaks a bound; the message names the field.
	ErrBadRules = errors.New("invalid rules")
	// ErrBadPlayer reports a zero, repeated or unknown player.
	ErrBadPlayer = errors.New("invalid player")
	// ErrBadPlace reports a place the rules do not name.
	ErrBadPlace = errors.New("invalid place")
	// ErrBadFaces reports a roll handed the wrong number of faces.
	ErrBadFaces = errors.New("wrong number of faces")
	// ErrBadFace reports a face outside its source's faces, or a piece with no face where one is needed.
	ErrBadFace = errors.New("invalid face")
	// ErrBadPick reports an index out of range or picked twice.
	ErrBadPick = errors.New("invalid pick")
	// ErrBadTime reports a zero time handed to a verb that needs one; the message names the field.
	ErrBadTime = errors.New("invalid time")
	// ErrTooSoon reports any verb that takes pieces out of a place inside its shown-after wait.
	ErrTooSoon = errors.New("too soon to reveal")
	// ErrInvalidData reports persisted state rejected by LoadBoard (R9).
	ErrInvalidData = errors.New("invalid board data")
)
