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

// helpingDef is a placeholder game: each task is a round in which every player
// rolls, then a group step combines the rolls and reads them against the shared
// score "target"; a result that reaches it raises "dishes". The numbers are
// placeholders, not the operator's.
func helpingDef(method game.GroupMethod, target int, tasks ...string) game.Definition {
	def := game.Definition{
		ID:   "helping-the-cook",
		Name: "Helping the cook (placeholder)",
		Scores: []game.Score{
			{Name: "target", Start: target},
			{Name: "dishes"},
			{Name: "roll", PerPlayer: true},
		},
	}
	for _, task := range tasks {
		def.Moves = append(def.Moves, game.Move{Name: task, OnTurn: true, Ask: &game.Request{Kind: "check"}, Sets: "roll"})
		def.Steps = append(def.Steps,
			game.Step{Word: game.StepRound, Moves: []string{task}},
			game.Step{Word: game.StepGroup, Of: "roll", Method: method, Beats: "target", Into: "dishes"})
	}
	return def
}

// cooks has player make the move and answer its ask with result and edge, then
// report no counts. It returns the milestones of the verb that ended the go.
func cooks(t *testing.T, g *game.Game, move string, player core.EntityID, result, edge int) []game.Milestone {
	t.Helper()
	_, err := g.Apply(&game.ApplyInput{Player: player, Active: player, Move: move})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: player, Result: result, Edge: edge})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: player})
	require.NoError(t, err)
	return out.Milestones
}

func resolved(ms []game.Milestone) []game.Milestone {
	var out []game.Milestone
	for _, m := range ms {
		if m.Kind == game.GroupResolved {
			out = append(out, m)
		}
	}
	return out
}

func TestTheGroupStepsOfAThreeTaskGameCombineEachRound(t *testing.T) {
	g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupBest, 11, "lift", "dodge", "spot"), Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)

	// task one: one clear winner, and the target of 11 is beaten.
	cooks(t, g, "lift", ana, 14, 0)
	cooks(t, g, "lift", bo, 9, 0)
	ms := cooks(t, g, "lift", cy, 12, 0)
	require.Equal(t, []game.Milestone{
		{Kind: game.GoEnded, Player: cy},
		{Kind: game.StepEnded, At: []int{0}, Word: game.StepRound},
		{Kind: game.StepStarted, At: []int{1}, Word: game.StepGroup},
		{Kind: game.GroupResolved, Player: ana, Amount: 14, Score: "roll", Key: "best", At: []int{1}, Word: game.StepGroup},
		{Kind: game.ScoreChanged, Score: "dishes", Amount: 1},
		{Kind: game.StepEnded, At: []int{1}, Word: game.StepGroup},
		{Kind: game.StepStarted, At: []int{2}, Word: game.StepRound},
	}, ms, "the group resolves in the verb that ended the round, between its start and end")
	require.Equal(t, game.WaitMoves, next(t, g).Kind, "the game moved on to the next round")
	require.Equal(t, 1, score(t, g, "dishes", ""))

	// task two: the best roll, 10, is under the target.
	cooks(t, g, "dodge", ana, 8, 0)
	cooks(t, g, "dodge", bo, 10, 0)
	ms = cooks(t, g, "dodge", cy, 7, 0)
	require.Equal(t, []game.Milestone{
		{Kind: game.GroupResolved, Player: bo, Amount: 10, Score: "roll", Key: "best", At: []int{3}, Word: game.StepGroup},
	}, resolved(ms))
	require.NotContains(t, kindsOf(ms), game.ScoreChanged)
	require.Equal(t, 1, score(t, g, "dishes", ""))

	// task three: beaten again; the last step of the game ends the hand.
	cooks(t, g, "spot", ana, 5, 0)
	cooks(t, g, "spot", bo, 9, 0)
	ms = cooks(t, g, "spot", cy, 15, 0)
	require.Equal(t, []game.Milestone{
		{Kind: game.GroupResolved, Player: cy, Amount: 15, Score: "roll", Key: "best", At: []int{5}, Word: game.StepGroup},
	}, resolved(ms))
	require.Equal(t, 2, score(t, g, "dishes", ""))
	require.Equal(t, game.WaitHand, next(t, g).Kind)
}

