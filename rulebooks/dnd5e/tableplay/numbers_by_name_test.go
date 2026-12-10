// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S24b. Every score of the game is handed to a row by its own name, and
// `<place>.<face>` is handed for each place the seat sees. The contest's
// names are the fixture's placeholders.

func TestAScoreIsHandedByItsOwnNameASeatsOwnValueForAPerPlayerOne(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {contestBarAt + 2}, "guard-b": {contestBarAt}})
	told := &scriptTeller{answers: map[string]map[tableplay.Moment][]string{}}
	door := doorFor(d.data, map[string]int{"alice": 100})
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: d.data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(d.checker, door, d.statuses), Teller: told,
	})
	require.NoError(t, err)
	var firstA, firstB *tableplay.Telling
	for i := range told.tellings {
		in := &told.tellings[i]
		if in.Moment != tableplay.MomentTurn {
			continue
		}
		if in.Member == "guard-a" && firstA == nil {
			firstA = in
		}
		if in.Member == "guard-b" && firstB == nil {
			firstB = in
		}
	}
	require.NotNil(t, firstA, "positive first: guard-a is told his turn")
	require.NotNil(t, firstB)
	assert.Equal(t, contestBarAt, firstA.Numbers[contestBar], "a shared score by its name")
	assert.Equal(t, 0, firstA.Numbers[contestDrinks], "his own value, before he drinks")
	assert.Equal(t, 0, firstB.Numbers[contestDrinks], "guard-b is handed HIS drinks, not guard-a's %d", contestBarAt+2)
	assert.NotContains(t, firstA.Numbers, contestPot, "the pot is `pot`, not its own name")
	assert.Contains(t, tableplay.NoticesFor(d.data.Settings.Game), contestDrinks)
	assert.Contains(t, tableplay.NoticesFor(d.data.Settings.Game), contestBar)
	assert.NotContains(t, tableplay.NoticesFor(d.data.Settings.Game), contestPot)
}

func TestACupAndAShowingPlaceCountOnePlaceEach(t *testing.T) {
	g := messHall().Game
	notices := tableplay.NoticesFor(g)
	for _, name := range []string{"cup.3", "showing.3", "kept.3"} {
		assert.Contains(t, notices, name, "a place a seat sees, a face of the die")
	}
	assert.NotContains(t, notices, "unrolled.3", "a place that only counts has no faces")
	assert.NotContains(t, notices, "turns_left")
}

func TestATurnsLeftRowIsRefusedByNameSayingWhatToWrite(t *testing.T) {
	instead, ok := tableplay.RetiredNumber("turns_left")
	require.True(t, ok)
	assert.Contains(t, instead, "Palm-uses", "what to write instead: the move's own uses score")
	_, ok = tableplay.RetiredNumber("pot")
	assert.False(t, ok, "positive: a number that stays is not retired")

	w, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{ID: "a", Game: messHall().Game, Members: []string{"x"}}}, Host: anyHost})
	require.NoError(t, err)
	instead, ok = w.Retired("turns_left")
	require.True(t, ok)
	assert.Contains(t, instead, "uses score")
}

func TestTheSitesNoticesAreEveryGamesNames(t *testing.T) {
	big := messHall().Game
	big.ID = "big"
	big.Rules = tablegame.Rules{Dice: 3, Sides: 8, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4, 5, 6, 7, 8}}
	w, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{
		{ID: "a", Game: messHall().Game, Members: []string{"x"}}, {ID: "b", Game: big, Members: []string{"y"}},
	}, Host: anyHost})
	require.NoError(t, err)
	notices := w.Notices()
	assert.Contains(t, notices, "cup.8", "the eight-sided game's faces")
	assert.Contains(t, notices, "cup.6")
	for i := 1; i < len(notices); i++ {
		require.Less(t, notices[i-1], notices[i], "sorted, and no name twice")
	}
}
