// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

func seatOf(t *testing.T, v View, member string) HandSeatView {
	t.Helper()
	require.NotNil(t, v.Hand)
	for _, s := range v.Hand.Seats {
		if s.Member == member {
			return s
		}
	}
	require.Failf(t, "no such seat", "%s is not in the hand", member)

	return HandSeatView{}
}

// TestTheViewFlagsReadTheGame: a seat's Watching, Turned and TurnsLeft are the
// game's: the watch it made (WatchRolls holds the seat), its `<name>-made`
// score and its `<name>-uses` score. They survive a save that has dropped the
// old record of them (Watch and Turns), so nothing else is read.
func TestTheViewFlagsReadTheGame(t *testing.T) {
	w, _ := cheatInside(t, "ana", 2)
	chk := &insideChecker{}
	viewAs := func(viewer string) View {
		data := w.data
		data.Watch, data.Turns = nil, nil // the old record is not what the view reads
		v, err := buildView(data, w.table, w.purses, sight{viewer: viewer})
		require.NoError(t, err)
		return v
	}

	// positive first: before ana watches or turns, the flags are the plain ones.
	before := seatOf(t, viewAs("ana"), "ana")
	require.False(t, before.Watching)
	require.False(t, before.Turned)
	require.NotNil(t, before.TurnsLeft)
	require.Equal(t, 2, *before.TurnsLeft)

	require.NoError(t, w.watch(context.Background(), "ana", chk))
	require.NoError(t, w.cheat(context.Background(), "ana", 2, 3, chk))

	ana := seatOf(t, viewAs("ana"), "ana")
	require.True(t, ana.Watching, "the game holds her watch")
	require.True(t, ana.Turned, "the game holds that she cheated")
	require.NotNil(t, ana.TurnsLeft)
	require.Equal(t, 1, *ana.TurnsLeft, "the game's uses left")
	other := seatOf(t, viewAs("guard-a"), "ana")
	require.False(t, other.Watching, "another seat's view carries none of it")
	require.False(t, other.Turned)
	require.Nil(t, other.TurnsLeft)
}

// TestAWatchRemadeByACheatIsTheGamesScoreOnly: a watch and then a cheat. The
// game's `watch` score is the re-made total, and WatchRolls holds the re-made
// working for any later Worsen, never a total.
func TestAWatchRemadeByACheatIsTheGamesScoreOnly(t *testing.T) {
	for _, member := range []string{"ana", "guard-a"} {
		t.Run(member, func(t *testing.T) {
			w, _ := cheatInside(t, member, 3)
			chk := &insideChecker{}

			require.NoError(t, w.watch(context.Background(), member, chk))
			require.JSONEq(t, `{"t":10}`, string(w.data.WatchRolls[member]), "the working of the roll")

			require.NoError(t, w.cheat(context.Background(), member, 2, 3, chk))

			require.Len(t, chk.worsen, 1)
			require.Equal(t, 10, chk.worsen[0].Total, "the standing total handed to Worsen is the game's score")
			require.JSONEq(t, `{"t":10}`, string(chk.worsen[0].Roll), "with the standing working")
			score, err := w.table.Score(scoreWatch, core.EntityID(member))
			require.NoError(t, err)
			require.Equal(t, 6, score, "the game's watch score is the re-made total")
			require.JSONEq(t, `{"w":1}`, string(w.data.WatchRolls[member]), "WatchRolls holds the re-made working")

			require.NoError(t, w.cheat(context.Background(), member, 4, 3, chk))
			require.Len(t, chk.worsen, 1, "only the first cheat of a hand re-makes the watch")
		})
	}
}
