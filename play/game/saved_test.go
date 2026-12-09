// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// Two real saves written by play/game v0.3.0 (the bytes its ToData produced for
// a hand with an ask open, and for a table before its first hand).
const (
	v030HandSave = `{"players":["ana","bo","cy"],"seated":["ana","bo","cy"],"shared":{"pot":100},"per_player":{"mark":{"ana":2,"bo":2,"cy":2},"palm-uses":{"ana":3,"bo":3,"cy":3},"watch":{"ana":0,"bo":0,"cy":0}},"made":[{"player":"cy","move":"watch"}],"ask":{"key":"perception","move":"watch","player":"cy"},"hand":2,"at":[1]}`
	v030Table    = `{"seated":["ana"],"shared":{"pot":0},"per_player":{"mark":{"ana":2},"palm-uses":{"ana":3},"watch":{"ana":0}},"hand":0}`
)

// withBodies is seatDef with a body on the ask, so a body that leaked into a
// save would show (the words in it are placeholders).
func withBodies() game.Definition {
	def := seatDef()
	for i := range def.Moves {
		if def.Moves[i].Ask != nil {
			def.Moves[i].Ask.Body = json.RawMessage(`{"detail": "placeholder"}`)
		}
	}
	return def
}

func TestAGameSavedBeforeRequestsLoadsUnchanged(t *testing.T) {
	for name, save := range map[string]string{"a hand with an ask open": v030HandSave, "a table before its first hand": v030Table} {
		t.Run(name, func(t *testing.T) {
			var data game.GameData
			require.NoError(t, json.Unmarshal([]byte(save), &data))
			g, err := game.Load(data, withBodies())
			require.NoError(t, err)
			again, err := json.Marshal(g.ToData())
			require.NoError(t, err)
			require.Equal(t, save, string(again), "not one saved byte moves")
		})
	}

	var data game.GameData
	require.NoError(t, json.Unmarshal([]byte(v030HandSave), &data))
	g, err := game.Load(data, withBodies())
	require.NoError(t, err)
	require.Equal(t, game.WaitAsk, next(t, g).Kind)
	require.JSONEq(t, `{"detail": "placeholder"}`, string(next(t, g).Ask.Body), "the body comes from the definition")
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: cy, Result: 5})
	require.NoError(t, err, "the loaded ask is answered by its kind")
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: core.EntityID("cy"), Result: 5})
	require.ErrorIs(t, err, game.ErrNoAsk, "and only once")
}

func TestADefinitionWithNoEffectsWritesNoOn(t *testing.T) {
	raw, err := json.Marshal(ladys())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"ask":{"kind":"perception"}`, "positive first: the definition is written")
	require.NotContains(t, string(raw), `"on"`)
	require.NotContains(t, string(raw), `"body"`)

	raw, err = json.Marshal(withOn(ladys(), game.Effect{Moment: game.Settled, To: game.EveryoneIn, Request: mark("k")}))
	require.NoError(t, err)
	require.Contains(t, string(raw), `"on":[{"moment":"settled","to":"everyone_in","request":{"kind":"k","body":`)
}
