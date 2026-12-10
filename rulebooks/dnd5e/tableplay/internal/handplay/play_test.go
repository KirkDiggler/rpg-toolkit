// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func TestAMoveTheStepDoesNotOfferIsRefused(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)

	// positive first: roll is offered to the seat whose go it is.
	offered, err := tb.Offered(&handplay.OfferedInput{Player: alice})
	require.NoError(t, err)
	assert.Contains(t, offered, "roll")
	assert.NotContains(t, offered, "keep", "nothing is showing yet")
	assert.NotContains(t, offered, "show", "nothing is in the cup yet")

	// the same table, a seat whose go it is not, is offered watch but not roll.
	other, err := tb.Offered(&handplay.OfferedInput{Player: bram})
	require.NoError(t, err)
	assert.Contains(t, other, "watch")
	assert.NotContains(t, other, "roll")

	// and the refusal, on a fresh table, leaves it exactly as it was.
	fresh := newTable(t)
	opened(t, fresh, 5, alice, bram, cora)
	before := fresh.ToData()
	_, err = fresh.Move(&handplay.MoveInput{Player: alice, Move: "keep", Picks: []int{0}, At: t0})
	require.Error(t, err)
	assert.ErrorIs(t, err, game.ErrNotOffered)
	assert.Equal(t, before, fresh.ToData())
}

func TestTheTableDrivesTheGamesSteps(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram, cora}})
	require.NoError(t, err)

	// nobody has paid: the game waits on payments and no move is made.
	require.Equal(t, game.WaitPay, wait(t, tb).Kind)
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 1, 1, 1, 1}, At: t0})
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrNotNow)
	assert.ErrorIs(t, err, game.ErrNotNow)

	for _, p := range []core.EntityID{alice, bram} {
		out, err := tb.Paid(&handplay.PaidInput{Player: p, Amount: 5})
		require.NoError(t, err)
		assert.Empty(t, out.Events, "the hand opens when the last stake lands")
	}
	_, err = tb.Paid(&handplay.PaidInput{Player: alice, Amount: 5})
	assert.ErrorIs(t, err, game.ErrNotNow, "a stake is paid once")

	out, err := tb.Paid(&handplay.PaidInput{Player: cora, Amount: 5})
	require.NoError(t, err)
	require.Len(t, out.Events, 2)
	assert.Equal(t, handplay.Event{Kind: handplay.HandOpened, Amount: 15}, out.Events[0])
	assert.Equal(t, handplay.Event{Kind: handplay.TurnStarted, Seat: alice}, out.Events[1])
	assert.Equal(t, game.WaitMoves, out.Next.Kind)

	// a second deal while the hand is open is refused.
	_, err = tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram}})
	assert.ErrorIs(t, err, handplay.ErrNotNow)
}

func TestTheTurnPassesByTheClock(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)

	active := func() core.EntityID {
		d := tb.ToData()
		require.NotNil(t, d.Clock)
		return d.Clock.Order[d.Clock.ActiveIdx]
	}
	require.Equal(t, alice, active())

	// four dice kept over two rolls: the go is still alice's.
	s.roll(alice, 1, 2, 3, 4, 5)
	s.keep(alice, 0, 1)
	s.roll(alice, 6, 6, 6)
	events := s.keep(alice, 0, 1)
	assert.Equal(t, []handplay.EventKind{handplay.Kept}, kinds(events))
	assert.Equal(t, alice, active(), "four of five dice kept")
	s.roll(alice, 3)

	// the fifth die kept: the go ends and the clock moves to the next seat.
	events = s.keep(alice, 0)
	assert.Equal(t, []handplay.EventKind{handplay.Kept, handplay.SeatDone, handplay.TurnStarted}, kinds(events))
	assert.Equal(t, bram, events[2].Seat)
	assert.Equal(t, bram, active())

	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, bram, hand.Active)
	assert.True(t, hand.Seats[0].Done)
	assert.False(t, hand.Seats[1].Done)

	// the seat whose go it is not cannot roll: the clock says whose go it is.
	_, err = tb.Move(&handplay.MoveInput{Player: cora, Move: "roll", Faces: []int{1, 1, 1, 1, 1}, At: s.now})
	assert.ErrorIs(t, err, game.ErrNotOffered)
}