func TestATieOnTheBestRollGoesToTheHigherEdgeThenTheEarlierAnswer(t *testing.T) {
	players := []core.EntityID{ana, bo, cy}
	for name, tc := range map[string]struct {
		first, second           core.EntityID
		firstEdge, secondEdge   int
		winner                  core.EntityID
		answeredFirstOutOfOrder bool
	}{
		"the higher edge wins though it answered later":  {first: ana, second: bo, firstEdge: 2, secondEdge: 5, winner: bo},
		"equal edges go to the earlier answer, ana":      {first: ana, second: bo, firstEdge: 3, secondEdge: 3, winner: ana},
		"equal edges go to the earlier answer, bo first": {first: bo, second: ana, firstEdge: 3, secondEdge: 3, winner: bo},
	} {
		t.Run(name, func(t *testing.T) {
			g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupBest, 11, "lift"), Players: players})
			require.NoError(t, err)
			cooks(t, g, "lift", tc.first, 12, tc.firstEdge)
			cooks(t, g, "lift", tc.second, 12, tc.secondEdge)
			ms := cooks(t, g, "lift", cy, 3, 99)
			require.Equal(t, score(t, g, "roll", ana), score(t, g, "roll", bo), "the tie is real: the rolls are equal")
			require.Equal(t, 12, score(t, g, "roll", ana))
			r := resolved(ms)
			require.Len(t, r, 1)
			require.Equal(t, tc.winner, r[0].Player)
			require.Equal(t, 12, r[0].Amount)
		})
	}
}

func TestATotalGroupAddsTheRollsAndHasNoWinner(t *testing.T) {
	g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupTotal, 30, "lift"), Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 14, 0)
	cooks(t, g, "lift", bo, 9, 0)
	ms := cooks(t, g, "lift", cy, 12, 0)
	require.Equal(t, []game.Milestone{
		{Kind: game.GroupResolved, Amount: 35, Score: "roll", Key: "total", At: []int{1}, Word: game.StepGroup},
	}, resolved(ms))
	require.Equal(t, 1, score(t, g, "dishes", ""), "35 reaches the target of 30")
}

func TestAFoldedPlayersRollIsNotCounted(t *testing.T) {
	play := func(t *testing.T, fold bool) (winner core.EntityID, amount int) {
		g, err := game.New(&game.NewInput{Definition: helpingDef(game.GroupBest, 11, "lift"), Players: []core.EntityID{ana, bo, cy}})
		require.NoError(t, err)
		_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
		require.NoError(t, err)
		_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 14})
		require.NoError(t, err)
		if fold {
			_, err = g.Fold(&game.FoldInput{Player: ana})
		} else {
			_, err = g.Advance(&game.AdvanceInput{Player: ana})
		}
		require.NoError(t, err)
		cooks(t, g, "lift", bo, 9, 0)
		r := resolved(cooks(t, g, "lift", cy, 12, 0))
		require.Len(t, r, 1)
		return r[0].Player, r[0].Amount
	}
	winner, amount := play(t, false)
	require.Equal(t, ana, winner, "positive first: ana's 14 would have won")
	require.Equal(t, 14, amount)
	winner, amount = play(t, true)
	require.Equal(t, cy, winner)
	require.Equal(t, 12, amount)
}

