// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// raisingRepeat repeats one round of "pass" until one player is left, raising
// the shared score "dc" by 1 each pass (placeholder numbers).
func raisingRepeat() game.Definition {
	return game.Definition{
		Steps: []game.Step{{
			Word:  game.StepRepeat,
			Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
			Raise: []game.Raise{{Score: "dc", Amount: 1}},
			Steps: []game.Step{{Word: game.StepRound, Moves: []string{"pass"}, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}}},
		}},
		Moves:  []game.Move{{Name: "pass", OnTurn: true}},
		Scores: []game.Score{{Name: "dc", Start: 10}, {Name: "mark", PerPlayer: true}},
	}
}

// passRound has every player still in pass once.
func passRound(t *testing.T, g *game.Game, players ...core.EntityID) {
	t.Helper()
	for _, p := range players {
		_, err := g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "pass"})
		require.NoError(t, err)
		_, err = g.Advance(&game.AdvanceInput{Player: p})
		require.NoError(t, err)
	}
}

func TestARepeatRaisesItsScoreEachPass(t *testing.T) {
	g := newGame(t, raisingRepeat(), ana, bo)
	require.Equal(t, 10, score(t, g, "dc", ana), "the first pass is at the start")

	passRound(t, g, ana, bo)
	require.Equal(t, 11, score(t, g, "dc", ana), "the second pass")
	passRound(t, g, ana, bo)
	require.Equal(t, 12, score(t, g, "dc", ana), "the third pass")
}

func TestARepeatRaiseIsReportedAsAScoreChange(t *testing.T) {
	g := newGame(t, raisingRepeat(), ana, bo)
	passRound(t, g, ana)
	_, err := g.Apply(&game.ApplyInput{Player: bo, Active: bo, Move: "pass"})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: bo})
	require.NoError(t, err)
	require.Contains(t, out.Milestones, game.Milestone{Kind: game.ScoreChanged, Score: "dc", Amount: 1})
}

func TestARepeatThatEndsDoesNotRaise(t *testing.T) {
	g := newGame(t, raisingRepeat(), ana, bo)
	_, err := g.Fold(&game.FoldInput{Player: bo}) // one left: the repeat's Until holds
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, next(t, g).Kind)
	require.Equal(t, 10, score(t, g, "dc", ana), "a repeat that ends does not begin again")
}

func TestCheckRefusesRaiseOutsideARepeat(t *testing.T) {
	require.NoError(t, check(raisingRepeat()), "positive first")

	def := raisingRepeat()
	def.Steps[0].Steps[0].Raise = []game.Raise{{Score: "dc", Amount: 1}}
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"raise"`)
	require.Contains(t, err.Error(), `"round"`)
}

func TestCheckRefusesRaiseOfAPerPlayerScore(t *testing.T) {
	def := raisingRepeat()
	def.Steps[0].Raise = []game.Raise{{Score: "mark", Amount: 1}}
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"mark"`)
	require.Contains(t, err.Error(), "per player")
}

func TestCheckRefusesARaiseNamingNoScoreOrNothingToAdd(t *testing.T) {
	def := raisingRepeat()
	def.Steps[0].Raise = []game.Raise{{Score: "nope", Amount: 1}}
	err := check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "no score")

	def.Steps[0].Raise = []game.Raise{{Score: "dc", Amount: 0}}
	err = check(def)
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), "above zero")
}

func TestTheGameKeepsItsOwnCopyOfARepeatsRaise(t *testing.T) {
	def := raisingRepeat()
	g := newGame(t, def, ana, bo)
	def.Steps[0].Raise[0].Amount = 50 // a shared Raise slice would change what the game raises
	def.Steps[0].Raise[0].Score = "mark"

	passRound(t, g, ana, bo)
	require.Equal(t, 11, score(t, g, "dc", ana), "the game raised by the amount it was built with")
}
