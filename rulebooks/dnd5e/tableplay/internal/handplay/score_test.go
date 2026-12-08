// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func TestAPlayersScoreIsChangedThroughTheGame(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	_, err := tb.Move(&handplay.MoveInput{Player: bram, Move: "watch", At: t0})
	require.NoError(t, err)
	_, err = tb.Answer(&handplay.AnswerInput{Player: bram, Key: "perception", Total: 14})
	require.NoError(t, err)
	got, err := tb.Score("watch", bram)
	require.NoError(t, err)
	require.Equal(t, 14, got, "positive first: the answer is the watch score")

	_, err = tb.AddToScore(&handplay.AddToScoreInput{Player: bram, Score: "watch", Amount: -5})
	require.NoError(t, err)
	got, err = tb.Score("watch", bram)
	require.NoError(t, err)
	assert.Equal(t, 9, got)
	other, err := tb.Score("watch", alice)
	require.NoError(t, err)
	assert.Equal(t, 0, other, "only that player's score moves")
}

func TestAScoreVerbRefusesWithItsReasonAndChangesNothing(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram)
	_, err := tb.AddToScore(&handplay.AddToScoreInput{Player: alice, Score: "watch", Amount: 1})
	require.NoError(t, err, "positive first: a known per-player score of a player in the hand")

	before := tb.ToData()
	cases := map[string]*handplay.AddToScoreInput{
		"unknown": {Player: alice, Score: "nope", Amount: 1},
		"shared":  {Player: alice, Score: "pot", Amount: 1},
		"absent":  {Player: cora, Score: "watch", Amount: 1},
		"nobody":  {Score: "watch", Amount: 1},
	}
	reasons := map[string]string{"unknown": "no score", "shared": "shared", "absent": "not in this hand", "nobody": "not in this hand"}
	for name, in := range cases {
		out, err := tb.AddToScore(in)
		require.Error(t, err, name)
		assert.Nil(t, out, name)
		assert.ErrorIs(t, err, handplay.ErrBadScore, name)
		assert.Contains(t, err.Error(), reasons[name], name)
		assert.Equal(t, before, tb.ToData(), name)
	}
	_, err = tb.AddToScore(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	idle := newTable(t)
	_, err = idle.AddToScore(&handplay.AddToScoreInput{Player: alice, Score: "watch", Amount: 1})
	assert.ErrorIs(t, err, handplay.ErrNotNow)
}

func TestTheSavedGameBetweenHandsHoldsNoPerHandState(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram)
	_, err := tb.Move(&handplay.MoveInput{Player: bram, Move: "watch", At: t0})
	require.NoError(t, err)
	_, err = tb.Answer(&handplay.AnswerInput{Player: bram, Key: "perception", Total: 14})
	require.NoError(t, err)
	// positive first: a hand open is saved as it stands, watch and all.
	open := tb.ToDataBetweenHands()
	assert.Equal(t, tb.ToData(), open)
	assert.Equal(t, 14, open.Game.PerPlayer["watch"][bram])

	s := sit(t, tb)
	s.all(alice, 1, 1, 1, 1, 1)
	s.all(bram, 2, 2, 2, 2, 2)
	s.settle()
	live := tb.ToData()
	require.NotEmpty(t, live.Game.Made, "the game itself keeps the marks until the next hand")
	assert.Equal(t, 14, live.Game.PerPlayer["watch"][bram])

	saved := tb.ToDataBetweenHands()
	assert.Empty(t, saved.Game.Made)
	assert.Equal(t, 0, saved.Game.PerPlayer["watch"][bram], "a per-hand score is back at its start")
	assert.Equal(t, 3, saved.Game.PerPlayer["palm-uses"][alice])
	assert.Equal(t, live.Game.Shared, saved.Game.Shared, "the pot is not per hand")
	assert.Equal(t, live, tb.ToData(), "saving changes nothing in the table")
	_, err = handplay.Load(saved, ladysFavor())
	assert.NoError(t, err, "and what is saved loads")
}