func TestAGroupWithNoAnswersResolvesWithNothing(t *testing.T) {
	def := func(target int) game.Definition {
		return game.Definition{
			Steps: []game.Step{
				{Word: game.StepSetup, Do: []string{"prep"}},
				{Word: game.StepGroup, Of: "roll", Method: game.GroupBest, Beats: "target", Into: "dishes"},
			},
			Scores: []game.Score{{Name: "target", Start: target}, {Name: "dishes"}, {Name: "roll", PerPlayer: true}},
		}
	}
	for name, tc := range map[string]struct{ target, dishes int }{"under the target": {11, 0}, "a target of nothing is met": {0, 1}} {
		t.Run(name, func(t *testing.T) {
			g := newUnpaid(t, def(tc.target), ana, bo)
			out, err := g.SetUp(&game.SetUpInput{Keys: []string{"prep"}})
			require.NoError(t, err)
			require.Equal(t, []game.Milestone{
				{Kind: game.GroupResolved, Amount: 0, Score: "roll", Key: "best", At: []int{1}, Word: game.StepGroup},
			}, resolved(out.Milestones))
			require.Equal(t, tc.dishes, score(t, g, "dishes", ""))
			require.Equal(t, game.WaitHand, out.Next.Kind, "the game moved on")
		})
	}
}

