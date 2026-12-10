// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// narrowPalm makes the work's Palm a lowest-die move that turns only to 3 or 1,
// as a written game could (S24d); the list and the pick are placeholders of ours.
// The roll under the cup is [3 3 5 2 6] with the face scores 1 2 0 4 5 6, so the
// lowest die is the first.
func narrowPalm(t *testing.T, w *work) {
	t.Helper()
	rules, err := rulesOf(w.data.Settings)
	require.NoError(t, err)
	for i := range rules.Verbs {
		if rules.Verbs[i].Move == "Palm" {
			rules.Verbs[i].Pick, rules.Verbs[i].Faces = handplay.PickLowest, []int{3, 1}
		}
	}
	table, err := handplay.Load(w.table.ToData(), rules)
	require.NoError(t, err)
	w.table = table
}

func TestTheOfferAndThePreCheckAreTheMovesOwnRule(t *testing.T) {
	w, door := cheatInside(t, "ana", 2)
	moves, err := handMovesOf(w.data, w.table, "ana")
	require.NoError(t, err)
	var before OfferedMove
	for _, m := range moves {
		if m.Name == "Palm" {
			before = m
		}
	}
	require.Equal(t, []int{0, 1, 2, 3, 4}, before.Pieces, "positive first: the dice table's move offers every die")
	require.Equal(t, []int{1, 2, 3, 4, 5, 6}, before.Faces)

	narrowPalm(t, w)
	moves, err = handMovesOf(w.data, w.table, "ana")
	require.NoError(t, err)
	var offered OfferedMove
	for _, m := range moves {
		if m.Name == "Palm" {
			offered = m
		}
	}
	assert.Equal(t, []int{0}, offered.Pieces, "the lowest die is the one die offered")
	assert.Equal(t, []int{3, 1}, offered.Faces, "only the move's own faces")

	// a turn outside the move's rule is refused by its reason before the Door is
	// asked or a skill is rolled: delete the TurnOf call in checkTurn and it is not.
	chk := &insideChecker{}
	err = w.with(chk).palm("ana", 0, 5)
	require.ErrorIs(t, err, tablegame.ErrBadFace)
	assert.ErrorContains(t, err, "[3 1]", "by its reason: the faces this move turns to")
	assert.Empty(t, door.log, "the Door was never asked")
	assert.Empty(t, chk.log, "no skill was rolled")

	// and a turn the offer lists is made.
	require.NoError(t, w.with(&insideChecker{}).palm("ana", 0, 3))
}
