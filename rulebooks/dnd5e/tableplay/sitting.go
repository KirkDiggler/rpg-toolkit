// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// work is one verb's working copy of a sitting: a deep copy of the caller's
// data, the loaded table, and what has happened so far. A verb that fails
// drops it, so the caller's data is never touched.
type work struct {
	data    SittingData
	table   *handplay.Table
	steps   []Step
	wallets []WalletChange

	// teller tells the guards what they are told; nil tells nobody.
	teller Teller

	// purses is each guard's coin as the Door said at the start of the verb,
	// moved by what the verb paid; it fills the steps' views and is never saved.
	purses map[string]int

	// door takes the coin and the uses the verb pays; the verbs that pay
	// refuse a nil one before they load.
	door Door

	// rolling is the guard whose turn is being played now, and rollNo the
	// roll of his hand it is on: what a telling's `roll` number reads.
	rolling string
	rollNo  int

	// cupper is the player whose roll is going under the cup in this verb, so
	// record tells their faces to them and a cup to everyone else.
	cupper string
}

// The events of the table itself, which the game has none of: a seat taken, a
// seat left, and the button passing. They travel in the same list as the
// game's events so a verb's steps keep the order the old table gave them.
const (
	eventSeatTaken   handplay.EventKind = "seat_taken"
	eventSeatLeft    handplay.EventKind = "seat_left"
	eventButtonMoved handplay.EventKind = "button_moved"
)

// invalidData is a sitting no verb could have produced. It wraps the game's
// ErrInvalidData and tablegame's, so a caller that knows either keeps its meaning.
func invalidData(format string, args ...any) error {
	return fmt.Errorf("tableplay: %w: %w: %s", handplay.ErrInvalidData, tablegame.ErrInvalidData, fmt.Sprintf(format, args...))
}

// openTable loads the game of a sitting and refuses a sitting no verb could
// have produced: one in the old shape, a repeated or empty seat, a button
// that is not seated, a game that does not load, or a record of the hand (the
// watch rolls and the turns) that disagrees with the game's own scores.
func openTable(d SittingData) (*handplay.Table, error) {
	if len(d.Table) > 0 {
		return nil, invalidData("the sitting is in the old shape, with its table under the key %q; it is not migrated", "table")
	}
	if len(d.Purses) > 0 {
		return nil, invalidData("the sitting is in the old shape, with its guards' coin under the key %q; it is not migrated", "purses")
	}
	for i, seat := range d.Seats {
		if seat == "" {
			return nil, invalidData("seat %d is the zero ID", i)
		}
		if slices.Contains(d.Seats[:i], seat) {
			return nil, invalidData("seat %s is repeated", seat)
		}
	}
	switch {
	case len(d.Seats) == 0 && d.Button != "":
		return nil, invalidData("button %s at an empty table", d.Button)
	case len(d.Seats) > 0 && d.Button == "":
		return nil, invalidData("no button at a table with seats")
	case d.Button != "" && !slices.Contains(d.Seats, d.Button):
		return nil, invalidData("button %s is not seated", d.Button)
	}
	rules, err := rulesOf(d.Settings)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	table, err := handplay.Load(d.Play, rules)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w: %w", tablegame.ErrInvalidData, err)
	}
	if err := checkRecord(d, table); err != nil {
		return nil, err
	}

	return table, nil
}

// checkRecord requires the record of the open hand to agree with the game: a
// seat's watch roll with the game's `watch` score (a roll made again at
// disadvantage is the score too), and a seat's turns with the cheat's uses
// counted down.
func checkRecord(d SittingData, table *handplay.Table) error {
	if d.Play.Board == nil || d.Play.Game == nil {
		switch {
		case len(d.Watch) > 0:
			return invalidData("a watch roll is recorded, and no hand is open")
		case len(d.Turns) > 0:
			return invalidData("turns are recorded, and no hand is open")
		case d.Cup != nil:
			return invalidData("a cup is recorded, and no hand is open")
		}
		return nil
	}
	for member := range d.Watch {
		if !slices.Contains(d.Play.Game.Players, core.EntityID(member)) {
			return invalidData("%s has a watch roll, and is not in the game", member)
		}
	}
	for member := range d.Turns {
		if !slices.Contains(d.Play.Game.Players, core.EntityID(member)) {
			return invalidData("%s has turned, and is not in the game", member)
		}
	}
	cheat, allowed := allowedCheat(d.Settings)
	for _, player := range d.Play.Game.Players {
		member := string(player)
		score, err := table.Score(scoreWatch, player)
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		if score != d.Watch[member].Total {
			return invalidData("%s's watch roll is %d, and the game scores %d", member, d.Watch[member].Total, score)
		}
		if allowed && cheat.UsesPerHand > 0 {
			left, err := table.Score(usesScore(cheat.Name), player)
			if err != nil {
				return fmt.Errorf("tableplay: %w", err)
			}
			if turns := d.Turns[member]; turns != cheat.UsesPerHand-left {
				return invalidData("%s has turned %d times, and the game has %d of %d uses left", member, turns, left, cheat.UsesPerHand)
			}
		}
	}

	return nil
}

// load copies data and loads its table; the load error is returned wrapped.
func load(data SittingData) (*work, error) {
	d := cloneData(data)
	table, err := openTable(d)
	if err != nil {
		return nil, err
	}
	return &work{data: d, table: table}, nil
}

// save writes the table back into the copy and returns it.
func (w *work) save() SittingData {
	if !w.handOpen() {
		// no hand is open, so nothing is under the cup, watched or turned.
		w.data.Cup = nil
		w.data.Watch = nil
		w.data.WatchRolls = nil
		w.data.Turns = nil
	}
	w.data.Play = w.table.ToDataBetweenHands()
	return w.data
}

