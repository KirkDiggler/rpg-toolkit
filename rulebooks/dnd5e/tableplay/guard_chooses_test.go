// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S27a. A guard's own machine chooses his move in a game with no pieces: his row
// writes `make: { <move>: {} }` and the table makes it through Play's own path.
// Liar's toast (the fixture's two placeholder moves) is the example; every name
// and number is a placeholder of ours.

func moveOf(steps []tableplay.Step, kind tableplay.StepKind, seat string) []string {
	var out []string
	for _, st := range steps {
		if st.Kind == kind && st.Seat == seat {
			out = append(out, st.Move)
		}
	}

	return out
}

func TestARowThatMakesAPlayMoveDecodesAndIsJudgedAgainstTheGame(t *testing.T) {
	canon, err := tableplay.DecodeAnswer([]byte(`{ "make": { "drink": {} } }`))
	require.NoError(t, err)
	assert.Equal(t, `{"make":{"drink":{}}}`, string(canon), "the empty body is the one shape")

	toast := toastGame(t)
	require.NoError(t, tableplay.CheckAnswer(toast, canon), "positive first: a move the game lists, with no body")
	bluff, err := tableplay.DecodeAnswer([]byte(`{"make":{"bluff":{}}}`))
	require.NoError(t, err)
	require.NoError(t, tableplay.CheckAnswer(toast, bluff))

	for name, tc := range map[string]struct{ raw, says string }{
		"a pick on a move that moves no piece": {`{"make":{"drink":{"pick":"highest","to":[6]}}}`, "`make` drink takes no pick and no faces: it moves no piece"},
		"a move the game lacks":                {`{"make":{"sing":{}}}`, `"sing"`},
	} {
		t.Run(name, func(t *testing.T) {
			err := tableplay.CheckAnswer(toast, json.RawMessage(tc.raw))
			require.ErrorIs(t, err, tableplay.ErrBadAnswer)
			assert.ErrorContains(t, err, tc.says)
		})
	}
	err = tableplay.CheckAnswer(toast, json.RawMessage(`{"make":{"sing":{}}}`))
	assert.ErrorContains(t, err, "drink, bluff", "a move the game lacks lists the moves it may name")

	// a game of pieces has no play move to name; a face-turning move needs its pick and faces.
	err = tableplay.CheckAnswer(palmGame(), json.RawMessage(`{"make":{"drink":{}}}`))
	require.ErrorIs(t, err, tableplay.ErrBadAnswer)
	assert.ErrorContains(t, err, `"drink"`)
	err = tableplay.CheckAnswer(palmGame(), json.RawMessage(`{"make":{"Palm":{}}}`))
	require.ErrorIs(t, err, tableplay.ErrBadAnswer)
	assert.ErrorContains(t, err, "needs a pick and the faces")

	full, folded, err := tableplay.AnswerWords(canon)
	require.NoError(t, err)
	assert.Equal(t, "makes drink", full)
	assert.Equal(t, "makes drink", folded)
	assert.True(t, tableplay.AnswerOpen(canon, map[string]int{"pot": 40}), "a move with no uses is not limited")
}

func TestAGuardsRowChoosesHisMoveInAGameWithNoPieces(t *testing.T) {
	d, data := toastDealWith(t, map[string][]int{"alice": {20, 20}, "guard-a": {20, 20}, "guard-b": {20, 20}},
		answering("guard-a", tableplay.MomentTurn, `{"make":{"bluff":{}}}`))
	one, err := playToast(t, d, data, toastDrink)
	require.NoError(t, err)

	assert.Equal(t, []string{toastBluff}, moveOf(one.Steps, tableplay.StepSaved, "guard-a"), "his row chose the bluff")
	assert.Equal(t, []string{toastDrink}, moveOf(one.Steps, tableplay.StepSaved, "guard-b"), "a guard with no row plays the default")
	asks := 0
	for _, a := range d.checker.asks {
		if a.Member == "guard-a" {
			asks++
		}
	}
	assert.Equal(t, 1, asks, "one save for his go")
	turned := d.told.tellingsOf("guard-a", tableplay.MomentTurn)
	require.NotEmpty(t, turned)
	assert.True(t, turned[0].Asks, "the turn asks in a game with no pieces")
	other := d.told.tellingsOf("guard-b", tableplay.MomentTurn)
	require.NotEmpty(t, other)
	assert.True(t, other[0].Asks, "and asks every guard of it")
}

