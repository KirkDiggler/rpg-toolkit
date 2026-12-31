// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// TestEachRefusalKindIsToldAsItself: resolution's refusal kinds map one to
// one onto session's, each keeping the rules' words; a kind session does not
// know fails closed as ErrInvalidWorld and is never passed off as another
// refusal; no refused step is no refusal.
func TestEachRefusalKindIsToldAsItself(t *testing.T) {
	steps := []resolution.RefusedStep{{Holder: "alice", Status: "martial_arts", Name: "Martial Arts", Step: "set the attack's ability", Why: "no monk level"}}
	words := resolution.RefusalWords(steps)
	require.NotEmpty(t, words)

	for kind, want := range map[resolution.RefusalKind]SwingRefusal{
		resolution.RefusedConflict:     SwingRefusedConflict,
		resolution.RefusedNoNumber:     SwingRefusedNoNumber,
		resolution.RefusedCannotAnswer: SwingRefusedCannotAnswer,
	} {
		t.Run(string(kind), func(t *testing.T) {
			err := swingRefused(steps, kind)
			var refused *SwingRefusedError
			require.ErrorAs(t, err, &refused)
			require.Equal(t, want, refused.Kind)
			require.Equal(t, words, refused.Words)
			require.NotErrorIs(t, err, ErrConflictingOffers, "the kind, not a sentinel, says conflict")
		})
	}

	t.Run("one for each of resolution's kinds", func(t *testing.T) {
		var told []SwingRefusal
		for _, kind := range resolution.RefusalKinds() {
			var refused *SwingRefusedError
			require.ErrorAs(t, swingRefused(steps, kind), &refused, "resolution's kind %q is told", kind)
			told = append(told, refused.Kind)
		}
		require.Equal(t, SwingRefusals(), told, "session's list is resolution's, kind for kind, in order")
	})

	t.Run("an unknown kind", func(t *testing.T) {
		err := swingRefused(steps, resolution.RefusalKind("a kind from a later resolution"))
		require.ErrorIs(t, err, ErrInvalidWorld)
		var refused *SwingRefusedError
		require.False(t, errors.As(err, &refused), "never passed off as a known refusal")
		require.Contains(t, err.Error(), words)
	})

	t.Run("no steps", func(t *testing.T) {
		require.NoError(t, swingRefused(nil, resolution.RefusedConflict))
	})
}
