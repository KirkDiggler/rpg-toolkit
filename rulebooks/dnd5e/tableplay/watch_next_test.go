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
	require.Empty(t, out.Steps, "and tells nobody")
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
