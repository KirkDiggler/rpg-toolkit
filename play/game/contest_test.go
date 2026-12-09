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

// contest is the drinking contest written in the base game's words alone: pay
// a stake, then rounds of one drink each, the shared dc rising every round
// after the first, a failed answer putting its player out, the last one in
// taking the pot. Every number is a placeholder of ours.
func contest() game.Definition {
	return game.Definition{
		ID:   "drinking-contest",
		Name: "Drinking contest (placeholder)",
		Steps: []game.Step{
			{Word: game.StepOpen, Cost: "stake", Into: "pot"},
			{
				Word:  game.StepRepeat,
				Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				Raise: []game.Raise{{Score: "dc", Amount: 1}},
				Steps: []game.Step{{Word: game.StepRound, Moves: []string{"drink"}}},
			},
			{Word: game.StepSettle, From: "pot"},
		},
		Moves: []game.Move{
			{Name: "drink", OnTurn: true, Ask: &game.Request{Kind: "con-save"}, Sets: "last", OutBelow: "dc"},
		},
		Scores: []game.Score{
			{Name: "pot"},
			{Name: "dc", PerHand: true, Start: 10}, // (placeholder)
			{Name: "last", PerPlayer: true, PerHand: true},
		},
		Winner: game.WinHighest,
		Tie:    game.TieSplit,
	}
}

// round has each player drink once, in order, with the result the map gives
// (a player with no entry has already left the game and is skipped).
func round(t *testing.T, g *game.Game, results map[core.EntityID]int, order ...core.EntityID) {
	t.Helper()
	for _, p := range order {
		w := next(t, g)
		if w.Kind != game.WaitMoves {
			return
		}
		r, ok := results[p]
		if !ok {
			continue
		}
		drinks(t, g, p, r)
		if next(t, g).Kind == game.WaitCounts {
			_, err := g.Advance(&game.AdvanceInput{Player: p})
			require.NoError(t, err)
		}
	}
}

func TestTheDrinkingContestPlaysThroughTheGame(t *testing.T) {
	g := newGame(t, contest(), ana, bo, cy)
	require.Equal(t, 60, score(t, g, "pot", ana), "everyone paid the stake")

	round(t, g, map[core.EntityID]int{ana: 12, bo: 9, cy: 15}, ana, bo, cy) // dc 10: bo is out
	require.Equal(t, 11, score(t, g, "dc", ana), "the dc rose for the second round")
	require.Equal(t, []core.EntityID{ana, cy}, next(t, g).Players)

	round(t, g, map[core.EntityID]int{ana: 10, cy: 11}, ana, cy) // dc 11: ana is out
	w := next(t, g)
	require.Equal(t, game.WaitSettle, w.Kind, "the last one in is left")
	require.Equal(t, []core.EntityID{cy}, w.Players)

	out, err := g.Settle(&game.SettleInput{})
	require.NoError(t, err)
	require.Equal(t, []game.Share{{Player: cy, Amount: 60}}, out.Shares)
	require.Zero(t, score(t, g, "pot", ana))
}

func TestEveryoneFailingInOneRoundEndsTheHandAndKeepsThePot(t *testing.T) {
	g := newGame(t, contest(), ana, bo, cy)
	// positive first: a round where someone passes goes on to the second.
	round(t, g, map[core.EntityID]int{ana: 12, bo: 12, cy: 9}, ana, bo, cy)
	require.Equal(t, game.WaitMoves, next(t, g).Kind)
	require.Equal(t, []core.EntityID{ana, bo}, next(t, g).Players)

	g = newGame(t, contest(), ana, bo, cy)
	drinks(t, g, ana, 1)
	drinks(t, g, bo, 1)
	out := drinks(t, g, cy, 1)
	require.Equal(t, game.WaitHand, out.Next.Kind, "nobody is left, so the hand is over")
	require.Equal(t, 60, score(t, g, "pot", ana), "the pot stays: nobody won it")
	for _, m := range out.Milestones {
		require.NotEqual(t, game.Paid, m.Kind, "nothing is paid out")
	}

	_, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	require.Equal(t, 60, score(t, g, "pot", ana), "the pot carries to the next hand")
	require.Equal(t, 10, score(t, g, "dc", ana), "the dc starts again each hand")
}

