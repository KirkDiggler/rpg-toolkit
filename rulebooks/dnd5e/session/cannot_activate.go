// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// CannotActivateError is the refusal of a use the rules refused: an ability
// that could have run and said no ("already raging", "already holding Bull's
// strength"). Its text is the sentence the player is shown and nothing else:
// the resolution's own reason with a capital first letter and a full stop,
// "Already raging." The chain of who refused is for logs and is still there
// to unwrap.
//
// It is [ErrCannotActivate] to errors.Is, as the encounter's CannotMoveError is
// [encounter.ErrCannotMove], and it unwraps to the resolution's own refusal,
// so errors.Is also answers [resolution.ErrActivationRefused].
type CannotActivateError struct {
	// Reason is the resolution's own words for the refusal, as they follow
	// [resolution.ErrActivationRefused]: "already raging".
	Reason string

	// cause is the resolution's refusal, whole, kept to unwrap.
	cause error
}

// Error is the sentence the player is shown: "Already raging."
func (e *CannotActivateError) Error() string { return reasonAsSentence(e.Reason) }

// Is reports whether target is [ErrCannotActivate].
func (e *CannotActivateError) Is(target error) bool { return target == ErrCannotActivate }

// Unwrap is the resolution's refusal, for a log and for errors.Is against
// [resolution.ErrActivationRefused].
func (e *CannotActivateError) Unwrap() error { return e.cause }

// reasonAsSentence makes a reason a sentence: a capital first letter and one full
// stop (none added to a reason that already ends in one).
func reasonAsSentence(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(reason)
	reason = string(unicode.ToUpper(first)) + reason[size:]
	if last := reason[len(reason)-1]; last != '.' && last != '!' && last != '?' {
		reason += "."
	}
	return reason
}

// activateRefusal is what the Activate door returns for an error the
// resolution gave. A use the resolution refused with
// [resolution.ErrActivationRefused] is a [CannotActivateError]; every other
// error keeps the door's own wording.
func activateRefusal(err error) error {
	translated := translateResolution(err)
	if errors.Is(translated, ErrCannotActivate) {
		_, reason, found := strings.Cut(err.Error(), resolution.ErrActivationRefused.Error()+": ")
		if found && strings.TrimSpace(reason) != "" {
			return &CannotActivateError{Reason: reason, cause: err}
		}
	}
	return fmt.Errorf("activate: %w", translated)
}
