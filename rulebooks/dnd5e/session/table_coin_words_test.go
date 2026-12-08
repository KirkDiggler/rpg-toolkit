// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_coin_words_test.go is rpg-project#1631 (S8b): a player short of a
// stake is told how far short, in the coin a wallet shows, through the verb. A
// refusal is proven by its reason on a fresh request: the same move succeeds
// when the cause is absent.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// dealerWith is a scene in which alice and bob sit, alice holds copper coin
// and the mess hall's stake is stake (the site's own when stake is empty).
func dealerWith(t *testing.T, copper int, stake string) *tableScene {
	t.Helper()
	var pairs []string
	if stake != "" {
		pairs = []string{`stake: "2 sp"`, `stake: "` + stake + `"`}
	}
	s, err := launchTableScene(t, 1000, pairs...)
	require.NoError(t, err)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.chars.byID["alice"].Wallet.Copper = copper

	return s
}

func TestAShortStakeIsRefusedInCoin(t *testing.T) {
	// POSITIVE FIRST: a dealer holding exactly the stake is dealt in, so the
	// refusals below are about the coin and nothing else.
	covered := dealerWith(t, 20, "")
	_, err := covered.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "20 copper covers a 2 sp stake")

	for _, tc := range []struct {
		name   string
		copper int
		stake  string
		said   string
	}{
		{"one silver short of two", 10, "", "You are 1 sp short of the 2 sp stake, so you cannot be dealt in."},
		{"one copper short of two silver", 19, "", "You are 1 cp short of the 2 sp stake, so you cannot be dealt in."},
		{"short by a silver and some copper", 5, "", "You are 1 sp 5 cp short of the 2 sp stake, so you cannot be dealt in."},
		{"short by a gold and two silver", 80, "2 gp", "You are 1 gp 2 sp short of the 2 gp stake, so you cannot be dealt in."},
		{"the whole stake short", 0, "", "You are 2 sp short of the 2 sp stake, so you cannot be dealt in."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := dealerWith(t, tc.copper, tc.stake)
			before := s.coinsOf()
			_, err := s.rawMove("alice", session.TableMoveDeal)
			refusedWith(t, err, session.ErrCannotCover, "table move: the stake is not covered: "+tc.said)
			require.NotContains(t, err.Error(), "charges")
			require.Equal(t, before, s.coinsOf(), "a refused deal takes nothing")
		})
	}
}
