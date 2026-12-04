// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// TableData is the serializable state of a Table (R8). Rules is configuration
// and is not part of it. An empty table marshals to {}.
type TableData struct {
	Seats  []core.EntityID `json:"seats,omitempty"`
	Button core.EntityID   `json:"button,omitempty"`
	Carry  int             `json:"carry,omitempty"`
	Hand   *HandData       `json:"hand,omitempty"`
}

// HandData is the serializable state of an open hand.
type HandData struct {
	Stake  int            `json:"stake"`
	Pot    int            `json:"pot"`
	Active int            `json:"active"` // index into Seats; -1 when the hand is ready
	Seats  []HandSeatData `json:"seats"`  // seats still in, in play order
	// Dealt is every seat dealt in, in play order, a folded seat included. An
	// old saved hand without it loads with Dealt equal to its Seats.
	Dealt []core.EntityID `json:"dealt,omitempty"`
}

// HandSeatData is the serializable state of one seat in an open hand.
type HandSeatData struct {
	Seat   core.EntityID `json:"seat"`
	Kept   []int         `json:"kept,omitempty"`
	Rolled []int         `json:"rolled,omitempty"`
}

// ToData returns a deep copy of the table's state (R8).
func (t *Table) ToData() TableData {
	d := TableData{Button: t.button, Carry: t.carry}
	if len(t.seats) > 0 {
		d.Seats = slices.Clone(t.seats)
	}
	if h := t.hand; h != nil {
		hd := &HandData{Stake: h.stake, Pot: h.pot, Active: h.active, Seats: make([]HandSeatData, len(h.seats)), Dealt: slices.Clone(h.dealt)}
		for i, s := range h.seats {
			hd.Seats[i] = HandSeatData{Seat: s.id, Kept: copyInts(s.kept), Rolled: copyInts(s.rolled)}
		}
		d.Hand = hd
	}
	return d
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidData, fmt.Sprintf(format, args...))
}

// LoadTable rebuilds a table from data and the rules it plays. It returns
// ErrBadRules for rules that break a bound, and otherwise rejects, wrapping
// ErrInvalidData, any state no verb can produce (R9).
func LoadTable(data TableData, rules Rules) (*Table, error) {
	if err := rules.validate(); err != nil {
		return nil, err
	}
	t := &Table{rules: rules.clone(), button: data.Button, carry: data.Carry}

	for i, s := range data.Seats {
		if s == "" {
			return nil, invalid("seat %d is the zero ID", i)
		}
		if slices.Contains(data.Seats[:i], s) {
			return nil, invalid("seat %s is repeated", s)
		}
	}
	switch {
	case len(data.Seats) == 0 && data.Button != "":
		return nil, invalid("button %s at an empty table", data.Button)
	case len(data.Seats) > 0 && data.Button == "":
		return nil, invalid("no button at a table with seats")
	case data.Button != "" && !slices.Contains(data.Seats, data.Button):
		return nil, invalid("button %s is not seated", data.Button)
	case data.Carry < 0:
		return nil, invalid("carry %d is negative", data.Carry)
	}
	if len(data.Seats) > 0 {
		t.seats = slices.Clone(data.Seats)
	}

	if data.Hand != nil {
		if data.Carry > 0 {
			return nil, invalid("carry %d while a hand is open", data.Carry)
		}
		h, err := t.loadHand(data.Hand)
		if err != nil {
			return nil, err
		}
		t.hand = h
	}
	return t, nil
}

func (t *Table) loadHand(d *HandData) (*hand, error) {
	switch {
	case d.Stake < 1:
		return nil, invalid("stake %d is below 1", d.Stake)
	case d.Pot < 0:
		return nil, invalid("pot %d is below zero", d.Pot)
	case len(d.Seats) == 0:
		return nil, invalid("hand has no seats")
	case d.Active < -1 || d.Active >= len(d.Seats):
		return nil, invalid("active %d is outside -1..%d", d.Active, len(d.Seats)-1)
	}
	h := &hand{stake: d.Stake, pot: d.Pot, active: d.Active}
	dealt, err := loadDealt(d)
	if err != nil {
		return nil, err
	}
	h.dealt = dealt
	for i, s := range d.Seats {
		if !t.seated(s.Seat) {
			return nil, invalid("hand seat %s is not seated", s.Seat)
		}
		for _, prev := range d.Seats[:i] {
			if prev.Seat == s.Seat {
				return nil, invalid("hand seat %s is repeated", s.Seat)
			}
		}
		for _, f := range slices.Concat(s.Kept, s.Rolled) {
			if f < 1 || f > t.rules.Sides {
				return nil, invalid("seat %s has face %d outside 1..%d", s.Seat, f, t.rules.Sides)
			}
		}
		if len(s.Kept) > t.rules.Dice {
			return nil, invalid("seat %s kept %d dice of %d", s.Seat, len(s.Kept), t.rules.Dice)
		}
		if len(s.Rolled) > 0 {
			if len(s.Kept)+len(s.Rolled) != t.rules.Dice {
				return nil, invalid("seat %s has %d kept and %d showing for %d dice", s.Seat, len(s.Kept), len(s.Rolled), t.rules.Dice)
			}
			if i != d.Active {
				return nil, invalid("seat %s has faces showing but is not active", s.Seat)
			}
		}
		h.seats = append(h.seats, handSeat{id: s.Seat, kept: copyInts(s.Kept), rolled: copyInts(s.Rolled)})
	}
	ready := t.ready(h)
	switch {
	case d.Active == -1 && !ready:
		return nil, invalid("no active seat while the hand is not ready")
	case d.Active >= 0 && ready:
		return nil, invalid("active seat while the hand is ready")
	case d.Active >= 0 && t.done(h.seats[d.Active]):
		return nil, invalid("active seat %s is done", h.seats[d.Active].id)
	}
	return h, nil
}

// loadDealt validates a hand's Dealt list and returns it, or the seats still in
// when an old saved hand has none.
func loadDealt(d *HandData) ([]core.EntityID, error) {
	for i, s := range d.Dealt {
		if s == "" {
			return nil, invalid("dealt seat %d is the zero ID", i)
		}
		if slices.Contains(d.Dealt[:i], s) {
			return nil, invalid("dealt seat %s is repeated", s)
		}
	}
	for _, s := range d.Seats {
		if len(d.Dealt) > 0 && !slices.Contains(d.Dealt, s.Seat) {
			return nil, invalid("hand seat %s was not dealt in", s.Seat)
		}
	}
	if len(d.Dealt) > 0 {
		return slices.Clone(d.Dealt), nil
	}
	var dealt []core.EntityID
	for _, s := range d.Seats {
		dealt = append(dealt, s.Seat)
	}
	return dealt, nil
}
