// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// S25c. Being put out by a failed move is not a fold: a seat that CHOOSES to
// fold is SeatFolded; a seat whose move's ask failed is SeatOut, naming the
// move. The names and numbers are placeholders of ours (the fixture's).

func TestAFailedMoveIsSeatOutNamingTheMoveAndAFoldIsStillSeatFolded(t *testing.T) {
	folding := noPiecesTable(t)
	opened(t, folding, 20, alice, bram, cora)
	folded, err := folding.Fold(&handplay.FoldInput{Player: alice})
	require.NoError(t, err)
	require.Contains(t, folded.Events, handplay.Event{Kind: handplay.SeatFolded, Seat: alice}, "positive first: a choice is a fold")
	assert.NotContains(t, kinds(folded.Events), handplay.SeatOut)

	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	attempt(t, tb, alice, 12)
	out := attempt(t, tb, bram, 9) // below the bar of 10
	assert.Contains(t, out, handplay.Event{Kind: handplay.SeatOut, Seat: bram, Move: "try"})
	assert.NotContains(t, kinds(out), handplay.SeatFolded, "a failed move is not a fold")
}
