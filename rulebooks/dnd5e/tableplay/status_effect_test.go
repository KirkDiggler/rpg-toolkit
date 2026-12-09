// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// failEffect is an effect of the game on its move's ask failing. The kind word
// is the table's scaffolding until the registry of kinds replaces it (placeholder).
func failEffect(kind, body string) game.Effect {
	e := game.Effect{Moment: game.AskFailed, Move: contestMove, To: game.ThePlayer, Request: game.Request{Kind: kind}}
	if body != "" {
		e.Request.Body = json.RawMessage(body)
	}
	return e
}

func TestTheFailStatusIsTheGamesAskFailedEffect(t *testing.T) {
	data, _ := contestPlayers(t, func(s *tableplay.Settings) {
		s.Game.Authored.Play.On = []game.Effect{
			failEffect("note", `{"status":"never"}`), // a request of another kind is no status
			failEffect("give-status", `{"status":"stupor"}`),
		}
	})
	given := &giveLog{}
	passed, _, err := drinkGiving(t, data, "alice", given, contestBarAt)
	require.NoError(t, err)
	require.Contains(t, kinds(passed.Steps), tableplay.StepSaved)
	assert.Empty(t, given.calls, "positive first: a passed save asks for no status")

	out, _, err := drinkGiving(t, passed.Data, "bram", given, contestBarAt-1)
	require.NoError(t, err)
	require.Contains(t, kinds(out.Steps), tableplay.StepFolded)
	require.Len(t, given.calls, 1, "a failed save asks for its status, once")
	assert.Equal(t, "stupor", given.calls[0].Status, "the status the game's effect names")
	assert.Equal(t, "bram", given.calls[0].Member)
}

func TestASavedSettingWithAFailStatusIsRefusedByName(t *testing.T) {
	good := marshal(t, contestSettings())
	var ok tableplay.Settings
	require.NoError(t, json.Unmarshal([]byte(good), &ok), "positive first: settings as written today load")

	old := strings.Replace(good, `"authored":{`, `"authored":{"fail_status":{"drink":"tipsy"},`, 1)
	require.Contains(t, old, "fail_status")
	var back tableplay.Settings
	err := json.Unmarshal([]byte(old), &back)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "fail_status")
	assert.Contains(t, err.Error(), "on: ask_failed")
}
