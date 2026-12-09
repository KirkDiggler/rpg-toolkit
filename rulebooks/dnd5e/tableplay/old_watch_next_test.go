// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// The mark survives a save and a load between hands: written as JSON and read
// back, the seat is still marked, still offered nothing more, and the deal that
// follows rolls it.
func TestTheMarkSurvivesASaveAndALoadBetweenHands(t *testing.T) {
	w, data := betweenHands(t)
	marked, err := watchAs(data, "ana", w.checker)
	require.NoError(t, err)

	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(mustJSON(t, marked.Data), &back))
	require.Equal(t, 1, scoreOf(t, back, "watch-next", "ana"), "read back, he is still marked")
	mine, err := tableplay.ViewFor(back, "ana", allKinds)
	require.NoError(t, err)
	require.True(t, mine.WatchingNext)
	require.False(t, offersWatch(t, back, "ana"))

	w.checker.totals["ana|perception"] = []int{14}
	out, err := dealNext(w, back, w.teller)
	require.NoError(t, err)
	require.Equal(t, 14, watchOf(t, out.Data, "ana"), "and the deal rolls it")
}

// withoutWatchNext is a sitting as the build before this one saved it: its game
// holds no `watch-next` score.
func withoutWatchNext(t *testing.T, d tableplay.SittingData) tableplay.SittingData {
	t.Helper()
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(mustJSON(t, d), &back))
	require.NotNil(t, back.Play.Game)
	require.Contains(t, back.Play.Game.PerPlayer, "watch-next", "positive first: the sitting written now holds the score")
	delete(back.Play.Game.PerPlayer, "watch-next")

	return back
}

// A sitting whose game was dealt before the table kept a mark to watch the next
// hand is refused by name on load, as one without `rolls` is, mid-hand and
// between hands, and never migrated; a verb on it changes nothing.
func TestASittingDealtBeforeTheTableKeptAWatchMarkIsRefusedByName(t *testing.T) {
	w, between := betweenHands(t)
	for name, d := range map[string]tableplay.SittingData{"mid-hand": w.data, "between hands": between} {
		t.Run(name, func(t *testing.T) {
			old := withoutWatchNext(t, d)
			_, err := tableplay.ViewOf(old, allKinds)
			require.ErrorIs(t, err, handplay.ErrInvalidData)
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.ErrorContains(t, err, `"watch-next"`, "refused by the score's name")
			require.ErrorContains(t, err, "old shape")
			require.ErrorContains(t, err, "not migrated", "with its reason")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: old, Member: "zed"})
			require.ErrorContains(t, err, `"watch-next"`, "a verb refuses it too")
		})
	}
}
