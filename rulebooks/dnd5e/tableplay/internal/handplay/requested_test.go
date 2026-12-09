// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// effects are the effects the tests hang on the no-pieces game. Every kind word
// and body is a placeholder of ours; the body keeps its spaces, for the check
// that it comes back byte for byte.
func effects() handplay.Rules {
	r := noPieces()
	r.Play.On = []game.Effect{
		{Moment: game.HandStarted, To: game.EveryoneIn, Request: game.Request{Kind: "note"}},
		{Moment: game.StepEnded, To: game.EveryoneIn, Request: game.Request{Kind: "paid-up"}},
		{Moment: game.AskFailed, Move: "try", To: game.ThePlayer, Request: game.Request{Kind: "mark", Body: json.RawMessage(`{"name": "marked"}`)}},
		{Moment: game.PlayerFolded, To: game.ThePlayer, Request: game.Request{Kind: "out"}},
		{Moment: game.Paid, To: game.ThePlayer, Request: game.Request{Kind: "winnings"}},
	}
	return r
}

func kindsFor(rs []game.Requested) []string {
	var out []string
	for _, r := range rs {
		out = append(out, string(r.Player)+":"+r.Request.Kind)
	}
	return out
}

func TestARequestedEffectComesOutOfTheVerb(t *testing.T) {
	tb, err := handplay.New(&handplay.NewInput{Rules: effects()})
	require.NoError(t, err)

	// the first deal is the first hand starting: the request is not lost to a New
	// that hands back nothing.
	d, err := tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram, cora}})
	require.NoError(t, err)
	assert.Equal(t, []string{"alice:note", "bram:note", "cora:note"}, kindsFor(d.Requested), "everyone dealt in, in hand order")

	p, err := tb.Paid(&handplay.PaidInput{Player: alice, Amount: 20})
	require.NoError(t, err)
	assert.Empty(t, p.Requested, "positive first: a stake that leaves the stakes open asks for nothing")
	for _, who := range []core.EntityID{bram, cora} {
		p, err = tb.Paid(&handplay.PaidInput{Player: who, Amount: 20})
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"alice:paid-up", "bram:paid-up", "cora:paid-up"}, kindsFor(p.Requested), "the last stake ends the step: a verb returns the requests of its own moment")

	// positive first: a pass asks for nothing.
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "try", At: t0})
	require.NoError(t, err)
	pass, err := tb.Answer(&handplay.AnswerInput{Player: alice, Key: "check", Total: 12})
	require.NoError(t, err)
	assert.Empty(t, pass.Requested, "an answer that holds asks for nothing")

	_, err = tb.Move(&handplay.MoveInput{Player: bram, Move: "try", At: t0})
	require.NoError(t, err)
	fail, err := tb.Answer(&handplay.AnswerInput{Player: bram, Key: "check", Total: 1})
	require.NoError(t, err)
	require.Equal(t, []string{"bram:mark", "bram:out"}, kindsFor(fail.Requested), "the failure, then the fold, in the order they happened")
	assert.Equal(t, `{"name": "marked"}`, string(fail.Requested[0].Request.Body), "the body comes back byte for byte")
	assert.Contains(t, kinds(fail.Events), handplay.SeatFolded)
}

func TestFoldAndSettleReturnTheirRequests(t *testing.T) {
	tb, err := handplay.New(&handplay.NewInput{Rules: effects()})
	require.NoError(t, err)
	opened(t, tb, 20, alice, bram, cora)

	f, err := tb.Fold(&handplay.FoldInput{Player: cora})
	require.NoError(t, err)
	assert.Equal(t, []string{"cora:out"}, kindsFor(f.Requested))

	attemptNoAsk := func(p core.EntityID, total int) {
		attempt(t, tb, p, total)
	}
	attemptNoAsk(alice, 12)
	attemptNoAsk(bram, 12)
	attemptNoAsk(alice, 12)
	attemptNoAsk(bram, 1) // alice is the last one in
	require.Equal(t, game.WaitSettle, wait(t, tb).Kind)
	s, err := tb.Settle(&handplay.SettleInput{})
	require.NoError(t, err)
	assert.Equal(t, []string{"alice:winnings", "alice:paid-up"}, kindsFor(s.Requested), "the settle returns what its payment asks, then the settle step ending")
}

func TestARefusedVerbReturnsNoRequestsAndChangesNothing(t *testing.T) {
	tb, err := handplay.New(&handplay.NewInput{Rules: effects()})
	require.NoError(t, err)
	_, err = tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram}})
	require.NoError(t, err)
	before := tb.ToData()

	out, err := tb.Paid(&handplay.PaidInput{Player: "nobody", Amount: 20})
	require.Error(t, err)
	assert.Nil(t, out, "a refused verb hands back no requests")
	assert.Equal(t, before, tb.ToData())

	// the next verb carries only its own requests, none left over from the refusal.
	p, err := tb.Paid(&handplay.PaidInput{Player: alice, Amount: 20})
	require.NoError(t, err)
	assert.Empty(t, p.Requested)
	p, err = tb.Paid(&handplay.PaidInput{Player: bram, Amount: 20})
	require.NoError(t, err)
	assert.Equal(t, []string{"alice:paid-up", "bram:paid-up"}, kindsFor(p.Requested))
}

