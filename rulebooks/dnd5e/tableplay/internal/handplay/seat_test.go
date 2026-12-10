// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// TestSeatMakesTheGameAndKeepsAHeldPlayersScores: with nothing dealt Seat makes
// the game; a player seated twice is no error and keeps his scores.
func TestSeatMakesTheGameAndKeepsAHeldPlayersScores(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Score("watch", alice)
	require.ErrorIs(t, err, handplay.ErrNotNow, "positive first: no game before a seat")

	_, err = tb.Seat(&handplay.SeatInput{Player: alice})
	require.NoError(t, err)
	got, err := tb.Score("watch", alice)
	require.NoError(t, err, "the game holds him now")
	require.Zero(t, got)
	_, err = tb.AddToSeatScore(&handplay.AddToScoreInput{Player: alice, Score: "watch", Amount: 4})
	require.NoError(t, err)
	_, err = tb.Seat(&handplay.SeatInput{Player: alice})
	require.NoError(t, err, "seated again is no error")
	got, err = tb.Score("watch", alice)
	require.NoError(t, err)
	require.Equal(t, 4, got, "and he keeps his scores")
}

// TestSeatRefusesByItsReasonAndChangesNothing: a nil input, the zero ID, and a
// hand open, each on a fresh request.
func TestSeatRefusesByItsReasonAndChangesNothing(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Seat(&handplay.SeatInput{Player: alice})
	require.NoError(t, err, "positive first: a seat is taken")
	before := tb.ToData()

	_, err = tb.Seat(nil)
	require.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Seat(&handplay.SeatInput{})
	require.Error(t, err, "the zero ID cannot be seated")
	require.NotErrorIs(t, err, handplay.ErrNotNow)
	require.Equal(t, before, tb.ToData())

	open := newTable(t)
	opened(t, open, 5, alice, bram)
	_, err = open.Seat(&handplay.SeatInput{Player: cora})
	require.ErrorIs(t, err, handplay.ErrNotNow, "no seat while a hand is open")
}
