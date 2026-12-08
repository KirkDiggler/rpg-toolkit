// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_door_words_test.go is rpg-project#1631 (S8b): what the Door says when it
// refuses, and the sentence a player reads for tableplay.ErrCannotPay, which
// the table gives only when the Door refuses a Pay it said yes to. No verb of
// the real Door reaches it (CanPay and Pay read the same wallet), so it is
// driven here by asking the Door and then telling the verb's error with what
// that Door refused.

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestTheDoorRefusesInCoinWords(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()

	paid, err := door.Pay(ctx, stakeOf("bob", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused, "positive first: bob's 100 copper covers 20")

	paid, err = door.Pay(ctx, stakeOf("bob", 200))
	require.NoError(t, err)
	require.Equal(t, "You are 1 gp 2 sp short of the 2 gp stake.", paid.Refused,
		"80 copper left, 200 asked: 120 short, and the stake, in the wallet's coin")

	ok, err := door.CanPay(ctx, stakeOf("bob", 81))
	require.NoError(t, err)
	require.False(t, ok)
	paid, err = door.Pay(ctx, stakeOf("bob", 81))
	require.NoError(t, err)
	require.Equal(t, "You are 1 cp short of the 1 ep 3 sp 1 cp stake.", paid.Refused)
}

func TestARefusedPaymentIsToldAsTheAmountShort(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()
	asked := fmt.Errorf("tableplay: %w: bob's stake", tableplay.ErrCannotPay)

	// POSITIVE FIRST: with nothing refused the door has no reason to give, and
	// the sentence says so plainly, never the invalid-session sentence.
	paid, err := door.Pay(ctx, stakeOf("bob", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused)
	refusedWith(t, door.Translate(asked, "bob", "", s.sitting()), session.ErrCannotPayAtTable,
		"the table cannot be paid: You cannot pay for that.")

	paid, err = door.Pay(ctx, stakeOf("bob", 200))
	require.NoError(t, err)
	require.NotEmpty(t, paid.Refused)
	refusedWith(t, door.Translate(asked, "bob", "", s.sitting()), session.ErrCannotPayAtTable,
		"the table cannot be paid: You are 1 gp 2 sp short of the 2 gp stake.")
	// A refusal of bob's is never read out as alice's, and never names bob.
	refusedWith(t, door.Translate(asked, "alice", "", s.sitting()), session.ErrCannotPayAtTable,
		"the table cannot be paid: Someone at the table cannot cover the stake, so no hand is dealt.")
}

// noneLeft is a game's own pool with nothing left in it.
type noneLeft struct{ key coreResources.ResourceKey }

func (n noneLeft) HasPool(key coreResources.ResourceKey) bool { return key == n.key }
func (n noneLeft) PoolLeft(coreResources.ResourceKey) int     { return 0 }
func (n noneLeft) SpendPool(coreResources.ResourceKey, int)   {}

func TestACheatWithNoUseLeftIsToldByItsName(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()
	use := func() *tableplay.PayAsk {
		return &tableplay.PayAsk{
			Member: "bob", Key: "palm", Budget: noneLeft{key: "palm-uses"},
			Profile: &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{"palm-uses": 1}},
		}
	}

	paid, err := door.Pay(ctx, stakeOf("bob", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused, "positive first: the same member pays coin")

	paid, err = door.Pay(ctx, use())
	require.NoError(t, err)
	require.Equal(t, "You have no palm left this hand.", paid.Refused)
	refusedWith(t, door.Translate(fmt.Errorf("tableplay: %w", tableplay.ErrCannotPay), "bob", "", s.sitting()),
		session.ErrCannotPayAtTable, "the table cannot be paid: You have no palm left this hand.")
}

// TestAShortDealerSentenceFollowsTheKeyOfTheRefusal is the review of #2882: the
// sentence for a dealer who cannot be dealt in names what the door refused, not
// the sitting's stake, so a fine wired through later reads true.
func TestAShortDealerSentenceFollowsTheKeyOfTheRefusal(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()
	asked := fmt.Errorf("tableplay: %w: bob", tableplay.ErrCannotCover)

	// POSITIVE FIRST: a refused stake reads as a dealer's short stake, with the
	// amount the door was asked (2 gp), not the sitting's 2 sp.
	paid, err := door.Pay(ctx, stakeOf("bob", 200))
	require.NoError(t, err)
	require.NotEmpty(t, paid.Refused)
	refusedWith(t, door.Translate(asked, "bob", "", s.sitting()), session.ErrCannotCover,
		"the stake is not covered: You are 1 gp short of the 2 gp stake, so you cannot be dealt in.")

	// A refusal of a fine is a fine, never "so you cannot be dealt in".
	fine := stakeOf("bob", 300)
	fine.Key = "fine"
	paid, err = door.Pay(ctx, fine)
	require.NoError(t, err)
	require.NotEmpty(t, paid.Refused)
	refusedWith(t, door.Translate(asked, "bob", "", s.sitting()), session.ErrCannotCover,
		"the stake is not covered: You are 2 gp short of the 3 gp fine.")
}
