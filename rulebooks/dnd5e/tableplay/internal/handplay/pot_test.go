// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func pot(t *testing.T, tb *handplay.Table) int {
	t.Helper()
	h, err := tb.Hand()
	require.NoError(t, err)
	return h.Pot
}

func TestAFineGoesIntoThePotAndAnAwardComesOut(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)

	out, err := tb.AddToPot(&handplay.AddToPotInput{Amount: 4})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Event{{Kind: handplay.PotAdded, Amount: 4}}, out.Events)
	assert.Equal(t, 19, pot(t, tb))

	out, err = tb.TakeFromPot(&handplay.TakeFromPotInput{Amount: 19})
	require.NoError(t, err, "the pot may be emptied")
	assert.Equal(t, []handplay.Event{{Kind: handplay.PotTaken, Amount: 19}}, out.Events)
	assert.Equal(t, 0, pot(t, tb))
	assert.Equal(t, game.WaitMoves, out.Next.Kind)
}

func TestAPotVerbRefusesWhatItCannotCoverAndChangesNothing(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	// positive first: taking exactly what the pot holds works on a copy of this table.
	again := newTable(t)
	opened(t, again, 5, alice, bram, cora)
	_, err := again.TakeFromPot(&handplay.TakeFromPotInput{Amount: 15})
	require.NoError(t, err)

	before := tb.ToData()
	_, err = tb.TakeFromPot(&handplay.TakeFromPotInput{Amount: 16})
	require.Error(t, err)
	assert.ErrorIs(t, err, handplay.ErrBadAmount)
	assert.Contains(t, err.Error(), "16 from a pot of 15", "the reason is the numbers")
	_, err = tb.TakeFromPot(&handplay.TakeFromPotInput{Amount: 0})
	assert.ErrorIs(t, err, handplay.ErrBadAmount)
	_, err = tb.AddToPot(&handplay.AddToPotInput{Amount: 0})
	assert.ErrorIs(t, err, handplay.ErrBadAmount)
	_, err = tb.AddToPot(&handplay.AddToPotInput{Amount: -3})
	assert.ErrorIs(t, err, handplay.ErrBadAmount)
	assert.Equal(t, before, tb.ToData())

	// between hands there is no pot to change.
	idle := newTable(t)
	_, err = idle.AddToPot(&handplay.AddToPotInput{Amount: 1})
	assert.ErrorIs(t, err, handplay.ErrNotNow)
	_, err = idle.TakeFromPot(&handplay.TakeFromPotInput{Amount: 1})
	assert.ErrorIs(t, err, handplay.ErrNotNow)
	_, err = idle.CallOff(&handplay.CallOffInput{Stake: 5})
	assert.ErrorIs(t, err, handplay.ErrNotNow)

	_, err = tb.AddToPot(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.TakeFromPot(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
	_, err = tb.CallOff(nil)
	assert.ErrorIs(t, err, handplay.ErrNilInput)
}

func TestACalledOffHandReturnsTheStakesAndCarriesTheRest(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	s := sit(t, tb)
	s.roll(alice, 1, 2, 3, 4, 5)
	s.fold(cora) // a folded seat is returned its stake too
	_, err := tb.AddToPot(&handplay.AddToPotInput{Amount: 4})
	require.NoError(t, err)

	out, err := tb.CallOff(&handplay.CallOffInput{Stake: 5})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Event{{Kind: handplay.HandCalledOff, Amount: 15}}, out.Events)
	assert.Equal(t, []handplay.Payout{{Seat: alice, Amount: 5}, {Seat: bram, Amount: 5}, {Seat: cora, Amount: 5}}, out.Returns)
	assert.Equal(t, 4, out.Carry, "the coins added stay as the carry")
	assert.Equal(t, game.WaitHand, out.Next.Kind)
	d := tb.ToData()
	assert.Nil(t, d.Board)
	assert.Nil(t, d.Clock, "a cup standing goes with the hand")

	events := opened(t, tb, 5, bram, cora, alice)
	assert.Equal(t, handplay.Event{Kind: handplay.HandOpened, Amount: 19}, events[0], "the carry joins the next hand")

	// a pot that is short returns what it can: a stake capped by the pot.
	short := newTable(t)
	opened(t, short, 5, alice, bram, cora)
	_, err = short.TakeFromPot(&handplay.TakeFromPotInput{Amount: 12})
	require.NoError(t, err)
	out, err = short.CallOff(&handplay.CallOffInput{Stake: 5})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Payout{{Seat: alice, Amount: 1}, {Seat: bram, Amount: 1}, {Seat: cora, Amount: 1}}, out.Returns)
	assert.Equal(t, 0, out.Carry)

	_, err = short.CallOff(&handplay.CallOffInput{Stake: 5})
	assert.ErrorIs(t, err, handplay.ErrNotNow, "the hand is already over")
	bad := newTable(t)
	opened(t, bad, 5, alice, bram, cora)
	_, err = bad.CallOff(&handplay.CallOffInput{Stake: 0})
	assert.ErrorIs(t, err, handplay.ErrBadAmount)
	_, err = bad.Hand()
	assert.NoError(t, err, "a refused call-off leaves the hand open")
}

// This case has no golden hand: the dice game had no stakes to pay, so a hand is
// never open with a stake still due. It is pinned here on its own.
func TestACallOffWhileStakesAreDueReturnsOnlyWhatWasPaid(t *testing.T) {
	tb := newTable(t)
	opened(t, tb, 5, alice, bram, cora)
	_, err := tb.EndHand(&handplay.EndHandInput{}) // the pot of 15 stays in the game, as a carry
	require.NoError(t, err)

	_, err = tb.Deal(&handplay.DealInput{Players: []core.EntityID{alice, bram, cora}})
	require.NoError(t, err)
	for _, p := range []core.EntityID{alice, bram} {
		_, err = tb.Paid(&handplay.PaidInput{Player: p, Amount: 5})
		require.NoError(t, err)
	}
	require.Equal(t, game.WaitPay, wait(t, tb).Kind)

	out, err := tb.CallOff(&handplay.CallOffInput{Stake: 5})
	require.NoError(t, err)
	assert.Equal(t, []handplay.Payout{{Seat: alice, Amount: 5}, {Seat: bram, Amount: 5}}, out.Returns,
		"cora never paid and is returned nothing")
	assert.Equal(t, 15, out.Carry, "what was in the pot before the hand stays")
	assert.Equal(t, []handplay.Event{{Kind: handplay.HandCalledOff, Amount: 10}}, out.Events)
	events := opened(t, tb, 5, alice, bram, cora)
	assert.Equal(t, handplay.Event{Kind: handplay.HandOpened, Amount: 30}, events[0])
}
