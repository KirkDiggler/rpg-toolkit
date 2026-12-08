// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"fmt"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// expectDoor is the Door an expectation replays a tableplay verb through: coins
// by member as the scene held them before the move, players' wallets and
// guards' purses alike. It pays and refuses as the session's does, and holds
// each guard's purse as the scene's monster sheets did. A test of the
// session's own door is table_door_test.go; this one only lets a test say
// what tableplay would have made.
type expectDoor struct {
	coins  map[string]int
	guards map[string]bool
}

var _ tableplay.Door = &expectDoor{}

// expectDoorOf is the door over this scene's wallets and guards' purses.
func (s *tableScene) expectDoor() *expectDoor {
	d := &expectDoor{coins: s.coinsOf(), guards: map[string]bool{}}
	for id, copper := range s.purses() {
		d.coins[id] = copper
		d.guards[id] = true
	}

	return d
}

func (d *expectDoor) CanPay(_ context.Context, in *tableplay.PayAsk) (bool, error) {
	return d.coins[in.Member] >= in.Profile.Pools[combat.CoinPool], nil
}

func (d *expectDoor) Pay(_ context.Context, in *tableplay.PayAsk) (*tableplay.Paid, error) {
	owed := in.Profile.Pools[combat.CoinPool]
	if d.coins[in.Member] < owed {
		return &tableplay.Paid{Refused: fmt.Sprintf("%s holds %d, short of %d", in.Member, d.coins[in.Member], owed)}, nil
	}
	d.coins[in.Member] -= owed

	return &tableplay.Paid{}, nil
}

func (d *expectDoor) Holds(_ context.Context, in *tableplay.HoldsAsk) (*tableplay.Holdings, error) {
	out := &tableplay.Holdings{Coin: map[string]int{}}
	for _, member := range in.Members {
		if d.guards[member] {
			out.Coin[member] = d.coins[member]
		}
	}

	return out, nil
}

// purses is each guard's coin, in copper, from his monster sheet in the stored
// session.
func (s *tableScene) purses() map[string]int {
	out := map[string]int{}
	for _, seat := range s.sitting().Settings.Seats {
		out[seat.Member] = s.purse(seat.Member)
	}

	return out
}

// purse is one guard's coin, in copper, from his monster sheet in the stored
// session.
func (s *tableScene) purse(guard string) int {
	s.t.Helper()
	for _, npc := range s.sess.byID["sess"].NPCs {
		if npc.ID == guard {
			return npc.Wallet.Copper
		}
	}
	s.t.Fatalf("no monster sheet for %q", guard)

	return 0
}

// viewFor is the table as tableplay shows it to a member, with each guard's
// purse as his sheet holds it: what a player is returned.
func (s *tableScene) viewFor(member string) tableplay.View {
	s.t.Helper()
	view, err := tableplay.ViewFor(s.sitting(), member)
	require.NoError(s.t, err)
	purses := s.purses()
	for i := range view.Seats {
		if view.Seats[i].Guard {
			view.Seats[i].Purse = purses[view.Seats[i].Member]
		}
	}

	return view
}
