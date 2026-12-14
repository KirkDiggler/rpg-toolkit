// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import "errors"

// ErrCannotAct is returned as a [CannotActError] when a member held by
// [SheetFacts.CannotAct] tries an action checked by the encounter.
var ErrCannotAct = errors.New("encounter: cannot act")

// CannotActError is the refusal of a held member's action. It is
// [ErrCannotAct] to errors.Is.
type CannotActError struct {
	// Member is who tried to act.
	Member MemberID
	// HeldBy names what holds them, in the sheet's order.
	HeldBy []string
}

// Error is the sentence the player is shown: "You are Asleep; you cannot act."
func (e *CannotActError) Error() string {
	return "You are " + listNames(e.HeldBy) + "; you cannot act."
}

// Is reports whether target is [ErrCannotAct].
func (e *CannotActError) Is(target error) bool { return target == ErrCannotAct }
