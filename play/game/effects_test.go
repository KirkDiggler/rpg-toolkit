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

// mark is a request the game hands back for a moment; its kind and body are
// our placeholders, and the game never reads them.
func mark(kind string) game.Request {
	return game.Request{Kind: kind, Body: json.RawMessage(`{ "name": "mark-" ,"n": 1 }`)}
}

// withOn adds effects to a definition.
func withOn(def game.Definition, on ...game.Effect) game.Definition {
	def.On = on
	return def
}

func TestAnEffectOnAskFailedIsRequestedForThePlayerPutOut(t *testing.T) {
	def := withOn(drinkRound(), game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Request: mark("on-fail")})
	g := newGame(t, def, ana, bo, cy)

	passed := drinks(t, g, ana, 12) // dc 10
	require.Empty(t, passed.Requested, "positive first: a pass requests nothing")
	require.Equal(t, game.WaitCounts, passed.Next.Kind)
	_, err := g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)

	failed := drinks(t, g, bo, 9)
	require.Equal(t, []game.Requested{{Player: bo, Request: mark("on-fail")}}, failed.Requested, "bo alone, and the request as written")
	require.Equal(t, `{ "name": "mark-" ,"n": 1 }`, string(failed.Requested[0].Request.Body), "the body is unread")
}

func TestAnEffectNamingAMoveFiresOnlyForThatMove(t *testing.T) {
	def := drinkRound()
	def.Moves = append(def.Moves, game.Move{Name: "sip", OnTurn: true, Ask: &game.Request{Kind: "con-save"}, Sets: "last", OutBelow: "dc"})
	def.Steps[0].Moves = []string{"drink", "sip"}
	def = withOn(def,
		game.Effect{Moment: game.AskFailed, Move: "drink", To: game.ThePlayer, Request: mark("for-drink")},
		game.Effect{Moment: game.AskFailed, Move: "sip", To: game.ThePlayer, Request: mark("for-sip")},
		game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Request: mark("for-any")})
	g := newGame(t, def, ana, bo)
	_, err := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "sip"})
	require.NoError(t, err)
	out, err := g.Answer(&game.AnswerInput{Key: "con-save", Player: ana, Result: 1})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("for-sip")},
		{Player: ana, Request: mark("for-any")},
	}, out.Requested, "in the order the effects are written")
}

func TestAnEffectOnSettledReachesTheWinner(t *testing.T) {
	def := withOn(contest(),
		game.Effect{Moment: game.Paid, To: game.ThePlayer, Request: mark("on-paid")},
		game.Effect{Moment: game.Settled, To: game.EveryoneIn, Request: mark("on-settled")})
	g := newGame(t, def, ana, bo, cy)
	round(t, g, map[core.EntityID]int{ana: 12, bo: 9, cy: 15}, ana, bo, cy)
	round(t, g, map[core.EntityID]int{ana: 10, cy: 11}, ana, cy)
	require.Equal(t, game.WaitSettle, next(t, g).Kind)

	out, err := g.Settle(&game.SettleInput{})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{
		{Player: cy, Request: mark("on-paid")},
		{Player: cy, Request: mark("on-settled")},
	}, out.Requested, "cy won the pot, and is the one left in")
}

func TestAnEffectOnEveryoneInReachesEachPlayerStillIn(t *testing.T) {
	def := withOn(seatDef(), game.Effect{Moment: game.HandStarted, To: game.EveryoneIn, Request: mark("on-hand")})
	g := newTable(t, def)
	out, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("on-hand")},
		{Player: bo, Request: mark("on-hand")},
	}, out.Requested, "each player of the hand, in order")

	_, err = g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)
	out, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{bo}})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{{Player: bo, Request: mark("on-hand")}}, out.Requested, "only who plays this hand")
}

func TestAnEffectOnAFoldIsHandedBackByEveryVerbThatCausesIt(t *testing.T) {
	def := withOn(drinkRound(), game.Effect{Moment: game.PlayerFolded, To: game.ThePlayer, Request: mark("on-fold")})
	g := newGame(t, def, ana, bo, cy)
	out, err := g.Fold(&game.FoldInput{Player: cy})
	require.NoError(t, err)
	require.Equal(t, []game.Requested{{Player: cy, Request: mark("on-fold")}}, out.Requested)
	failed := drinks(t, g, ana, 1)
	require.Equal(t, []game.Requested{{Player: ana, Request: mark("on-fold")}}, failed.Requested, "Answer puts a player out too")
}

