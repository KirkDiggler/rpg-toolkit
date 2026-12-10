// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// coinProfile is the cost of an amount of copper.
func coinProfile(copper int) *combat.SpendProfile {
	return &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{combat.CoinPool: copper}}
}

// payRequest is a pay request: the cost's key as the game calls it, and the cost
// as the rulebook writes it, with the pools the game owns when the payment is
// made from them.
func (w *work) payRequest(member, key string, profile *combat.SpendProfile, budget combat.PoolSource) (*Request, error) {
	raw, err := json.Marshal(profile)
	if err != nil {
		return nil, fmt.Errorf("tableplay: the cost of %s: %w", key, err)
	}
	r, err := w.req(KindPay, member, payBody{Key: key, Profile: raw})
	if err != nil {
		return nil, err
	}
	r.Budget = budget

	return r, nil
}

// canPay asks the host whether it would take a coin payment from a member,
// wrapping its error.
func (w *work) canPay(ctx context.Context, member, key string, copper int) (bool, error) {
	r, err := w.payRequest(member, key, coinProfile(copper), nil)
	if err != nil {
		return false, err
	}
	v, err := w.host.Would(ctx, r)
	if err != nil {
		return false, fmt.Errorf("tableplay: %s can pay %s: %w", member, key, err)
	}
	if v == nil {
		return false, fmt.Errorf("tableplay: %s can pay %s: the host answered nothing", member, key)
	}

	return v.Refused == "", nil
}

// payCoin takes coin from a member through the host. A refusal is
// ErrCannotPay wrapping the host's reason.
func (w *work) payCoin(ctx context.Context, member, key string, copper int) error {
	r, err := w.payRequest(member, key, coinProfile(copper), nil)
	if err != nil {
		return err
	}
	paid, err := w.host.Do(ctx, r)
	if err != nil {
		return fmt.Errorf("tableplay: %s pays %s: %w", member, key, err)
	}
	if paid == nil {
		return fmt.Errorf("tableplay: %s pays %s: the Door answered nothing", member, key)
	}
	if paid.Refused != "" {
		return fmt.Errorf("%w: %s's %s: %s", ErrCannotPay, member, key, paid.Refused)
	}
	w.credit(member, -copper)

	return nil
}

// gameBudget is the hand's own `<name>-uses` score as a [combat.PoolSource]:
// the pool a cheat's use is paid from. It owns that one pool and no other.
type gameBudget struct {
	w      *work
	player core.EntityID
	key    coreResources.ResourceKey
	// err is the first failure of a spend, for the verb to end with: SpendPool
	// returns none.
	err error
}

// HasPool is true only for the cheat's own uses.
func (b *gameBudget) HasPool(key coreResources.ResourceKey) bool { return key == b.key }

// PoolLeft is the uses the player has left this hand.
func (b *gameBudget) PoolLeft(key coreResources.ResourceKey) int {
	if key != b.key {
		return 0
	}
	left, err := b.w.table.Score(string(b.key), b.player)
	if err != nil {
		b.err = err
		return 0
	}

	return left
}

// SpendPool lowers the score by n through the game's own Add.
func (b *gameBudget) SpendPool(key coreResources.ResourceKey, n int) {
	if key != b.key {
		return
	}
	if _, err := b.w.table.AddToScore(&handplay.AddToScoreInput{Player: b.player, Score: string(b.key), Amount: -n}); err != nil {
		b.err = err
	}
}

// usesOf is how many uses a seat holds of the move at the start of a hand: the
// start of the game's own `<name>-uses` score, which is what the move's rules
// were built with (rulesOf is the one place a cheat's limit is read). 0 when the
// game holds no such score: the move is not paid for and has no limit.
func (w *work) usesOf(move string) int {
	name := usesScore(move)
	for _, def := range w.table.ScoreDefs() {
		if def.Name == name {
			return def.Start
		}
	}

	return 0
}

// useRequest is the payment of one use of a cheat: its own `<name>-uses` pool,
// one point, with the game's budget to spend it from.
func (w *work) useRequest(member string, cheat TurnMove) (*Request, *gameBudget, error) {
	key := coreResources.ResourceKey(usesScore(cheat.Name))
	budget := &gameBudget{w: w, player: core.EntityID(member), key: key}
	r, err := w.payRequest(member, cheat.Name,
		&combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{key: 1}}, budget)

	return r, budget, err
}