func TestAGroupStepAsTheLastStepOfARepeatAndBeforeSettleBothRun(t *testing.T) {
	repeat := helpingDef(game.GroupBest, 11, "lift")
	repeat.Steps = []game.Step{{
		Word:  game.StepRepeat,
		Steps: repeat.Steps,
		Until: []game.Test{{Kind: game.TestReaches, Count: "dishes", N: 1}},
	}}
	g, err := game.New(&game.NewInput{Definition: repeat, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 4, 0)
	cooks(t, g, "lift", bo, 5, 0)
	require.Equal(t, game.WaitMoves, next(t, g).Kind, "not beaten: the repeat goes round again")
	cooks(t, g, "lift", ana, 4, 0)
	cooks(t, g, "lift", bo, 20, 0)
	require.Equal(t, 1, score(t, g, "dishes", ""))
	require.Equal(t, game.WaitHand, next(t, g).Kind, "beaten: the repeat ends")

	settle := helpingDef(game.GroupBest, 11, "lift")
	settle.Steps = append(settle.Steps, game.Step{Word: game.StepSettle, From: "pot"})
	settle.Scores = append(settle.Scores, game.Score{Name: "pot", Start: 10})
	settle.Winner, settle.Tie = game.WinHighest, game.TieSplit
	g, err = game.New(&game.NewInput{Definition: settle, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 4, 0)
	cooks(t, g, "lift", bo, 5, 0)
	require.Equal(t, game.WaitSettle, next(t, g).Kind, "the group resolved and the game waits at the settle")
}

func TestTheEdgeAndOrderOfAnswersSurviveASave(t *testing.T) {
	def := helpingDef(game.GroupBest, 11, "lift")
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	cooks(t, g, "lift", bo, 12, 4)
	cooks(t, g, "lift", ana, 12, 4) // a tie in rolls and edge: the earlier answer, bo, wins

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"answered":{"roll":{"ana":{"order":2,"edge":4},"bo":{"order":1,"edge":4}}}`)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := game.Load(data, def)
	require.NoError(t, err)
	again, err := json.Marshal(loaded.ToData())
	require.NoError(t, err)
	require.Equal(t, string(raw), string(again))

	r := resolved(cooks(t, loaded, "lift", cy, 3, 0))
	require.Len(t, r, 1)
	require.Equal(t, bo, r[0].Player)
}

func TestLoadRefusesAnswersNoGroupStepReads(t *testing.T) {
	def := helpingDef(game.GroupBest, 11, "lift")
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 12, 0)

	data := g.ToData()
	data.Answered = map[string]map[core.EntityID]game.AnswerData{"roll": {ana: {Order: 0}}}
	_, err = game.Load(data, def)
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "below 1")

	data.Answered = map[string]map[core.EntityID]game.AnswerData{"dishes": {ana: {Order: 1}}}
	_, err = game.Load(data, def)
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "no group step reads")

	data.Answered = map[string]map[core.EntityID]game.AnswerData{"roll": {ana: {Order: 1}, bo: {Order: 1}}}
	_, err = game.Load(data, def)
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "share order")
}

func TestAnOldSaveLoadsAndSavesBackToTheSameBytes(t *testing.T) {
	// ladys has no group step, so an answer there keeps no edge and no order.
	for _, save := range []string{v030HandSave, v030Table} {
		var data game.GameData
		require.NoError(t, json.Unmarshal([]byte(save), &data))
		g, err := game.Load(data, withBodies())
		require.NoError(t, err)
		again, err := json.Marshal(g.ToData())
		require.NoError(t, err)
		require.Equal(t, save, string(again))
	}

	g := newGame(t, ladys(), ana, bo)
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "watch"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 7, Edge: 3})
	require.NoError(t, err)
	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"watch":{"ana":7`, "positive first: the answer was kept")
	require.NotContains(t, string(raw), "answered")
}

func TestCheckRefusesABadGroupStepByName(t *testing.T) {
	require.NoError(t, check(helpingDef(game.GroupBest, 11, "lift")), "positive first")
	group := func(def game.Definition, edit func(*game.Step)) game.Definition {
		def.Steps = append([]game.Step(nil), def.Steps...)
		edit(&def.Steps[1])
		return def
	}
	base := helpingDef(game.GroupBest, 11, "lift")
	for name, tc := range map[string]struct {
		edit   func(*game.Step)
		is     error
		reason string
	}{
		"of missing":       {func(s *game.Step) { s.Of = "" }, game.ErrBadDefinition, "group step at [1] combines of \"\", which is not a per-player score"},
		"of not a score":   {func(s *game.Step) { s.Of = "nope" }, game.ErrBadDefinition, `combines of "nope", which is not a per-player score`},
		"of shared":        {func(s *game.Step) { s.Of = "dishes" }, game.ErrBadDefinition, `combines of "dishes", which is not a per-player score`},
		"method missing":   {func(s *game.Step) { s.Method = "" }, game.ErrBadDefinition, "has no method: write best, total"},
		"method off list":  {func(s *game.Step) { s.Method = "median" }, game.ErrUnknownWord, `has method "median": write best, total`},
		"beats missing":    {func(s *game.Step) { s.Beats = "" }, game.ErrBadDefinition, `has beats "", which is not a shared score`},
		"beats per player": {func(s *game.Step) { s.Beats = "roll" }, game.ErrBadDefinition, `has beats "roll", which is not a shared score`},
		"into missing":     {func(s *game.Step) { s.Into = "" }, game.ErrBadDefinition, `has into "", which is not a shared score`},
		"into not a score": {func(s *game.Step) { s.Into = "nope" }, game.ErrBadDefinition, `has into "nope", which is not a shared score`},
		"carries moves":    {func(s *game.Step) { s.Moves = []string{"lift"} }, game.ErrBadDefinition, `field "moves" is written on a "group" step`},
		"carries until":    {func(s *game.Step) { s.Until = []game.Test{{Kind: game.TestPlayersLeft, N: 1}} }, game.ErrBadDefinition, `field "until" is written on a "group" step`},
		"carries cost":     {func(s *game.Step) { s.Cost = "x" }, game.ErrBadDefinition, `field "cost" is written on a "group" step`},
		"carries from":     {func(s *game.Step) { s.From = "dishes" }, game.ErrBadDefinition, `field "from" is written on a "group" step`},
		"carries raise":    {func(s *game.Step) { s.Raise = []game.Raise{{Score: "dishes", Amount: 1}} }, game.ErrBadDefinition, `field "raise" is written on a "group" step`},
		"carries do":       {func(s *game.Step) { s.Do = []string{"x"} }, game.ErrBadDefinition, `field "do" is written on a "group" step`},
		"carries done":     {func(s *game.Step) { s.Done = []game.Test{{Kind: game.TestPlayersLeft, N: 1}} }, game.ErrBadDefinition, `field "done" is written on a "group" step`},
		"carries steps":    {func(s *game.Step) { s.Steps = []game.Step{{Word: game.StepSetup, Do: []string{"x"}}} }, game.ErrBadDefinition, `field "steps" is written on a "group" step`},
	} {
		t.Run(name, func(t *testing.T) {
			err := check(group(base, tc.edit))
			require.ErrorIs(t, err, tc.is)
			require.Contains(t, err.Error(), tc.reason)
		})
	}

	for field, edit := range map[string]func(*game.Step){
		"of":     func(s *game.Step) { s.Of = "roll" },
		"method": func(s *game.Step) { s.Method = game.GroupBest },
		"beats":  func(s *game.Step) { s.Beats = "target" },
	} {
		t.Run("a round carries "+field, func(t *testing.T) {
			err := check(func() game.Definition {
				d := base
				d.Steps = append([]game.Step(nil), d.Steps...)
				edit(&d.Steps[0])
				return d
			}())
			require.ErrorIs(t, err, game.ErrBadDefinition)
			require.Contains(t, err.Error(), `field "`+field+`" is written on a "round" step`)
			require.Contains(t, err.Error(), "step at [0]")
		})
	}
}

func TestAnEffectOnGroupResolvedIsRequestedForTheWinner(t *testing.T) {
	def := withOn(helpingDef(game.GroupBest, 11, "lift"), game.Effect{Moment: game.GroupResolved, To: game.ThePlayer, Request: mark("won-the-roll")})
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 6})
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	_, err = g.Apply(&game.ApplyInput{Player: bo, Active: bo, Move: "lift"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: bo, Result: 13})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{{Player: bo, Request: mark("won-the-roll")}}, out.Requested)

	// positive first is above; with no winner the effect asks for nobody.
	total := withOn(helpingDef(game.GroupTotal, 11, "lift"), game.Effect{Moment: game.GroupResolved, To: game.ThePlayer, Request: mark("won-the-roll")})
	g, err = game.New(&game.NewInput{Definition: total, Players: []core.EntityID{ana}})
	require.NoError(t, err)
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 13})
	require.NoError(t, err)
	out, err = g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	require.Contains(t, kindsOf(out.Milestones), game.GroupResolved)
	require.Empty(t, out.Requested)
}

