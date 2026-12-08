// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

var empty = map[string]int{"cup": 0}

func apply(g *game.Game, player core.EntityID, move string) (*game.ApplyOutput, error) {
	return g.Apply(&game.ApplyInput{Player: player, Active: ana, Move: move, Counts: empty})
}

func TestApplyMakesAnOfferedMove(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	out, err := apply(g, ana, "roll")
	require.NoError(t, err)
	require.Nil(t, out.Waits)
	require.Equal(t, []game.Milestone{{Kind: game.MoveMade, Player: ana, Move: "roll"}}, out.Milestones)
}

func TestApplyRefusesAMoveNotOffered(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	// positive first: the move is offered to the active player on this game.
	require.Contains(t, offered(t, g, ana, empty), "roll")

	_, err := apply(g, bo, "roll") // not the active player
	require.ErrorIs(t, err, game.ErrNotOffered)
	_, err = apply(g, ana, "nope") // no such move
	require.ErrorIs(t, err, game.ErrNotOffered)
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "roll", Counts: map[string]int{"cup": 5}})
	require.ErrorIs(t, err, game.ErrNotOffered)
}

func TestApplyRefusesAPlayerNotInTheGame(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, cy, "watch")
	require.ErrorIs(t, err, game.ErrNotInGame)
}

func TestUsesCountDownAndRefuseAtZero(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	for i := 3; i > 0; i-- {
		require.Equal(t, i, score(t, g, "palm-uses", ana))
		require.Contains(t, offered(t, g, ana, empty), "palm")
		_, err := apply(g, ana, "palm")
		require.NoError(t, err)
	}
	require.Equal(t, 0, score(t, g, "palm-uses", ana))
	require.NotContains(t, offered(t, g, ana, empty), "palm")
	_, err := apply(g, ana, "palm")
	require.ErrorIs(t, err, game.ErrNotOffered)
	require.ErrorIs(t, err, game.ErrNoUses, "the reason is that the uses are spent")
	require.Equal(t, 3, score(t, g, "palm-uses", bo), "bo's uses are bo's own")
}

func TestAMoveWithAnAskWaitsAndTheAnswerSetsTheScore(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	out, err := apply(g, ana, "watch")
	require.NoError(t, err)
	require.Equal(t, &game.Ask{Key: "perception", Move: "watch", Player: ana}, out.Waits)
	require.Equal(t, 0, score(t, g, "watch", ana))

	ans, err := g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 14})
	require.NoError(t, err)
	require.NotEmpty(t, ans.Milestones)
	require.Equal(t, 14, score(t, g, "watch", ana))
	require.Equal(t, 0, score(t, g, "watch", bo))
}

func TestAnswerRefusesWhatWasNotAsked(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 14})
	require.ErrorIs(t, err, game.ErrNoAsk, "nothing is open")

	_, err = apply(g, ana, "watch")
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "other", Player: ana, Result: 14})
	require.ErrorIs(t, err, game.ErrNoAsk, "wrong key")
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: bo, Result: 14})
	require.ErrorIs(t, err, game.ErrNoAsk, "wrong player")
	require.Equal(t, 0, score(t, g, "watch", ana))
}

func TestApplyRefusesWhileAnAskIsOpen(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "roll") // positive first: a move applies with no ask open
	require.NoError(t, err)
	_, err = apply(g, ana, "watch")
	require.NoError(t, err)

	_, err = apply(g, bo, "watch")
	require.ErrorIs(t, err, game.ErrWaiting)
	_, err = apply(g, ana, "palm")
	require.ErrorIs(t, err, game.ErrWaiting)

	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 1})
	require.NoError(t, err)
	_, err = apply(g, bo, "watch")
	require.NoError(t, err)
}

func TestTheAnswerOfASharedScoreIsShared(t *testing.T) {
	def := game.Definition{
		Moves:  []game.Move{{Name: "ask", Ask: "luck-roll", Sets: "luck"}},
		Scores: []game.Score{{Name: "luck"}},
	}
	g := newGame(t, def, ana, bo)
	_, err := g.Apply(&game.ApplyInput{Player: bo, Active: ana, Move: "ask"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "luck-roll", Player: bo, Result: 7})
	require.NoError(t, err)
	require.Equal(t, 7, score(t, g, "luck", ana))
	require.Equal(t, 7, score(t, g, "luck", bo))
}

func TestScoresBelongToTheGameNotTheDefinition(t *testing.T) {
	def := ladys()
	before := ladys()
	one := newGame(t, def, ana, bo)
	two := newGame(t, def, ana, bo)

	_, err := apply(one, ana, "palm")
	require.NoError(t, err)
	_, err = one.Add(&game.AddInput{Score: "pot", Amount: 10})
	require.NoError(t, err)

	require.Equal(t, 2, score(t, one, "palm-uses", ana))
	require.Equal(t, 3, score(t, two, "palm-uses", ana))
	require.Equal(t, 10, score(t, one, "pot", ana))
	require.Equal(t, 0, score(t, two, "pot", ana))
	require.Equal(t, before, def, "play never changes the definition")
}

