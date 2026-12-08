// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
)

// The stored sheet read as a ledger (what AbilitiesOf pays from) and the loaded
// creature must say the same thing about coin: a sheet that lists an ability
// unpayable while the creature could pay it is two truths about one cost.
func TestASheetAndItsCreatureAnswerCoinTheSame(t *testing.T) {
	cost := &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 15}}

	for name, tc := range map[string]struct {
		wallet  currency.Money
		left    int
		payable bool
	}{
		// The positive first: a sheet with coin is payable on both sides.
		"with coin":    {wallet: currency.FromCopper(15), left: 15, payable: true},
		"short of it":  {wallet: currency.FromCopper(14), left: 14, payable: false},
		"with no coin": {wallet: currency.Money{}, left: 0, payable: false},
	} {
		t.Run(name, func(t *testing.T) {
			sheet := &Data{ID: "b", Name: "Bandit", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 12, Wallet: tc.wallet}
			creature, err := Load(context.Background(), sheet)
			require.NoError(t, err)
			stored := &sheetLedger{sheet: sheet}

			require.Equal(t, tc.left, creature.PoolLeft(combat.CoinPool))
			require.Equal(t, tc.left, stored.PoolLeft(combat.CoinPool))
			require.Equal(t, tc.payable, combat.CanPay(creature, cost))
			require.Equal(t, tc.payable, combat.CanPay(stored, cost))
		})
	}
}

// SpendPool is public and reachable outside the gate: a coin spend the wallet
// cannot cover is refused here too, and nothing moves.
func TestSpendingCoinPastTheWalletChangesNothing(t *testing.T) {
	m, err := Load(context.Background(), &Data{
		ID: "b", Name: "Bandit", HitPoints: 11, MaxHitPoints: 11, ArmorClass: 12, Wallet: currency.FromCopper(10),
	})
	require.NoError(t, err)

	// Positive first: a spend the wallet covers does move it.
	m.SpendPool(combat.CoinPool, 4)
	require.Equal(t, 6, m.PoolLeft(combat.CoinPool))
	require.True(t, m.IsDirty())
	m.dirty = false

	m.SpendPool(combat.CoinPool, 7)

	require.Equal(t, 6, m.PoolLeft(combat.CoinPool), "a spend past the wallet leaves the wallet as it was")
	require.False(t, m.IsDirty())
}
