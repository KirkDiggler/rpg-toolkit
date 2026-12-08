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

// goOf plays one player's go in ladys: roll, then keep, until five are kept.
func goOf(t *testing.T, g *game.Game, p core.EntityID) {
	t.Helper()
	for _, kept := range []int{2, 4, 5} {
		_, err := g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "roll", Counts: map[string]int{"cup": 0}})
		require.NoError(t, err)
		_, err = g.Advance(&game.AdvanceInput{Player: p, Counts: map[string]int{"cup": 5, "kept": kept - 2}})
		require.NoError(t, err)
		_, err = g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "keep", Counts: map[string]int{"cup": 5}})
		require.NoError(t, err)
		out, err := g.Advance(&game.AdvanceInput{Player: p, Counts: map[string]int{"cup": 0, "kept": kept}})
		require.NoError(t, err)
		if kept == 5 {
			require.Contains(t, kinds(out.Milestones), game.GoEnded)
		} else {
			require.NotContains(t, kinds(out.Milestones), game.GoEnded)
		}
	}
}

func kinds(ms []game.Milestone) []game.MilestoneKind {
	out := make([]game.MilestoneKind, len(ms))
	for i, m := range ms {
		out[i] = m.Kind
	}
	return out
}

func TestLadysFavorPlaysThroughItsStepsAlone(t *testing.T) {
	players := []core.EntityID{ana, bo, cy}
	g := newUnpaid(t, ladys(), players...)

	w := next(t, g)
	require.Equal(t, game.Wait{Kind: game.WaitPay, At: []int{0}, Key: "stake", Into: "pot", Players: players}, w)
	for i, p := range players {
		out, err := g.Paid(&game.PaidInput{Player: p, Amount: stake})
		require.NoError(t, err)
		require.Equal(t, game.PaymentLanded, out.Milestones[0].Kind)
		if i < 2 {
			require.Equal(t, game.WaitPay, out.Next.Kind)
		}
	}
	require.Equal(t, 60, score(t, g, "pot", ana))
	w = next(t, g)
	require.Equal(t, game.WaitMoves, w.Kind)
	require.Equal(t, []int{1}, w.At)
	require.Equal(t, players, w.Players)

	// ana spends a palm during her go, to see it come back next hand.
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "palm", Counts: map[string]int{"cup": 0}})
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 0}})
	require.NoError(t, err)
	require.Equal(t, 2, score(t, g, "palm-uses", ana))

	for _, p := range players {
		goOf(t, g, p)
	}
	require.Equal(t, game.WaitSettle, next(t, g).Kind)

	out, err := g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 6, bo: 6, cy: 9}})
	require.NoError(t, err)
	require.Equal(t, []core.EntityID{ana, bo}, out.Winners)
	require.Equal(t, []game.Share{{Player: ana, Amount: 30}, {Player: bo, Amount: 30}}, out.Shares)
	require.Zero(t, out.Carry)
	require.Equal(t, game.WaitHand, out.Next.Kind)

	hand, err := g.NextHand(&game.NextHandInput{Players: players})
	require.NoError(t, err)
	require.Equal(t, game.WaitPay, hand.Next.Kind)
	require.Equal(t, 3, score(t, g, "palm-uses", ana), "a per-hand score is back at its start")

	// hand two: a point added to the pot, then a three-way tie.
	payAll(t, g)
	_, err = g.Add(&game.AddInput{Score: "pot", Amount: 1})
	require.NoError(t, err)
	require.Equal(t, 61, score(t, g, "pot", ana))
	for _, p := range players {
		goOf(t, g, p)
	}
	out, err = g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 5, bo: 5, cy: 5}})
	require.NoError(t, err)
	require.Equal(t, []game.Share{{Player: ana, Amount: 20}, {Player: bo, Amount: 20}, {Player: cy, Amount: 20}}, out.Shares)
	require.Equal(t, 1, out.Carry)
	require.Equal(t, 1, score(t, g, "pot", ana))

	// hand three: the remainder joins the stakes.
	_, err = g.NextHand(&game.NextHandInput{Players: players})
	require.NoError(t, err)
	require.Equal(t, 1, score(t, g, "pot", ana), "the pot's remainder is kept")
	payAll(t, g)
	require.Equal(t, 61, score(t, g, "pot", ana))
	require.Equal(t, 3, g.ToData().Hand)
}

