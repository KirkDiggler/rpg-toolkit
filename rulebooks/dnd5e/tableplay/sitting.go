// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// work is one verb's working copy of a sitting: a deep copy of the caller's
// data, the loaded table, and what has happened so far. A verb that fails
// drops it, so the caller's data is never touched.
type work struct {
	data    SittingData
	table   *tablegame.Table
	steps   []Step
	wallets []WalletChange

	// teller tells the guards what they are told; nil tells nobody.
	teller Teller

	// rolling is the guard whose turn is being played now, and rollNo the
	// roll of his hand it is on: what a telling's `roll` number reads.
	rolling string
	rollNo  int

	// cupper is the player whose roll is going under the cup in this verb, so
	// record tells their faces to them and a cup to everyone else.
	cupper string
}

// load copies data and loads its table; the load error is returned wrapped.
func load(data SittingData) (*work, error) {
	d := cloneData(data)
	table, err := tablegame.LoadTable(d.Table, d.Settings.Game.Rules)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	return &work{data: d, table: table}, nil
}

// save writes the table back into the copy and returns it.
func (w *work) save() SittingData {
	if _, err := w.table.Hand(); err != nil {
		// no hand is open, so nothing is under the cup, watched or turned.
		w.data.Cup = nil
		w.data.Watch = nil
		w.data.Turns = nil
	}
	w.data.Table = w.table.ToData()
	return w.data
}

// record maps the leaf's milestones to steps, each carrying its own copy of
// the table as it stands after the leaf call that produced them. A voided
// hand is counted before the snapshot is taken.
func (w *work) record(ms []tablegame.Milestone, dealer string, keep *tablegame.KeepOutput) error {
	for _, m := range ms {
		if m.Kind == tablegame.HandVoided {
			w.data.Hands++
			w.data.Results = keepResult(w.data.Results, HandResult{
				Hand: w.data.Hands, Pot: m.Amount, Carry: m.Amount, Voided: true,
			})
		}
	}
	view, err := buildView(w.data, w.table, sight{})
	if err != nil {
		return err
	}
	for _, m := range ms {
		st, ok := stepFor(m, dealer, keep, w.table)
		if !ok {
			continue
		}
		if m.Kind == tablegame.Rolled && w.cupper != "" && string(m.Seat) == w.cupper {
			if err := w.recordCupped(st, view); err != nil {
				return err
			}
			continue
		}
		st.View = cloneView(view)
		w.steps = append(w.steps, st)
	}
	return nil
}

// recordCupped is a player's roll going under the cup: the rolled step is told
// to the roller with their own view, and a cupped step to every other seated
// member with the public one, which hides the faces.
func (w *work) recordCupped(rolled Step, public View) error {
	seen, err := buildView(w.data, w.table, sight{viewer: w.cupper})
	if err != nil {
		return err
	}
	rolled.Told = []string{w.cupper}
	rolled.View = seen
	cupped := Step{Kind: StepCupped, Seat: w.cupper, View: cloneView(public)}
	for _, seat := range w.data.Table.Seats {
		if string(seat) != w.cupper {
			cupped.Told = append(cupped.Told, string(seat))
		}
	}
	w.steps = append(w.steps, rolled, cupped)

	return nil
}

// seated reports whether member holds a seat.
func (w *work) seated(member string) bool {
	return slices.Contains(w.data.Table.Seats, core.EntityID(member))
}

// refuseSeat is the check every verb on an existing seat starts with: the
// member must be seated and must not be a guard's seat.
func (w *work) refuseSeat(member string) error {
	if !w.seated(member) {
		return fmt.Errorf("%w: %s", ErrNotSeated, member)
	}
	if isGuard(w.data.Settings, member) {
		return fmt.Errorf("%w: %s", ErrGuardSeat, member)
	}
	return nil
}

// SitInput is the input to Sit.
type SitInput struct {
	Data   SittingData
	Member string

	// Teller tells each guard seated that someone sat down. Nil tells
	// nobody.
	Teller Teller
}

