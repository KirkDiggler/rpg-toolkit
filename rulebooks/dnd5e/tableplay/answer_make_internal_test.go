// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// A row is no wider than the move it makes: a move that picks one way allows
// only that pick, and a move with a list of faces allows only those. The moves
// and lists are placeholders of ours (a written game names them in S24d).
func TestARowIsNoWiderThanItsMove(t *testing.T) {
	narrow := []handplay.MoveVerbs{{Move: "Palm", Verb: handplay.VerbTurn, From: []string{"cup"}, Pick: handplay.PickHighest, Faces: []int{3, 1}}}
	wide := []handplay.MoveVerbs{{Move: "Palm", Verb: handplay.VerbTurn, From: []string{"cup"}, Pick: handplay.PickAny}}

	require.NoError(t, checkMakeAgainst(narrow, "g", 6, "Palm", MakeRule{Pick: PickHighest, To: []int{1}}), "positive first: the move's own pick, one of its faces")
	err := checkMakeAgainst(narrow, "g", 6, "Palm", MakeRule{Pick: PickLowest, To: []int{3}})
	require.ErrorIs(t, err, ErrBadAnswer)
	assert.ErrorContains(t, err, "picks lowest, and the move allows only highest")
	err = checkMakeAgainst(narrow, "g", 6, "Palm", MakeRule{Pick: PickHighest, To: []int{3, 6}})
	require.ErrorIs(t, err, ErrBadAnswer)
	assert.ErrorContains(t, err, "face 6, and the move turns only to [3 1]")

	for _, pick := range []string{PickHighest, PickLowest, PickAny} {
		assert.NoError(t, checkMakeAgainst(wide, "g", 6, "Palm", MakeRule{Pick: pick, To: []int{6}}), "a move that picks any allows %s", pick)
	}
	err = checkMakeAgainst(wide, "g", 6, "Palm", MakeRule{Pick: PickAny, To: []int{7}})
	require.ErrorIs(t, err, ErrBadAnswer)
	assert.ErrorContains(t, err, "face 7")
	err = checkMakeAgainst(wide, "g", 6, "Slip", MakeRule{Pick: PickAny, To: []int{3}})
	require.ErrorIs(t, err, ErrBadAnswer)
	assert.ErrorContains(t, err, `"Slip"`)
}