// doorWontPay is why a cheat was not made: the Door said, before any piece
// moved, that it would not pay the use. It is ErrCannotPay to a player's verb;
// a guard's caller makes no turn of it.
type doorWontPay struct{ member, cheat string }

func (e *doorWontPay) Error() string {
	return fmt.Sprintf("%s: the Door will not pay %s a use of %s", ErrCannotPay.Error(), e.member, e.cheat)
}

func (e *doorWontPay) Unwrap() error { return ErrCannotPay }

// canPayUse asks the Door whether it would pay one use of a cheat, before any
// piece moves. A cheat with no limit costs nothing and is always paid for.
func (w *work) canPayUse(ctx context.Context, member string, cheat TurnMove) (bool, error) {
	if w.usesOf(cheat.Name) <= 0 {
		return true, nil
	}
	ask, budget, err := w.useRequest(member, cheat)
	if err != nil {
		return false, err
	}
	// THE COUNT IS READ BEFORE THE HOST IS EVEN ASKED, so a host that spends the
	// budget while it is only asked "would you?" is counted when it is asked to do it.
	w.usesBefore = budget.PoolLeft(budget.key)
	v, err := w.host.Would(ctx, ask)
	if err != nil {
		return false, fmt.Errorf("tableplay: %s can pay a use of %s: %w", member, cheat.Name, err)
	}
	if budget.err != nil {
		return false, fmt.Errorf("tableplay: %w", budget.err)
	}
	if v == nil {
		return false, fmt.Errorf("tableplay: %s can pay a use of %s: the host answered nothing", member, cheat.Name)
	}

	return v.Refused == "", nil
}

// payUse pays one use of a cheat through the Door, from the game's own budget,
// after the game has offered the move and before the skill is rolled. A cheat
// with no limit costs nothing. The Door spends the use itself, and the table
// checks that it did, exactly once: a Door that answers paid and leaves the
// budget alone would leave the record of turns and the game's score
// disagreeing. A refusal is ErrCannotPay wrapping the host's reason.
func (w *work) payUse(ctx context.Context, member string, cheat TurnMove) error {
	if w.usesOf(cheat.Name) <= 0 {
		return nil
	}
	ask, budget, err := w.useRequest(member, cheat)
	if err != nil {
		return err
	}
	key := budget.key
	before := budget.PoolLeft(key)
	if w.usesBefore >= 0 {
		before, w.usesBefore = w.usesBefore, -1 // the count read ahead of Would
	}
	paid, err := w.host.Do(ctx, ask)
	if err != nil {
		return fmt.Errorf("tableplay: %s pays a use of %s: %w", member, cheat.Name, err)
	}
	if budget.err != nil {
		return fmt.Errorf("tableplay: %w", budget.err)
	}
	if paid == nil {
		return fmt.Errorf("tableplay: %s pays a use of %s: the Door answered nothing", member, cheat.Name)
	}
	if paid.Refused != "" {
		return fmt.Errorf("%w: %s's use of %s: %s", ErrCannotPay, member, cheat.Name, paid.Refused)
	}
	if after := budget.PoolLeft(key); after != before-1 {
		return fmt.Errorf("tableplay: the Door took %d uses of %s from %s, not one", before-after, cheat.Name, member)
	}

	return nil
}

// begin readies a verb: it hands the work its host and reads each guard's coin
// from it, once. The coin is followed through the verb in w.purses, shown in the
// steps' views, and never saved. A host handed in as a Host (not built from the
// old seams) must answer every kind the table asks and the game names, or the
// verb is ErrBadSettings naming the kind.
func (w *work) begin(ctx context.Context, host Host) error {
	w.host = host
	if err := checkKinds(w.data.Settings, w.table.Rules(), host); err != nil {
		return err
	}
	w.purses = make(map[string]int, len(w.data.Settings.Seats))
	for _, seat := range w.data.Settings.Seats {
		r, err := w.req(KindCoinHeld, seat.Member, nil)
		if err != nil {
			return err
		}
		held, err := host.Read(ctx, r)
		if err != nil {
			return fmt.Errorf("tableplay: reading what the Door holds: %w", err)
		}
		if held == nil {
			return fmt.Errorf("tableplay: reading what the Door holds: the Door answered nothing")
		}
		w.purses[seat.Member] = held.Total
	}

	return nil
}

// credit moves a guard's purse as the verb pays into it, and a debit is a
// negative amount; a player has no purse.
func (w *work) credit(member string, amount int) {
	if isGuard(w.data.Settings, member) {
		w.purses[member] += amount
	}
}
