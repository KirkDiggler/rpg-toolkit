// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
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
// score and its `<name>-uses` score, and nothing else is read: the sitting
// holds no other record of them.
func TestTheViewFlagsReadTheGame(t *testing.T) {
	w, _ := cheatInside(t, "ana", 2)
	chk := &insideChecker{}
	viewAs := func(viewer string) View {
		v, err := buildView(w.data, w.table, w.purses, sight{viewer: viewer})
		require.NoError(t, err)
		return v
	}

	// positive first: before ana watches or turns, the flags are the plain ones.
	before := seatOf(t, viewAs("ana"), "ana")
	require.False(t, before.Watching)
	require.False(t, before.Turned)
	require.NotNil(t, before.TurnsLeft)
	require.Equal(t, 2, *before.TurnsLeft)

	require.NoError(t, w.with(chk).watch(context.Background(), "ana"))
	require.NoError(t, w.with(chk).cheat(context.Background(), "ana", 2, 3))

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

			require.NoError(t, w.with(chk).watch(context.Background(), member))
			require.JSONEq(t, `{"t":10}`, string(w.data.WatchRolls[member]), "the working of the roll")

			require.NoError(t, w.with(chk).cheat(context.Background(), member, 2, 3))

			require.Len(t, chk.worsen, 1)
			require.Equal(t, 10, chk.worsen[0].Total, "the standing total handed to Worsen is the game's score")
			require.JSONEq(t, `{"t":10}`, string(chk.worsen[0].Roll), "with the standing working")
			score, err := w.table.Score(scoreWatch, core.EntityID(member))
			require.NoError(t, err)
			require.Equal(t, 6, score, "the game's watch score is the re-made total")
			require.JSONEq(t, `{"w":1}`, string(w.data.WatchRolls[member]), "WatchRolls holds the re-made working")

			require.NoError(t, w.with(chk).cheat(context.Background(), member, 4, 3))
			require.Len(t, chk.worsen, 1, "only the first cheat of a hand re-makes the watch")
		})
	}
}

// TestWhoWatchedIsTheGamesAndNotTheKeys: "is this seat watching" is read from
// the game's own mark of the once-a-hand `watch` move, by the view, by the
// compare and by the standing roll. WatchRolls' keys decide none of them: a
// seat that watched is watching with no key, and a key for a seat that did
// not is no watch. (Built on the work directly, past the load that refuses
// such a sitting, so each reader is asked on its own.)
func TestWhoWatchedIsTheGamesAndNotTheKeys(t *testing.T) {
	w, _ := cheatInside(t, "ana", 2)
	chk := &insideChecker{}
	require.NoError(t, w.with(chk).watch(context.Background(), "ana"))
	delete(w.data.WatchRolls, "ana")                               // the game still has her watch
	w.data.WatchRolls = map[string]json.RawMessage{"guard-b": nil} // and a key for a seat that never watched

	viewOfSeat := func(viewer string) HandSeatView {
		v, err := buildView(w.data, w.table, w.purses, sight{viewer: viewer})
		require.NoError(t, err)
		return seatOf(t, v, viewer)
	}
	require.True(t, viewOfSeat("ana").Watching, "the game made her watch")
	require.False(t, viewOfSeat("guard-b").Watching, "a key does not make a watch")

	scores, _, err := w.with(chk).compare(context.Background(), "guard-a", 1)
	require.NoError(t, err)
	for _, s := range scores {
		switch s.Member {
		case "ana":
			require.Equal(t, "watch", s.Source)
			require.Equal(t, 10, s.Score)
		case "guard-b":
			require.Equal(t, "passive", s.Source, "no watch, so the passive Perception")
		}
	}
}
