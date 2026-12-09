// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// noPieces is a game that keeps nothing on a board: pay a stake, then rounds of
// one move that asks, the shared score "bar" rising each round after the first,
// an answer below it putting its player out, the last one in taking the pot.
// Every number and name is a placeholder of ours.
func noPieces() handplay.Rules {
	return handplay.Rules{
		Play: game.Definition{
			ID:   "no-pieces",
			Name: "A game with no pieces (placeholder)",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: "pot"},
				{
					Word:  game.StepRepeat,
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
					Raise: []game.Raise{{Score: "bar", Amount: 1}},
					Steps: []game.Step{{Word: game.StepRound, Moves: []string{"try"}}},
				},
				{Word: game.StepSettle, From: "pot"},
			},
			Moves: []game.Move{
				{Name: "try", OnTurn: true, Ask: &game.Request{Kind: "check"}, Sets: "last", OutBelow: "bar"},
			},
			Scores: []game.Score{
				{Name: "pot"},
				{Name: "bar", PerHand: true, Start: 10}, // (placeholder)
				{Name: "last", PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
		},
	}
}

func TestAGameWithNoPiecesChecks(t *testing.T) {
	require.NoError(t, noPieces().Check())
	// the same rules build a table: nothing to deal onto, nothing to refuse.
	_, err := handplay.New(&handplay.NewInput{Rules: noPieces()})
	require.NoError(t, err)
}

func TestKeptWithoutPiecesIsRefused(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the rules without a Kept pass")

	r := noPieces()
	r.Kept = "kept"
	err := r.Check()
	require.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "Kept", "the message names the field")
	assert.Contains(t, err.Error(), "no pieces", "and why: the pieces have no place for it")
}

func TestAMoveWithVerbsButNoPiecesIsRefused(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the rules without verbs pass")

	r := noPieces()
	r.Verbs = []handplay.MoveVerbs{{Move: "try", Verb: handplay.VerbReveal, From: []string{"cup"}, To: "showing"}}
	err := r.Check()
	require.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "Verbs", "the message names the field")
	assert.Contains(t, err.Error(), "no pieces", "and why: there is nothing for a verb to act on")
}

// attempt has the seat try, then answers the ask with the number.
func attempt(t *testing.T, tb *handplay.Table, p core.EntityID, total int) []handplay.Event {
	t.Helper()
	out, err := tb.Move(&handplay.MoveInput{Player: p, Move: "try", At: t0})
	require.NoError(t, err)
	require.Equal(t, game.WaitAsk, out.Next.Kind, "the move asks")
	ans, err := tb.Answer(&handplay.AnswerInput{Player: p, Key: "check", Total: total})
	require.NoError(t, err)
	return append(out.Events, ans.Events...)
}

func noPiecesTable(t *testing.T) *handplay.Table {
	t.Helper()
	tb, err := handplay.New(&handplay.NewInput{Rules: noPieces()})
	require.NoError(t, err)
	return tb
}

func TestTheDrinkingContestPlaysThroughHandplay(t *testing.T) {
	tb := noPiecesTable(t)
	opening := opened(t, tb, 20, alice, bram, cora)
	assert.Equal(t, []handplay.EventKind{handplay.HandOpened, handplay.TurnStarted}, kinds(opening[len(opening)-2:]))
	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, 60, hand.Pot)
	assert.Equal(t, alice, hand.Active, "the first seat is to act")

	// round one, the bar at 10: bram answers below it and is out.
	off, err := tb.Offered(&handplay.OfferedInput{Player: alice})
	require.NoError(t, err)
	assert.Equal(t, []string{"try"}, off)
	assert.Equal(t, []handplay.EventKind{handplay.SeatDone, handplay.TurnStarted}, kinds(attempt(t, tb, alice, 12)))
	out := attempt(t, tb, bram, 9)
	assert.Contains(t, kinds(out), handplay.SeatFolded, "an answer below the bar puts the seat out")
	assert.NotContains(t, kinds(out), handplay.SeatDone, "a seat that is out has no go to end")
	attempt(t, tb, cora, 15)

	// round two, the bar raised to 11: only alice and cora are still in.
	bar, err := tb.Score("bar", "")
	require.NoError(t, err)
	assert.Equal(t, 11, bar, "the bar rose for the second round")
	hand, err = tb.Hand()
	require.NoError(t, err)
	require.Len(t, hand.Seats, 2)
	assert.Equal(t, alice, hand.Active)
	assert.Contains(t, kinds(attempt(t, tb, alice, 10)), handplay.SeatFolded)
	assert.Equal(t, game.WaitMoves, wait(t, tb).Kind, "cora has still to take her go")
	events := attempt(t, tb, cora, 11)
	assert.Equal(t, game.WaitSettle, wait(t, tb).Kind, "the last one in is left")
	assert.Contains(t, kinds(events), handplay.HandReady)
	hand, err = tb.Hand()
	require.NoError(t, err)
	assert.True(t, hand.Ready)
	assert.Equal(t, []handplay.SeatView{{Seat: cora, Done: false}}, hand.Seats, "no pieces: a seat shows no faces and no total")

	res, err := tb.Settle(&handplay.SettleInput{})
	require.NoError(t, err)
	assert.Equal(t, []core.EntityID{cora}, res.Winners)
	assert.Equal(t, []game.Share{{Player: cora, Amount: 60}}, res.Shares, "the last one in takes the pot")
	_, err = tb.Hand()
	require.ErrorIs(t, err, handplay.ErrNotNow, "the hand is over")
}