// twoRounds is round[lift], group, round[lift, pass], group: in the second round a
// player may pass instead of rolling.
func twoRounds() game.Definition {
	def := helpingDef(game.GroupBest, 11, "lift")
	def.Moves = append(def.Moves, game.Move{Name: "pass", OnTurn: true})
	def.Steps = append(def.Steps,
		game.Step{Word: game.StepRound, Moves: []string{"lift", "pass"}},
		game.Step{Word: game.StepGroup, Of: "roll", Method: game.GroupBest, Beats: "target", Into: "dishes"})
	return def
}

func passes(t *testing.T, g *game.Game, player core.EntityID) []game.Milestone {
	t.Helper()
	_, err := g.Apply(&game.ApplyInput{Player: player, Active: player, Move: "pass"})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: player})
	require.NoError(t, err)
	return out.Milestones
}

func TestAGroupReadsOnlyAnswersGivenSinceTheLastGroupReadThem(t *testing.T) {
	g, err := game.New(&game.NewInput{Definition: twoRounds(), Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 2, 0)
	cooks(t, g, "lift", bo, 3, 0)
	r := resolved(cooks(t, g, "lift", cy, 15, 0))
	require.Equal(t, cy, r[0].Player, "positive first: cy wins round one")

	cooks(t, g, "lift", ana, 10, 0)
	cooks(t, g, "lift", bo, 4, 0)
	r = resolved(passes(t, g, cy))
	require.Len(t, r, 1)
	require.Equal(t, ana, r[0].Player, "cy gave no answer this round")
	require.Equal(t, 10, r[0].Amount)
	require.Equal(t, 1, score(t, g, "dishes", ""), "10 is under the target")
	require.Equal(t, 15, score(t, g, "roll", cy), "the stored value stays readable")
	require.NotContains(t, mustJSON(t, g.ToData()), "answered")
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

func TestAGroupInsideARepeatOfItsOwnResolvesOnce(t *testing.T) {
	build := func(until int) game.Definition {
		def := helpingDef(game.GroupBest, 11, "lift")
		def.Steps = append(def.Steps[:1:1], game.Step{
			Word:  game.StepRepeat,
			Steps: []game.Step{def.Steps[1]},
			Until: []game.Test{{Kind: game.TestReaches, Count: "dishes", N: until}},
		})
		return def
	}
	g, err := game.New(&game.NewInput{Definition: build(5), Players: []core.EntityID{ana}})
	require.NoError(t, err)
	ms := cooks(t, g, "lift", ana, 20, 0)
	require.Len(t, resolved(ms), 1)
	require.Contains(t, kindsOf(ms), game.RepeatCouldNotGoOn)
	require.Equal(t, 1, score(t, g, "dishes", ""))
	require.Equal(t, game.WaitHand, next(t, g).Kind)

	g, err = game.New(&game.NewInput{Definition: build(1), Players: []core.EntityID{ana}})
	require.NoError(t, err)
	ms = cooks(t, g, "lift", ana, 20, 0)
	require.Len(t, resolved(ms), 1)
	require.NotContains(t, kindsOf(ms), game.RepeatCouldNotGoOn, "the until held after that one pass")
	require.Equal(t, 1, score(t, g, "dishes", ""))
}

func TestANewHandClearsTheRememberedAnswers(t *testing.T) {
	def := helpingDef(game.GroupBest, 11, "lift")
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "lift"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 12, Edge: 2})
	require.NoError(t, err)
	require.Contains(t, mustJSON(t, g.ToData()), "answered", "positive first")
	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	require.NotContains(t, mustJSON(t, g.ToData()), "answered")
}