// handOpen reports whether a hand is open.
func (w *work) handOpen() bool {
	_, err := w.table.Hand()
	return err == nil
}

// hand is the open hand, or ErrNoHand.
func (w *work) hand() (*handplay.HandView, error) {
	hand, err := w.table.Hand()
	if errors.Is(err, handplay.ErrNotNow) {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}

	return hand, nil
}

// passButton passes the button to the next seat in table order, and says so.
func (w *work) passButton() handplay.Event {
	at := slices.Index(w.data.Seats, w.data.Button)
	w.data.Button = w.data.Seats[(at+1)%len(w.data.Seats)]

	return handplay.Event{Kind: eventButtonMoved, Seat: w.data.Button}
}

// fold folds a seat out of the open hand through the game, and passes the
// button when that voids the hand, as the table has always done.
func (w *work) fold(member string) ([]handplay.Event, error) {
	out, err := w.table.Fold(&handplay.FoldInput{Player: core.EntityID(member)})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	events := out.Events
	if slices.ContainsFunc(events, func(e handplay.Event) bool { return e.Kind == handplay.HandVoided }) {
		events = append(events, w.passButton())
	}

	return events, nil
}

// record maps the game's events to steps, each carrying its own copy of the
// table as it stands after the call that produced them. A voided hand is
// counted before the snapshot is taken.
func (w *work) record(events []handplay.Event, dealer string) error {
	for _, e := range events {
		if e.Kind == handplay.HandVoided {
			w.data.Hands++
			w.data.Results = keepResult(w.data.Results, HandResult{
				Hand: w.data.Hands, Pot: e.Amount, Carry: e.Amount, Voided: true,
			})
		}
	}
	view, err := buildView(w.data, w.table, w.purses, sight{})
	if err != nil {
		return err
	}
	for _, e := range events {
		st, ok := stepFor(e, dealer, w.table)
		if !ok {
			continue
		}
		if e.Kind == handplay.Rolled && w.cupper != "" && string(e.Seat) == w.cupper {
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
	seen, err := buildView(w.data, w.table, w.purses, sight{viewer: w.cupper})
	if err != nil {
		return err
	}
	rolled.Told = []string{w.cupper}
	rolled.View = seen
	cupped := Step{Kind: StepCupped, Seat: w.cupper, View: cloneView(public)}
	for _, seat := range w.data.Seats {
		if string(seat) != w.cupper {
			cupped.Told = append(cupped.Told, string(seat))
		}
	}
	w.steps = append(w.steps, rolled, cupped)

	return nil
}

// seated reports whether member holds a seat.
func (w *work) seated(member string) bool {
	return slices.Contains(w.data.Seats, core.EntityID(member))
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

	// Door is read for each guard's coin, which the steps' views show. Nil is
	// ErrNilInput.
	Door Door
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
	if in == nil || in.Member == "" || in.Door == nil {
		return nil, fmt.Errorf("%w: Sit", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Door); err != nil {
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
	if len(w.data.Seats) >= maxSeats {
		return nil, fmt.Errorf("%w: %d seats taken", ErrTableFull, maxSeats)
	}
	w.data.Seats = append(w.data.Seats, core.EntityID(in.Member))
	sat := []handplay.Event{{Kind: eventSeatTaken, Seat: core.EntityID(in.Member)}}
	if len(w.data.Seats) == 1 {
		w.data.Button = core.EntityID(in.Member)
		sat = append(sat, handplay.Event{Kind: eventButtonMoved, Seat: w.data.Button})
	}
	if err := w.record(sat, ""); err != nil {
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

	// Door takes every coin and every use the verb pays, and says paid or
	// refused. Nil is ErrNilInput: this verb can pay or pay out.
	Door Door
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
	if in == nil || in.Member == "" || in.Roller == nil || in.Door == nil {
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
	if err := w.begin(ctx, in.Door); err != nil {
		return nil, err
	}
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
	var events []handplay.Event
	if hand, err := w.table.Hand(); err == nil &&
		slices.ContainsFunc(hand.Seats, func(s handplay.SeatView) bool { return string(s.Seat) == member }) {
		if events, err = w.fold(member); err != nil {
			return err
		}
	}
	at := slices.Index(w.data.Seats, core.EntityID(member))
	w.data.Seats = slices.Delete(w.data.Seats, at, at+1)
	events = append(events, handplay.Event{Kind: eventSeatLeft, Seat: core.EntityID(member)})
	if w.data.Button == core.EntityID(member) {
		w.data.Button = ""
		if len(w.data.Seats) > 0 {
			w.data.Button = w.data.Seats[at%len(w.data.Seats)]
		}
		events = append(events, handplay.Event{Kind: eventButtonMoved, Seat: w.data.Button})
	}
	if err := w.record(events, ""); err != nil {
		return err
	}

	return w.finish(ctx, roller, checker)
}

// SitOutInput is the input to SitOut.
type SitOutInput struct {
	Data   SittingData
	Member string
	Out    bool

	// Door is read for each guard's coin, which the steps' views show. Nil is
	// ErrNilInput.
	Door Door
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
func SitOut(ctx context.Context, in *SitOutInput) (*SitOutOutput, error) {
	if in == nil || in.Member == "" || in.Door == nil {
		return nil, fmt.Errorf("%w: SitOut", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Door); err != nil {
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
	view, err := buildView(w.data, w.table, w.purses, sight{})
	if err != nil {
		return nil, err
	}
	w.steps = []Step{{Kind: kind, Seat: in.Member, View: view}}
	return &SitOutOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}