func TestPalmTurnsAPieceInTheCupAndWaitsOnItsAsk(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.now = t0
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{5, 1, 1, 1, 1}, At: t0})
	require.NoError(t, err)

	uses, err := tb.Score("palm-uses", alice)
	require.NoError(t, err)
	require.Equal(t, 3, uses)

	out, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "palm", Index: 0, Face: 3, At: t0})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Event{{Kind: handplay.FaceSet, Seat: alice, Zone: "cup", Index: 0, From: 5, To: 3}}, out.Events)
	require.Equal(t, game.WaitAsk, out.Next.Kind)
	require.NotNil(t, out.Next.Ask)
	assert.Equal(t, "sleight-of-hand", out.Next.Ask.Key)

	uses, err = tb.Score("palm-uses", alice)
	require.NoError(t, err)
	assert.Equal(t, 2, uses, "the move is paid for when it is made")

	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, []int{3, 1, 1, 1, 1}, hand.Seats[0].Rolled, "the cup piece changed")

	// while the ask is open nothing else is made, and nothing is offered.
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "show", At: t0.Add(3 * time.Second)})
	assert.ErrorIs(t, err, game.ErrWaiting)
	offered, err := tb.Offered(&handplay.OfferedInput{Player: alice})
	require.NoError(t, err)
	assert.Empty(t, offered)

	// a wrong key is not an answer; the right one returns the game to moves.
	_, err = tb.Answer(&handplay.AnswerInput{Player: alice, Key: "perception", Total: 9})
	assert.ErrorIs(t, err, game.ErrNoAsk)
	ans, err := tb.Answer(&handplay.AnswerInput{Player: alice, Key: "sleight-of-hand", Total: 17})
	require.NoError(t, err)
	assert.Equal(t, game.WaitMoves, ans.Next.Kind)
	assert.Empty(t, ans.Events, "an answer is not a move at the table")
	offered, err = tb.Offered(&handplay.OfferedInput{Player: alice})
	require.NoError(t, err)
	assert.Contains(t, offered, "show")

	// palm out of the cup is refused when the cup is empty (positive above).
	fresh := newTable(t)
	opened(t, fresh, 5, alice, bram, cora)
	_, err = fresh.Move(&handplay.MoveInput{Player: alice, Move: "palm", Index: 0, Face: 3, At: t0})
	assert.ErrorIs(t, err, game.ErrNotOffered)

	// a piece that is not there is refused by the pieces and the game is not changed.
	bad := newTable(t)
	opened(t, bad, 5, alice, bram, cora)
	_, err = bad.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 1, 1, 1, 1}, At: t0})
	require.NoError(t, err)
	before := bad.ToData()
	_, err = bad.Move(&handplay.MoveInput{Player: alice, Move: "palm", Index: 9, Face: 3, At: t0})
	assert.ErrorIs(t, err, pieces.ErrBadPick)
	assert.Equal(t, before, bad.ToData(), "the palm use was not spent")
}

func TestWatchWaitsOnPerception(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)

	// positive first: watch is offered to a seat whose go it is not.
	offered, err := tb.Offered(&handplay.OfferedInput{Player: cora})
	require.NoError(t, err)
	require.Contains(t, offered, "watch")

	out, err := tb.Move(&handplay.MoveInput{Player: cora, Move: "watch", At: t0})
	require.NoError(t, err)
	require.Equal(t, game.WaitAsk, out.Next.Kind)
	require.NotNil(t, out.Next.Ask)
	assert.Equal(t, "perception", out.Next.Ask.Key)
	assert.Equal(t, cora, out.Next.Ask.Player)
	assert.Empty(t, out.Events)

	ans, err := tb.Answer(&handplay.AnswerInput{Player: cora, Key: "perception", Total: 14})
	require.NoError(t, err)
	assert.Equal(t, game.WaitMoves, ans.Next.Kind)
	score, err := tb.Score("watch", cora)
	require.NoError(t, err)
	assert.Equal(t, 14, score)

	// the go is still alice's: a watch from the table does not pass the turn.
	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, alice, hand.Active)

	// once a hand: a second watch is not offered.
	_, err = tb.Move(&handplay.MoveInput{Player: cora, Move: "watch", At: t0})
	assert.ErrorIs(t, err, game.ErrNotOffered)
}