func TestEveryoneOutAtOnceVoidsAHandWithNoPieces(t *testing.T) {
	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	// positive first: with one passing, the hand goes on to a second round.
	attempt(t, tb, alice, 12)
	attempt(t, tb, bram, 12)
	events := attempt(t, tb, cora, 1)
	hand, err := tb.Hand()
	require.NoError(t, err, "alice and bram are still in, so the hand is open")
	require.Len(t, hand.Seats, 2)
	assert.NotContains(t, kinds(events), handplay.HandVoided)

	tb = noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	attempt(t, tb, alice, 1)
	attempt(t, tb, bram, 1)
	events = attempt(t, tb, cora, 1)
	assert.Contains(t, kinds(events), handplay.HandVoided, "nobody is left")
	_, err = tb.Hand()
	require.ErrorIs(t, err, handplay.ErrNotNow)
	assert.Equal(t, 60, scoreOf(t, tb, "pot"), "the pot stays for the next hand")
}

func TestNoBoardIsSavedForAGameWithNoPieces(t *testing.T) {
	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	attempt(t, tb, alice, 12)

	data := tb.ToData()
	require.NotNil(t, data.Game)
	require.NotNil(t, data.Clock, "positive first: a hand is open, so its clock is saved")
	assert.Nil(t, data.Board, "there is no board to save")
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), `"board"`)
	assert.Contains(t, string(raw), `"clock"`)

	var back handplay.Data
	require.NoError(t, json.Unmarshal(raw, &back))
	loaded, err := handplay.Load(back, noPieces())
	require.NoError(t, err)
	assert.Equal(t, data, loaded.ToData())
	hand, err := loaded.Hand()
	require.NoError(t, err, "the loaded table has its hand open")
	assert.Equal(t, bram, hand.Active)
	attempt(t, loaded, bram, 15)
	attempt(t, loaded, cora, 15)
	assert.Equal(t, 11, scoreOf(t, loaded, "bar"), "the raised bar is held across the save")

}

func scoreOf(t *testing.T, tb *handplay.Table, name string) int {
	t.Helper()
	n, err := tb.Score(name, "")
	require.NoError(t, err)
	return n
}

func TestASavedBoardIsRefusedForAGameWithNoPieces(t *testing.T) {
	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	data := tb.ToData()
	_, err := handplay.Load(data, noPieces())
	require.NoError(t, err, "positive first: the save as written loads")

	data.Board = &pieces.BoardData{}
	_, err = handplay.Load(data, noPieces())
	require.ErrorIs(t, err, handplay.ErrInvalidData)
	assert.Contains(t, err.Error(), "no pieces", "the reason: a game with no pieces has no board to hold")

	// the dice table still wants its board with its clock.
	dice := newTable(t)
	opened(t, dice, 5, alice, bram)
	saved := dice.ToData()
	saved.Board = nil
	_, err = handplay.Load(saved, ladysFavor())
	require.ErrorIs(t, err, handplay.ErrInvalidData)
	assert.Contains(t, err.Error(), "clock without a board")
}

