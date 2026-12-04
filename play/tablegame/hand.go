// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// OpenHandInput is the input to OpenHand. In's own order is ignored.
type OpenHandInput struct {
	Stake int
	In    []core.EntityID
}

// OpenHandOutput is the result of OpenHand.
type OpenHandOutput struct {
	Milestones []Milestone
	Pot        int
	First      core.EntityID
}

// OpenHand opens a hand. It returns ErrHandOpen when a hand is open,
// ErrBadStake unless Stake >= 1, ErrBadSeats unless In has at least two seats
// and no duplicates, and ErrNotSeated when a seat in In is not seated. The pot
// becomes Stake*len(In) plus the carry, and the carry becomes 0 (R6). Play
// order is table order starting at the button; when the button seat is not in
// the hand it starts at the first in-seat after the button (R4, R5).
func (t *Table) OpenHand(input *OpenHandInput) (*OpenHandOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: OpenHand", ErrNilInput)
	}
	if t.hand != nil {
		return nil, fmt.Errorf("%w", ErrHandOpen)
	}
	if input.Stake < 1 {
		return nil, fmt.Errorf("%w: stake %d is below 1", ErrBadStake, input.Stake)
	}
	if len(input.In) < 2 {
		return nil, fmt.Errorf("%w: %d seats, need at least two", ErrBadSeats, len(input.In))
	}
	for i, s := range input.In {
		if slices.Contains(input.In[:i], s) {
			return nil, fmt.Errorf("%w: %s is listed twice", ErrBadSeats, s)
		}
	}
	for _, s := range input.In {
		if !t.seated(s) {
			return nil, fmt.Errorf("%w: %s", ErrNotSeated, s)
		}
	}

	h := &hand{stake: input.Stake, pot: input.Stake*len(input.In) + t.carry}
	start := slices.Index(t.seats, t.button)
	for k := range t.seats {
		s := t.seats[(start+k)%len(t.seats)]
		if slices.Contains(input.In, s) {
			h.seats = append(h.seats, handSeat{id: s})
			h.dealt = append(h.dealt, s)
		}
	}
	t.hand = h
	t.carry = 0
	first := h.seats[0].id
	return &OpenHandOutput{
		Pot:   h.pot,
		First: first,
		Milestones: []Milestone{
			{Kind: HandOpened, Amount: h.pot},
			{Kind: TurnStarted, Seat: first},
		},
	}, nil
}

// RollInput is the input to Roll. Faces are the caller's: the table never rolls.
type RollInput struct {
	Seat  core.EntityID
	Faces []int
}

// RollOutput is the result of Roll.
type RollOutput struct {
	Milestones []Milestone
}

// Roll lays the faces the active seat rolled for every die it has not kept. It
// returns ErrNoHand; ErrNotActive unless Seat is the active seat; ErrMustKeep
// when faces are already showing; ErrBadDice unless there is one face per die
// not kept; and ErrBadFace unless every face is in 1..Sides (R5, R7).
func (t *Table) Roll(input *RollInput) (*RollOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Roll", ErrNilInput)
	}
	s, err := t.activeSeat(input.Seat)
	if err != nil {
		return nil, err
	}
	if len(s.rolled) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrMustKeep, input.Seat)
	}
	if want := t.rules.Dice - len(s.kept); len(input.Faces) != want {
		return nil, fmt.Errorf("%w: %d faces for %d dice", ErrBadDice, len(input.Faces), want)
	}
	for _, f := range input.Faces {
		if err := t.faceInRange(f); err != nil {
			return nil, err
		}
	}
	s.rolled = copyInts(input.Faces)
	return &RollOutput{Milestones: []Milestone{{Kind: Rolled, Seat: input.Seat, Faces: copyInts(input.Faces)}}}, nil
}

// KeepInput is the input to Keep. Picks index the faces showing.
type KeepInput struct {
	Seat  core.EntityID
	Picks []int
}

// KeepOutput is the result of Keep.
type KeepOutput struct {
	Milestones []Milestone
	Done       bool
	Total      int
}

