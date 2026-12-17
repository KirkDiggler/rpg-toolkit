// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// The table tools act on a table from outside a seat. They hold no opinion
// about when they are used, nothing in this package calls them, and no setting
// triggers them: a caller outside the package does. Each conserves coins, emits
// ordinary public steps the whole table sees, and on a refusal returns nothing
// and leaves the caller's data unchanged.

// ToPot is the Fine target that puts the coins into the open hand's pot.
const ToPot = "pot"

// costFine is the cost key a fine is paid under.
const costFine = "fine"

// publicStep puts a step on the story with the public view: every cup hidden.
func (w *work) publicStep(st Step) error { return w.stepFor(st, sight{}) }

// pay pays coins out to a member: a wallet change for a player and for a guard
// alike. The host applies it, so what the table pays out is always a value it
// returns, and no purse is kept here.
func (w *work) pay(member string, amount int) {
	if amount == 0 {
		return
	}
	w.wallets = append(w.wallets, WalletChange{Member: member, Delta: amount})
	w.credit(member, amount)
}

// FoldSeatInput is the input to FoldSeat.
type FoldSeatInput struct {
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

// FoldSeatOutput is the result of FoldSeat.
type FoldSeatOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// FoldSeat folds a seat, a guard's or a player's, out of the open hand from
// outside the seat. Its stake stays in the pot and it stays seated. A cup
// standing on that seat is cleared and its faces are never shown. Then the
// guards play on and a ready hand settles. It returns ErrNilInput (a nil Roller
// included), ErrNoHand, and ErrNotInHand.
func FoldSeat(ctx context.Context, in *FoldSeatInput) (*FoldSeatOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: FoldSeat", ErrNilInput)
	}
	if err := needsChecker(in.Teller, in.Host, "FoldSeat"); err != nil {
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
	hand, err := w.hand()
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(hand.Seats, func(s handplay.SeatView) bool { return string(s.Seat) == in.Member }) {
		return nil, fmt.Errorf("%w: %s", ErrNotInHand, in.Member)
	}
	if w.data.Cup != nil && w.data.Cup.Seat == in.Member {
		w.data.Cup = nil
	}
	folded, err := w.fold(in.Member)
	if err != nil {
		return nil, err
	}
	if err := w.record(folded, ""); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}

	return &FoldSeatOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// UnseatInput is the input to Unseat.
type UnseatInput struct {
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

// UnseatOutput is the result of Unseat.
type UnseatOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// Unseat takes a member, a guard or a player, from the table. In an open hand
// the seat folds first and its stake stays in the pot. A guard's purse stays
// recorded under its member, so coins are conserved, and it is not dealt in
// again. A cup standing on the seat is cleared. Steps: folded, left, button, as
// for Leave. It returns ErrNilInput (a nil Roller included) and ErrNotSeated.
func Unseat(ctx context.Context, in *UnseatInput) (*UnseatOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: Unseat", ErrNilInput)
	}
	if err := needsChecker(in.Teller, in.Host, "Unseat"); err != nil {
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
	if !w.seated(in.Member) {
		return nil, fmt.Errorf("%w: %s", ErrNotSeated, in.Member)
	}
	if err := w.takeOff(ctx, in.Member, in.Roller); err != nil {
		return nil, err
	}

	return &UnseatOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// BarInput is the input to Bar and Unbar.
type BarInput struct {
	Data   SittingData
	Member string

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// BarOutput is the result of Bar.
type BarOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Bar bars a member from sitting. It does not unseat: that is Unseat. Barring
// a member already barred changes nothing and returns no step. Step: barred.
func Bar(ctx context.Context, in *BarInput) (*BarOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Bar", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if slices.Contains(w.data.Barred, in.Member) {
		return &BarOutput{Data: cloneData(in.Data)}, nil
	}
	w.data.Barred = append(w.data.Barred, in.Member)
	sort.Strings(w.data.Barred)
	if err := w.publicStep(Step{Kind: StepBarred, Seat: in.Member}); err != nil {
		return nil, err
	}

	return &BarOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// UnbarOutput is the result of Unbar.
type UnbarOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Unbar lifts a bar. Lifting a bar that is not there changes nothing and
// returns no step. Step: unbarred.
func Unbar(ctx context.Context, in *BarInput) (*UnbarOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Unbar", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	at := slices.Index(w.data.Barred, in.Member)
	if at < 0 {
		return &UnbarOutput{Data: cloneData(in.Data)}, nil
	}
	w.data.Barred = slices.Delete(w.data.Barred, at, at+1)
	if len(w.data.Barred) == 0 {
		w.data.Barred = nil
	}
	if err := w.publicStep(Step{Kind: StepUnbarred, Seat: in.Member}); err != nil {
		return nil, err
	}

	return &UnbarOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// AwardInput is the input to Award.
type AwardInput struct {
	Data   SittingData
	Member string
	Amount int

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// AwardOutput is the result of Award.
type AwardOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Award pays coins from the open hand's pot to a seated member: a wallet change,
// for a guard as for a player. Step: paid, with Amount, the kind a
// settle uses. It returns ErrNilInput, ErrNoHand, ErrBadAmount (below 1, or more
// than the pot holds) and ErrNotSeated.
func Award(ctx context.Context, in *AwardInput) (*AwardOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Award", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	hand, err := w.hand()
	if err != nil {
		return nil, err
	}
	if in.Amount < 1 || in.Amount > hand.Pot {
		return nil, fmt.Errorf("%w: %d from a pot of %d", ErrBadAmount, in.Amount, hand.Pot)
	}
	if !w.seated(in.Member) {
		return nil, fmt.Errorf("%w: %s", ErrNotSeated, in.Member)
	}
	if _, err := w.table.TakeFromPot(&handplay.TakeFromPotInput{Amount: in.Amount}); err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.refuseEndings("Award"); err != nil {
		return nil, err
	}
	w.pay(in.Member, in.Amount)
	if err := w.publicStep(Step{Kind: StepPaid, Seat: in.Member, Amount: in.Amount}); err != nil {
		return nil, err
	}

	return &AwardOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// FineInput is the input to Fine.
type FineInput struct {
	Data   SittingData
	Member string
	Amount int
	To     string

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// FineOutput is the result of Fine.
type FineOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Fine moves coins from a seated member to another seated member, or into the
// open hand's pot when To is ToPot. The member pays through the Door (the key
// "fine"); the payee, a guard or a player, is paid a wallet change. Coins are
// conserved. Step: fined, with
// Seat the member fined, Amount, and Payee. It returns ErrNilInput,
// ErrNotSeated (the member, or a payee that is not seated), ErrBadAmount (below
// 1), ErrNoHand (To is ToPot between hands), and ErrCannotCover when the
// Door says the member cannot pay, and ErrCannotPay when it refuses the payment.
func Fine(ctx context.Context, in *FineInput) (*FineOutput, error) {
	if in == nil || in.Member == "" || in.To == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Fine", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if !w.seated(in.Member) {
		return nil, fmt.Errorf("%w: %s", ErrNotSeated, in.Member)
	}
	if in.Amount < 1 {
		return nil, fmt.Errorf("%w: %d is below 1", ErrBadAmount, in.Amount)
	}
	if in.To == ToPot {
		if _, err := w.hand(); err != nil {
			return nil, err
		}
		if w.table.Rules().PotName() == "" {
			return nil, fmt.Errorf("%w: Fine to the pot: the game names no pot, so there is none to fine into; fine a seat instead", ErrNotOffered)
		}
	} else if !w.seated(in.To) {
		return nil, fmt.Errorf("%w: %s", ErrNotSeated, in.To)
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	can, err := w.canPay(ctx, in.Member, costFine, in.Amount)
	if err != nil {
		return nil, err
	}
	if !can {
		return nil, fmt.Errorf("%w: %s cannot pay %d", ErrCannotCover, in.Member, in.Amount)
	}
	if err := w.payCoin(ctx, in.Member, costFine, in.Amount); err != nil {
		return nil, err
	}
	if in.To == ToPot {
		if _, err := w.table.AddToPot(&handplay.AddToPotInput{Amount: in.Amount}); err != nil {
			return nil, fmt.Errorf("tableplay: %w", err)
		}
		if err := w.refuseEndings("Fine"); err != nil {
			return nil, err
		}
	} else {
		w.pay(in.To, in.Amount)
	}
	if err := w.publicStep(Step{Kind: StepFined, Seat: in.Member, Amount: in.Amount, Payee: in.To}); err != nil {
		return nil, err
	}

	return &FineOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// CallOffInput is the input to CallOff.
type CallOffInput struct {
	Data SittingData

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// CallOffOutput is the result of CallOff.
type CallOffOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// CallOff closes the open hand with no winner and, for a game that names a pot,
// returns the stakes (a game with no pot has none, and no coin moves): every
// seat dealt in, a folded seat included, gets the leaf's share as a wallet
// change (a guard's too), and what is left stays as the carry.
// The hand is counted, and a voided result is kept. A cup standing goes with the
// hand, and its faces are never shown. Steps: called_off, with Amount the coins
// returned, then button. It returns ErrNilInput and ErrNoHand.
func CallOff(ctx context.Context, in *CallOffInput) (*CallOffOutput, error) {
	if in == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: CallOff", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	hand, err := w.hand()
	if err != nil {
		return nil, err
	}
	// THE WATCH A SEAT WAS MARKED FOR IS REFUNDED WITH HIS STAKE: read before the
	// hand ends, from the game's own `watch-marked`, which only a watch rolled at the
	// deal from a mark raises (a watch pressed mid-hand does not).
	var refunded []core.EntityID
	for _, seat := range hand.Seats {
		if n, err := w.table.Score(scoreWatchMarked, seat.Seat); err == nil && n > 0 {
			refunded = append(refunded, seat.Seat)
		}
	}
	called, err := w.table.CallOff(&handplay.CallOffInput{Stake: w.data.Settings.Stake.Copper})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.refuseEndings("CallOff"); err != nil {
		return nil, err
	}
	for _, seat := range refunded {
		if _, err := w.table.AddToSeatScore(&handplay.AddToScoreInput{Player: seat, Score: scoreWatchNext, Amount: 1}); err != nil {
			return nil, fmt.Errorf("tableplay: %w", err)
		}
	}
	for _, r := range called.Returns {
		w.pay(string(r.Seat), r.Amount)
	}
	w.data.Hands++
	closed := HandResult{Hand: w.data.Hands, Pot: hand.Pot, Carry: called.Carry, Voided: true}
	if closed.Scores, err = closingScores(w.data, w.table); err != nil {
		return nil, err
	}
	w.data.Results = keepResult(w.data.Results, closed)
	if err := w.record(append(called.Events, w.passButton()), ""); err != nil {
		return nil, err
	}

	return &CallOffOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// CloseInput is the input to Close and Reopen.
type CloseInput struct {
	Data SittingData

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// CloseOutput is the result of Close.
type CloseOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Close closes the table: Sit and Deal then refuse (ErrTableClosed). It is
// refused with ErrHandOpen while a hand is open: call the hand off or let it
// settle first. Closing a closed table changes nothing and returns no step.
// Step: closed.
func Close(ctx context.Context, in *CloseInput) (*CloseOutput, error) {
	if in == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: Close", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if w.handOpen() {
		return nil, fmt.Errorf("%w", ErrHandOpen)
	}
	if w.data.Closed {
		return &CloseOutput{Data: cloneData(in.Data)}, nil
	}
	w.data.Closed = true
	if err := w.publicStep(Step{Kind: StepClosed}); err != nil {
		return nil, err
	}

	return &CloseOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// ReopenOutput is the result of Reopen.
type ReopenOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Reopen opens a closed table again. Reopening an open table changes nothing
// and returns no step. Step: reopened.
func Reopen(ctx context.Context, in *CloseInput) (*ReopenOutput, error) {
	if in == nil || in.Host == nil {
		return nil, fmt.Errorf("%w: Reopen", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if !w.data.Closed {
		return &ReopenOutput{Data: cloneData(in.Data)}, nil
	}
	w.data.Closed = false
	if err := w.publicStep(Step{Kind: StepReopened}); err != nil {
		return nil, err
	}

	return &ReopenOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}