func TestARowNamingAMoveHeCannotMakeNowRecordsTheSkipAndPlaysTheDefault(t *testing.T) {
	d, data := toastDealWith(t, map[string][]int{"alice": {20, 20}, "guard-a": {20, 20}, "guard-b": {20, 20}},
		answering("guard-a", tableplay.MomentTurn, `{"make":{"bluff":{}}}`))
	one, err := playToast(t, d, data, toastDrink)
	require.NoError(t, err)
	require.Equal(t, []string{toastBluff}, moveOf(one.Steps, tableplay.StepSaved, "guard-a"), "positive first: the bluff was made once")

	two, err := playToast(t, d, one.Data, toastDrink)
	require.NoError(t, err)
	assert.Equal(t, []string{toastDrink}, moveOf(two.Steps, tableplay.StepSaved, "guard-a"), "the bluff is once a hand: the default is played")
	assert.Empty(t, stepsOf(two.Steps, tableplay.StepFolded), "he does not fold for it")
	var details [][]string
	for _, st := range stepsOf(two.Steps, tableplay.StepMoved) {
		if st.Seat == "guard-a" {
			details = append(details, st.Detail)
		}
	}
	require.Len(t, details, 1)
	require.Len(t, details[0], 2)
	assert.Contains(t, details[0][0], "skipped bluff: ")
	assert.Equal(t, "played the default: drink", details[0][1])
	asks := 0
	for _, a := range d.checker.asks {
		if a.Member == "guard-a" {
			asks++
		}
	}
	assert.Equal(t, 2, asks, "one save a go: the refused bluff handed him no second roll")
}

func TestAGuardWithNoAnswerPlaysTheDefaultAndTheRecordSaysSo(t *testing.T) {
	// no row answers: the contest's guards with a teller that says nothing.
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {contestBarAt + 2}, "guard-b": {contestBarAt}})
	out, err := d.deal(t)
	require.NoError(t, err)
	require.Equal(t, []string{contestMove}, moveOf(out.Steps, tableplay.StepSaved, "guard-a"), "positive first: he drank")
	var details [][]string
	for _, st := range stepsOf(out.Steps, tableplay.StepMoved) {
		if st.Seat == "guard-a" {
			details = append(details, st.Detail)
		}
	}
	require.Len(t, details, 1)
	assert.Equal(t, []string{"played the default: drink"}, details[0])

	// no teller at all: nobody was asked, so the record says nothing.
	bare := newSaveChecker(t, map[string][]int{"guard-a": {contestBarAt + 2}, "guard-b": {contestBarAt}})
	data := guardTable(t, "guard-a", nil)
	quiet, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(bare, doorFor(data, map[string]int{"alice": 100}), &giveLog{}),
	})
	require.NoError(t, err)
	require.Equal(t, []string{contestMove}, moveOf(quiet.Steps, tableplay.StepSaved, "guard-a"))
	assert.Empty(t, stepsOf(quiet.Steps, tableplay.StepMoved), "no teller: nothing to say")
}

func TestAGameOfPiecesTurnStillDoesNotAsk(t *testing.T) {
	told := &scriptTeller{}
	data := newTable(t, messHall(), "ana")
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(t), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: threes{}, Teller: told,
	})
	require.NoError(t, err)
	turns := told.tellingsOf("guard-a", tableplay.MomentTurn)
	require.NotEmpty(t, turns, "positive first: a guard of pieces is told his turn")
	for _, in := range turns {
		assert.False(t, in.Asks, "a game of pieces asks at rolled and dealt, not at turn")
	}
}

func TestAMomentSaysPerGameWhetherItAsks(t *testing.T) {
	contest, dice := contestSettings().Game, messHall().Game
	assert.True(t, tableplay.MomentTurn.AsksAt(contest), "the turn asks in a game with no pieces")
	assert.False(t, tableplay.MomentTurn.AsksAt(dice), "and not in a game of pieces")
	for _, m := range []tableplay.Moment{tableplay.MomentDealt, tableplay.MomentRolled} {
		assert.True(t, m.AsksAt(dice), "%s asks in a game of pieces", m)
		assert.False(t, m.AsksAt(contest), "%s is never told in a game with no pieces", m)
	}
	for _, m := range []tableplay.Moment{tableplay.MomentDealing, tableplay.MomentCaught, tableplay.MomentSat} {
		assert.False(t, m.AsksAt(contest) || m.AsksAt(dice), m)
	}
}