// Keep moves the picked faces from the faces showing to the seat's kept faces,
// in pick order, and discards the faces not picked. It returns ErrNoHand;
// ErrNotActive; ErrMustRoll when no faces are showing; ErrBadPick on an index
// out of range or repeated; and ErrKeepTooFew unless at least
// min(KeepAtLeast, faces showing) are picked. When the seat is now done the
// turn passes to the next seat, or the hand is ready (R4, R5).
func (t *Table) Keep(input *KeepInput) (*KeepOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Keep", ErrNilInput)
	}
	s, err := t.activeSeat(input.Seat)
	if err != nil {
		return nil, err
	}
	if len(s.rolled) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrMustRoll, input.Seat)
	}
	for i, p := range input.Picks {
		if p < 0 || p >= len(s.rolled) {
			return nil, fmt.Errorf("%w: index %d of %d faces showing", ErrBadPick, p, len(s.rolled))
		}
		if slices.Contains(input.Picks[:i], p) {
			return nil, fmt.Errorf("%w: index %d picked twice", ErrBadPick, p)
		}
	}
	if need := min(t.rules.KeepAtLeast, len(s.rolled)); len(input.Picks) < need {
		return nil, fmt.Errorf("%w: kept %d, need at least %d", ErrKeepTooFew, len(input.Picks), need)
	}

	picked := make([]int, len(input.Picks))
	for i, p := range input.Picks {
		picked[i] = s.rolled[p]
	}
	s.kept = append(s.kept, picked...)
	s.rolled = nil
	out := &KeepOutput{
		Milestones: []Milestone{{Kind: Kept, Seat: input.Seat, Faces: copyInts(picked)}},
		Done:       t.done(*s),
		Total:      t.total(s.kept),
	}
	if out.Done {
		out.Milestones = append(out.Milestones, Milestone{Kind: SeatDone, Seat: input.Seat, Amount: out.Total})
		at := t.hand.index(input.Seat)
		out.Milestones = append(out.Milestones, t.advance(t.hand, at+1)...)
	}
	return out, nil
}

// SetFaceInput is the input to SetFace.
type SetFaceInput struct {
	Seat  core.EntityID
	Zone  Zone
	Index int
	Face  int
}

// SetFaceOutput is the result of SetFace.
type SetFaceOutput struct {
	Milestones []Milestone
	From       int
}

// SetFace changes one die of a seat still in the hand: any seat, active or
// not, done or not. It returns ErrNoHand; ErrNotInHand; ErrBadZone; ErrBadPick
// when Index is outside the zone; and ErrBadFace unless Face is in 1..Sides.
// Setting a face to the value it already has is allowed and reported. The
// table never judges the change (R11).
func (t *Table) SetFace(input *SetFaceInput) (*SetFaceOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: SetFace", ErrNilInput)
	}
	if t.hand == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	at := t.hand.index(input.Seat)
	if at < 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotInHand, input.Seat)
	}
	s := &t.hand.seats[at]
	var zone []int
	switch input.Zone {
	case ZoneKept:
		zone = s.kept
	case ZoneRolled:
		zone = s.rolled
	default:
		return nil, fmt.Errorf("%w: %q", ErrBadZone, input.Zone)
	}
	if input.Index < 0 || input.Index >= len(zone) {
		return nil, fmt.Errorf("%w: index %d of %d in %s", ErrBadPick, input.Index, len(zone), input.Zone)
	}
	if err := t.faceInRange(input.Face); err != nil {
		return nil, err
	}
	from := zone[input.Index]
	zone[input.Index] = input.Face
	return &SetFaceOutput{
		From: from,
		Milestones: []Milestone{{
			Kind: FaceSet, Seat: input.Seat, Zone: input.Zone, Index: input.Index, From: from, To: input.Face,
		}},
	}, nil
}

// FoldInput is the input to Fold.
type FoldInput struct {
	Seat core.EntityID
}

// FoldOutput is the result of Fold.
type FoldOutput struct {
	Milestones []Milestone
}

