// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// within runs f and fails the test, instead of hanging the suite, when f does
// not return: a game that loops without handing back a wait.
func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the game did not hand back a wait: it loops")
	}
}

// neverEnds is a repeat whose Until never holds, around a turns step that ends
// when one player is left.
func neverEnds() game.Definition {
	return game.Definition{
		Steps: []game.Step{{
			Word:  game.StepRepeat,
			Until: []game.Test{{Kind: game.TestReaches, Count: "pot", N: 100}},
			Steps: []game.Step{{
				Word:  game.StepTurns,
				Moves: []string{"drink"},
				Done:  []game.Test{{Kind: game.TestHolds, Count: "k", N: 1}},
				Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
			}},
		}},
		Moves:  []game.Move{{Name: "drink", OnTurn: true}},
		Scores: []game.Score{{Name: "pot"}},
	}
}

func TestEveryoneFoldingEndsTheHandInsteadOfLooping(t *testing.T) {
	g := newGame(t, repeatDef(), ana, bo, cy)
	var out *game.FoldOutput
	var err error
	within(t, func() {
		_, _ = g.Fold(&game.FoldInput{Player: ana})
		_, _ = g.Fold(&game.FoldInput{Player: bo})
		out, err = g.Fold(&game.FoldInput{Player: cy})
	})
	require.NoError(t, err)
	require.Equal(t, game.Wait{Kind: game.WaitHand}, out.Next)
	require.Contains(t, kinds(out.Milestones), game.StepEnded)
	require.Equal(t, game.WaitHand, next(t, g).Kind)
}

func TestEveryoneFoldingAtAnyStepEndsTheHand(t *testing.T) {
	// at a settle: the pot stays whole in its score for the next hand.
	g := withPot(t, settleDef(), 20, ana, bo)
	var out *game.FoldOutput
	within(t, func() {
		_, _ = g.Fold(&game.FoldInput{Player: ana})
		out, _ = g.Fold(&game.FoldInput{Player: bo})
	})
	require.Equal(t, game.WaitHand, out.Next.Kind)
	require.Equal(t, 20, score(t, g, "pot", ana))

	// at a payment.
	u := newUnpaid(t, ladys(), ana, bo)
	within(t, func() {
		_, _ = u.Fold(&game.FoldInput{Player: ana})
		out, _ = u.Fold(&game.FoldInput{Player: bo})
	})
	require.Equal(t, game.WaitHand, out.Next.Kind)

	// while an ask is open.
	a := newGame(t, ladys(), ana, bo)
	_, err := apply(a, ana, "watch")
	require.NoError(t, err)
	within(t, func() {
		_, _ = a.Fold(&game.FoldInput{Player: bo})
		out, _ = a.Fold(&game.FoldInput{Player: ana})
	})
	require.Equal(t, game.WaitHand, out.Next.Kind)
	require.Nil(t, a.ToData().Ask)
}

func TestARepeatThatCannotGoOnHandsBackTheHandWait(t *testing.T) {
	// New: one player, the turns step ends at once, the repeat's test never holds.
	var g *game.Game
	var err error
	within(t, func() { g, err = game.New(&game.NewInput{Definition: neverEnds(), Players: []core.EntityID{ana}}) })
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, next(t, g).Kind)

	// a verb: two players, one folds, and the pass ends with no one to wait on.
	var h *game.Game
	within(t, func() { h, err = game.New(&game.NewInput{Definition: neverEnds(), Players: []core.EntityID{ana, bo}}) })
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, next(t, h).Kind)
	var out *game.FoldOutput
	within(t, func() { out, err = h.Fold(&game.FoldInput{Player: bo}) })
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, out.Next.Kind)
	var stuck *game.Milestone
	for i := range out.Milestones {
		if out.Milestones[i].Kind == game.RepeatCouldNotGoOn {
			stuck = &out.Milestones[i]
		}
	}
	require.NotNil(t, stuck, "the caller is told which repeat could not go on")
	require.Equal(t, []int{0}, stuck.At)
	require.Equal(t, game.StepRepeat, stuck.Word)
}

