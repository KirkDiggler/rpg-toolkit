// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// doorCall is one thing the table asked its Door, as the Door saw it.
type doorCall struct {
	Op     string // "can" or "pay"
	Member string
	Key    string
	Pools  map[resources.ResourceKey]int
	// Budget is whether the ask carried a budget, and BudgetHas whether that
	// budget owned the first pool asked. Left and After are what the budget
	// read before the Door paid and after it did.
	Budget    bool
	BudgetHas bool
	Left      int
	After     int
}

// testDoor is the pass-through Door of the tests: the host's wallets and one
// purse per guard, a record of every ask, and the levers a test pulls to make
// it refuse or fail. It pays the way the old table did: a player's coin is a
// wallet change, a guard's coin leaves its purse.
type testDoor struct {
	wallets map[string]int
	purses  map[string]int
	guards  map[string]bool
	// open is a Door whose coin never runs out: for a test that is not about
	// coins.
	open bool

	log     []doorCall
	charges []tableplay.WalletChange

	cannot map[string]bool   // member -> CanPay answers false
	refuse map[string]string // member -> Pay is refused with this reason
	err    error             // every CanPay and Pay fails with it
	// provisional is the Door's contract: a Pay is held until the host says the
	// verb returned without error (commit), and dropped when it did not (discard).
	provisional bool
	pending     []func()

	// holdsErr makes Holds fail.
	holdsErr error
	// refuseKey refuses a Pay whose Key is this one, whoever asks.
	refuseKey string
	// cannotKey makes CanPay false for a Key, whoever asks.
	cannotKey map[string]bool
}

// openDoor is a Door that pays anything and spends any budget asked of it.
func openDoor() *testDoor { return &testDoor{open: true} }

// doorFor is the host's Door for a sitting's settings: a purse per guard from
// the settings, and the wallets given for the players. A player the wallets do
// not name cannot pay.
func doorFor(data tableplay.SittingData, wallets map[string]int) *testDoor {
	d := &testDoor{wallets: map[string]int{}, purses: map[string]int{}, guards: map[string]bool{}}
	for _, seat := range data.Settings.Seats {
		d.guards[seat.Member] = true
		d.purses[seat.Member] = seat.Purse.Copper
	}
	for member, coins := range wallets {
		if !d.guards[member] {
			d.wallets[member] = coins
		}
	}
	return d
}

func (d *testDoor) coin(member string) (int, bool) {
	if d.open {
		return 1 << 40, true
	}
	if d.guards[member] {
		return d.purses[member], true
	}
	coins, ok := d.wallets[member]
	return coins, ok && coins >= 0
}

func (d *testDoor) CanPay(_ context.Context, in *tableplay.PayAsk) (bool, error) {
	call := d.note("can", in)
	d.log = append(d.log, call)
	if d.err != nil {
		return false, d.err
	}
	if d.cannot[in.Member] || d.cannotKey[in.Key] {
		return false, nil
	}
	if want := in.Profile.Pools[combat.CoinPool]; want > 0 {
		have, ok := d.coin(in.Member)
		return ok && have >= want, nil
	}
	for key, n := range in.Profile.Pools {
		if in.Budget != nil && in.Budget.HasPool(key) {
			return in.Budget.PoolLeft(key) >= n, nil
		}
	}
	return true, nil
}

func (d *testDoor) Pay(_ context.Context, in *tableplay.PayAsk) (*tableplay.Paid, error) {
	call := d.note("pay", in)
	defer func() { d.log = append(d.log, call) }()
	if d.err != nil {
		return nil, d.err
	}
	if why, ok := d.refuse[in.Member]; ok {
		return &tableplay.Paid{Refused: why}, nil
	}
	if d.refuseKey != "" && d.refuseKey == in.Key {
		return &tableplay.Paid{Refused: "the door is shut for " + in.Key}, nil
	}
	if want := in.Profile.Pools[combat.CoinPool]; want > 0 {
		have, ok := d.coin(in.Member)
		if !ok || have < want {
			return &tableplay.Paid{Refused: fmt.Sprintf("%s holds %d, and %d is asked", in.Member, have, want)}, nil
		}
		take := func() {
			switch {
			case d.guards[in.Member]:
				if !d.open {
					d.purses[in.Member] -= want
				}
			default:
				if !d.open {
					d.wallets[in.Member] -= want
				}
				d.charges = append(d.charges, tableplay.WalletChange{Member: in.Member, Delta: -want})
			}
		}
		if d.provisional {
			d.pending = append(d.pending, take)
		} else {
			take()
		}
		return &tableplay.Paid{}, nil
	}
	for key, n := range in.Profile.Pools {
		if in.Budget != nil && in.Budget.HasPool(key) {
			if in.Budget.PoolLeft(key) < n {
				return &tableplay.Paid{Refused: fmt.Sprintf("no %s left", key)}, nil
			}
			in.Budget.SpendPool(key, n)
			call.After = in.Budget.PoolLeft(key)
		}
	}
	return &tableplay.Paid{}, nil
}

