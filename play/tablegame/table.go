// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// Table is a dice game in progress at a table. It is pure state: it holds no
// purse, rolls no dice, and publishes nothing. Instances are not safe for
// concurrent use (R10).
type Table struct {
	rules  Rules
	seats  []core.EntityID
	button core.EntityID
	carry  int
	hand   *hand
}

// hand is the open hand: the seats still in, in play order.
type hand struct {
	stake  int
	pot    int
	dealt  []core.EntityID // every seat dealt in, in play order; never shrinks while the hand is open
	seats  []handSeat
	active int // index into seats; -1 when the hand is ready
}

type handSeat struct {
	id     core.EntityID
	kept   []int
	rolled []int
}

// HandView is a deep copy of the open hand.
type HandView struct {
	Stake  int
	Pot    int
	Active core.EntityID // zero when the hand is ready
	Ready  bool
	Seats  []SeatView // seats still in, in play order
}

// SeatView is a deep copy of one seat in the open hand.
type SeatView struct {
	Seat   core.EntityID
	Kept   []int
	Rolled []int
	Done   bool
	Total  int
}

// NewInput is the input to New.
type NewInput struct {
	Rules Rules
}

// New returns an empty table playing rules. It returns ErrNilInput on a nil
// input (R3) and ErrBadRules when rules break a bound. The table copies
// FaceScores.
func New(input *NewInput) (*Table, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: New", ErrNilInput)
	}
	if err := input.Rules.validate(); err != nil {
		return nil, err
	}
	return &Table{rules: input.Rules.clone()}, nil
}

// SitInput is the input to Sit.
type SitInput struct {
	Seat core.EntityID
}

// SitOutput is the result of Sit.
type SitOutput struct {
	Milestones []Milestone
}

// Sit adds a seat at the end of the order. It returns ErrBadSeat on the zero
// ID and ErrDuplicateSeat when the seat is already seated. It is allowed while
// a hand is open; the seat is not in that hand. The first seat at an empty
// table takes the button (R4, R5).
func (t *Table) Sit(input *SitInput) (*SitOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Sit", ErrNilInput)
	}
	if input.Seat == "" {
		return nil, fmt.Errorf("%w: zero seat ID", ErrBadSeat)
	}
	if t.seated(input.Seat) {
		return nil, fmt.Errorf("%w: %s", ErrDuplicateSeat, input.Seat)
	}
	t.seats = append(t.seats, input.Seat)
	out := &SitOutput{Milestones: []Milestone{{Kind: SeatTaken, Seat: input.Seat}}}
	if len(t.seats) == 1 {
		t.button = input.Seat
		out.Milestones = append(out.Milestones, Milestone{Kind: ButtonMoved, Seat: input.Seat})
	}
	return out, nil
}

// LeaveInput is the input to Leave.
type LeaveInput struct {
	Seat core.EntityID
}

// LeaveOutput is the result of Leave.
type LeaveOutput struct {
	Milestones []Milestone
}

// Leave removes a seat from the table. It returns ErrNotSeated for a seat that
// is not seated. A seat in the open hand folds first, exactly as Fold, and its
// milestones come first. When the leaving seat held the button, the button
// passes to the next seat in table order, or to the zero value when the table
// is empty (R4, R5).
func (t *Table) Leave(input *LeaveInput) (*LeaveOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Leave", ErrNilInput)
	}
	at := slices.Index(t.seats, input.Seat)
	if at < 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotSeated, input.Seat)
	}
	out := &LeaveOutput{}
	if t.hand != nil && t.hand.index(input.Seat) >= 0 {
		out.Milestones = t.fold(input.Seat)
	}
	t.seats = slices.Delete(t.seats, at, at+1)
	out.Milestones = append(out.Milestones, Milestone{Kind: SeatLeft, Seat: input.Seat})
	if t.button == input.Seat {
		t.button = ""
		if len(t.seats) > 0 {
			t.button = t.seats[at%len(t.seats)]
		}
		out.Milestones = append(out.Milestones, Milestone{Kind: ButtonMoved, Seat: t.button})
	}
	return out, nil
}