func TestCheckRefusesAnEffectOnAMomentOffTheList(t *testing.T) {
	good := game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Request: mark("k")}
	require.NoError(t, check(withOn(drinkRound(), good)), "positive first")
	for _, m := range game.EffectMoments() {
		e := good
		e.Moment = m
		e.To = game.EveryoneIn
		require.NoError(t, check(withOn(drinkRound(), e)), "every moment on the list is accepted: %s", m)
	}
	require.Len(t, game.EffectMoments(), 10)

	e := good
	e.Moment = game.MoveMade
	err := check(withOn(drinkRound(), e))
	require.ErrorIs(t, err, game.ErrUnknownWord)
	require.Contains(t, err.Error(), "move_made")
	for _, m := range game.EffectMoments() {
		require.Contains(t, err.Error(), string(m), "the message lists what may be written")
	}
}

func TestCheckRefusesABadEffectByItsReason(t *testing.T) {
	good := game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Request: mark("k")}
	cases := []struct {
		name   string
		mutate func(*game.Effect)
		is     error
		says   string
	}{
		{"receiver off the list", func(e *game.Effect) { e.To = "somebody" }, game.ErrUnknownWord, "somebody"},
		{"no receiver", func(e *game.Effect) { e.To = "" }, game.ErrUnknownWord, "the_player"},
		{"no kind", func(e *game.Effect) { e.Request.Kind = "" }, game.ErrBadDefinition, "no kind"},
		{"body not an object", func(e *game.Effect) { e.Request.Body = json.RawMessage(`[1]`) }, game.ErrBadDefinition, "JSON object"},
		{"a move the game lacks", func(e *game.Effect) { e.Move = "nope" }, game.ErrBadDefinition, `"nope"`},
		{"the player of a moment with none", func(e *game.Effect) { e.Moment = game.StepStarted }, game.ErrBadDefinition, "names no player"},
		{"a move on a moment that carries none", func(e *game.Effect) { e.Moment, e.Move, e.To = game.HandStarted, "drink", game.EveryoneIn }, game.ErrBadDefinition, "carries no move"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := good
			c.mutate(&e)
			err := check(withOn(drinkRound(), e))
			require.ErrorIs(t, err, c.is)
			require.Contains(t, err.Error(), c.says)
		})
	}
}

func TestOnIsClonedWithTheDefinition(t *testing.T) {
	def := withOn(drinkRound(), game.Effect{Moment: game.AskFailed, To: game.ThePlayer, Request: mark("on-fail")})
	g := newGame(t, def, ana, bo, cy)
	def.On[0].Request.Kind = "changed" // a shared On slice would change what is requested
	def.On[0].Request.Body[2] = 'X'    // and a shared body would change its bytes
	def.On[0].To = game.EveryoneIn
	def.On[0].Moment = game.PlayerFolded

	failed := drinks(t, g, bo, 9)
	require.Equal(t, []game.Requested{{Player: bo, Request: mark("on-fail")}}, failed.Requested)

	failed.Requested[0].Request.Body[2] = 'Y' // what the game hands back is a copy too
	other := drinks(t, g, cy, 9)
	require.Equal(t, []game.Requested{{Player: cy, Request: mark("on-fail")}}, other.Requested)
}

// players reads who a verb's requests are for, in order.
func players(rs []game.Requested) []core.EntityID {
	out := make([]core.EntityID, len(rs))
	for i, r := range rs {
		out[i] = r.Player
	}
	return out
}

func TestEveryoneInIsReadAtTheMomentNotWhenTheVerbEnds(t *testing.T) {
	def := withOn(seatDef(),
		game.Effect{Moment: game.HandEnded, To: game.EveryoneIn, Request: mark("hand-over")},
		game.Effect{Moment: game.HandStarted, To: game.EveryoneIn, Request: mark("hand-on")})
	g := newGame(t, def, ana, bo)
	_, err := g.EndHand(&game.EndHandInput{})
	require.NoError(t, err)

	out, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{bo, cy}}) // the lineup changes
	require.NoError(t, err)
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("hand-over")}, // the hand that ended had ana and bo
		{Player: bo, Request: mark("hand-over")},
		{Player: bo, Request: mark("hand-on")}, // the hand that began has bo and cy
		{Player: cy, Request: mark("hand-on")},
	}, out.Requested)
}

