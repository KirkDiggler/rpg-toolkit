// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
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

	// usesBefore is the uses a seat had left before the host was asked whether it
	// would take one, read ahead of Would; -1 when none is waiting.
	usesBefore int

	// faults are the changes the host faulted on in this verb, for its output.
	faults []Fault

	// host is what every request the verb makes is asked of; set by begin.
	host Host

	// rolling is the guard whose turn is being played now: a telling to him
	// carries the game's count of his rolls as its `roll` number.
	rolling string

	// at is the host's clock for the verb: it stamps a guard's roll going under
	// his cup. Zero when the verb was handed none.
	at time.Time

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
// ErrInvalidData and the handplay engine's, so a caller that knows either keeps its meaning.
func invalidData(format string, args ...any) error {
	return fmt.Errorf("tableplay: %w: %w: %s", handplay.ErrInvalidData, ErrInvalidData, fmt.Sprintf(format, args...))
}

// openTable loads the game of a sitting and refuses a sitting no verb could
// have produced: one in the old shape, a repeated or empty seat, a button
// that is not seated, a game that does not load, or a record of the hand (the
// watch rolls and the turns) that disagrees with the game's own scores.
func openTable(d SittingData) (*handplay.Table, error) {
	if d.Settings.Game.Authored == nil {
		return nil, invalidData("the sitting is in the old shape, with its game the dice settings and no written game; it is not migrated, and the table is set up again from the site")
	}
	if len(d.Table) > 0 {
		return nil, invalidData("the sitting is in the old shape, with its table under the key %q; it is not migrated", "table")
	}
	if len(d.Purses) > 0 {
		return nil, invalidData("the sitting is in the old shape, with its guards' coin under the key %q; it is not migrated", "purses")
	}
	for key, held := range map[string]json.RawMessage{"watch": d.OldWatch, "turns": d.OldTurns, "turned": d.OldTurned} {
		if len(held) > 0 {
			return nil, invalidData("the sitting is in the old shape, with %s under the key %q; the game's scores are the one record of it now, and it is not migrated", oldRecordWords[key], key)
		}
	}
	// A GAME DEALT BEFORE THE TABLE COUNTED EACH SEAT'S ROLLS holds no `rolls`
	// score, and a guard's go held across moves needs it: it is refused by name.
	// An authored game is its author's, and holds only the scores it defines.
	if d.Play.Game != nil && !d.Settings.Game.pieceless() {
		if _, ok := d.Play.Game.PerPlayer[scoreRolls]; !ok {
			return nil, invalidData("the sitting is in the old shape, with a game dealt before the table counted each seat's rolls (it holds no %q score); the game's scores are the one record of it, and it is not migrated", scoreRolls)
		}
	}
	// A GAME DEALT BEFORE THE TABLE KEPT A MARK TO WATCH THE NEXT HAND holds no
	// `watch-next` score: refused by name too, as the one above (rpg-project#1640).
	if d.Play.Game != nil && !d.Settings.Game.pieceless() {
		if _, ok := d.Play.Game.PerPlayer[scoreWatchNext]; !ok {
			return nil, invalidData("the sitting is in the old shape, with a game dealt before the table kept each seat's mark to watch the next hand (it holds no %q score); the game's scores are the one record of it, and it is not migrated", scoreWatchNext)
		}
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
		return nil, fmt.Errorf("tableplay: %w: %w", ErrInvalidData, err)
	}
	if err := checkRecord(d, table); err != nil {
		return nil, err
	}

	return table, nil
}

// oldRecordWords says what each old key held, for the refusal that names it.
var oldRecordWords = map[string]string{
	"watch":  "its watch rolls",
	"turns":  "its count of turns",
	"turned": "its list of the seats that turned",
}