func TestAMoveOfAnotherStepIsNotOffered(t *testing.T) {
	def := game.Definition{
		Steps: []game.Step{
			{Word: game.StepRound, Moves: []string{"bet"}},
			{Word: game.StepTurns, Moves: []string{"roll"}, Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 1}}},
		},
		Moves: []game.Move{{Name: "bet", OnTurn: true}, {Name: "roll", OnTurn: true}},
	}
	g := newGame(t, def, ana, bo)
	require.Equal(t, []string{"bet"}, offered(t, g, ana, nil), "positive first: the round's move is offered")
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "roll"})
	require.ErrorIs(t, err, game.ErrNotOffered)
	require.Contains(t, err.Error(), "round")

	_, err = g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "bet"})
	require.NoError(t, err)
	out, err := g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)
	require.Contains(t, kinds(out.Milestones), game.GoEnded, "an OnTurn move ends a go in a round")
	require.Empty(t, offered(t, g, ana, nil), "ana's OnTurn go is over, and this player was not Active anyway")

	_, err = g.Apply(&game.ApplyInput{Player: bo, Active: bo, Move: "bet"})
	require.NoError(t, err)
	out, err = g.Advance(&game.AdvanceInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, game.Wait{Kind: game.WaitMoves, At: []int{1}, Players: []core.EntityID{ana, bo}}, out.Next)
	require.Equal(t, []string{"roll"}, offered(t, g, ana, nil))
	require.Contains(t, kinds(out.Milestones), game.StepEnded)
	require.Contains(t, kinds(out.Milestones), game.StepStarted)
}

func TestAnOnTurnMoveIsNotOfferedToAPlayerWhoseGoIsOver(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "keep")
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
	require.NoError(t, err)
	require.NotContains(t, offered(t, g, ana, empty), "roll", "her go is over")
	require.Contains(t, offered(t, g, ana, empty), "palm", "a move that is not OnTurn is still hers")
	require.Contains(t, offered(t, g, bo, map[string]int{"cup": 0}), "palm")
}

func TestATurnsStepEndsWhenOnePlayerIsLeft(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	require.Equal(t, game.WaitMoves, next(t, g).Kind)
	out, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, game.WaitSettle, out.Next.Kind)
	require.Contains(t, kinds(out.Milestones), game.StepEnded)

	st, err := g.Settle(&game.SettleInput{})
	require.NoError(t, err)
	require.Equal(t, []game.Share{{Player: ana, Amount: 2 * stake}}, st.Shares)
}

func repeatDef() game.Definition {
	return game.Definition{
		Steps: []game.Step{
			{
				Word:  game.StepRepeat,
				Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				Steps: []game.Step{{Word: game.StepRound, Moves: []string{"drink"}}},
			},
			{Word: game.StepSettle, From: "pot"},
		},
		Moves:  []game.Move{{Name: "drink", OnTurn: true}},
		Scores: []game.Score{{Name: "pot"}},
		Winner: game.WinHighest,
		Tie:    game.TieSplit,
	}
}

func drink(t *testing.T, g *game.Game, p core.EntityID) {
	t.Helper()
	_, err := g.Apply(&game.ApplyInput{Player: p, Active: p, Move: "drink"})
	require.NoError(t, err)
	_, err = g.Advance(&game.AdvanceInput{Player: p})
	require.NoError(t, err)
}

func TestARepeatRunsItsStepsUntilItsTestHolds(t *testing.T) {
	g := newGame(t, repeatDef(), ana, bo, cy)
	w := next(t, g)
	require.Equal(t, game.Wait{Kind: game.WaitMoves, At: []int{0, 0}, Players: []core.EntityID{ana, bo, cy}}, w)

	drink(t, g, ana)
	_, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	drink(t, g, cy)
	w = next(t, g)
	require.Equal(t, game.WaitMoves, w.Kind, "two are left, so the round runs again")
	require.Equal(t, []int{0, 0}, w.At)
	require.Equal(t, []core.EntityID{ana, cy}, w.Players, "everyone still in has a fresh go")

	drink(t, g, ana)
	out, err := g.Fold(&game.FoldInput{Player: cy})
	require.NoError(t, err)
	require.Equal(t, game.WaitSettle, out.Next.Kind, "one is left, so the repeat ends")
	require.Equal(t, []game.MilestoneKind{game.PlayerFolded, game.StepEnded, game.StepEnded, game.StepStarted}, kinds(out.Milestones))
	require.Equal(t, []int{0}, out.Milestones[2].At, "the repeat itself ends")
	require.Equal(t, game.StepRepeat, out.Milestones[2].Word)
}