// note is the call as the Door saw it, with what the budget read before the
// Door acted.
func (d *testDoor) note(op string, in *tableplay.PayAsk) doorCall {
	c := doorCall{Op: op, Member: in.Member, Key: in.Key, Pools: map[resources.ResourceKey]int{}}
	if in.Profile != nil {
		for k, v := range in.Profile.Pools {
			c.Pools[k] = v
		}
	}
	c.Budget = in.Budget != nil
	for key := range c.Pools {
		if c.Budget && in.Budget.HasPool(key) {
			c.BudgetHas = true
			c.Left = in.Budget.PoolLeft(key)
			c.After = c.Left
		}
	}
	return c
}

// with is the wallet changes of a verb as the host sees them: the charges the
// Door made since the last time this was asked, then the changes the table
// returned (its payouts), and applies the payouts to the guards' purses.
func (d *testDoor) with(payouts []tableplay.WalletChange) []tableplay.WalletChange {
	out := append(slices.Clone(d.charges), payouts...)
	d.charges = nil
	d.apply(payouts)
	return out
}

// apply is the host applying a verb's payouts: a guard's goes into its purse, a
// player's into its wallet.
func (d *testDoor) apply(payouts []tableplay.WalletChange) {
	for _, c := range payouts {
		switch {
		case d.open:
		case d.guards[c.Member]:
			d.purses[c.Member] += c.Delta
		default:
			d.wallets[c.Member] += c.Delta
		}
	}
}

// held is every coin the Door's purses hold.
func (d *testDoor) held() int {
	n := 0
	for _, p := range d.purses {
		n += p
	}
	return n
}

// asks is the log as short words, "can guard-a stake 20" and "pay ana stake 20".
func (d *testDoor) asks() []string {
	var out []string
	for _, c := range d.log {
		var pools []string
		for k, v := range c.Pools {
			pools = append(pools, fmt.Sprintf("%s=%d", k, v))
		}
		slices.Sort(pools)
		out = append(out, fmt.Sprintf("%s %s %s %s", c.Op, c.Member, c.Key, strings.Join(pools, ",")))
	}
	return out
}

// net is the sum of the wallet changes that landed in PLAYERS' wallets: a
// guard's change goes to its purse, which the Door holds.
func (d *testDoor) net(changes []tableplay.WalletChange) int {
	n := 0
	for _, c := range changes {
		if !d.guards[c.Member] {
			n += c.Delta
		}
	}
	return n
}

// world is every coin the table's world holds besides the players' wallets:
// the guards' purses at the Door, the carry and the open pot.
func (d *testDoor) world(data tableplay.SittingData) int {
	n := mustView(data).Carry + d.held()
	if h := mustView(data).Hand; h != nil {
		n += h.Pot
	}
	return n
}

// Holds is the Door's coin for the members asked of: a guard's purse, a
// player's wallet when it has one.
func (d *testDoor) Holds(_ context.Context, in *tableplay.HoldsAsk) (*tableplay.Holdings, error) {
	if d.holdsErr != nil {
		return nil, d.holdsErr
	}
	out := &tableplay.Holdings{Coin: map[string]int{}}
	for _, member := range in.Members {
		if coins, ok := d.coin(member); ok && !d.open {
			out.Coin[member] = coins
		}
	}
	return out, nil
}

// commit is the host applying what the Door took, after a verb that returned
// without error.
func (d *testDoor) commit() {
	for _, take := range d.pending {
		take()
	}
	d.pending = nil
}

// discard is the host dropping what the Door took, after a verb that failed.
func (d *testDoor) discard() { d.pending = nil }