// checkRecord requires the hand's own record to be the hand's: a cup is the
// table's only while a hand is open. Who watched and who cheated is the game's
// scores and nothing else, so nothing here compares them.
func checkRecord(d SittingData, table *handplay.Table) error {
	if (d.Play.Board == nil || d.Play.Game == nil) && d.Cup != nil {
		return invalidData("a cup is recorded, and no hand is open")
	}
	// WatchRolls is the working of a roll and nothing more: the game says who
	// watched. A working for a seat that has not, and (where a cheat's Worsen
	// would need one) a watch with no working, are refused.
	for member := range d.WatchRolls {
		if !watching(table, member) {
			return invalidData("%s has a watch working in watch_rolls, and the game has not made their watch", member)
		}
	}
	if len(allowedCheats(d.Settings, table.Rules())) > 0 && d.Play.Game != nil {
		for _, player := range d.Play.Game.Players {
			if _, held := d.WatchRolls[string(player)]; !held && watching(table, string(player)) {
				return invalidData("the game made %s's watch, and watch_rolls holds no working for a Worsen", player)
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
	return &work{data: d, table: table, usesBefore: -1}, nil
}

// save writes the table back into the copy and returns it.
func (w *work) save() SittingData {
	// A HAND THAT HAS ENDED seats every table seat at the game, so a seat taken
	// while it was open (and so not seated by Sit) holds his scores, and may mark
	// his watch for the next hand, without waiting for someone else to sit. Nothing
	// is seated before a game exists (the first Sit makes it). A seating that fails
	// leaves him unseated, as before this was done: he is then not offered Watch.
	if !w.handOpen() {
		_ = w.seatTable(false)
	}
	if !w.handOpen() {
		// no hand is open, so nothing is under the cup, watched or turned.
		w.data.Cup = nil
		w.data.WatchRolls = nil
	}
	w.data.Play = w.table.ToDataBetweenHands()
	return w.data
}

// seatTable seats every table seat at the game with no hand open, in seat order.
// With create false it does nothing before a game exists.
func (w *work) seatTable(create bool) error {
	if _, err := w.table.Next(); err != nil && !create {
		return nil
	}
	for _, seat := range w.data.Seats {
		if _, err := w.table.Seat(&handplay.SeatInput{Player: seat}); err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
	}

	return nil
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
	at := slices.Index(w.data.Seats, w.data.Button) // -1 when nobody holds it: the first seat takes it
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
	// the button passes when the hand is voided, unless the leaver is the only seat:
	// the table is about to be empty, and no seat is left to take it
	if len(w.data.Seats) > 1 && slices.ContainsFunc(events, func(e handplay.Event) bool { return e.Kind == handplay.HandVoided }) {
		events = append(events, w.passButton())
	}

	return events, nil
}

// record maps the game's events to steps, each carrying its own copy of the
// table as it stands after the call that produced them. A voided hand is
// counted before the snapshot is taken.
func (w *work) record(events []handplay.Event, dealer string) error {
	for _, e := range events {
		if e.Kind == handplay.HandClosed {
			w.data.Hands++
			closed := HandResult{Hand: w.data.Hands}
			var err error
			if closed.Scores, err = closingScores(w.data, w.table); err != nil {
				return err
			}
			w.data.Results = keepResult(w.data.Results, closed)
			events = append(slices.Clone(events), w.passButton())
		}
		if e.Kind == handplay.HandVoided {
			w.data.Hands++
			voided := HandResult{Hand: w.data.Hands, Pot: e.Amount, Carry: e.Amount, Voided: true}
			var err error
			if voided.Scores, err = closingScores(w.data, w.table); err != nil {
				return err
			}
			w.data.Results = keepResult(w.data.Results, voided)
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

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// SitOutput is the result of Sit.
type SitOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Sit seats a player at the next seat. It is allowed while a hand is open; the
// new seat is not in that hand. With no hand open he is also seated at the game
// (every seat is, in seat order), so he may mark his watch before his first deal.
// It returns ErrNilInput, ErrAlreadySeated when
// the member holds a seat (a guard's included), and ErrTableFull when eight
// seats are taken. Steps: sat.
func Sit(ctx context.Context, in *SitInput) (*SitOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Sit", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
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
	// SEATED AT THE GAME TOO when no hand is open, so he holds his scores (a mark
	// to watch) before his first deal. Every table seat is seated, in seat order
	// (the guards' first; a seat the game holds is a no-op), so the game's `seated`
	// list and per-player scores also hold seats that the first deal does not deal
	// into (one sitting out, one with no coin, one who sat and left): the game
	// cannot unseat. What a player sees and the order of play do not move. Mid-hand
	// a Sit seats him at the game when that hand ends (see [work.save]).
	if !w.handOpen() {
		if err := w.seatTable(true); err != nil {
			return nil, err
		}
	}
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

	// At is the verb's time on the host's own clock, which stamps the cup of a
	// guard whose roll this verb puts down (he waits his beat there, like a
	// player). THE HOST MUST SET IT; a value a client sent is never read. Zero is
	// legal.
	At time.Time

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers, and every guard keeps the
	// best two.
	Teller Teller

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// LeaveOutput is the result of Leave.
type LeaveOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// Leave takes a player from the table. Mid-hand the player folds first and the
// stake stays in the pot; no wallet change is made for it. Steps follow the
// leaf's order: folded, then turn when the hand goes on, then left, then
// button when the leaver held it. Then, when a guard has the turn, his roll goes under his cup and waits ([PlayOn]), and a ready hand
// settles. It returns ErrNilInput (a nil Roller included), ErrNotSeated, and
// ErrGuardSeat for a guard's seat.
func Leave(ctx context.Context, in *LeaveInput) (*LeaveOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: Leave", ErrNilInput)
	}
	if err := needsChecker(in.Teller, in.Host, "Leave"); err != nil {
		return nil, err
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	w.at = in.At
	w.teller = in.Teller
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if err := w.takeOff(ctx, in.Member, in.Roller); err != nil {
		return nil, err
	}
	return &LeaveOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// takeOff takes a seat from the table: it folds first when the seat is in the
// open hand, clears the seat's cup and sitting-out mark, then the guards play
// on and a ready hand settles. A guard's purse stays recorded under its member.
func (w *work) takeOff(ctx context.Context, member string, roller Roller) error {
	if w.data.Cup != nil && w.data.Cup.Seat == member {
		w.data.Cup = nil
	}
	if i := slices.Index(w.data.SittingOut, member); i >= 0 {
		w.data.SittingOut = slices.Delete(w.data.SittingOut, i, i+1)
		if len(w.data.SittingOut) == 0 {
			w.data.SittingOut = nil
		}
	}
	// A PLAYER WHO LEAVES LOSES HIS MARK to watch the next hand: sitting again, he
	// is not marked.
	if held, ok := w.watchNext(member); ok && held > 0 {
		if _, err := w.table.AddToSeatScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: scoreWatchNext, Amount: -held}); err != nil {
			return fmt.Errorf("tableplay: %w", err)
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
		if len(w.data.Seats) > 0 { // a seat takes it; with none left nobody holds it
			w.data.Button = w.data.Seats[at%len(w.data.Seats)]
			events = append(events, handplay.Event{Kind: eventButtonMoved, Seat: w.data.Button})
		}
	}
	if err := w.record(events, ""); err != nil {
		return err
	}

	return w.finish(ctx, roller)
}

// SitOutInput is the input to SitOut.
type SitOutInput struct {
	Data   SittingData
	Member string
	Out    bool

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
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
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: SitOut", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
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