func TestAShowInsideTheBeatIsTooSoon(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 2, 3, 4, 5}, At: t0})
	require.NoError(t, err)

	before := tb.ToData()
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "show", At: t0.Add(2 * time.Second)})
	require.Error(t, err)
	assert.ErrorIs(t, err, pieces.ErrTooSoon)
	assert.Equal(t, before, tb.ToData(), "a refused show changes nothing")

	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "show", At: t0.Add(3 * time.Second)})
	require.NoError(t, err)

	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3, 4, 5}, hand.Seats[0].Rolled)

	// a zero time is the caller's mistake, not a free pass.
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "keep", Picks: []int{0}})
	assert.ErrorIs(t, err, pieces.ErrBadTime)
}

func TestKeepingTooFewIsRefusedAndKeepingEnoughIsNot(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.roll(alice, 1, 2, 3, 4, 5)

	before := tb.ToData()
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "keep", At: s.now})
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrKeepTooFew)
	assert.Equal(t, before, tb.ToData())

	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "keep", Picks: []int{1, 1}, At: s.now})
	assert.ErrorIs(t, err, pieces.ErrBadPick)

	events := s.keep(alice, 4)
	assert.Equal(t, []handplay.Event{{Kind: handplay.Kept, Seat: alice, Faces: []int{5}}}, events)

	// the dice not kept went back to be rolled again: four faces, not five.
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 1, 1, 1, 1}, At: s.now})
	assert.ErrorIs(t, err, pieces.ErrBadFaces)
	_, err = tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 1, 1, 7}, At: s.now})
	assert.ErrorIs(t, err, pieces.ErrBadFace)
	s.roll(alice, 1, 1, 1, 1)
}

func TestTheCarryIsThePotsRemainderAndJoinsTheNextHand(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.all(alice, 3, 3, 3, 3, 3)
	s.all(bram, 3, 3, 3, 3, 3)
	s.all(cora, 6, 6, 6, 6, 6)

	out := s.settle()
	assert.Equal(t, []core.EntityID{alice, bram}, out.Winners)
	assert.Equal(t, []game.Share{{Player: alice, Amount: 7}, {Player: bram, Amount: 7}}, out.Shares)
	assert.Equal(t, 1, out.Carry, "a tie on an odd pot leaves the remainder")
	assert.Equal(t, game.WaitHand, out.Next.Kind)

	// between hands there is no hand to look at, and nothing to move.
	_, err := tb.Hand()
	assert.ErrorIs(t, err, handplay.ErrNotNow)
	_, err = tb.Fold(&handplay.FoldInput{Player: alice})
	assert.ErrorIs(t, err, handplay.ErrNotNow)

	events := opened(t, tb, 5, bram, cora, alice)
	require.NotEmpty(t, events)
	assert.Equal(t, handplay.Event{Kind: handplay.HandOpened, Amount: 16}, events[0], "the stakes plus the carry")
	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.Equal(t, 16, hand.Pot)
	assert.Equal(t, bram, hand.Active)
	assert.Equal(t, []core.EntityID{bram, cora, alice}, []core.EntityID{hand.Seats[0].Seat, hand.Seats[1].Seat, hand.Seats[2].Seat})
}

func TestAFoldTakesTheSeatOffTheClock(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)

	// a seat that is not the one to act folds: nothing starts, nothing is ready.
	events := s.fold(cora)
	assert.Equal(t, []handplay.Event{{Kind: handplay.SeatFolded, Seat: cora}}, events)
	assert.Equal(t, []core.EntityID{alice, bram}, tb.ToData().Clock.Order)

	// the one to act folds: one seat is left, so the hand is ready.
	events = s.fold(alice)
	assert.Equal(t, []handplay.Event{{Kind: handplay.SeatFolded, Seat: alice}, {Kind: handplay.HandReady}}, events,
		"one seat is left, so the hand is ready at once")
	assert.Equal(t, game.WaitSettle, wait(t, tb).Kind)

	// a folded seat cannot act again.
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{1, 1, 1, 1, 1}, At: t0})
	assert.Error(t, err)
	_, err = tb.Fold(&handplay.FoldInput{Player: alice})
	assert.ErrorIs(t, err, game.ErrNotInGame)
}