// Seats returns a copy of the seats in table order. An empty table answers an
// empty slice and nil.
func (t *Table) Seats() ([]core.EntityID, error) {
	return append([]core.EntityID{}, t.seats...), nil
}

// Button returns the seat that acts first in the next hand, or ErrNoSeats at an
// empty table.
func (t *Table) Button() (core.EntityID, error) {
	if len(t.seats) == 0 {
		return "", fmt.Errorf("%w: no button", ErrNoSeats)
	}
	return t.button, nil
}

// Carry returns the coins left in from a split that did not divide evenly, or
// from a hand everyone left (R6).
func (t *Table) Carry() (int, error) {
	return t.carry, nil
}

// Rules returns a copy of the rules the table plays.
func (t *Table) Rules() (Rules, error) {
	return t.rules.clone(), nil
}

// Hand returns a deep copy of the open hand, or ErrNoHand between hands.
func (t *Table) Hand() (*HandView, error) {
	if t.hand == nil {
		return nil, fmt.Errorf("%w: between hands", ErrNoHand)
	}
	h := t.hand
	v := &HandView{Stake: h.stake, Pot: h.pot, Ready: h.active < 0, Seats: make([]SeatView, len(h.seats))}
	if h.active >= 0 {
		v.Active = h.seats[h.active].id
	}
	for i, s := range h.seats {
		v.Seats[i] = SeatView{
			Seat:   s.id,
			Kept:   copyInts(s.kept),
			Rolled: copyInts(s.rolled),
			Done:   t.done(s),
			Total:  t.total(s.kept),
		}
	}
	return v, nil
}

func (t *Table) seated(id core.EntityID) bool {
	return slices.Contains(t.seats, id)
}

// total is the sum of what each kept face counts.
func (t *Table) total(kept []int) int {
	sum := 0
	for _, f := range kept {
		sum += t.rules.FaceScores[f-1]
	}
	return sum
}

// done reports a seat that has kept every die.
func (t *Table) done(s handSeat) bool {
	return len(s.kept) == t.rules.Dice
}

// index returns where id sits in play order, or -1.
func (h *hand) index(id core.EntityID) int {
	for i, s := range h.seats {
		if s.id == id {
			return i
		}
	}
	return -1
}

// ready reports every seat still in done, or exactly one seat still in.
func (t *Table) ready(h *hand) bool {
	if len(h.seats) == 1 {
		return true
	}
	for _, s := range h.seats {
		if !t.done(s) {
			return false
		}
	}
	return true
}

// nextToAct returns the first seat that is not done at or after from in play
// order, wrapping, or -1.
func (t *Table) nextToAct(h *hand, from int) int {
	for k := 0; k < len(h.seats); k++ {
		i := (from + k) % len(h.seats)
		if !t.done(h.seats[i]) {
			return i
		}
	}
	return -1
}

// advance settles who acts after a seat's turn ended or a seat left the hand:
// the hand is ready, or the next seat to act starts its turn. from is where the
// search for the next seat begins.
func (t *Table) advance(h *hand, from int) []Milestone {
	if t.ready(h) {
		h.active = -1
		for i := range h.seats {
			h.seats[i].rolled = nil
		}
		return []Milestone{{Kind: HandReady}}
	}
	h.active = t.nextToAct(h, from)
	return []Milestone{{Kind: TurnStarted, Seat: h.seats[h.active].id}}
}

// moveButton passes the button to the next seat in table order after the
// current button. The table must have seats.
func (t *Table) moveButton() Milestone {
	at := slices.Index(t.seats, t.button)
	t.button = t.seats[(at+1)%len(t.seats)]
	return Milestone{Kind: ButtonMoved, Seat: t.button}
}
