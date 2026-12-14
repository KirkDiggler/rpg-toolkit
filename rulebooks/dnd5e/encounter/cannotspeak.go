// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
)

// ErrCannotSpeak is returned as a [CannotSpeakError] when a member whose
// sheet says it cannot speak tries to say a line to a creature.
var ErrCannotSpeak = errors.New("encounter: cannot speak")

// CannotSpeakError is the refusal of a held member's line to a creature. It
// is [ErrCannotSpeak] to errors.Is.
type CannotSpeakError struct {
	// Member is who tried to speak.
	Member MemberID
	// HeldBy names what holds them, in the sheet's order.
	HeldBy []string
}

// Error is the sentence the player is shown: "You are Asleep; you cannot speak."
func (e *CannotSpeakError) Error() string {
	return "You are " + listNames(e.HeldBy) + "; you cannot speak."
}

// Is reports whether target is [ErrCannotSpeak].
func (e *CannotSpeakError) Is(target error) bool { return target == ErrCannotSpeak }

// ErrCannotAnswer is returned as a [CannotAnswerError] when a line is said
// to a creature whose sheet says it cannot speak and the creature is not down.
var ErrCannotAnswer = errors.New("encounter: cannot answer")

// CannotAnswerError is the refusal of a line to a held creature. It is
// [ErrCannotAnswer] to errors.Is.
type CannotAnswerError struct {
	// Target is the creature addressed.
	Target MemberID
	// HeldBy names what holds it, in the sheet's order.
	HeldBy []string
}

// Error names the creature by id and what keeps it from answering.
func (e *CannotAnswerError) Error() string {
	return fmt.Sprintf("%q is %s and cannot answer", e.Target, listNames(e.HeldBy))
}

// Is reports whether target is [ErrCannotAnswer].
func (e *CannotAnswerError) Is(target error) bool { return target == ErrCannotAnswer }