// A go in turns ends only after an OnTurn move, once.
func TestAMoveThatIsNotOnTurnNeverEndsAGoInTurns(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "keep")
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)

	// ana's go is over; she palms anyway, and the kept count still reads five.
	_, err = apply(g, ana, "palm")
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	require.NotContains(t, kinds(out.Milestones), game.GoEnded)
	require.Equal(t, []core.EntityID{ana}, g.ToData().Over)

	// bo palms during ana's go with five kept: his go does not end.
	_, err = apply(g, bo, "palm")
	require.NoError(t, err)
	out, err = g.Advance(&game.AdvanceInput{Player: bo, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	require.NotContains(t, kinds(out.Milestones), game.GoEnded)
	require.NotContains(t, g.ToData().Over, bo)

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	_, err = game.Load(data, ladys())
	require.NoError(t, err, "the save loads")
}

func TestAdvanceRefusesAnUntilOrDoneCountThatWasNotHandedIn(t *testing.T) {
	mistyped := ladys()
	mistyped.Steps[1].Until = []game.Test{{Kind: game.TestEmpty, Count: "dekc"}}
	g := newGame(t, mistyped, ana, bo)
	_, err := apply(g, ana, "keep")
	require.NoError(t, err)
	before := g.ToData()
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 1}})
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "dekc")
	require.Equal(t, before, g.ToData(), "nothing changed")
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 1, "dekc": 1}})
	require.NoError(t, err, "positive: handed in, it reads")

	// a Done test after one that is false is read too.
	second := ladys()
	second.Steps[1].Done = []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}, {Kind: game.TestEmpty, Count: "cup"}}
	h := newGame(t, second, ana, bo)
	_, err = apply(h, ana, "keep")
	require.NoError(t, err)
	_, err = h.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 1}})
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "cup")

	// verbs that carry no counts skip the test, as before.
	k := newGame(t, mistyped, ana, bo, cy)
	_, err = k.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
}

func TestLoadRefusesAPositionTheRunnerWouldAlreadyHaveLeft(t *testing.T) {
	unpaid := newUnpaid(t, ladys(), ana, bo).ToData()
	paid := newGame(t, ladys(), ana, bo).ToData()
	cases := map[string]struct {
		from   game.GameData
		mutate func(*game.GameData)
		reason string
	}{
		"everyone has paid":      {unpaid, func(d *game.GameData) { d.Over = []core.EntityID{ana, bo} }, "paid"},
		"every go is over":       {paid, func(d *game.GameData) { d.Over = []core.EntityID{ana, bo} }, "over"},
		"an until already holds": {paid, func(d *game.GameData) { d.Folded = []core.EntityID{bo} }, "until"},
		"nobody is in":           {paid, func(d *game.GameData) { d.Folded = []core.EntityID{ana, bo} }, "nobody"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := tc.from
			d.Players, d.Seated = append([]core.EntityID(nil), d.Players...), append([]core.EntityID(nil), d.Seated...)
			tc.mutate(&d)
			_, err := game.Load(d, ladys())
			require.ErrorIs(t, err, game.ErrInvalidData)
			require.Contains(t, err.Error(), tc.reason)
		})
	}
	_, err := game.Load(unpaid, ladys())
	require.NoError(t, err, "positive first")
	_, err = game.Load(paid, ladys())
	require.NoError(t, err, "positive first")

	// counts due while a fold already made the until hold is a position a verb can produce.
	g := newGame(t, ladys(), ana, bo, cy)
	_, err = apply(g, ana, "palm")
	require.NoError(t, err)
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	_, err = g.Fold(&game.FoldInput{Player: cy})
	require.NoError(t, err)
	_, err = game.Load(g.ToData(), ladys())
	require.NoError(t, err)
}

