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

// kitchenEnding is helpingDef's three tasks (a placeholder game) with two
// effects on the steps ending: a request for each player when dishes reaches 2,
// another for each player when it is below 2.
func kitchenEnding() game.Definition {
	return withOn(helpingDef(game.GroupBest, 11, "lift", "dodge", "spot"),
		game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, When: []game.Test{{Kind: game.TestReaches, Count: "dishes", N: 2}}, Request: mark("fed")},
		game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, When: []game.Test{{Kind: game.TestBelow, Count: "dishes", N: 2}}, Request: mark("hungry")})
}

// playKitchen plays the three tasks, every player rolling the same in each task,
// and returns what the last verb handed back.
func playKitchen(t *testing.T, rolls [3]int) *game.AdvanceOutput {
	t.Helper()
	g, err := game.New(&game.NewInput{Definition: kitchenEnding(), Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	var out []game.Milestone
	var last *game.AdvanceOutput
	for i, task := range []string{"lift", "dodge", "spot"} {
		for _, p := range []core.EntityID{ana, bo, cy} {
			_, err = g.Apply(&game.ApplyInput{Player: p, Active: p, Move: task})
			require.NoError(t, err)
			_, err = g.Answer(&game.AnswerInput{Key: "check", Player: p, Result: rolls[i]})
			require.NoError(t, err)
			last, err = g.Advance(&game.AdvanceInput{Player: p})
			require.NoError(t, err)
			out = last.Milestones
		}
	}
	require.Contains(t, kindsOf(out), game.StepsEnded)
	return last
}

func TestTheKitchenEndsOneWayOrTheOtherByTheDishes(t *testing.T) {
	two := playKitchen(t, [3]int{12, 5, 12}) // tasks one and three beat the target of 11
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("fed")}, {Player: bo, Request: mark("fed")}, {Player: cy, Request: mark("fed")},
	}, two.Requested)

	one := playKitchen(t, [3]int{12, 5, 5})
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("hungry")}, {Player: bo, Request: mark("hungry")}, {Player: cy, Request: mark("hungry")},
	}, one.Requested)
}

func TestBelowOnAPlayersOwnScoreJudgesEachPlayer(t *testing.T) {
	build := func(when []game.Test) game.Definition {
		return withOn(helpingDef(game.GroupBest, 11, "lift"),
			game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, When: when, Request: mark("low")})
	}
	run := func(def game.Definition) []game.Requested {
		g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo, cy}})
		require.NoError(t, err)
		var out *game.AdvanceOutput
		for p, roll := range map[core.EntityID]int{ana: 14, bo: 9, cy: 12} {
			_, err = g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "lift"})
			require.NoError(t, err)
			_, err = g.Answer(&game.AnswerInput{Key: "check", Player: p, Result: roll})
			require.NoError(t, err)
			out, err = g.Advance(&game.AdvanceInput{Player: p})
			require.NoError(t, err)
		}
		return out.Requested
	}
	require.Len(t, run(build(nil)), 3, "positive first: with no when everyone gets it, and ana is at or above 10")
	require.Equal(t, []game.Requested{{Player: bo, Request: mark("low")}},
		run(build([]game.Test{{Kind: game.TestBelow, Count: "roll", N: 10}})))
}