func TestASetupStepWaitsOnItsKeys(t *testing.T) {
	def := game.Definition{
		Steps: []game.Step{
			{Word: game.StepSetup, Do: []string{"fill"}},
			{Word: game.StepTurns, Moves: []string{"roll"}, Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 1}}},
		},
		Moves: []game.Move{{Name: "roll", OnTurn: true}},
	}
	g := newUnpaid(t, def, ana, bo)
	require.Equal(t, game.Wait{Kind: game.WaitSetUp, At: []int{0}, Keys: []string{"fill"}}, next(t, g))
	require.Empty(t, offered(t, g, ana, nil))

	_, err := g.SetUp(&game.SetUpInput{Keys: []string{"other"}})
	require.ErrorIs(t, err, game.ErrInvalidData)
	require.Contains(t, err.Error(), "fill")
	require.Equal(t, game.WaitSetUp, next(t, g).Kind)

	out, err := g.SetUp(&game.SetUpInput{Keys: []string{"fill"}})
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, out.Next.Kind)
	require.Contains(t, kinds(out.Milestones), game.SetUpDone)
}

func TestAPaymentIsRefusedForThoseWhoCannotPayIt(t *testing.T) {
	g := newUnpaid(t, ladys(), ana, bo, cy)
	_, err := g.Paid(&game.PaidInput{Player: core.EntityID("zed"), Amount: 5})
	require.ErrorIs(t, err, game.ErrNotInGame)
	_, err = g.Paid(&game.PaidInput{Player: ana, Amount: -1})
	require.ErrorIs(t, err, game.ErrInvalidData)
	_, err = g.Paid(&game.PaidInput{Player: ana, Amount: 5})
	require.NoError(t, err)
	_, err = g.Paid(&game.PaidInput{Player: ana, Amount: 5})
	require.ErrorIs(t, err, game.ErrNotNow, "ana has paid")
	require.Equal(t, 5, score(t, g, "pot", ana))

	// a player who cannot pay is folded by the caller, and the rest carry on.
	out, err := g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	require.Equal(t, game.WaitPay, out.Next.Kind, "cy still owes")
	require.Equal(t, []core.EntityID{cy}, out.Next.Players)
	out2, err := g.Paid(&game.PaidInput{Player: cy, Amount: 5})
	require.NoError(t, err)
	require.Equal(t, game.WaitMoves, out2.Next.Kind)
}

func TestNextHandResetsPerHandAndKeepsTheRest(t *testing.T) {
	def := ladys()
	def.Scores = append(def.Scores, game.Score{Name: "wins", PerPlayer: true}, game.Score{Name: "bets", PerHand: true, Start: 2})
	g := newGame(t, def, ana, bo, cy)
	_, err := g.Add(&game.AddInput{Score: "pot", Amount: 7})
	require.NoError(t, err)
	_, err = g.Add(&game.AddInput{Score: "bets", Amount: 9})
	require.NoError(t, err)
	_, err = g.Add(&game.AddInput{Score: "wins", Player: ana, Amount: 2})
	require.NoError(t, err)
	_, err = g.Add(&game.AddInput{Score: "wins", Player: cy, Amount: 5})
	require.NoError(t, err)
	_, err = apply(g, ana, "watch")
	require.NoError(t, err)
	_, err = g.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 12})
	require.NoError(t, err)
	advance(t, g)
	_, err = apply(g, ana, "palm")
	require.NoError(t, err)
	advance(t, g)
	_, err = g.Fold(&game.FoldInput{Player: bo})
	require.NoError(t, err)
	pot := score(t, g, "pot", ana)
	require.NotContains(t, offered(t, g, ana, empty), "watch") // positive: watch is made, so not offered

	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	out, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	require.Equal(t, []game.MilestoneKind{game.HandEnded, game.HandStarted}, kinds(out.Milestones)[:2])
	require.Equal(t, 1, out.Milestones[0].Amount)
	require.Equal(t, 2, out.Milestones[1].Amount)

	require.Equal(t, pot, score(t, g, "pot", ana), "a shared score that is not per hand survives")
	payAll(t, g)
	require.Equal(t, 3, score(t, g, "palm-uses", ana))
	require.Equal(t, 2, score(t, g, "bets", ana), "a shared per-hand score is back at its start")
	require.Equal(t, 0, score(t, g, "watch", ana))
	require.Contains(t, offered(t, g, ana, empty), "watch", "the once-per-hand mark is cleared")
	require.Contains(t, offered(t, g, bo, empty), "watch", "a folded player is back in")
	require.Equal(t, 2, score(t, g, "wins", ana), "a per-player score that is not per hand stays for a player who stays")
	require.Equal(t, 0, score(t, g, "wins", bo), "and starts at Start for a new player")
}