func TestTheGameKeepsItsOwnCopyOfTheDefinition(t *testing.T) {
	def := ladys()
	g := newGame(t, def, ana, bo)
	def.Moves[0].Name = "changed"
	def.Steps[1].Done[0].N = 99
	def.Moves[0].When[0].Kind = game.TestNotEmpty // a shared When slice would change what is offered
	require.Contains(t, offered(t, g, ana, empty), "roll")
	_, err := g.Done(&game.DoneInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	done, err := g.Done(&game.DoneInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	require.True(t, done)
}

func TestAddChangesAScoreAndNamesIt(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	out, err := g.Add(&game.AddInput{Score: "palm-uses", Player: bo, Amount: -2})
	require.NoError(t, err)
	require.Equal(t, []game.Milestone{{Kind: game.ScoreChanged, Player: bo, Score: "palm-uses", Amount: -2}}, out.Milestones)
	require.Equal(t, 1, score(t, g, "palm-uses", bo))
	require.Equal(t, 3, score(t, g, "palm-uses", ana))

	_, err = g.Add(&game.AddInput{Score: "nope", Player: bo, Amount: 1})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	_, err = g.Add(&game.AddInput{Score: "palm-uses", Player: cy, Amount: 1})
	require.ErrorIs(t, err, game.ErrNotInGame)
	_, err = g.Add(&game.AddInput{Score: "palm-uses", Amount: 1})
	require.ErrorIs(t, err, game.ErrBadPlayer, "a per-player score needs its player")
}

func TestDoneReadsTheHandedInCounts(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	done := func(kept int) bool {
		d, err := g.Done(&game.DoneInput{Player: ana, Counts: map[string]int{"kept": kept}})
		require.NoError(t, err)
		return d
	}
	require.True(t, done(5)) // positive first
	require.False(t, done(4))

	_, err := g.Done(&game.DoneInput{Player: ana})
	require.ErrorIs(t, err, game.ErrInvalidData, "kept was not handed in")
	_, err = g.Done(&game.DoneInput{Player: cy, Counts: map[string]int{"kept": 5}})
	require.ErrorIs(t, err, game.ErrNotInGame)

	noTurns := game.Definition{Steps: []game.Step{{Word: game.StepSettle}}, Winner: game.WinLowest, Tie: game.TieSplit}
	_, err = newGame(t, noTurns, ana).Done(&game.DoneInput{Player: ana})
	require.ErrorIs(t, err, game.ErrBadDefinition, "no turns step to read")
}

func TestDoneFindsTheTurnsStepInsideARepeat(t *testing.T) {
	def := game.Definition{Steps: []game.Step{{
		Word:  game.StepRepeat,
		Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
		Steps: []game.Step{{Word: game.StepTurns, Done: []game.Test{{Kind: game.TestEmpty, Count: "cup"}}}},
	}}}
	g := newGame(t, def, ana, bo)
	d, err := g.Done(&game.DoneInput{Player: ana, Counts: map[string]int{"cup": 0}})
	require.NoError(t, err)
	require.True(t, d)
}

func TestFoldTakesAPlayerOut(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	out, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, []game.Milestone{{Kind: game.PlayerFolded, Player: bo}}, out.Milestones)
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.ErrorIs(t, err, game.ErrNotInGame)
	_, err = g.Fold(&game.FoldInput{Player: cy})
	require.ErrorIs(t, err, game.ErrNotInGame)
	require.Equal(t, 3, score(t, g, "palm-uses", bo), "a folded player's scores can still be read")
}

func TestScoreRefusesWhatItCannotRead(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.Score(&game.ScoreInput{Name: "nope", Player: ana})
	require.ErrorIs(t, err, game.ErrBadDefinition)
	_, err = g.Score(&game.ScoreInput{Name: "watch", Player: cy})
	require.ErrorIs(t, err, game.ErrNotInGame)
}

func TestNewRefusesWhatCannotPlay(t *testing.T) {
	_, err := game.New(&game.NewInput{Definition: ladys()})
	require.ErrorIs(t, err, game.ErrBadPlayer, "nobody is playing")
	_, err = game.New(&game.NewInput{Definition: ladys(), Players: []core.EntityID{ana, ana}})
	require.ErrorIs(t, err, game.ErrBadPlayer)
	_, err = game.New(&game.NewInput{Definition: ladys(), Players: []core.EntityID{""}})
	require.ErrorIs(t, err, game.ErrBadPlayer)
	bad := ladys()
	bad.Steps[0].Word = "loop"
	_, err = game.New(&game.NewInput{Definition: bad, Players: []core.EntityID{ana}})
	require.ErrorIs(t, err, game.ErrUnknownWord, "New runs Check")
}

func TestFoldingTheAskedPlayerCancelsTheAsk(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)

	// folding someone not asked leaves the ask open (and is allowed).
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = apply(g, ana, "palm")
	require.ErrorIs(t, err, game.ErrWaiting)

	out, err := g.Fold(&game.FoldInput{Player: ana})
	require.NoError(t, err)
	require.Equal(t, []game.Milestone{
		{Kind: game.PlayerFolded, Player: ana},
		{Kind: game.AskCancelled, Player: ana, Move: "watch", Key: "perception"},
	}, out.Milestones)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 9})
	require.ErrorIs(t, err, game.ErrNoAsk)
	require.Equal(t, 0, score(t, g, "watch", ana), "nothing is stored for a folded player")
	require.Nil(t, g.ToData().Ask)
}

func TestAddIsAllowedWhileAnAskIsOpen(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)
	_, err = g.Add(&game.AddInput{Score: "pot", Amount: 5})
	require.NoError(t, err)
	require.Equal(t, 5, score(t, g, "pot", ana))
}
