// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S24b. A row names the move it makes and says its own pick and faces. The move
// "Palm", the faces [3 1] and every number here are PLACEHOLDERS OF OURS.

func palmGame() tableplay.Game {
	game := tableplay.Game{
		ID: "ladys-favor", Name: "Lady's Favor",
		Rules:  tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		Slots:  []string{"Wish", "Wager", "Leap", "Favor", "Fortune"},
		Cheats: []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: 3}},
	}

	return game
}

func TestARowThatMakesAMoveDecodesCanonically(t *testing.T) {
	first, err := tableplay.DecodeAnswer([]byte(`{"make":{"Palm":{"pick":"highest","to":[3,1]}}}`))
	require.NoError(t, err)
	again, err := tableplay.DecodeAnswer([]byte(`{ "make" : { "Palm" : { "to" : [3, 1], "pick" : "highest" } } }`))
	require.NoError(t, err)
	assert.Equal(t, `{"make":{"Palm":{"pick":"highest","to":[3,1]}}}`, string(first), "the author's order of faces is kept")
	assert.Equal(t, string(first), string(again), "two spellings, one answer")
	both, err := tableplay.DecodeAnswer([]byte(`{"watch":true,"make":{"Palm":{"pick":"lowest","to":[2]}},"keep":{"best":2}}`))
	require.NoError(t, err)
	assert.Equal(t, `{"keep":{"best":2},"make":{"Palm":{"pick":"lowest","to":[2]}},"watch":true}`, string(both), "keep, make, watch")
}

func TestARowThatTurnsWorstIsRefusedByNameSayingWhatToWrite(t *testing.T) {
	_, err := tableplay.DecodeAnswer([]byte(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`))
	require.NoError(t, err, "positive first: the new spelling decodes")
	_, err = tableplay.DecodeAnswer([]byte(`{"turn":"worst"}`))
	require.ErrorIs(t, err, tableplay.ErrBadAnswer)
	assert.ErrorContains(t, err, "`turn: worst`", "the old word, by name")
	assert.ErrorContains(t, err, "make: { <move>: { pick: <highest when low wins>, to: [<best face>] } }", "what to write instead")
}

func TestARowThatMakesIsRefusedByItsReason(t *testing.T) {
	for name, tc := range map[string]struct{ raw, says string }{
		"no move":          {`{"make":{}}`, "names no move"},
		"two moves":        {`{"make":{"Palm":{"pick":"any","to":[3]},"Slip":{"pick":"any","to":[3]}}}`, "names 2 moves"},
		"an unknown pick":  {`{"make":{"Palm":{"pick":"sneakiest","to":[3]}}}`, `"sneakiest" is not a pick`},
		"no pick":          {`{"make":{"Palm":{"to":[3]}}}`, "needs a `pick`"},
		"no faces":         {`{"make":{"Palm":{"pick":"highest"}}}`, "needs `to`"},
		"an empty list":    {`{"make":{"Palm":{"pick":"highest","to":[]}}}`, "needs `to`"},
		"a face twice":     {`{"make":{"Palm":{"pick":"highest","to":[3,3]}}}`, "a face twice"},
		"an unknown key":   {`{"make":{"Palm":{"pick":"highest","to":[3],"how":"slyly"}}}`, "nothing else"},
		"turn with a make": {`{"turn":"worst","make":{"Palm":{"pick":"highest","to":[3]}}}`, "`turn: worst`"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tableplay.DecodeAnswer([]byte(tc.raw))
			require.ErrorIs(t, err, tableplay.ErrBadAnswer)
			assert.ErrorContains(t, err, tc.says)
		})
	}
}

func TestACheckOfAMakeJudgesTheMoveTheDieAndTheFaces(t *testing.T) {
	game := palmGame()
	good := json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3,1]}}}`)
	require.NoError(t, tableplay.CheckAnswer(game, good), "positive first: the game's palm takes any pick and its faces")
	for _, pick := range []string{"any", "lowest"} {
		raw, err := tableplay.DecodeAnswer([]byte(`{"make":{"Palm":{"pick":"` + pick + `","to":[6]}}}`))
		require.NoError(t, err)
		require.NoError(t, tableplay.CheckAnswer(game, raw), "a move that picks any allows %s", pick)
	}
	err := tableplay.CheckAnswer(game, json.RawMessage(`{"make":{"Steal":{"pick":"highest","to":[3]}}}`))
	require.ErrorIs(t, err, tableplay.ErrBadAnswer)
	assert.ErrorContains(t, err, `"Steal"`, "a move the game does not have, by name")
	assert.ErrorContains(t, err, "Palm", "and the moves it has")
	err = tableplay.CheckAnswer(game, json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[7]}}}`))
	require.ErrorIs(t, err, tableplay.ErrBadAnswer)
	assert.ErrorContains(t, err, "face 7")
	game.Cheats = nil
	err = tableplay.CheckAnswer(game, good)
	require.ErrorIs(t, err, tableplay.ErrBadAnswer, "a game with no such move")
}

func TestAMakeIsOpenWhileItsMovesUsesRemain(t *testing.T) {
	raw := json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	assert.True(t, tableplay.AnswerOpen(raw, map[string]int{"Palm-uses": 1}), "positive first")
	assert.False(t, tableplay.AnswerOpen(raw, map[string]int{"Palm-uses": 0}), "none left")
	assert.True(t, tableplay.AnswerOpen(raw, map[string]int{"pot": 40}), "a move with no uses score is not limited")
}

func TestAMakeIsSaidInWords(t *testing.T) {
	full, folded, err := tableplay.AnswerWords(json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3,1]}}}`))
	require.NoError(t, err)
	assert.Equal(t, "makes Palm on his highest die, to 3 or 1", full)
	assert.Equal(t, "makes Palm", folded)
}
