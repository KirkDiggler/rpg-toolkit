// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// Roller is the one die source a verb rolls with.
type Roller interface {
	RollN(ctx context.Context, count, size int) ([]int, error)
}

// DealInput is the input to Deal. Wallets is every seated player's current
// coins in copper.
type DealInput struct {
	Data    SittingData
	Member  string
	Wallets map[string]int
	Roller  Roller
}

// DealOutput is the result of Deal.
type DealOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Deal opens the next hand for any seated player. Dealt in, in table order:
// every guard whose purse covers the stake, and every player not sitting out
// whose wallet covers it. The stake is taken: a WalletChange of minus the
// stake per player, the purse reduced per guard. Steps: dealt, turn, then the
// guards play on.
//
// It returns ErrNilInput (a nil Roller included), ErrHandOpen, ErrNotSeated,
// ErrGuardSeat, ErrCannotCover when a player not sitting out has no wallet
// entry or a negative one or when the dealer is not dealt in, and
// ErrNotEnoughSeats when fewer than two seats are dealt in. A roller error is
// returned wrapped.
func Deal(ctx context.Context, in *DealInput) (*DealOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil {
		return nil, fmt.Errorf("%w: Deal", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if _, err := w.table.Hand(); err == nil {
		return nil, fmt.Errorf("%w", ErrHandOpen)
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	stake := w.data.Settings.Stake.Copper
	var in2 []core.EntityID
	dealerIn := false
	for _, seat := range w.data.Table.Seats {
		member := string(seat)
		dealt := false
		switch {
		case isGuard(w.data.Settings, member):
			dealt = w.data.Purses[member] >= stake
		case slices.Contains(w.data.SittingOut, member):
		default:
			coins, ok := in.Wallets[member]
			if !ok || coins < 0 {
				return nil, fmt.Errorf("%w: %s has no coins to read", ErrCannotCover, member)
			}
			dealt = coins >= stake
		}
		if dealt {
			in2 = append(in2, seat)
			dealerIn = dealerIn || member == in.Member
		}
	}
	if !dealerIn {
		return nil, fmt.Errorf("%w: dealer %s is not dealt in", ErrCannotCover, in.Member)
	}
	if len(in2) < 2 {
		return nil, fmt.Errorf("%w: %d dealt in", ErrNotEnoughSeats, len(in2))
	}
	for _, seat := range in2 {
		member := string(seat)
		if isGuard(w.data.Settings, member) {
			w.data.Purses[member] -= stake
		} else {
			w.wallets = append(w.wallets, WalletChange{Member: member, Delta: -stake})
		}
	}
	opened, err := w.table.OpenHand(&tablegame.OpenHandInput{Stake: stake, In: in2})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.record(opened.Milestones, in.Member, nil); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}
	return &DealOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// RollInput is the input to Roll.
type RollInput struct {
	Data   SittingData
	Member string
	Roller Roller
}

// RollOutput is the result of Roll.
type RollOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Roll rolls the active player's unkept dice. A roll never ends a turn, so no
// guard plays on. It returns ErrNilInput (a nil Roller included), ErrNotSeated,
// ErrGuardSeat, ErrNoHand between hands, ErrNotYourTurn unless the member is
// the hand's active seat, and the leaf's ErrMustKeep wrapped, returned before the roller is asked when faces
// are already showing. Steps: rolled.
func Roll(ctx context.Context, in *RollInput) (*RollOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil {
		return nil, fmt.Errorf("%w: Roll", ErrNilInput)
	}
	w, hand, err := loadForPlay(in.Data, in.Member)
	if err != nil {
		return nil, err
	}
	kept := 0
	for _, hs := range hand.Seats {
		if string(hs.Seat) == in.Member {
			kept = len(hs.Kept)
			if len(hs.Rolled) > 0 {
				// a refused act rolls nothing: the faces are showing, so keep first.
				return nil, fmt.Errorf("tableplay: %w", tablegame.ErrMustKeep)
			}
		}
	}
	rules := w.data.Settings.Game.Rules
	faces, err := in.Roller.RollN(ctx, rules.Dice-kept, rules.Sides)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %s rolls: %w", in.Member, err)
	}
	rolled, err := w.table.Roll(&tablegame.RollInput{Seat: core.EntityID(in.Member), Faces: faces})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.record(rolled.Milestones, "", nil); err != nil {
		return nil, err
	}
	return &RollOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// KeepInput is the input to Keep. Picks index the faces showing.
type KeepInput struct {
	Data   SittingData
	Member string
	Picks  []int
	Roller Roller
}

// KeepOutput is the result of Keep.
type KeepOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Keep keeps dice from the active player's roll. Steps: kept, then turn; then
// the guards play on; then a ready hand settles: paid per winner in play
// order, settled, button. It returns ErrNilInput (a nil Roller included),
// ErrNotSeated, ErrGuardSeat, ErrNoHand, ErrNotYourTurn, and the leaf's
// ErrMustRoll, ErrBadPick and ErrKeepTooFew wrapped.
func Keep(ctx context.Context, in *KeepInput) (*KeepOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil {
		return nil, fmt.Errorf("%w: Keep", ErrNilInput)
	}
	w, _, err := loadForPlay(in.Data, in.Member)
	if err != nil {
		return nil, err
	}
	keep, err := w.table.Keep(&tablegame.KeepInput{Seat: core.EntityID(in.Member), Picks: in.Picks})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if err := w.record(keep.Milestones, "", keep); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}
	return &KeepOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// loadForPlay is the start of Roll and Keep: load, the seat checks, an open
// hand, and the member being the active seat.
func loadForPlay(data SittingData, member string) (*work, *tablegame.HandView, error) {
	w, err := load(data)
	if err != nil {
		return nil, nil, err
	}
	if err := w.refuseSeat(member); err != nil {
		return nil, nil, err
	}
	hand, err := w.table.Hand()
	if errors.Is(err, tablegame.ErrNoHand) {
		return nil, nil, fmt.Errorf("%w", ErrNoHand)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("tableplay: %w", err)
	}
	if string(hand.Active) != member {
		return nil, nil, fmt.Errorf("%w: %s", ErrNotYourTurn, member)
	}
	return w, hand, nil
}
