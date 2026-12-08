// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// TestATurnToAFaceNoDieHasIsToldInWords is rpg-project#1631 (S8b) through the
// verb: a turn to a face past the die was told as "invalid session data".
func TestATurnToAFaceNoDieHasIsToldInWords(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20})
	before := asJSON(t, s.sitting())

	_, err := s.turn("alice", 0, 9)
	refusedWith(t, err, session.ErrBadTableMove,
		"table move: that move cannot be made at this table now: No die has that face. Turn a die to a face from 1 to 6.")
	require.NotErrorIs(t, err, session.ErrInvalidSession)
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused turn changes nothing")

	_, err = s.turn("alice", 0, 5)
	require.NoError(t, err, "positive first: the same turn to a face the die has goes through")
}