func TestARaisedScoreSurvivesASaveAndLoad(t *testing.T) {
	g := newGame(t, contest(), ana, bo, cy)
	round(t, g, map[core.EntityID]int{ana: 12, bo: 9, cy: 15}, ana, bo, cy)
	require.Equal(t, 11, score(t, g, "dc", ana))

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	back, err := game.Load(data, contest())
	require.NoError(t, err)
	require.Equal(t, g.ToData(), back.ToData())
	require.Equal(t, 11, score(t, back, "dc", ana), "the raised dc is held")
	require.Equal(t, []core.EntityID{ana, cy}, next(t, back).Players, "bo's fold is held")

	round(t, back, map[core.EntityID]int{ana: 10, cy: 11}, ana, cy)
	require.Equal(t, game.WaitSettle, next(t, back).Kind, "the loaded game plays on: ana fails the raised dc")
}

// earlierSave is a game saved before OutBelow and Raise existed, as the
// save of that time wrote it (a Lady's Favor hand, bo folded, ana's watch
// asked). GameData did not change, so it is the shape in the wild.
const earlierSave = `{
  "players": ["ana", "bo", "cy"],
  "seated": ["ana", "bo", "cy"],
  "folded": ["bo"],
  "shared": {"pot": 60},
  "per_player": {"palm-uses": {"ana": 3, "bo": 3, "cy": 2}, "watch": {"ana": 0, "bo": 0, "cy": 0}},
  "made": [{"player": "ana", "move": "watch"}],
  "ask": {"key": "perception", "move": "watch", "player": "ana"},
  "hand": 2,
  "at": [1]
}`

func TestAGameSavedBeforeLoadsUnchanged(t *testing.T) {
	var data game.GameData
	require.NoError(t, json.Unmarshal([]byte(earlierSave), &data))
	g, err := game.Load(data, ladys())
	require.NoError(t, err)

	w := next(t, g)
	require.Equal(t, game.WaitAsk, w.Kind)
	require.Equal(t, "perception", w.Ask.Key)
	require.Equal(t, 2, score(t, g, "palm-uses", cy))
	out, err := g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 3})
	require.NoError(t, err)
	require.Equal(t, game.WaitCounts, out.Next.Kind, "a move with no OutBelow never folds on an answer")
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.ErrorIs(t, err, game.ErrNotInGame, "bo stays out")

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	require.JSONEq(t, `{"players":["ana","bo","cy"],"seated":["ana","bo","cy"],"folded":["bo"],"shared":{"pot":60},
	  "per_player":{"palm-uses":{"ana":3,"bo":3,"cy":2},"watch":{"ana":3,"bo":0,"cy":0}},
	  "made":[{"player":"ana","move":"watch"}],"hand":2,"at":[1],"reporting":"ana","reporting_move":"watch"}`, string(raw))
}

func TestADefinitionWithoutTheNewWordsWritesNone(t *testing.T) {
	raw, err := json.Marshal(ladys())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"ask":{"kind":"perception"}`, "positive first: the definition is written")
	require.NotContains(t, string(raw), "out_below")
	require.NotContains(t, string(raw), "raise")

	raw, err = json.Marshal(contest())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"out_below":"dc"`)
	require.Contains(t, string(raw), `"raise":[{"score":"dc","amount":1}]`)
}

func TestAContestDefinitionIsRefusedAtBuildByItsReason(t *testing.T) {
	require.NoError(t, check(contest()), "positive first")

	def := contest()
	def.Moves[0].OutBelow = "nope"
	_, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "no score")

	def = contest()
	def.Steps[1].Raise = []game.Raise{{Score: "last", Amount: 1}}
	_, err = game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "per player")

	data := newGame(t, contest(), ana, bo).ToData()
	_, err = game.Load(data, def)
	require.ErrorIs(t, err, game.ErrBadDefinition, "Load runs Check too")
}
