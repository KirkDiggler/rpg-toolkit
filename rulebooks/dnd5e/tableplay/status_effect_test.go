// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
		s.Game.Authored.Play.On = []game.Effect{failEffect("give-status", `{"status":"stupor"}`)}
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

// An effect the table cannot carry out is refused when the table is built, not
// dropped: a game that asks for a note, or anything else the table has no kind
// for, would otherwise play on without it. The registry of kinds replaces this.
func TestAnEffectOfAKindTheTableCannotCarryOutIsRefusedByItsKind(t *testing.T) {
	ok := contestSettings()
	ok.Game.Authored.Play.On = []game.Effect{failEffect("give-status", `{"status":"stupor"}`)}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: ok})
	require.NoError(t, err, "positive first: the kind the table carries out is accepted")

	for name, e := range map[string]game.Effect{
		"on the move's ask failing": failEffect("note", `{"text":"hello"}`),
		"on another moment":         {Moment: game.HandStarted, To: game.EveryoneIn, Request: game.Request{Kind: "announce"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := contestSettings()
			s.Game.Authored.Play.On = []game.Effect{failEffect("give-status", `{"status":"stupor"}`), e}
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			assert.Contains(t, err.Error(), `"`+e.Request.Kind+`"`, "the reason names the kind")
			assert.Contains(t, err.Error(), "Play.On[1]", "and the effect")
			assert.Contains(t, err.Error(), "give-status", "and the one kind the table carries out")
		})
	}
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

// A saved dice table cannot carry a fail_status: the dice game's rules are built
// from its settings when it loads and are never written, and the only place the
// key was ever written is an authored game's rules, in a test. Every saved table
// this repository holds is read here.
func TestNoSavedTableCarriesAFailStatus(t *testing.T) {
	var files []string
	for _, pattern := range []string{"testdata/*.json", "../session/testdata/table_sitting_*.json"} {
		got, err := filepath.Glob(pattern)
		require.NoError(t, err)
		files = append(files, got...)
	}
	require.GreaterOrEqual(t, len(files), 4, "positive first: the saved tables are found")
	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "fail_status", f)
	}

	// and the dice table, as it is saved from its settings, has none either.
	assert.NotContains(t, marshal(t, contestAlice(t)), "fail_status")
}