// Fold takes a seat out of the hand; it stays seated and its stake stays in the
// pot. It returns ErrNoHand and ErrNotInHand. When the active seat folds the
// turn passes; when the fold leaves the hand ready, faces still showing are
// cleared and no seat is active. When no seat is left the hand is voided: the
// pot becomes the carry and the button moves (R4, R5, R6).
func (t *Table) Fold(input *FoldInput) (*FoldOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Fold", ErrNilInput)
	}
	if t.hand == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if t.hand.index(input.Seat) < 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotInHand, input.Seat)
	}
	return &FoldOutput{Milestones: t.fold(input.Seat)}, nil
}

// fold removes a seat that is known to be in the hand.
func (t *Table) fold(seat core.EntityID) []Milestone {
	h := t.hand
	at := h.index(seat)
	wasActive := at == h.active
	wasReady := h.active < 0
	h.seats = slices.Delete(h.seats, at, at+1)
	ms := []Milestone{{Kind: SeatFolded, Seat: seat}}

	if len(h.seats) == 0 {
		ms = append(ms, Milestone{Kind: HandVoided, Amount: h.pot})
		t.carry = h.pot
		t.hand = nil
		return append(ms, t.moveButton())
	}
	switch {
	case wasActive:
		ms = append(ms, t.advance(h, at)...)
	case wasReady:
		// already ready: no turn starts and nothing newly becomes ready
	default:
		if at < h.active {
			h.active--
		}
		if t.ready(h) {
			ms = append(ms, t.advance(h, 0)...)
		}
	}
	return ms
}

// Result is one seat's showing at settle.
type Result struct {
	Seat  core.EntityID
	Kept  []int
	Done  bool
	Total int
}

// Payout is coins owed to one seat.
type Payout struct {
	Seat   core.EntityID
	Amount int
}

// SettleInput is the input to Settle.
type SettleInput struct{}

// SettleOutput is the result of Settle.
type SettleOutput struct {
	Milestones []Milestone
	Results    []Result
	Winners    []core.EntityID
	Payouts    []Payout
	Carry      int
}

// Settle closes a ready hand and splits the pot. It returns ErrNoHand and
// ErrHandNotReady. When one seat is still in it wins the whole pot whether or
// not it is done. Otherwise the winners are the seats with the best total
// (lowest when Rules.Low, else highest); each is paid pot / winners and the
// remainder becomes the carry, so payouts plus carry equal the pot (R6). The
// button moves to the next seat in table order (R4, R5).
func (t *Table) Settle(input *SettleInput) (*SettleOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Settle", ErrNilInput)
	}
	h := t.hand
	if h == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if h.active >= 0 {
		return nil, fmt.Errorf("%w", ErrHandNotReady)
	}

	out := &SettleOutput{}
	for _, s := range h.seats {
		out.Results = append(out.Results, Result{Seat: s.id, Kept: copyInts(s.kept), Done: t.done(s), Total: t.total(s.kept)})
	}
	best := out.Results[0].Total
	for _, r := range out.Results {
		if (t.rules.Low && r.Total < best) || (!t.rules.Low && r.Total > best) {
			best = r.Total
		}
	}
	for _, r := range out.Results {
		if len(out.Results) == 1 || r.Total == best {
			out.Winners = append(out.Winners, r.Seat)
		}
	}
	share := h.pot / len(out.Winners)
	out.Carry = h.pot % len(out.Winners)
	for _, w := range out.Winners {
		out.Payouts = append(out.Payouts, Payout{Seat: w, Amount: share})
		out.Milestones = append(out.Milestones, Milestone{Kind: Paid, Seat: w, Amount: share})
	}
	out.Milestones = append(out.Milestones, Milestone{Kind: Settled})
	t.carry = out.Carry
	t.hand = nil
	out.Milestones = append(out.Milestones, t.moveButton())
	return out, nil
}

// activeSeat returns the active seat when id is it.
func (t *Table) activeSeat(id core.EntityID) (*handSeat, error) {
	h := t.hand
	if h == nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if h.active < 0 || h.seats[h.active].id != id {
		return nil, fmt.Errorf("%w: %s", ErrNotActive, id)
	}
	return &h.seats[h.active], nil
}

// faceInRange reports a face outside 1..Sides.
func (t *Table) faceInRange(f int) error {
	if f < 1 || f > t.rules.Sides {
		return fmt.Errorf("%w: %d is outside 1..%d", ErrBadFace, f, t.rules.Sides)
	}
	return nil
}