func TestTheTableRoundTrips(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	// alice's cup is down, and bram's watch is an open ask.
	_, err := tb.Move(&handplay.MoveInput{Player: alice, Move: "roll", Faces: []int{4, 4, 2, 6, 1}, At: s.now})
	require.NoError(t, err)
	_, err = tb.Move(&handplay.MoveInput{Player: bram, Move: "watch", At: s.now})
	require.NoError(t, err)
	require.Equal(t, game.WaitAsk, wait(t, tb).Kind)

	saved := tb.ToData()
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	var back handplay.Data
	require.NoError(t, json.Unmarshal(raw, &back))

	loaded, err := handplay.Load(back, ladysFavor())
	require.NoError(t, err)

	wantHand, err := tb.Hand()
	require.NoError(t, err)
	gotHand, err := loaded.Hand()
	require.NoError(t, err)
	assert.Equal(t, wantHand, gotHand)
	assert.Equal(t, wait(t, tb), wait(t, loaded))
	assert.Equal(t, saved, loaded.ToData())
	assert.Equal(t, []int{4, 4, 2, 6, 1}, gotHand.Seats[0].Rolled, "the cup came back")

	// and the loaded table plays on: the ask is answered, the cup is shown.
	_, err = loaded.Answer(&handplay.AnswerInput{Player: bram, Key: "perception", Total: 11})
	require.NoError(t, err)
	_, err = loaded.Move(&handplay.MoveInput{Player: alice, Move: "show", At: s.now.Add(3 * time.Second)})
	require.NoError(t, err)
}

func TestAnIdleTableSavesNothingAndAHandBetweenHandsSavesNoBoard(t *testing.T) {
	tb := newTable(t)
	raw, err := json.Marshal(tb.ToData())
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(raw), "a table nobody dealt saves no game, board or clock")

	loaded, err := handplay.Load(handplay.Data{}, ladysFavor())
	require.NoError(t, err)
	_, err = loaded.Next()
	assert.ErrorIs(t, err, handplay.ErrNotNow, "nothing is dealt")

	// after a settle the hand is over: the game is saved, the board and clock are not.
	opened(t, tb, 5, alice, bram)
	s := sit(t, tb)
	s.all(alice, 3, 3, 3, 3, 3)
	s.all(bram, 6, 6, 6, 6, 6)
	s.settle()
	d := tb.ToData()
	assert.NotNil(t, d.Game)
	assert.Nil(t, d.Board)
	assert.Nil(t, d.Clock)
	raw, err = json.Marshal(d)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), `"board"`)
	assert.NotContains(t, string(raw), `"clock"`)
	again, err := handplay.Load(d, ladysFavor())
	require.NoError(t, err)
	assert.Equal(t, d, again.ToData())
}

func TestLoadRefusesWhatNoVerbCouldMake(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	good := tb.ToData()
	_, err := handplay.Load(good, ladysFavor())
	require.NoError(t, err, "positive first: the saved hand loads")

	noClock := good
	noClock.Clock = nil
	_, err = handplay.Load(noClock, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData, "a board without a clock")

	noBoard := good
	noBoard.Board = nil
	_, err = handplay.Load(noBoard, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData, "a clock without a board, in a hand")

	noGame := good
	noGame.Game = nil
	_, err = handplay.Load(noGame, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData, "a board with no game")

	wrongOrder := tb.ToData()
	wrongOrder.Clock.Order = []core.EntityID{alice, bram}
	_, err = handplay.Load(wrongOrder, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData, "a clock that lacks a seat still in")

	// a game between hands with a board left over.
	s := sit(t, newTable(t))
	opened(t, s.tb, 5, alice, bram)
	s.all(alice, 3, 3, 3, 3, 3)
	s.all(bram, 6, 6, 6, 6, 6)
	ready := s.tb.ToData()
	s.settle()
	over := s.tb.ToData()
	over.Board, over.Clock = ready.Board, ready.Clock
	_, err = handplay.Load(over, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData, "a board in a game with no hand open")

	// and the game's own refusal is wrapped and stays reachable.
	broken := tb.ToData()
	broken.Game.Hand = 0
	_, err = handplay.Load(broken, ladysFavor())
	assert.ErrorIs(t, err, handplay.ErrInvalidData)
	assert.ErrorIs(t, err, game.ErrInvalidData)
}

