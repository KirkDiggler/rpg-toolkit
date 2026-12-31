// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// afford_coin_internal_test.go is rpg-project#1631 (S8b): a price that names
// coin, and a wallet that cannot cover it, is a shortfall in coin, in the
// words a wallet reads. It is never "charges".

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

func sheetWithCoin(t *testing.T, copper int) *character.Character {
	t.Helper()
	sheet, err := character.Load(context.Background(), &character.Data{
		ID: "alice", PlayerID: "player-alice", Name: "alice", Level: 1, ClassID: classes.Fighter, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 10, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 10, abilities.CHA: 10,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		Wallet: currency.FromCopper(copper),
	})
	require.NoError(t, err)

	return sheet
}

func pooled(key coreResources.ResourceKey, n int) *combat.SpendProfile {
	return &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{key: n}}
}

func TestACoinShortfallIsNeverCalledCharges(t *testing.T) {
	// POSITIVE FIRST: a pool that is not coin and has none left is still
	// charges, by its own name, so the coin case below is the only change.
	empty := shortfallForPay(sheetWithCoin(t, 20), pooled(resources.RageCharges, 1), nil)
	require.Equal(t, CurrencyCharges, empty.Currency)
	require.Equal(t, "Rage: 1 needed, 0 left", empty.Text)

	for _, tc := range []struct {
		name         string
		held, price  int
		needed, left string
	}{
		{"one silver short of two", 10, 20, "2 sp", "1 sp"},
		{"one copper short of two silver", 19, 20, "2 sp", "1 sp 9 cp"},
		{"two gold asked, 80 copper held", 80, 200, "2 gp", "1 ep 3 sp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := shortfallForPay(sheetWithCoin(t, tc.held), pooled(combat.CoinPool, tc.price), nil)
			require.Equal(t, ShortfallNoBudget, got.Reason)
			require.Equal(t, CurrencyCoin, got.Currency)
			require.Equal(t, tc.price, got.Needed, "the figures are copper")
			require.Equal(t, tc.held, got.Left)
			require.Equal(t, "coin: "+tc.needed+" needed, "+tc.left+" left", got.Text)
			require.NotContains(t, got.Text, "charges")
		})
	}
}

// Catches a shortfall that counts a capacity the price's own grant covers
// (rpg-project#2060, rpg-toolkit#3285): the Attack action's first swing
// spends an attack its own action banks, so the gate counts the grant
// beside what is left ([combat.Shortfall]). A first swing short only of a
// charge is short of the charge, never of the attack its grant pays.
func TestAShortfallCountsWhatThePriceItselfBanks(t *testing.T) {
	firstSwing := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Pools:    map[coreResources.ResourceKey]int{resources.RageCharges: 1},
	}
	got := shortfallForPay(sheetWithCoin(t, 0), firstSwing, nil)
	require.Equal(t, CurrencyCharges, got.Currency, "short of the charge: %s", got.Text)
	require.Equal(t, "Rage: 1 needed, 0 left", got.Text)

	// The grant counts only as much as it banks, toward its own key.
	short := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 10},
		Grants:   map[combat.CapacityType]int{combat.CapacityMovement: 5, combat.CapacityAttack: 5},
	}
	got = shortfallForPay(sheetWithCoin(t, 0), short, nil)
	require.Equal(t, 10, got.Needed)
	require.Equal(t, 5, got.Left, "its own grant counts, another key's does not")
}

// Catches a shortfall read off a price the rulebook refuses outright
// (rpg-toolkit#3287): one that pays a spend wholly from what it banks
// itself and charges nothing else does not validate, and the gate refuses it
// before it counts. The shortfall says so, in the rulebook's words, as an
// unreadable price, never "action cannot be paid for".
func TestAPriceTheRulebookRefusesIsUnreadableNotUnpayable(t *testing.T) {
	selfCovered := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}
	want := selfCovered.Validate()
	require.Error(t, want, "precondition: the rulebook refuses the price")

	got := shortfallForPay(sheetWithCoin(t, 0), selfCovered, nil)
	require.Equal(t, ShortfallUnreadable, got.Reason, "%s", got.Text)
	require.Contains(t, got.Text, "from what it banks itself")
	require.ErrorIs(t, got.refusal, ErrBadCost)
}
