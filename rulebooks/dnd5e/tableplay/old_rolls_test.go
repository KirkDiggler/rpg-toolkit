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

// withoutRolls is a sitting as an earlier build saved it: its game holds no
// `rolls` score.
func withoutRolls(t *testing.T, d tableplay.SittingData) tableplay.SittingData {
	t.Helper()
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(mustJSON(t, d), &back))
	require.NotNil(t, back.Play.Game)
	require.Contains(t, back.Play.Game.PerPlayer, "rolls", "positive first: the sitting written now holds the score")
	delete(back.Play.Game.PerPlayer, "rolls")

	return back
}

// A sitting whose game was dealt by an earlier build, before the table counted
// each seat's rolls, is refused by name on load, mid-hand and between hands, and
// never migrated; a verb on it changes nothing.
func TestASittingDealtBeforeTheTableCountedRollsIsRefusedByName(t *testing.T) {
	w := newWaiting(t, "")
	_, err := tableplay.ViewOf(w.data, allKinds)
	require.NoError(t, err, "positive first: the shape written now loads")
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: w.data, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)

	for name, d := range map[string]tableplay.SittingData{"mid-hand": w.data, "between hands": called.Data} {
		t.Run(name, func(t *testing.T) {
			old := withoutRolls(t, d)
			_, err := tableplay.ViewOf(old, allKinds)
			require.ErrorIs(t, err, handplay.ErrInvalidData)
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.ErrorContains(t, err, `"rolls"`, "refused by the score's name")
			require.ErrorContains(t, err, "old shape")
			require.ErrorContains(t, err, "not migrated", "with its reason")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: old, Member: "zed"})
			require.ErrorContains(t, err, `"rolls"`, "a verb refuses it too")
		})
	}
}