// SitOutput is the result of Sit.
type SitOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Sit seats a player at the next seat. It is allowed while a hand is open; the
// new seat is not in that hand. It returns ErrNilInput, ErrAlreadySeated when
// the member holds a seat (a guard's included), and ErrTableFull when eight
// seats are taken. Steps: sat.
func Sit(ctx context.Context, in *SitInput) (*SitOutput, error) {
	if in == nil || in.Member == "" {
		return nil, fmt.Errorf("%w: Sit", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if w.data.Closed {
		return nil, fmt.Errorf("%w", ErrTableClosed)
	}
	if slices.Contains(w.data.Barred, in.Member) {
		return nil, fmt.Errorf("%w: %s", ErrBarred, in.Member)
	}
	if w.seated(in.Member) {
		return nil, fmt.Errorf("%w: %s", ErrAlreadySeated, in.Member)
	}
	if len(w.data.Table.Seats) >= maxSeats {
		return nil, fmt.Errorf("%w: %d seats taken", ErrTableFull, maxSeats)
	}
	sat, err := w.table.Sit(&tablegame.SitInput{Seat: core.EntityID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.record(sat.Milestones, "", nil); err != nil {
		return nil, err
	}
	w.teller = in.Teller
	if err := w.tellSat(ctx, in.Member); err != nil {
		return nil, err
	}
	return &SitOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// LeaveInput is the input to Leave.
type LeaveInput struct {
	Data   SittingData
	Member string
	Roller Roller

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers, and every guard keeps the
	// best two.
	Teller Teller

	// Checker rolls a guard's Perception and a guard's turn, the same seam a
	// player's Watch and Turn use. Nil is fine until an answer needs it; the
	// verb is then refused (ErrNilInput) and changes nothing.
	Checker Checker
}

// LeaveOutput is the result of Leave.
type LeaveOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Leave takes a player from the table. Mid-hand the player folds first and the
// stake stays in the pot; no wallet change is made for it. Steps follow the
// leaf's order: folded, then turn when the hand goes on, then left, then
// button when the leaver held it. Then the guards play on and a ready hand
// settles. It returns ErrNilInput (a nil Roller included), ErrNotSeated, and
// ErrGuardSeat for a guard's seat.
func Leave(ctx context.Context, in *LeaveInput) (*LeaveOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil {
		return nil, fmt.Errorf("%w: Leave", ErrNilInput)
	}
	if err := needsChecker(in.Teller, in.Checker, "Leave"); err != nil {
		return nil, err
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	w.teller = in.Teller
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if err := w.takeOff(ctx, in.Member, in.Roller, in.Checker); err != nil {
		return nil, err
	}
	return &LeaveOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// takeOff takes a seat from the table: it folds first when the seat is in the
// open hand, clears the seat's cup and sitting-out mark, then the guards play
// on and a ready hand settles. A guard's purse stays recorded under its member.
func (w *work) takeOff(ctx context.Context, member string, roller Roller, checker Checker) error {
	if w.data.Cup != nil && w.data.Cup.Seat == member {
		w.data.Cup = nil
	}
	if i := slices.Index(w.data.SittingOut, member); i >= 0 {
		w.data.SittingOut = slices.Delete(w.data.SittingOut, i, i+1)
		if len(w.data.SittingOut) == 0 {
			w.data.SittingOut = nil
		}
	}
	left, err := w.table.Leave(&tablegame.LeaveInput{Seat: core.EntityID(member)})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if err := w.record(left.Milestones, "", nil); err != nil {
		return err
	}

	return w.finish(ctx, roller, checker)
}

// SitOutInput is the input to SitOut.
type SitOutInput struct {
	Data   SittingData
	Member string
	Out    bool
}

// SitOutOutput is the result of SitOut.
type SitOutOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// SitOut asks that a player not be dealt in (Out true) or be dealt in again
// (Out false), from the next Deal; a seat already in an open hand stays in it.
// Asking for the state already held changes nothing and returns no step and no
// error. It returns ErrNilInput, ErrNotSeated and ErrGuardSeat. Steps: sat_out
// or sat_in.
func SitOut(_ context.Context, in *SitOutInput) (*SitOutOutput, error) {
	if in == nil || in.Member == "" {
		return nil, fmt.Errorf("%w: SitOut", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	at := slices.Index(w.data.SittingOut, in.Member)
	if (at >= 0) == in.Out {
		return &SitOutOutput{Data: cloneData(in.Data)}, nil
	}
	kind := StepSatIn
	if in.Out {
		kind = StepSatOut
		w.data.SittingOut = append(w.data.SittingOut, in.Member)
		sort.Strings(w.data.SittingOut)
	} else {
		w.data.SittingOut = slices.Delete(w.data.SittingOut, at, at+1)
		if len(w.data.SittingOut) == 0 {
			w.data.SittingOut = nil
		}
	}
	view, err := buildView(w.data, w.table, sight{})
	if err != nil {
		return nil, err
	}
	w.steps = []Step{{Kind: kind, Seat: in.Member, View: view}}
	return &SitOutOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}