func TestAPlayerPutOutIsInForTheFailAndOutForTheFold(t *testing.T) {
	def := withOn(drinkRound(),
		game.Effect{Moment: game.AskFailed, To: game.EveryoneIn, Request: mark("failed")},
		game.Effect{Moment: game.PlayerFolded, To: game.EveryoneIn, Request: mark("folded")})
	g := newGame(t, def, ana, bo)
	pass := drinks(t, g, ana, 12)
	require.Empty(t, pass.Requested, "positive first: a pass asks for neither")
	_, err := g.Advance(&game.AdvanceInput{Player: ana})
	require.NoError(t, err)

	out := drinks(t, g, bo, 9)
	require.Equal(t, []game.Requested{
		{Player: ana, Request: mark("failed")}, // bo is not yet out when his ask fails
		{Player: bo, Request: mark("failed")},
		{Player: ana, Request: mark("folded")}, // and is out for the fold
	}, out.Requested)
}

func TestACascadeInOneVerbIsRequestedInTheOrderItHappens(t *testing.T) {
	def := withOn(drinkRound(),
		game.Effect{Moment: game.StepEnded, To: game.EveryoneIn, Request: mark("round-over")},
		game.Effect{Moment: game.PlayerFolded, To: game.EveryoneIn, Request: mark("folded")},
		game.Effect{Moment: game.AskFailed, To: game.EveryoneIn, Request: mark("failed")},
		game.Effect{Moment: game.AskAnswered, To: game.EveryoneIn, Request: mark("answered")})
	g := newGame(t, def, ana, bo, cy)
	for _, p := range []core.EntityID{ana, bo} {
		passed := drinks(t, g, p, 12)
		require.Equal(t, []core.EntityID{ana, bo, cy}, players(passed.Requested), "only the answer, to the three in")
		_, err := g.Advance(&game.AdvanceInput{Player: p})
		require.NoError(t, err)
	}

	// cy's failed answer puts him out, which ends the round, which ends the hand.
	out := drinks(t, g, cy, 1)
	seen := make([]string, 0, len(out.Requested))
	for _, r := range out.Requested {
		seen = append(seen, r.Request.Kind+":"+string(r.Player))
	}
	require.Equal(t, []string{
		"answered:ana", "answered:bo", "answered:cy",
		"failed:ana", "failed:bo", "failed:cy",
		"folded:ana", "folded:bo",
		"round-over:ana", "round-over:bo",
	}, seen)
	require.Equal(t, game.WaitHand, out.Next.Kind)
}

func TestCheckRefusesAnEffectThatCanNeverFire(t *testing.T) {
	def := drinkRound()
	def.Moves = append(def.Moves,
		game.Move{Name: "wait", OnTurn: true},                                                    // no ask
		game.Move{Name: "sip", OnTurn: true, Ask: &game.Request{Kind: "con-save"}, Sets: "last"}) // an ask that never fails
	def.Steps[0].Moves = []string{"drink", "wait", "sip"}
	on := func(moment game.MilestoneKind, move string) game.Definition {
		d := def
		d.On = []game.Effect{{Moment: moment, Move: move, To: game.ThePlayer, Request: mark("k")}}
		return d
	}

	require.NoError(t, check(on(game.AskFailed, "drink")), "positive first: a move that asks and can put a player out")
	require.NoError(t, check(on(game.AskAnswered, "sip")), "an ask with no out_below is still answered")
	require.NoError(t, check(on(game.PlayerFolded, "")), "an effect naming no move is not tied to one")

	for _, moment := range []game.MilestoneKind{game.AskAnswered, game.AskFailed} {
		err := check(on(moment, "wait"))
		require.ErrorIs(t, err, game.ErrBadDefinition, string(moment))
		require.Contains(t, err.Error(), `"wait"`)
		require.Contains(t, err.Error(), "no ask")
	}
	err := check(on(game.AskFailed, "sip"))
	require.ErrorIs(t, err, game.ErrBadDefinition)
	require.Contains(t, err.Error(), `"sip"`)
	require.Contains(t, err.Error(), "no out_below")
}
