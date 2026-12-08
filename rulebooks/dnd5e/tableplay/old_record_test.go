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
	watched, err := tableplay.Watch(ctx(), &tableplay.WatchInput{
		Door: openDoor(), Data: data, Member: "ana", Checker: checker,
	})
	require.NoError(t, err)
	_, err = tableplay.ViewOf(watched.Data)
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

			_, err := tableplay.ViewOf(old)
			require.ErrorIs(t, err, handplay.ErrInvalidData)
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.ErrorContains(t, err, `"`+key+`"`, "refused by the key's name")
			require.ErrorContains(t, err, "old shape")
			require.ErrorContains(t, err, "the game's scores", "with its reason")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Door: openDoor(), Data: old, Member: "zed"})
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
