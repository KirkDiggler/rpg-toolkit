// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import (
	"fmt"
)

// AddToPotInput is the input to AddToPot.
type AddToPotInput struct {
	Amount int
}

// AddToPotOutput is the result of AddToPot.
type AddToPotOutput struct {
	Milestones []Milestone
	Pot        int // the pot after the coins went in
}

// AddToPot puts coins the caller gives into the open hand's pot. It returns
// ErrNoHand when no hand is open, and ErrBadAmount unless Amount >= 1. The
// carry is not a place to add from outside: between hands there is nothing to
// add to. The table never learns where the coins came from (R5, R6).
func (t *Table) AddToPot(input *AddToPotInput) (*AddToPotOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: AddToPot", ErrNilInput)
	}
	if t.hand == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if input.Amount < 1 {
		return nil, fmt.Errorf("%w: %d is below 1", ErrBadAmount, input.Amount)
	}
	t.hand.pot += input.Amount
	return &AddToPotOutput{
		Pot:        t.hand.pot,
		Milestones: []Milestone{{Kind: PotAdded, Amount: input.Amount}},
	}, nil
}

// TakeFromPotInput is the input to TakeFromPot.
type TakeFromPotInput struct {
	Amount int
}

// TakeFromPotOutput is the result of TakeFromPot.
type TakeFromPotOutput struct {
	Milestones []Milestone
	Pot        int // the pot after the coins came out
}

// TakeFromPot takes coins out of the open hand's pot and reports them; the
// caller moves them wherever they go. It returns ErrNoHand when no hand is
// open, and ErrBadAmount when Amount is below 1 or more than the pot holds. The
// pot may be emptied (R5, R6).
func (t *Table) TakeFromPot(input *TakeFromPotInput) (*TakeFromPotOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: TakeFromPot", ErrNilInput)
	}
	if t.hand == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if input.Amount < 1 || input.Amount > t.hand.pot {
		return nil, fmt.Errorf("%w: %d from a pot of %d", ErrBadAmount, input.Amount, t.hand.pot)
	}
	t.hand.pot -= input.Amount
	return &TakeFromPotOutput{
		Pot:        t.hand.pot,
		Milestones: []Milestone{{Kind: PotTaken, Amount: input.Amount}},
	}, nil
}

// CallOffInput is the input to CallOff.
type CallOffInput struct{}

// CallOffOutput is the result of CallOff.
type CallOffOutput struct {
	Milestones []Milestone
	Returns    []Payout // one per seat dealt in, folded seats included, in play order
	Carry      int      // what the shares left behind, now the table's carry
}

// CallOff closes the open hand with no winner. Every seat dealt in, a folded
// seat included, is returned an equal share of the pot, capped at the stake:
// min(stake, pot / seats dealt in), rounded down. Whatever the shares leave
// (an earlier carry, coins added, the odd coins of a short pot) becomes the
// carry, so Returns plus Carry equal the pot (R6). The button moves as at a
// settle. It returns ErrNoHand when no hand is open (R4, R5).
func (t *Table) CallOff(input *CallOffInput) (*CallOffOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: CallOff", ErrNilInput)
	}
	h := t.hand
	if h == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	share := min(h.stake, h.pot/len(h.dealt))
	out := &CallOffOutput{}
	for _, s := range h.dealt {
		out.Returns = append(out.Returns, Payout{Seat: s, Amount: share})
	}
	returned := share * len(h.dealt)
	out.Carry = h.pot - returned
	t.carry = out.Carry
	t.hand = nil
	out.Milestones = []Milestone{{Kind: HandCalledOff, Amount: returned}, t.moveButton()}
	return out, nil
}
