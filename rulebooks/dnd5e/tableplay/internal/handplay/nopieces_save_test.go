// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A hand with no pieces has no board, so a board is not how a hand is told open:
// the saved state of an open hand must keep the scores the game raised in it.
func TestAPiecelessHandKeepsItsPerHandScoresWhileItIsOpen(t *testing.T) {
	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	attempt(t, tb, alice, 12)
	attempt(t, tb, bram, 12)
	attempt(t, tb, cora, 12)
	bar, err := tb.Score("bar", "")
	require.NoError(t, err)
	require.Equal(t, 11, bar, "positive first: the second round has raised the bar")

	saved := tb.ToDataBetweenHands()
	assert.Equal(t, tb.ToData(), saved, "an open hand saves as it stands")
	assert.Equal(t, 11, saved.Game.Shared["bar"], "the raised bar is kept")
	assert.Equal(t, 12, saved.Game.PerPlayer["last"][alice], "and what each seat last answered")
}