func TestAPlayerWhoSitsOutAHandKeepsTheirScoresAndFindsThemWhenDealtBackIn(t *testing.T) {
	def := ladys()
	def.Scores = append(def.Scores, game.Score{Name: "wins", PerPlayer: true})
	g := newGame(t, def, ana, bo, cy)
	_, err := g.Add(&game.AddInput{Score: "wins", Player: cy, Amount: 5})
	require.NoError(t, err)
	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)

	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	require.Equal(t, 5, score(t, g, "wins", cy), "a player sitting out keeps what they have")
	require.Equal(t, 3, score(t, g, "palm-uses", cy), "and a per-hand score is at its start for them too")
	_, err = g.Offered(&game.OfferedInput{Player: cy, Active: ana, Counts: empty})
	require.ErrorIs(t, err, game.ErrNotInGame, "but they are not playing this hand")

	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo, cy}})
	require.NoError(t, err)
	require.Equal(t, 5, score(t, g, "wins", cy), "dealt back in, cy finds them")

	// the save carries them, and Load refuses a save that loses them.
	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	back, err := game.Load(data, def)
	require.NoError(t, err)
	require.Equal(t, g.ToData(), back.ToData())

	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	out := g.ToData()
	require.Contains(t, out.Seated, cy)
	delete(out.PerPlayer["wins"], cy)
	_, err = game.Load(out, def)
	require.ErrorIs(t, err, game.ErrInvalidData, "a score held for someone seated must not be lost")
}

func TestNextHandRefusesPlayersAsNewDoes(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	for _, ps := range [][]core.EntityID{nil, {ana, ana}, {""}} {
		_, err = g.NextHand(&game.NextHandInput{Players: ps})
		require.ErrorIs(t, err, game.ErrBadPlayer)
	}
	require.Equal(t, game.WaitHand, next(t, g).Kind, "a refusal leaves the hand over")
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
}

func TestNextHandIsRefusedMidHand(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.ErrorIs(t, err, game.ErrNotNow)
	require.Contains(t, err.Error(), "moves")
}

func TestEndHandEndsWithoutASettle(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	_, err := apply(g, ana, "watch")
	require.NoError(t, err)
	pot := score(t, g, "pot", ana)
	out, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	require.Equal(t, game.Wait{Kind: game.WaitHand}, out.Next)
	require.NotContains(t, kinds(out.Milestones), game.Settled)
	require.Equal(t, pot, score(t, g, "pot", ana), "scores stay for the caller to undo with Add")
	require.Nil(t, g.ToData().Ask, "an open ask is dropped")

	_, err = g.EndHand(&game.EndHandInput{})
	require.ErrorIs(t, err, game.ErrNotNow, "the hand is already over")
}