func TestBelowIsTheMirrorOfReachesInAMovesWhenAndAnUntil(t *testing.T) {
	moveDef := func(kind game.TestKind) game.Definition {
		return game.Definition{
			Steps:  []game.Step{{Word: game.StepRound, Moves: []string{"lift"}}},
			Moves:  []game.Move{{Name: "lift", OnTurn: true, When: []game.Test{{Kind: kind, Count: "gate", N: 2}}}},
			Scores: []game.Score{{Name: "gate"}},
		}
	}
	for kind, tc := range map[game.TestKind]struct{ before, after int }{ // moves offered before and after gate rises to 2
		game.TestBelow:   {before: 1, after: 0},
		game.TestReaches: {before: 0, after: 1},
	} {
		g, err := game.New(&game.NewInput{Definition: moveDef(kind), Players: []core.EntityID{ana}})
		require.NoError(t, err)
		require.Len(t, offered(t, g, ana, nil), tc.before, string(kind))
		_, err = g.Add(&game.AddInput{Score: "gate", Amount: 2})
		require.NoError(t, err)
		require.Len(t, offered(t, g, ana, nil), tc.after, string(kind))
	}

	untilDef := func(kind game.TestKind, start int) game.Definition {
		return game.Definition{
			Steps:  []game.Step{{Word: game.StepRound, Moves: []string{"lift"}, Until: []game.Test{{Kind: kind, Count: "gate", N: 1}}}},
			Moves:  []game.Move{{Name: "lift", OnTurn: true}},
			Scores: []game.Score{{Name: "gate", Start: start}},
		}
	}
	g, err := game.New(&game.NewInput{Definition: untilDef(game.TestReaches, 0), Players: []core.EntityID{ana}})
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, next(t, g).Kind)
	out, err := g.Add(&game.AddInput{Score: "gate", Amount: 1})
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, out.Next.Kind, "reaches 1 ends the step")

	g, err = game.New(&game.NewInput{Definition: untilDef(game.TestBelow, 1), Players: []core.EntityID{ana}})
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, next(t, g).Kind)
	out, err = g.Add(&game.AddInput{Score: "gate", Amount: -1})
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, out.Next.Kind, "below 1 ends the step")
}

func stepsEnded(ms []game.Milestone) int {
	n := 0
	for _, m := range ms {
		if m.Kind == game.StepsEnded {
			n++
		}
	}
	return n
}

func TestStepsEndedIsEmittedOnceOnEachPathAndNotAgain(t *testing.T) {
	endsLast := func(t *testing.T, ms []game.Milestone, hand int) {
		t.Helper()
		require.Equal(t, 1, stepsEnded(ms))
		require.Equal(t, game.Milestone{Kind: game.StepsEnded, Amount: hand}, ms[len(ms)-1], "after the last StepEnded")
	}

	t.Run("the last step ends", func(t *testing.T) {
		g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupBest, 11, "lift"), Players: []core.EntityID{ana}})
		require.NoError(t, err)
		endsLast(t, cooks(t, g, "lift", ana, 5, 0), 1)
		out, err := g.Add(&game.AddInput{Score: "dishes", Amount: 1})
		require.NoError(t, err)
		require.Zero(t, stepsEnded(out.Milestones), "not again by the next verb")

		_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana}})
		require.NoError(t, err)
		endsLast(t, cooks(t, g, "lift", ana, 5, 0), 2)
	})

	t.Run("everyone folds", func(t *testing.T) {
		g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupBest, 11, "lift"), Players: []core.EntityID{ana, bo}})
		require.NoError(t, err)
		out, err := g.Fold(&game.FoldInput{Player: ana})
		require.NoError(t, err)
		require.Zero(t, stepsEnded(out.Milestones), "positive first: one player is still in")
		out, err = g.Fold(&game.FoldInput{Player: bo})
		require.NoError(t, err)
		endsLast(t, out.Milestones, 1)
	})

	t.Run("a repeat could not go on", func(t *testing.T) {
		def := helpingDef(game.GroupBest, 11, "lift")
		def.Steps = append(def.Steps[:1:1], game.Step{
			Word:  game.StepRepeat,
			Steps: []game.Step{def.Steps[1]},
			Until: []game.Test{{Kind: game.TestReaches, Count: "dishes", N: 5}},
		})
		g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana}})
		require.NoError(t, err)
		ms := cooks(t, g, "lift", ana, 20, 0)
		require.Contains(t, kindsOf(ms), game.RepeatCouldNotGoOn)
		endsLast(t, ms, 1)
	})

	t.Run("a settle", func(t *testing.T) {
		g := newUnpaid(t, settleDef(), ana, bo)
		out, err := g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1, bo: 2}})
		require.NoError(t, err)
		endsLast(t, out.Milestones, 1)
	})

	t.Run("a call-off is not by play", func(t *testing.T) {
		g := newUnpaid(t, settleDef(), ana, bo)
		out, err := g.EndHand(&game.EndHandInput{})
		require.NoError(t, err)
		require.Zero(t, stepsEnded(out.Milestones))
	})
}