func TestEveryVerbRefusesANilInput(t *testing.T) {
	tb := newTable(t)
	_, err := handplay.New(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Deal(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Paid(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Offered(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Move(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Answer(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Fold(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Settle(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.EndHand(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.Score("pot", "")
	assert.Error(t, err, "no hand dealt")
}

func TestSettleIsOnlyAtTheSettle(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Settle(&handplay.SettleInput{})
	assert.ErrorIs(t, err, handplay.ErrNotNow, "nothing dealt")

	opened(t, tb, 5, alice, bram, cora)
	_, err = tb.Settle(&handplay.SettleInput{})
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrNotNow)
	assert.ErrorIs(t, err, game.ErrNotNow)
}

func TestEndHandDropsTheBoardAndTheClockAndKeepsThePot(t *testing.T) {
	tb := newTable(t)
	_, err := tb.EndHand(&handplay.EndHandInput{})
	assert.ErrorIs(t, err, handplay.ErrNotNow, "no hand to end")

	opened(t, tb, 5, alice, bram, cora)
	out, err := tb.EndHand(&handplay.EndHandInput{})
	require.NoError(t, err)
	assert.Equal(t, game.WaitHand, out.Next.Kind)
	d := tb.ToData()
	assert.Nil(t, d.Board)
	assert.Nil(t, d.Clock)
	pot, err := tb.Score("pot", "")
	require.NoError(t, err)
	assert.Equal(t, 15, pot)

	events := opened(t, tb, 5, alice, bram, cora)
	assert.Equal(t, handplay.Event{Kind: handplay.HandOpened, Amount: 30}, events[0])
}

func TestAFoldWhileStakesAreDueCanOpenTheHand(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram, cora}})
	require.NoError(t, err)
	for _, p := range []core.EntityID{alice, bram} {
		_, err := tb.Paid(&handplay.PaidInput{Player: p, Amount: 5})
		require.NoError(t, err)
	}
	// cora cannot pay and folds: the rest have paid, so the hand opens on 10.
	out, err := tb.Fold(&handplay.FoldInput{Player: cora})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Event{
		{Kind: handplay.SeatFolded, Seat: cora},
		{Kind: handplay.HandOpened, Amount: 10},
		{Kind: handplay.TurnStarted, Seat: alice},
	}, out.Events)
	assert.Equal(t, []core.EntityID{alice, bram}, tb.ToData().Clock.Order)
}

func TestASeatThatHasPaidIsNotDone(t *testing.T) {
	tb := newTable(t)
	_, err := tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram, cora}})
	require.NoError(t, err)
	_, err = tb.Paid(&handplay.PaidInput{Player: alice, Amount: 5})
	require.NoError(t, err)
	hand, err := tb.Hand()
	require.NoError(t, err)
	assert.False(t, hand.Seats[0].Done, "a stake paid is not a go over")

	// positive first, on the same table once the hand is on: a seat whose kept
	// holds all five is done, and a seat that has paid and not played is not.
	for _, p := range []core.EntityID{bram, cora} {
		_, err = tb.Paid(&handplay.PaidInput{Player: p, Amount: 5})
		require.NoError(t, err)
	}
	s := sit(t, tb)
	s.all(alice, 1, 1, 1, 1, 1)
	hand, err = tb.Hand()
	require.NoError(t, err)
	assert.True(t, hand.Seats[0].Done)
	assert.False(t, hand.Seats[1].Done)
	assert.False(t, hand.Seats[2].Done)
}

func TestARulesWithASetupStepIsRefusedByName(t *testing.T) {
	r := ladysFavor()
	require.NoError(t, r.Check(), "positive first")

	r.Play.Steps = append([]game.Step{{Word: game.StepSetup, Do: []string{"shuffle"}}}, r.Play.Steps...)
	err := r.Check()
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "setup")
	assert.Contains(t, err.Error(), "no verb", "it says why")

	// and inside a repeat, at any depth.
	n := ladysFavor()
	n.Play.Steps = []game.Step{{Word: game.StepRepeat, Steps: []game.Step{
		{Word: game.StepSetup, Do: []string{"shuffle"}},
		n.Play.Steps[0], n.Play.Steps[1], n.Play.Steps[2],
	}, Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}}}}
	err = n.Check()
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrBadRules)
	assert.Contains(t, err.Error(), "setup")
}

func TestAReadyHandShowsNothingRolled(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.roll(alice, 1, 4, 4, 5, 1)
	hand, err := tb.Hand()
	require.NoError(t, err)
	require.Equal(t, []int{1, 4, 4, 5, 1}, hand.Seats[0].Rolled, "positive first: the cup shows before the hand is ready")

	s.fold(bram)
	s.fold(cora)
	hand, err = tb.Hand()
	require.NoError(t, err)
	require.True(t, hand.Ready)
	assert.Empty(t, hand.Seats[0].Rolled, "a ready hand shows no faces, as the dice game's did")
}
