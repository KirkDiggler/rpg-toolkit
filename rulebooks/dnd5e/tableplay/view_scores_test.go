// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// Every number and name here comes from the contest fixture and is a
// PLACEHOLDER OF OURS (bar 12, a drink of 20 or 14, the pot "kitty").

func viewScore(t *testing.T, v tableplay.View, name, member string) int {
	t.Helper()
	for _, s := range v.Scores {
		if s.Name == name && s.Member == member {
			return s.Value
		}
	}
	t.Fatalf("no score %q for %q in %+v", name, member, v.Scores)
	return 0
}

func TestTheContestViewShowsTheBarAndEachSeatsDrinks(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	// declaration order: the bar, then each seat still in, play order (the pot is left out).
	assert.Equal(t, []tableplay.ScoreView{
		{Name: contestBar, Value: contestBarAt},
		{Name: contestDrinks, Member: "alice"},
		{Name: contestDrinks, Member: "bram"},
	}, view.Scores)
}

func TestTheDiceTablesViewShowsNoScores(t *testing.T) {
	data, _ := dealtAna(t)
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, view.Hand, "positive first: a hand is open and the view reads it")
	require.NotEmpty(t, view.Hand.Seats)
	assert.Empty(t, view.Scores, "the dice game's scores are the table's bookkeeping, not the author's")
}

func TestTheBarMovesWhenARoundIsRaised(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	first, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	v, err := tableplay.ViewOf(first.Data, allKinds)
	require.NoError(t, err)
	assert.Equal(t, contestBarAt, viewScore(t, v, contestBar, ""), "the round is not over: the bar stays")
	assert.Equal(t, 20, viewScore(t, v, contestDrinks, "alice"), "read now, not as dealt")

	second, _, err := drinkBy(t, first.Data, "bram", 20)
	require.NoError(t, err)
	v, err = tableplay.ViewOf(second.Data, allKinds)
	require.NoError(t, err)
	assert.Equal(t, contestBarAt+1, viewScore(t, v, contestBar, ""), "the round raised the bar")
}

func TestTheKittyIsNotListedTwice(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, view.Hand)
	assert.Positive(t, view.Hand.Pot, "positive first: the pot holds the stakes")
	require.NotEmpty(t, view.Scores, "positive first: the list holds something")
	for _, s := range view.Scores {
		assert.NotEqual(t, contestPot, s.Name, "the pot is Hand.Pot, drawn once")
	}
}

func TestABystanderAndEverySeatReadTheSameScores(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	played, _, err := drinkBy(t, data, "alice", 14)
	require.NoError(t, err)
	whole, err := tableplay.ViewOf(played.Data, allKinds)
	require.NoError(t, err)
	require.NotEmpty(t, whole.Scores)
	require.Equal(t, 14, viewScore(t, whole, contestDrinks, "alice"), "positive first: a drink is on the list")
	for _, viewer := range []string{"alice", "bram", ""} {
		v, err := tableplay.ViewFor(played.Data, viewer, allKinds)
		require.NoError(t, err)
		assert.Equal(t, whole.Scores, v.Scores, "viewer %q reads the same list", viewer)
	}
}

func TestADiceGameViewNeverGainsScoresForAnyViewer(t *testing.T) {
	data, _ := dealtAna(t)
	for _, viewer := range []string{"ana", ""} {
		v, err := tableplay.ViewFor(data, viewer, allKinds)
		require.NoError(t, err)
		require.NotNil(t, v.Hand, "positive first")
		assert.Empty(t, v.Scores, "viewer %q", viewer)
	}
}
