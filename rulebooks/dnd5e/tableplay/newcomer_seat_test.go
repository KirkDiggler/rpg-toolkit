// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// undealt is a table where ana and bo have sat and nothing has been dealt: the
// waiting fixture's settings, with no deal made.
func undealt(t *testing.T) (*waiting, tableplay.SittingData) {
	t.Helper()
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	data := newTable(t, settings, "ana", "bo")
	w := &waiting{
		t: t, data: data, door: doorFor(data, map[string]int{"ana": 100, "bo": 100}),
		checker: newChecker(t), teller: &scriptTeller{},
	}
	w.checker.totals["ana|perception"] = []int{17}
	w.checker.totals["bo|perception"] = []int{15}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		w.checker.passive[m] = 5
	}

	return w, data
}

// TestBeforeTheFirstHandASeatedPlayerMayMarkHisWatchAndItIsRolledAtTheDeal:
// positive first (he is offered Watch, presses it, and the mark is rolled at the
// first deal), then the absence: a bystander is offered nothing.
func TestBeforeTheFirstHandASeatedPlayerMayMarkHisWatchAndItIsRolledAtTheDeal(t *testing.T) {
	w, data := undealt(t)
	require.True(t, offersWatch(t, data, "ana"), "positive first: a seated player is offered Watch before any deal")
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "ana"))
	require.False(t, offersWatch(t, marked.Data, "ana"), "once")

	dealt, err := dealNext(w, marked.Data, w.teller)
	require.NoError(t, err)
	require.Equal(t, 1, perceptionAsks(w.checker, "ana"), "his Perception is rolled once, at the first deal")
	require.Equal(t, 17, watchOf(t, dealt.Data, "ana"))
	require.Zero(t, scoreOf(t, dealt.Data, "watch-next", "ana"), "the mark is spent")
	require.Zero(t, perceptionAsks(w.checker, "bo"), "bo pressed nothing")

	// the absence, after the positive above
	require.False(t, offersWatch(t, data, "zed"), "a bystander is not offered Watch")
	require.False(t, offersWatch(t, data, "guard-a"), "nor a guard")
	for _, viewer := range []string{"bo", "zed", ""} {
		theirs, err := tableplay.ViewFor(marked.Data, viewer, allKinds)
		require.NoError(t, err)
		require.False(t, theirs.WatchingNext, "the mark to watch the next hand is the marker's alone: viewer %q", viewer)
	}
}

// TestASittingSavedWithASeatTakenBeforeTheFirstDealReloadsAndDeals: what a Sit
// before the first deal saved loads, is viewed, and deals.
func TestASittingSavedWithASeatTakenBeforeTheFirstDealReloadsAndDeals(t *testing.T) {
	w, data := undealt(t)
	_, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err, "positive first: it loads")
	require.NotNil(t, data.Play.Game, "a seat taken before the first deal holds a game, with no hand open")
	require.Nil(t, data.Play.Board)

	dealt, err := dealNext(w, marshalRoundTrip(t, data), w.teller)
	require.NoError(t, err)
	require.NotNil(t, dealt.Data.Play.Board, "and it deals")
}

// marshalRoundTrip is the sitting as a host would store and fetch it.
func marshalRoundTrip(t *testing.T, data tableplay.SittingData) tableplay.SittingData {
	t.Helper()
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &back))

	return back
}