func TestAViewOfAGameWithNoPiecesShowsScoresNotPlaces(t *testing.T) {
	tb := noPiecesTable(t)
	opened(t, tb, 20, alice, bram, cora)
	attempt(t, tb, alice, 12)

	host, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, 60, host.Pot, "positive first: the pot is shown")
	assert.Equal(t, bram, host.Active, "and whose go it is")
	assert.Equal(t, []handplay.SeatView{
		{Seat: alice, Done: true}, {Seat: bram}, {Seat: cora},
	}, host.Seats, "the seats, and whose go is over, and no place of any")
	assert.Equal(t, 12, scoreOf2(t, tb, "last", alice), "the score the answer set is read from the table")
	assert.Equal(t, 10, scoreOf(t, tb, "bar"))

	want := []handplay.SeatSight{{Seat: alice, Done: true}, {Seat: bram}, {Seat: cora}}
	for _, viewer := range []core.EntityID{alice, bram, cora, spectator} {
		v := viewFor(t, tb, viewer)
		assert.Equal(t, 60, v.Pot, "viewer %s", viewer)
		assert.Equal(t, bram, v.Active, "viewer %s", viewer)
		assert.False(t, v.Ready)
		// the widening loop: no viewer is shown a face, a hidden count or a total
		// of a place the game does not have, so every viewer's seats are exactly these.
		assert.Equal(t, want, v.Seats, "viewer %s", viewer)
	}

	_, err = tb.ViewFor(&handplay.ViewForInput{})
	require.ErrorIs(t, err, pieces.ErrBadPlayer, "a zero viewer is refused, as it is with pieces")
	_, err = noPiecesTable(t).ViewFor(&handplay.ViewForInput{Viewer: alice})
	require.ErrorIs(t, err, handplay.ErrNotNow, "no hand open, no view")
}

func scoreOf2(t *testing.T, tb *handplay.Table, name string, p core.EntityID) int {
	t.Helper()
	n, err := tb.Score(name, p)
	require.NoError(t, err)
	return n
}

func TestAGameWithNoPiecesRefusesATestThatReadsACount(t *testing.T) {
	require.NoError(t, noPieces().Check(), "positive first: the game as it stands passes")
	// a test of players-left or of a score reads no count, so it is fine.
	ok := noPieces()
	ok.Play.Moves[0].When = []game.Test{{Kind: game.TestPlayersLeft, N: 1}, {Kind: game.TestReaches, Count: "bar", N: 1}}
	require.NoError(t, ok.Check())

	cases := []struct {
		name   string
		break_ func(r *handplay.Rules)
		field  string
	}{
		{"a move's When", func(r *handplay.Rules) {
			r.Play.Moves[0].When = []game.Test{{Kind: game.TestEmpty, Count: "cup"}}
		}, "Moves[0].When[0]"},
		{"a turns step's Done", func(r *handplay.Rules) {
			r.Play.Steps[1].Steps[0] = game.Step{Word: game.StepTurns, Moves: []string{"try"},
				Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 5}}}
		}, "Steps[1].Steps[0].Done[0]"},
		{"a step's Until", func(r *handplay.Rules) {
			r.Play.Steps[1].Steps[0].Until = []game.Test{{Kind: game.TestNotEmpty, Count: "cup"}}
		}, "Steps[1].Steps[0].Until[0]"},
		{"a repeat's Until", func(r *handplay.Rules) {
			r.Play.Steps[1].Until = append(r.Play.Steps[1].Until, game.Test{Kind: game.TestEmpty, Count: "cup"})
		}, ""}, // play/game refuses a count test there itself: no field of ours
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := noPieces()
			c.break_(&r)
			err := r.Check()
			require.ErrorIs(t, err, handplay.ErrBadRules)
			if c.field == "" {
				assert.Contains(t, err.Error(), "needs a count", "the game's own reason")
			} else {
				assert.Contains(t, err.Error(), c.field, "the message names the field")
				assert.Contains(t, err.Error(), "no pieces", "and why")
			}
			_, err = handplay.New(&handplay.NewInput{Rules: r})
			require.ErrorIs(t, err, handplay.ErrBadRules, "no table is built that takes stakes and offers nothing")
		})
	}
}