func TestCheckRefusesABadEffectWhen(t *testing.T) {
	good := game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, When: []game.Test{{Kind: game.TestBelow, Count: "dishes", N: 2}}, Request: mark("k")}
	base := helpingDef(game.GroupBest, 11, "lift")
	require.NoError(t, check(withOn(base, good)), "positive first")

	other := good
	other.When = []game.Test{{Kind: game.TestHolds, Count: "kept", N: 1}}
	err := check(withOn(base, good, other))
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `effect 1 has a when test "holds", and an effect reads only scores: write reaches, below`)

	other.When = []game.Test{{Kind: game.TestPlayersLeft, N: 1}}
	require.ErrorIs(t, check(withOn(base, other)), game.ErrBadDefinition)

	other.When = []game.Test{{Kind: game.TestReaches, Count: "nope", N: 1}}
	err = check(withOn(base, other))
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `effect 0 has a when test "reaches" that reads "nope", which is no score`)

	other.When = []game.Test{{Kind: "above", Count: "dishes", N: 1}}
	err = check(withOn(base, other))
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), `effect 0 has a when test "above"`)

	toPlayer := good
	toPlayer.To = game.ThePlayer
	err = check(withOn(base, toPlayer))
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `effect 0 is to the_player, and the moment "steps_ended" names no player; write everyone_in`)
}

func TestTestKindsAreTheClosedList(t *testing.T) {
	require.Equal(t, []game.TestKind{"holds", "empty", "not-empty", "players-left", "reaches", "below"}, game.TestKinds())
}

func TestARepeatUntilBelowEndsOnThePassAfterTheScoreDrops(t *testing.T) {
	def := game.Definition{
		Steps: []game.Step{{
			Word:  game.StepRepeat,
			Steps: []game.Step{{Word: game.StepRound, Moves: []string{"lift"}}},
			Until: []game.Test{{Kind: game.TestBelow, Count: "gate", N: 1}},
		}},
		Moves:  []game.Move{{Name: "lift", OnTurn: true}},
		Scores: []game.Score{{Name: "gate", Start: 1}},
	}
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana}})
	require.NoError(t, err)
	lift := func() *game.AdvanceOutput {
		_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
		require.NoError(t, err)
		out, err := g.Advance(&game.AdvanceInput{Player: ana})
		require.NoError(t, err)
		return out
	}
	out := lift()
	require.Equal(t, game.WaitMoves, out.Next.Kind, "positive first: gate is 1, so the repeat goes round again")
	require.Zero(t, stepsEnded(out.Milestones))
	_, err = g.Add(&game.AddInput{Score: "gate", Amount: -1})
	require.NoError(t, err)
	out = lift()
	require.Equal(t, game.WaitHand, out.Next.Kind)
	require.Equal(t, 1, stepsEnded(out.Milestones))
}

func TestAnEffectsWhenIsCopiedIntoTheGame(t *testing.T) {
	def := withOn(helpingDef(game.GroupBest, 11, "lift"),
		game.Effect{Moment: game.StepsEnded, To: game.EveryoneIn, When: []game.Test{{Kind: game.TestReaches, Count: "dishes", N: 1}}, Request: mark("fed")})
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana}})
	require.NoError(t, err)
	def.On[0].When[0].N = 99 // the author's slice, changed after New
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 20})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{{Player: ana, Request: mark("fed")}}, out.Requested)
}

func TestAnOldSaveLoadsUnchangedAndAnEffectWhenRoundTrips(t *testing.T) {
	for _, save := range []string{v030HandSave, v030Table} {
		var data game.GameData
		require.NoError(t, json.Unmarshal([]byte(save), &data))
		g, err := game.Load(data, withBodies())
		require.NoError(t, err)
		again, err := json.Marshal(g.ToData())
		require.NoError(t, err)
		require.Equal(t, save, string(again))
	}

	raw, err := json.Marshal(withOn(ladys(), game.Effect{Moment: game.Settled, To: game.EveryoneIn, Request: mark("k")}))
	require.NoError(t, err)
	require.Contains(t, string(raw), `"moment":"settled","to":"everyone_in"`, "an effect with no when saves as it did")

	def := kitchenEnding()
	raw, err = json.Marshal(def)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"when":[{"kind":"reaches","count":"dishes","n":2}]`)
	var back game.Definition
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, def.On[0].When, back.On[0].When)
	require.Equal(t, def.On[1].When, back.On[1].When)
}