func TestInARoundOnlyAnOnTurnMoveEndsAGo(t *testing.T) {
	def := game.Definition{
		Steps: []game.Step{{Word: game.StepRound, Moves: []string{"chat", "bet"}}},
		Moves: []game.Move{{Name: "chat"}, {Name: "bet", OnTurn: true}},
	}
	g := newGame(t, def, ana, bo)
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "chat"})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	require.NotContains(t, kinds(out.Milestones), game.GoEnded, "a chat is not a go")
	require.Equal(t, []core.EntityID{ana, bo}, out.Next.Players)

	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "bet"})
	require.NoError(t, err)
	out, err = g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	require.Contains(t, kinds(out.Milestones), game.GoEnded, "positive: a bet is")
	require.Equal(t, []core.EntityID{bo}, out.Next.Players)
}

func TestEndHandWhileCountsAreDueLeavesNothingWaiting(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "palm")
	require.NoError(t, err)
	require.Equal(t, game.WaitCounts, next(t, g).Kind)
	out, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	require.Equal(t, game.Wait{Kind: game.WaitHand}, out.Next)
	require.Empty(t, g.ToData().Reporting)
	require.Empty(t, g.ToData().ReportingMove)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 0}})
	require.ErrorIs(t, err, game.ErrNotNow)
}

func TestEndHandTellsTheCallerAnOpenAskIsMoot(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)
	out, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	require.Contains(t, out.Milestones, game.Milestone{Kind: game.AskCancelled, Player: ana, Move: "watch", Key: "perception"})
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 3})
	require.ErrorIs(t, err, game.ErrNoAsk)

	// positive: with no ask open there is nothing to cancel.
	h := newGame(t, ladys(), ana, bo)
	out, err = h.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	require.NotContains(t, kinds(out.Milestones), game.AskCancelled)
}

// cupTurns is a turns step that ends on `cup empty`.
func cupTurns() game.Step {
	return game.Step{
		Word:  game.StepTurns,
		Moves: []string{"roll"},
		Done:  []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}},
		Until: []game.Test{{Kind: game.TestEmpty, Count: "cup"}},
	}
}

func rollAndReport(t *testing.T, g *game.Game) *game.AdvanceOutput {
	t.Helper()
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "roll"})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 1, "cup": 0}})
	require.NoError(t, err)
	return out
}

func TestCountsHandedInApplyOnlyToTheStepTheyWereHandedInFor(t *testing.T) {
	moves := []game.Move{{Name: "roll", OnTurn: true}}

	// (a) two consecutive steps that each end on cup empty: the second is entered.
	two := game.Definition{Steps: []game.Step{cupTurns(), cupTurns()}, Moves: moves}
	g := newGame(t, two, ana, bo, cy)
	out := rollAndReport(t, g)
	require.Equal(t, []game.MilestoneKind{game.StepEnded, game.StepStarted}, kinds(out.Milestones), "the first ends, the second starts and waits")
	require.Equal(t, game.WaitMoves, out.Next.Kind)
	require.Equal(t, []int{1}, out.Next.At)
	require.Equal(t, []core.EntityID{ana, bo, cy}, out.Next.Players)

	// (b) a repeat of such a step goes round again, and is not called stuck.
	rep := game.Definition{
		Steps: []game.Step{{Word: game.StepRepeat, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}, Steps: []game.Step{cupTurns()}}},
		Moves: moves,
	}
	h := newGame(t, rep, ana, bo, cy)
	out = rollAndReport(t, h)
	require.NotContains(t, kinds(out.Milestones), game.RepeatCouldNotGoOn)
	require.Equal(t, game.WaitMoves, out.Next.Kind)
	require.Equal(t, []int{0, 0}, out.Next.At)
	out = rollAndReport(t, h)
	require.NotContains(t, kinds(out.Milestones), game.RepeatCouldNotGoOn, "and again")
	require.Equal(t, game.WaitMoves, out.Next.Kind)

	// (c) a repeat that really cannot go on still says so.
	var stuck *game.Game
	var err error
	within(t, func() { stuck, err = game.New(&game.NewInput{Definition: neverEnds(), Players: []core.EntityID{ana}}) })
	require.NoError(t, err)
	require.Equal(t, game.WaitHand, next(t, stuck).Kind)
	s2, err := game.New(&game.NewInput{Definition: neverEnds(), Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	fo, err := s2.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Contains(t, kinds(fo.Milestones), game.RepeatCouldNotGoOn)
}
