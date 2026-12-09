// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// betweenHands is the waiting fixture's table after its first hand is called
// off: ana and bo seated, both guards, the game dealt once and no hand open.
func betweenHands(t *testing.T) (*waiting, tableplay.SittingData) {
	t.Helper()
	w := newWaiting(t, "")
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: w.data, Door: w.door})
	require.NoError(t, err)
	_, err = tableplay.ViewOf(called.Data)
	require.NoError(t, err, "positive first: the table between hands loads")

	return w, called.Data
}

func watchAs(data tableplay.SittingData, member string, c *fakeChecker) (*tableplay.WatchOutput, error) {
	return tableplay.Watch(ctx(), &tableplay.WatchInput{Door: openDoor(), Data: data, Member: member, Checker: c})
}

// TestWatchBetweenHandsMarksTheNextHand: between hands a seat that has sat at
// the game may Watch, and it rolls nothing: it raises the game's `watch-next`
// score for him alone, which is kept in the sitting. A second press is
// ErrAlreadyWatching, and the refusals a watch always gave still stand.
func TestWatchBetweenHandsMarksTheNextHand(t *testing.T) {
	w, data := betweenHands(t)
	require.Zero(t, scoreOf(t, data, "watch-next", "ana"), "positive first: nobody is marked")
	calls := w.checker.calls()

	out, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	require.Equal(t, calls, w.checker.calls(), "marking rolls nothing")
	require.Len(t, out.Steps, 1, "and writes one step")
	require.Equal(t, tableplay.StepWatchNext, out.Steps[0].Kind)
	require.Equal(t, "ana", out.Steps[0].Seat)
	require.Equal(t, []string{"ana"}, out.Steps[0].Told, "told to the marker alone")
	require.False(t, out.Steps[0].RecordOnly)
	require.Equal(t, 1, scoreOf(t, out.Data, "watch-next", "ana"))
	require.Zero(t, scoreOf(t, out.Data, "watch-next", "bo"), "bo is not marked")
	require.Zero(t, watchOf(t, out.Data, "ana"), "no watch is rolled yet")

	again, err := watchAs(out.Data, "ana", w.checker)
	require.ErrorIs(t, err, tableplay.ErrAlreadyWatching, "once, for the next hand only")
	require.Nil(t, again)

	_, err = watchAs(data, "guard-a", w.checker)
	require.ErrorIs(t, err, tableplay.ErrGuardSeat)
	_, err = watchAs(data, "zed", w.checker)
	require.ErrorIs(t, err, tableplay.ErrNotSeated)
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Door: openDoor(), Data: data, Member: "cy"})
	require.NoError(t, err)
	_, err = watchAs(late.Data, "cy", w.checker)
	require.ErrorIs(t, err, tableplay.ErrNoHand, "cy has not sat at the game, which holds no mark for him")
	require.Equal(t, calls, w.checker.calls(), "every refusal comes before any roll")
}

func offersWatch(t *testing.T, data tableplay.SittingData, viewer string) bool {
	t.Helper()
	view, err := tableplay.ViewFor(data, viewer)
	require.NoError(t, err)
	for _, move := range view.Offered {
		if move.Name == "watch" {
			require.Equal(t, "watch", move.Sends, "it is sent as the watch the table already takes")
			return true
		}
	}

	return false
}

// TestWatchBetweenHandsIsOffered: between hands Watch is offered to every
// seated player the game holds a mark for, until he has pressed it, and what is
// offered is what the verb accepts. During a hand it is the ordinary watch.
func TestWatchBetweenHandsIsOffered(t *testing.T) {
	w, data := betweenHands(t)
	require.True(t, offersWatch(t, w.data, "ana"), "positive first: during a hand it is the ordinary watch")

	require.True(t, offersWatch(t, data, "ana"))
	require.True(t, offersWatch(t, data, "bo"))
	require.False(t, offersWatch(t, data, "guard-a"), "a guard has no screen")
	require.False(t, offersWatch(t, data, "zed"), "nor does a stranger")
	require.False(t, offersWatch(t, data, ""))
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Door: openDoor(), Data: data, Member: "cy"})
	require.NoError(t, err)
	require.False(t, offersWatch(t, late.Data, "cy"), "the verb refuses a seat the game holds no mark for, so it is not offered")
	require.True(t, offersWatch(t, late.Data, "ana"))

	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Door: openDoor(), Data: data, Member: "bo"})
	require.NoError(t, err)
	require.True(t, offersWatch(t, out.Data, "bo"), "a seat sitting out may mark the hand he sits back in for")

	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	require.False(t, offersWatch(t, marked.Data, "ana"), "once: the verb would refuse a second press")
	require.True(t, offersWatch(t, marked.Data, "bo"), "bo is not marked, and is still offered it")
}

// TestMyOwnViewSaysMyWatchIsSetForTheNextHand: the marker's own view says he is
// watching the next hand, so the screen can show the button pressed.
func TestMyOwnViewSaysMyWatchIsSetForTheNextHand(t *testing.T) {
	w, data := betweenHands(t)
	before, err := tableplay.ViewFor(data, "ana")
	require.NoError(t, err)
	require.False(t, before.WatchingNext, "positive first: not set until he presses it")

	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)
	mine, err := tableplay.ViewFor(marked.Data, "ana")
	require.NoError(t, err)
	require.True(t, mine.WatchingNext, "my own view says it is set")
}

// TestNoOtherSeatLearnsThatAPlayerMarkedHisWatch: the mark is the marker's
// alone. First (positive) his own view and his own step carry it; then no other
// seat's view, no ViewOf, no step view and no wire form of any of them says it.
// The saved sitting holds the score for the game, as it holds every seat's
// scores, but the table's history a reader sees (Past, Last, steps) never does.
func TestNoOtherSeatLearnsThatAPlayerMarkedHisWatch(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)

	mine, err := tableplay.ViewFor(marked.Data, "ana")
	require.NoError(t, err)
	require.True(t, mine.WatchingNext, "positive first: my own view carries it")
	require.Equal(t, []string{"ana"}, marked.Steps[0].Told, "and my own step is told to me")

	for _, viewer := range []string{"bo", "guard-a", "zed", ""} {
		theirs, err := tableplay.ViewFor(marked.Data, viewer)
		require.NoError(t, err)
		require.False(t, theirs.WatchingNext, "viewer %q", viewer)
		before, err := tableplay.ViewFor(data, viewer)
		require.NoError(t, err)
		require.Equal(t, marshal(t, before), marshal(t, theirs), "viewer %q sees the table exactly as before ana pressed it", viewer)
	}
	whole, err := tableplay.ViewOf(marked.Data)
	require.NoError(t, err)
	require.False(t, whole.WatchingNext, "the whole truth sets no flag")
	before, err := tableplay.ViewOf(data)
	require.NoError(t, err)
	require.Equal(t, marshal(t, before), marshal(t, whole), "and reads as it did before the press (history included)")

	for _, st := range marked.Steps {
		require.False(t, st.View.WatchingNext, "no step view carries the flag")
		require.NotContains(t, marshal(t, st.View), "watching_next")
	}
}
