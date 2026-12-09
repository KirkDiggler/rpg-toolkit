// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// withRequests is the no-pieces game with a body on the move's ask and two effects
// that carry bodies. Every kind word and body is a placeholder of ours.
func withRequests() handplay.Rules {
	r := noPieces()
	r.Play.Moves[0].Ask = &game.Request{Kind: "check", Body: json.RawMessage(`{"how":"plain"}`)} // (placeholder)
	r.Play.On = []game.Effect{
		{Moment: game.AskFailed, Move: "try", To: game.ThePlayer, Request: game.Request{Kind: "mark", Body: json.RawMessage(`{"name":"marked"}`)}},
		{Moment: game.HandStarted, To: game.EveryoneIn, Request: game.Request{Kind: "note"}},
	}
	return r
}

func TestRulesCloneSharesNoRequestWithItsSource(t *testing.T) {
	src := withRequests()
	require.NoError(t, src.Check(), "positive first: the rules as written pass")

	cp := src.Clone()
	assert.Equal(t, src, cp, "positive first: a clone equals its source")

	cp.Play.Moves[0].Ask.Kind = "tampered"
	cp.Play.Moves[0].Ask.Body[2] = 'X'
	assert.Equal(t, "check", src.Play.Moves[0].Ask.Kind, "the move's ask is the clone's own")
	assert.JSONEq(t, `{"how":"plain"}`, string(src.Play.Moves[0].Ask.Body), "and so is its body")

	cp.Play.On[0].Request.Body[2] = 'X'
	assert.JSONEq(t, `{"name":"marked"}`, string(src.Play.On[0].Request.Body), "an effect's body is the clone's own")
	cp.Play.On[1].Move = "tampered"
	assert.Empty(t, src.Play.On[1].Move, "and the effects are a list of its own")
	cp.Play.On = append(cp.Play.On[:0], cp.Play.On[1:]...)
	assert.Len(t, src.Play.On, 2, "dropping one from the clone leaves the source whole")
}