func TestThePositionRoundTrips(t *testing.T) {
	states := map[string]func(*game.Game){
		"one go over": func(g *game.Game) {
			_, err := apply(g, ana, "keep")
			require.NoError(t, err)
			_, err = g.Advance(&game.AdvanceInput{Player: ana, Counts: map[string]int{"kept": 5}})
			require.NoError(t, err)
		},
		"counts due": func(g *game.Game) { _, err := apply(g, bo, "palm"); require.NoError(t, err) },
		"ask open":   func(g *game.Game) { _, err := apply(g, bo, "watch"); require.NoError(t, err) },
		"hand over": func(g *game.Game) {
			_, err := g.EndHand(&game.EndHandInput{})
			require.NoError(t, err)
		},
		"second hand": func(g *game.Game) {
			_, err := g.EndHand(&game.EndHandInput{})
			require.NoError(t, err)
			_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
			require.NoError(t, err)
		},
	}
	for name, setup := range states {
		t.Run(name, func(t *testing.T) {
			g := newGame(t, ladys(), ana, bo)
			setup(g)
			raw, err := json.Marshal(g.ToData())
			require.NoError(t, err)
			var data game.GameData
			require.NoError(t, json.Unmarshal(raw, &data))
			back, err := game.Load(data, ladys())
			require.NoError(t, err)
			require.Equal(t, next(t, g), next(t, back))
			require.Equal(t, g.ToData(), back.ToData())
		})
	}
}

func TestLoadRefusesAPositionNoStepHas(t *testing.T) {
	counts := func() game.GameData {
		g := newGame(t, ladys(), ana, bo)
		_, err := apply(g, ana, "palm")
		require.NoError(t, err)
		return g.ToData()
	}
	over := func() game.GameData { return newGame(t, ladys(), ana, bo).ToData() }
	handOver := func() game.GameData {
		g := newGame(t, ladys(), ana, bo)
		_, err := g.EndHand(&game.EndHandInput{})
		require.NoError(t, err)
		return g.ToData()
	}
	cases := map[string]struct {
		from   func() game.GameData
		mutate func(*game.GameData)
	}{
		"no such step":          {over, func(d *game.GameData) { d.At = []int{9} }},
		"negative step":         {over, func(d *game.GameData) { d.At = []int{-1} }},
		"inside a non-repeat":   {over, func(d *game.GameData) { d.At = []int{1, 0} }},
		"over a stranger":       {over, func(d *game.GameData) { d.Over = []core.EntityID{cy} }},
		"over twice":            {over, func(d *game.GameData) { d.Over = []core.EntityID{ana, ana} }},
		"over at a settle":      {over, func(d *game.GameData) { d.At = []int{2}; d.Over = []core.EntityID{ana} }},
		"reporting at an open":  {counts, func(d *game.GameData) { d.At = []int{0} }},
		"reporting a stranger":  {counts, func(d *game.GameData) { d.Reporting = cy }},
		"reporting a folded":    {counts, func(d *game.GameData) { d.Folded = []core.EntityID{ana} }},
		"reporting no move":     {counts, func(d *game.GameData) { d.ReportingMove = "" }},
		"reporting a bad move":  {counts, func(d *game.GameData) { d.ReportingMove = "nope" }},
		"a move without report": {over, func(d *game.GameData) { d.ReportingMove = "palm" }},
		"ask at a settle": {over, func(d *game.GameData) {
			d.At = []int{2}
			d.Ask = &game.Ask{Key: "perception", Move: "watch", Player: ana}
			d.Made = []game.MadeData{{Player: ana, Move: "watch"}}
		}},
		"ask after the hand": {handOver, func(d *game.GameData) {
			d.Ask = &game.Ask{Key: "perception", Move: "watch", Player: ana}
			d.Made = []game.MadeData{{Player: ana, Move: "watch"}}
		}},
		"reporting after hand": {handOver, func(d *game.GameData) { d.Reporting, d.ReportingMove = ana, "palm" }},
		"over after the hand":  {handOver, func(d *game.GameData) { d.Over = []core.EntityID{ana} }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := tc.from()
			tc.mutate(&d)
			_, err := game.Load(d, ladys())
			require.ErrorIs(t, err, game.ErrInvalidData)
		})
	}
	for name, from := range map[string]func() game.GameData{"counts": counts, "over": over, "hand over": handOver} {
		_, err := game.Load(from(), ladys())
		require.NoError(t, err, "positive first: %s", name)
	}
}