func TestEndHandAndCallOffReturnTheRequestsOfTheHandEnding(t *testing.T) {
	r := effects()
	r.Play.On = []game.Effect{{Moment: game.StepEnded, To: game.EveryoneIn, Request: game.Request{Kind: "over"}}}
	for name, end := range map[string]func(*handplay.Table) ([]game.Requested, error){
		"EndHand": func(tb *handplay.Table) ([]game.Requested, error) {
			out, err := tb.EndHand(&handplay.EndHandInput{})
			if err != nil {
				return nil, err
			}
			return out.Requested, nil
		},
		"CallOff": func(tb *handplay.Table) ([]game.Requested, error) {
			out, err := tb.CallOff(&handplay.CallOffInput{Stake: 20})
			if err != nil {
				return nil, err
			}
			return out.Requested, nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			tb, err := handplay.New(&handplay.NewInput{Rules: r})
			require.NoError(t, err)
			d, err := tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram}})
			require.NoError(t, err)
			assert.Empty(t, d.Requested, "positive first: dealing ends no step")
			got, err := end(tb)
			require.NoError(t, err)
			assert.Equal(t, []string{"alice:over", "bram:over"}, kindsFor(got), "the step in progress ends with the hand")
		})
	}
}

func TestAGoEndingAfterAnAnswerReturnsItsRequest(t *testing.T) {
	r := noPieces()
	r.Play.On = []game.Effect{{Moment: game.GoEnded, To: game.ThePlayer, Request: game.Request{Kind: "went"}}}
	tb, err := handplay.New(&handplay.NewInput{Rules: r})
	require.NoError(t, err)
	opened(t, tb, 20, alice, bram)
	m, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "try", At: t0})
	require.NoError(t, err)
	assert.Empty(t, m.Requested, "positive first: the move only asks; the go has not ended")
	a, err := tb.Answer(&handplay.AnswerInput{Player: alice, Key: "check", Total: 12})
	require.NoError(t, err)
	assert.Equal(t, []string{"alice:went"}, kindsFor(a.Requested), "the counts the answer hands the game end the go")
}

func TestAnOldFailStatusIsRefusedByName(t *testing.T) {
	good, err := json.Marshal(noPieces())
	require.NoError(t, err)
	var ok handplay.Rules
	require.NoError(t, json.Unmarshal(good, &ok), "positive first: rules as written today load")
	require.NoError(t, ok.Check())

	// the rules a table saved before the game carried effects: a side list of
	// statuses by move. It is refused, not dropped, so a game does not quietly
	// stop giving its status.
	old := strings.Replace(string(good), `{"play":`, `{"fail_status":{"try":"marked"},"play":`, 1)
	require.Contains(t, old, "fail_status", "the probe holds the old key")
	var back handplay.Rules
	err = json.Unmarshal([]byte(old), &back)
	require.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "fail_status", "the message names the old field")
	assert.Contains(t, err.Error(), "on: ask_failed", "and what to write instead")
}

// potRound is a game whose round ends when the pot reaches 100 (placeholder), and
// one effect on the round ending.
func potRound() handplay.Rules {
	r := noPieces()
	r.Play.Steps = []game.Step{
		{Word: game.StepOpen, Cost: "stake", Into: "pot"},
		{Word: game.StepRound, Moves: []string{"try"}, Until: []game.Test{{Kind: game.TestReaches, Count: "pot", N: 100}}},
		{Word: game.StepSettle, From: "pot"},
	}
	r.Play.On = []game.Effect{{Moment: game.StepEnded, To: game.EveryoneIn, Request: game.Request{Kind: "pot-full"}}}
	return r
}

func openedOn(t *testing.T, rules handplay.Rules, players ...core.EntityID) *handplay.Table {
	t.Helper()
	tb, err := handplay.New(&handplay.NewInput{Rules: rules})
	require.NoError(t, err)
	opened(t, tb, 20, players...)
	return tb
}

func TestAddToPotReturnsTheRequestsOfAStepItEnds(t *testing.T) {
	tb := openedOn(t, potRound(), alice, bram) // the pot holds 40
	short, err := tb.AddToPot(&handplay.AddToPotInput{Amount: 30})
	require.NoError(t, err)
	assert.Empty(t, short.Requested, "positive first: a pot still short of 100 ends nothing")
	full, err := tb.AddToPot(&handplay.AddToPotInput{Amount: 30})
	require.NoError(t, err)
	assert.Equal(t, []string{"alice:pot-full", "bram:pot-full"}, kindsFor(full.Requested), "the pot reaching 100 ends the round")
}
