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

// TestANewcomerWhoMarksLeavesAndSitsAgainHasNoMarkAndMayMarkAgain: leaving drops
// the mark (the standing rule), and sitting again he is seated at the game still,
// so he is offered Watch and may press it once more.
func TestANewcomerWhoMarksLeavesAndSitsAgainHasNoMarkAndMayMarkAgain(t *testing.T) {
	w, data := betweenHands(t)
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	require.NoError(t, err)
	marked, err := watchAs(late.Data, "cy", w.checker)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "cy"), "positive first: he marked")

	left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: marked.Data, Member: "cy", Host: tableplay.HostOf(nil, w.door, nil), Roller: threes{}})
	require.NoError(t, err)
	back, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: left.Data, Member: "cy"})
	require.NoError(t, err, "sitting again is no error, though the game still holds him")
	require.Zero(t, scoreOf(t, back.Data, "watch-next", "cy"), "the mark left with him")
	require.True(t, offersWatch(t, back.Data, "cy"))
	again, err := watchAs(back.Data, "cy", w.checker)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, again.Data, "watch-next", "cy"), "and he may mark again")
}

// TestAWatchBeforeTheFirstDealIsRefusedByItsReason: each refusal on a fresh
// request, by the error that names why, and none rolls anything.
func TestAWatchBeforeTheFirstDealIsRefusedByItsReason(t *testing.T) {
	w, data := undealt(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err, "positive first: a seated player's watch is taken")
	calls := w.checker.calls()

	_, err = watchAs(data, "zed", w.checker)
	require.ErrorIs(t, err, tableplay.ErrNotSeated, "a stranger is not seated")
	_, err = watchAs(data, "guard-a", w.checker)
	require.ErrorIs(t, err, tableplay.ErrGuardSeat, "a guard has no screen")
	_, err = watchAs(marked.Data, "ana", w.checker)
	require.ErrorIs(t, err, tableplay.ErrAlreadyWatching, "once")
	require.Equal(t, calls, w.checker.calls(), "every refusal comes before any roll")
}

// TestTheMarkBeforeTheFirstDealIsTheMarkersAlone: pressing it changes no other
// viewer's view of the table, the whole truth included.
func TestTheMarkBeforeTheFirstDealIsTheMarkersAlone(t *testing.T) {
	w, data := undealt(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	mine, err := tableplay.ViewFor(marked.Data, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.WatchingNext, "positive first: my own view carries it")
	for _, viewer := range []string{"bo", "guard-a", "zed", ""} {
		before, err := tableplay.ViewFor(data, viewer, allKinds)
		require.NoError(t, err)
		after, err := tableplay.ViewFor(marked.Data, viewer, allKinds)
		require.NoError(t, err)
		require.False(t, after.WatchingNext, "viewer %q", viewer)
		require.Equal(t, marshal(t, before), marshal(t, after), "viewer %q sees the table as before ana pressed it", viewer)
	}
	whole, err := tableplay.ViewOf(marked.Data, allKinds)
	require.NoError(t, err)
	require.False(t, whole.WatchingNext)
}

// TestASittingSavedBeforeThisBuildHoldsNoGameAndDealsTheSameBytes: a sitting a
// build before this one saved, with seats taken and nothing dealt, holds no game;
// it loads, is viewed, and deals to the very bytes the new sitting deals to
// (the game's seated order is the same), and a Sit on it makes the game.
func TestASittingSavedBeforeThisBuildHoldsNoGameAndDealsTheSameBytes(t *testing.T) {
	w, data := undealt(t)
	older := marshalRoundTrip(t, data)
	older.Play.Game = nil
	require.NotNil(t, data.Play.Game, "positive first: the new one holds a game")
	_, err := tableplay.ViewOf(older, allKinds)
	require.NoError(t, err, "the older one loads")

	fromOlder, err := dealNext(w, older, w.teller)
	require.NoError(t, err, "and plays")
	w2, _ := undealt(t)
	fromNew, err := dealNext(w2, data, w2.teller)
	require.NoError(t, err)
	require.Equal(t, marshal(t, fromOlder.Data), marshal(t, fromNew.Data), "the deal makes the same sitting from either")

	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: older, Member: "cy"})
	require.NoError(t, err)
	require.NotNil(t, sat.Data.Play.Game, "a Sit on it makes the game")
	require.True(t, offersWatch(t, sat.Data, "ana"), "and every seat holds his mark then")
}

// TestASeatTakenMidHandMayMarkHisWatchOnceThatHandEnds: cy sits while a hand is
// open and is not in it; when it ends, with nobody else sitting, he is offered
// Watch for the next hand and his mark is taken, and it is his alone. Leaving
// drops it.
func TestASeatTakenMidHandMayMarkHisWatchOnceThatHandEnds(t *testing.T) {
	w := newWaiting(t, "")
	mid, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: "cy"})
	require.NoError(t, err)
	require.True(t, offersWatch(t, mid.Data, "ana"), "positive first: during the hand, ana is offered the ordinary watch")

	ended, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: mid.Data, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)
	require.True(t, offersWatch(t, ended.Data, "ana"), "positive first: a seat that played is offered it, as the hand ends")
	require.True(t, offersWatch(t, ended.Data, "cy"), "and so is the seat taken mid-hand, with nobody else sitting")
	marked, err := watchAs(ended.Data, "cy", w.checker)
	require.NoError(t, err)
	require.Equal(t, 1, scoreOf(t, marked.Data, "watch-next", "cy"))
	for _, viewer := range []string{"ana", "bo", "zed", ""} {
		theirs, err := tableplay.ViewFor(marked.Data, viewer, allKinds)
		require.NoError(t, err)
		require.False(t, theirs.WatchingNext, "the mark is his alone: viewer %q", viewer)
	}

	left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: marked.Data, Member: "cy", Host: tableplay.HostOf(nil, w.door, nil), Roller: threes{}})
	require.NoError(t, err)
	back, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: left.Data, Member: "cy"})
	require.NoError(t, err)
	require.Zero(t, scoreOf(t, back.Data, "watch-next", "cy"), "leaving dropped it")
}
