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

// TestAnOldSittingWithWatchTurnsOrTurnedIsRefusedByName: the game's scores are
// the one record of who watched and who cheated, so a sitting that carries the
// old record under `watch`, `turns` or `turned` is refused, by that key and
// with its reason, never migrated, and a verb on it changes nothing.
func TestAnOldSittingWithWatchTurnsOrTurnedIsRefusedByName(t *testing.T) {
	// positive first: the shape written now loads, mid-hand, after a watch.
	data, _ := dealtAna(t)
	checker := newChecker(t)
	checker.totals["ana|perception"] = []int{12}
	watched, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(checker, openDoor(), nil), Data: data, Member: "ana"})
	require.NoError(t, err)
	_, err = tableplay.ViewOf(watched.Data, allKinds)
	require.NoError(t, err)
	t.Run("the old keys are not written", func(t *testing.T) {
		var written map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(marshal(t, watched.Data)), &written))
		for _, key := range []string{"watch", "turns", "turned"} {
			require.NotContains(t, written, key, "nothing writes the old record any more")
		}
		require.Contains(t, written, "watch_rolls", "the working of the watch is kept")
	})

	for key, value := range map[string]string{
		"watch":  `{"ana":{"total":0}}`,
		"turns":  `{"ana":1}`,
		"turned": `["ana"]`,
	} {
		t.Run(key, func(t *testing.T) {
			var raw map[string]json.RawMessage
			require.NoError(t, json.Unmarshal([]byte(marshal(t, data)), &raw))
			raw[key] = json.RawMessage(value)
			var old tableplay.SittingData
			require.NoError(t, json.Unmarshal(mustJSON(t, raw), &old))

			_, err := tableplay.ViewOf(old, allKinds)
			require.ErrorIs(t, err, handplay.ErrInvalidData)
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.ErrorContains(t, err, `"`+key+`"`, "refused by the key's name")
			require.ErrorContains(t, err, "old shape")
			require.ErrorContains(t, err, "the game's scores", "with its reason")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: old, Member: "zed"})
			require.ErrorContains(t, err, `"`+key+`"`, "a verb refuses it too")
		})
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)

	return b
}

// TestAWatchRollTheGameDoesNotAgreeWithIsRefusedByName: WatchRolls holds only
// the working of a roll, and the game says who watched. A working for a seat
// whose watch the game has not made, and a watch the game made with no working
// where a cheat's Worsen would need one, are refused on load, by the seat's
// name and with the reason.
func TestAWatchRollTheGameDoesNotAgreeWithIsRefusedByName(t *testing.T) {
	settings := messHall()
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	table := newTable(t, settings, "ana")
	roller := newRoller(t, join(guardAFour(), guardBFour())...)
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: table, Member: "ana", Host: tableplay.HostOf(nil, doorFor(table, map[string]int{"ana": 100}), nil), Roller: roller,
	})
	require.NoError(t, err)
	checker := newChecker(t)
	checker.totals["ana|perception"] = []int{12}
	watched, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(checker, openDoor(), nil), Data: dealt.Data, Member: "ana"})
	require.NoError(t, err)
	_, err = tableplay.ViewOf(watched.Data, allKinds)
	require.NoError(t, err, "positive first: a working that agrees with the game loads")

	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(marshal(t, watched.Data)), &raw))
	for name, tc := range map[string]struct {
		rolls string
		says  string
	}{
		"a working for a seat that did not watch": {`{"ana":{"a":1},"guard-b":null}`, "guard-b"},
		"a watch with no working":                 {`{}`, "ana"},
	} {
		t.Run(name, func(t *testing.T) {
			bad := map[string]json.RawMessage{}
			for k, v := range raw {
				bad[k] = v
			}
			bad["watch_rolls"] = json.RawMessage(tc.rolls)
			var d tableplay.SittingData
			require.NoError(t, json.Unmarshal(mustJSON(t, bad), &d))
			_, err := tableplay.ViewOf(d, allKinds)
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.ErrorContains(t, err, tc.says)
			require.ErrorContains(t, err, "watch")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "zed"})
			require.Error(t, err, "a verb refuses it too")
		})
	}
}
