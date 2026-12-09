// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestTheViewOffersDrinkToTheSeatToAct(t *testing.T) {
	data, _ := contestPlayers(t, nil)

	// positive first: the seat on the go is offered the game's move, sent as Play.
	offered := handMoves(offeredOf(t, data, "alice"))
	require.NotEmpty(t, offered, "alice is on the go, so her view offers her a move")
	assert.Equal(t, []tableplay.OfferedMove{{Name: contestMove, Sends: "play"}}, offered,
		"the game's own word for the move, and the one verb that makes it")

	assert.Empty(t, handMoves(offeredOf(t, data, "bram")), "bram is not on the go: nothing is offered him")

	out, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	assert.Equal(t, []tableplay.OfferedMove{{Name: contestMove, Sends: "play"}}, handMoves(offeredOf(t, out.Data, "bram")),
		"the go has passed: bram is offered it")
	assert.Empty(t, handMoves(offeredOf(t, out.Data, "alice")), "and alice is not")
}
