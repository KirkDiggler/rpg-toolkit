// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// cheatOf is the offered cheat of a view, and whether there is one.
func cheatOf(moves []tableplay.OfferedMove) (tableplay.OfferedMove, bool) {
	for _, m := range moves {
		if m.Sends == "turn" {
			return m, true
		}
	}

	return tableplay.OfferedMove{}, false
}

func TestACheatsOfferNamesItsDiceAndFaces(t *testing.T) {
	data := dealtPalm(t, palmTable(3, ""))

	// Before the roll nothing is under the cup: no cheat is offered at all.
	_, before := cheatOf(offeredOf(t, data, "ana"))
	assert.False(t, before, "no roll yet, no cheat offered")

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", At: rolledAt,
		Roller: newRoller(t, rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	require.NoError(t, err)

	// Positive first: ana's own offer names her five dice and the six faces.
	palm, ok := cheatOf(offeredOf(t, rolled.Data, "ana"))
	require.True(t, ok, "ana's roll is under her cup, so Palm is offered")
	assert.Equal(t, []int{0, 1, 2, 3, 4}, palm.Pieces, "the dice under ana's cup, counting from 0")
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6}, palm.Faces, "the faces of the die, counting from 1")

	// Then the widening: no other seat's view holds a cheat offer or any target.
	for _, viewer := range []string{"bo", "guard-a", "stranger", ""} {
		for _, m := range offeredOf(t, rolled.Data, viewer) {
			assert.Empty(t, m.Pieces, "%q is offered %q with dice to turn, and they are not under their cup", viewer, m.Name)
			assert.Empty(t, m.Faces, "%q is offered %q with faces to turn to", viewer, m.Name)
		}
	}

	// Every other move of ana's leaves both nil.
	for _, m := range offeredOf(t, rolled.Data, "ana") {
		if m.Sends != "turn" {
			assert.Nil(t, m.Pieces, "%s carries no dice", m.Name)
			assert.Nil(t, m.Faces, "%s carries no faces", m.Name)
		}
	}
}