func TestAPlayerWithNoAnswerContributesNothingWhileOthersAnswer(t *testing.T) {
	// cy is in, and passes instead of rolling.
	for method, want := range map[game.GroupMethod]int{game.GroupBest: 6, game.GroupTotal: 10} {
		def := twoRounds()
		def.Steps = def.Steps[2:]
		def.Scores[2].Start = 8 // a counted non-answer would show as 8
		def.Steps[1].Method = method
		g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo, cy}})
		require.NoError(t, err)
		cooks(t, g, "lift", ana, 4, 0)
		cooks(t, g, "lift", bo, 6, 0)
		r := resolved(passes(t, g, cy))
		require.Len(t, r, 1)
		require.Equal(t, want, r[0].Amount, string(method))
		if method == game.GroupBest {
			require.Equal(t, bo, r[0].Player)
		}
	}
}

func TestAGroupReachedByFoldResolvesInsideTheFoldAndRequestsTheWinner(t *testing.T) {
	def := withOn(helpingDef(game.GroupBest, 11, "lift"), game.Effect{Moment: game.GroupResolved, To: game.ThePlayer, Request: mark("won")})
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	cooks(t, g, "lift", ana, 12, 0)
	cooks(t, g, "lift", bo, 8, 0)
	out, err := g.Fold(&game.FoldInput{Player: cy})
	require.NoError(t, err)
	r := resolved(out.Milestones)
	require.Len(t, r, 1, "the fold of the last go due reached the group")
	require.Equal(t, ana, r[0].Player)
	require.Equal(t, []game.Requested{{Player: ana, Request: mark("won")}}, out.Requested)
}

func TestTheLatestAnswerOfAPlayerIsTheOneAGroupUses(t *testing.T) {
	def := helpingDef(game.GroupBest, 11, "lift")
	def.Moves = append(def.Moves, game.Move{Name: "reroll", Ask: &game.Request{Kind: "check"}, Sets: "roll"})
	def.Steps[0].Moves = []string{"lift", "reroll"}
	g, err := game.New(&game.NewInput{Definition: def, Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)

	// ana answers first with edge 9, bo answers with edge 5, then ana answers again
	// on the same score with edge 0: her latest answer is the one that counts.
	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "reroll"})
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "check", Player: ana, Result: 12, Edge: 9})
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	cooks(t, g, "lift", bo, 12, 5)
	raw := mustJSON(t, g.ToData())
	require.Contains(t, raw, `"ana":{"order":1,"edge":9}`, "positive first: the first answer is kept")
	r := resolved(cooks(t, g, "lift", ana, 12, 0))
	require.Len(t, r, 1)
	require.Equal(t, bo, r[0].Player, "ana's earlier edge of 9 no longer counts")
}
