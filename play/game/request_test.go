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

// body is a request's body as a caller wrote it: odd spacing and key order,
// which a game that read and re-wrote it would lose. The words in it are our
// placeholders, never the operator's.
const body = `{ "zeta": 1,  "alpha": ["x", {"deep": true}] }`

// requestDef is a round of one OnTurn move whose ask carries body.
func requestDef() game.Definition {
	return game.Definition{
		Steps:  []game.Step{{Word: game.StepRound, Moves: []string{"try"}}},
		Moves:  []game.Move{{Name: "try", OnTurn: true, Ask: &game.Request{Kind: "kind-a", Body: json.RawMessage(body)}, Sets: "last"}},
		Scores: []game.Score{{Name: "last", PerPlayer: true}},
	}
}

func TestAnAskIsCarriedUnread(t *testing.T) {
	g := newGame(t, requestDef(), ana, bo)
	out, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "try"})
	require.NoError(t, err)
	require.Equal(t, "kind-a", out.Waits.Key, "the kind is the key the ask is answered by")
	require.Equal(t, body, string(out.Waits.Body), "the body comes back byte for byte")
	require.Equal(t, body, string(out.Next.Ask.Body), "and so does the wait")
	require.Equal(t, body, string(next(t, g).Ask.Body))

	saved, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(saved), "zeta", "a request is definition, never state")
	require.Contains(t, string(saved), `"ask":{"key":"kind-a","move":"try","player":"ana"}`)
}

func TestTheGameKeepsItsOwnCopyOfAnAsksBody(t *testing.T) {
	def := requestDef()
	g := newGame(t, def, ana, bo)
	def.Moves[0].Ask.Body[3] = 'X' // a body shared with the caller would change
	def.Moves[0].Ask.Kind = "changed"
	out, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "try"})
	require.NoError(t, err)
	require.Equal(t, body, string(out.Waits.Body), "the game's body is the one it was built with")
	require.Equal(t, "kind-a", out.Waits.Key)

	out.Waits.Body[3] = 'Y' // and what it hands back is a copy too
	require.Equal(t, body, string(next(t, g).Ask.Body))

	next(t, g).Ask.Body[3] = 'Z' // the wait is a copy as well
	require.Equal(t, body, string(next(t, g).Ask.Body))
}

func TestCheckRefusesAnAskWithNoKind(t *testing.T) {
	require.NoError(t, check(requestDef()), "positive first")
	def := requestDef()
	def.Moves[0].Ask = &game.Request{Body: json.RawMessage(`{}`)}
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `move "try"`)
	require.Contains(t, err.Error(), "no kind")
}

func TestCheckRefusesAnAsksBodyThatIsNotAnObject(t *testing.T) {
	for _, ok := range []string{``, `null`, ` null `, `{}`, body} {
		def := requestDef()
		def.Moves[0].Ask.Body = json.RawMessage(ok)
		require.NoError(t, check(def), "positive first: %q", ok)
	}
	for _, bad := range []string{`[1]`, `"x"`, `7`, `{"a":`, `{} {}`} {
		def := requestDef()
		def.Moves[0].Ask.Body = json.RawMessage(bad)
		err := check(def)
		require.ErrorIs(t, err, game.ErrBadDefinition, bad)
		require.Contains(t, err.Error(), "JSON object", bad)
	}
}

func TestAnAskOpenedByLoadCarriesItsBody(t *testing.T) {
	g := newGame(t, requestDef(), ana, bo)
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "try"})
	require.NoError(t, err)
	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	back, err := game.Load(data, requestDef())
	require.NoError(t, err)
	require.Equal(t, body, string(next(t, back).Ask.Body), "the body comes from the definition, not the save")
	_, err = back.Answer(&game.AnswerInput{Key: "kind-a", Player: core.EntityID("ana"), Result: 4})
	require.NoError(t, err)
}

func TestANullBodyIsAnAbsentBody(t *testing.T) {
	for name, raw := range map[string]string{"omitted": ``, "null": `null`} {
		t.Run(name, func(t *testing.T) {
			var def game.Definition
			require.NoError(t, json.Unmarshal([]byte(`{"id":"x","steps":[{"word":"round","moves":["try"]}],"moves":[{"name":"try","on_turn":true,"ask":{"kind":"kind-a"`+withBody(raw)+`}}]}`), &def))
			g := newGame(t, def, ana, bo)
			out, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "try"})
			require.NoError(t, err)
			require.Empty(t, out.Waits.Body, "no body comes back, whichever way it was written absent")
			require.Nil(t, out.Waits.Body)

			saved, err := json.Marshal(g.ToData())
			require.NoError(t, err)
			require.NotContains(t, string(saved), "body")
			again, err := json.Marshal(def)
			require.NoError(t, err)
			if raw == "" {
				require.NotContains(t, string(again), "body", "an omitted body writes none")
			}
		})
	}
}

func withBody(raw string) string {
	if raw == "" {
		return ""
	}
	return `,"body":` + raw
}
