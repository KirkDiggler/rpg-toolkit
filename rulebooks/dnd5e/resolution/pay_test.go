// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

const palmUses coreResources.ResourceKey = "palm-uses"

// palmBudget is a second budget that owns "palm-uses" and counts every debit.
type palmBudget struct {
	left   int
	spends int
}

func (b *palmBudget) HasPool(key coreResources.ResourceKey) bool { return key == palmUses }

func (b *palmBudget) PoolLeft(key coreResources.ResourceKey) int {
	if key == palmUses {
		return b.left
	}
	return 0
}

func (b *palmBudget) SpendPool(key coreResources.ResourceKey, n int) {
	if key == palmUses {
		b.left -= n
		b.spends++
	}
}

func coinCost(payer string, copper int) *Cost {
	return &Cost{PayerID: payer, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: copper},
	}}
}

func seekerWithCopper(t *testing.T, copper int) *character.Data {
	t.Helper()
	data := scoreSeeker(t)
	data.Wallet = currency.FromCopper(copper)
	return data
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

func guardWithCopper(t *testing.T, copper int) *monster.Data {
	t.Helper()
	data := scoreGuard(t)
	data.Wallet = currency.FromCopper(copper)
	return data
}

func TestPayChargesCoinFromTheSheet(t *testing.T) {
	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(),
		Character: seekerWithCopper(t, 20), Cost: coinCost(seekerID, 20),
	})

	require.NoError(t, err)
	require.Len(t, out.DirtyCharacters, 1)
	require.Equal(t, seekerID, out.DirtyCharacters[0].ID)
	require.Zero(t, out.DirtyCharacters[0].Wallet.Copper, "2 sp is 20 cp, and all of it was charged")
	require.Empty(t, out.DirtyMonsters)
}

func TestPayRefusesWhatTheSheetCannotCoverWithErrCannotPay(t *testing.T) {
	// Positive first: the very same sheet CAN pay a cost it covers.
	sheet := seekerWithCopper(t, 10)
	ok, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: sheet, Cost: coinCost(seekerID, 10)})
	require.NoError(t, err)
	require.Len(t, ok.DirtyCharacters, 1, "a covered cost comes back dirty, so the check below can see a dirty sheet")

	// Then the refusal, on a fresh sheet.
	fresh := seekerWithCopper(t, 10)
	before := asJSON(t, fresh)
	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: fresh, Cost: coinCost(seekerID, 20)})

	require.ErrorIs(t, err, ErrCannotPay)
	require.ErrorContains(t, err, "coin", "the reason names the pool that ran short")
	require.ErrorContains(t, err, "20 needed, 10 left")
	require.Nil(t, out, "a refused payment returns no output, and no dirty sheet")
	require.Equal(t, before, asJSON(t, fresh), "nothing was spent")
}

func TestPayTakesAPoolFromTheBudget(t *testing.T) {
	cost := &Cost{PayerID: seekerID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{palmUses: 1},
	}}

	// Positive first: without a budget the sheet owns no palm-uses and refuses.
	_, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 5), Cost: cost})
	require.ErrorIs(t, err, ErrCannotPay)

	budget := &palmBudget{left: 2}
	sheet := seekerWithCopper(t, 5)
	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: sheet, Cost: cost, Budget: budget})

	require.NoError(t, err)
	require.Equal(t, 1, budget.left, "the budget was debited 1")
	require.Equal(t, 1, budget.spends)
	require.Equal(t, 5, sheet.Wallet.Copper, "the sheet was not charged")
	for _, dirty := range out.DirtyCharacters {
		require.Equal(t, 5, dirty.Wallet.Copper)
	}
}

func TestPayMixesSheetCoinAndBudgetPoolInOnePayment(t *testing.T) {
	cost := &Cost{PayerID: seekerID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{palmUses: 1, combat.CoinPool: 20},
	}}
	budget := &palmBudget{left: 1}

	// The sheet is short: neither the sheet nor the budget is charged.
	_, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 10), Cost: cost, Budget: budget})
	require.ErrorIs(t, err, ErrCannotPay)
	require.Equal(t, 1, budget.left, "all or none: the budget kept its use")

	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 25), Cost: cost, Budget: budget})
	require.NoError(t, err)
	require.Zero(t, budget.left)
	require.Equal(t, 5, out.DirtyCharacters[0].Wallet.Copper)
}

func TestCanPayChangesNothing(t *testing.T) {
	sheet := seekerWithCopper(t, 20)
	before := asJSON(t, sheet)
	budget := &palmBudget{left: 1}
	cost := &Cost{PayerID: seekerID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{palmUses: 1, combat.CoinPool: 20},
	}}

	can, err := CanPay(context.Background(), &PayInput{Game: rulebookGame(), Character: sheet, Cost: cost, Budget: budget})
	require.NoError(t, err)
	require.True(t, can)
	require.Equal(t, before, asJSON(t, sheet), "the sheet is as it was, economy and wallet")
	require.Equal(t, 1, budget.left, "the budget is as it was")
	require.Zero(t, budget.spends)

	// Asking twice answers the same: the first ask spent nothing.
	again, err := CanPay(context.Background(), &PayInput{Game: rulebookGame(), Character: sheet, Cost: cost, Budget: budget})
	require.NoError(t, err)
	require.True(t, again)

	short := seekerWithCopper(t, 19)
	can, err = CanPay(context.Background(), &PayInput{Game: rulebookGame(), Character: short, Cost: cost, Budget: budget})
	require.NoError(t, err, "cannot pay is an answer, not an error")
	require.False(t, can)

	// A malformed ask is an error, not a no.
	_, err = CanPay(context.Background(), &PayInput{Game: rulebookGame(), Cost: cost})
	require.ErrorIs(t, err, ErrBadParticipant)
}

func TestPayRefusesBothOrNeitherSheet(t *testing.T) {
	cases := map[string]*PayInput{
		"neither": {Cost: coinCost(seekerID, 1)},
		"both": {
			Character: seekerWithCopper(t, 5), Monster: guardWithCopper(t, 5), Cost: coinCost(seekerID, 1),
		},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Pay(context.Background(), in)
			require.ErrorIs(t, err, ErrBadParticipant)
			_, err = CanPay(context.Background(), in)
			require.ErrorIs(t, err, ErrBadParticipant)
		})
	}

	_, err := Pay(context.Background(), nil)
	require.ErrorIs(t, err, ErrNilInput)
}

func TestPayNamesTheOneSheetAsPayer(t *testing.T) {
	_, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 5), Cost: coinCost("somebody-else", 1)})
	require.ErrorIs(t, err, ErrNoPayer)

	_, err = Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 5), Cost: &Cost{Profile: &combat.SpendProfile{}}})
	require.ErrorIs(t, err, ErrBadCost, "a price nobody pays is refused")
}

func TestPayWithNoCostIsFree(t *testing.T) {
	sheet := seekerWithCopper(t, 5)
	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Character: sheet})

	require.NoError(t, err)
	require.NotNil(t, out)
	require.Empty(t, out.DirtyCharacters)
	require.Empty(t, out.DirtyMonsters)
}

func TestAMonsterPaysCoinFromItsWallet(t *testing.T) {
	out, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Monster: guardWithCopper(t, 30), Cost: coinCost(guardID, 12)})

	require.NoError(t, err)
	require.Empty(t, out.DirtyCharacters)
	require.Len(t, out.DirtyMonsters, 1)
	require.Equal(t, 18, out.DirtyMonsters[0].Wallet.Copper)

	fresh := guardWithCopper(t, 5)
	refused, err := Pay(context.Background(), &PayInput{Game: rulebookGame(), Monster: fresh, Cost: coinCost(guardID, 12)})
	require.ErrorIs(t, err, ErrCannotPay)
	require.ErrorContains(t, err, "12 needed, 5 left")
	require.Nil(t, refused)
	require.Equal(t, 5, fresh.Wallet.Copper)
}

func TestAMonsterPaysFromASecondBudget(t *testing.T) {
	cost := &Cost{PayerID: guardID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{palmUses: 1},
	}}
	budget := &palmBudget{left: 1}

	can, err := CanPay(context.Background(), &PayInput{Game: rulebookGame(), Monster: guardWithCopper(t, 0), Cost: cost, Budget: budget})
	require.NoError(t, err)
	require.True(t, can)
	require.Equal(t, 1, budget.left)

	_, err = Pay(context.Background(), &PayInput{Game: rulebookGame(), Monster: guardWithCopper(t, 0), Cost: cost, Budget: budget})
	require.NoError(t, err)
	require.Zero(t, budget.left)
}

func TestPayNamesWhatItUsedUp(t *testing.T) {
	a := budgetFixtures(t)
	definitionOf := func(data *character.Data, itemID string) *combat.SpendProfile {
		sheet, err := character.Load(a.ctx, data)
		require.NoError(t, err)
		granted, err := sheet.GrantedAbility(&character.GrantedAbilityInput{ItemID: itemID, Grant: "second-wind"})
		require.NoError(t, err)
		return granted.Definition.Cost
	}
	tonic := a.ownedThing("tonic-1", packDescription("tonic", "Tonic", 1, coreResources.ResetShortRest))
	data := a.holder(a.draught("draught-1"), tonic)

	// Positive first: the last charge of a draught that never refills is used up.
	out, err := Pay(a.ctx, &PayInput{Game: rulebookGame(),
		Character: data,
		Cost:      &Cost{PayerID: activationFighterID, Profile: definitionOf(data, "draught-1")},
	})
	require.NoError(t, err)
	require.Equal(t, []UsedUpItem{a.usedUpEntry("draught-1", "Healing draught")}, out.UsedUp)
	require.Equal(t, []string{"tonic-1"}, ownedIDs(out.DirtyCharacters[0]), "the draught is gone from the sheet")

	// A charge that refills is spent and not named.
	again, err := Pay(a.ctx, &PayInput{Game: rulebookGame(),
		Character: data,
		Cost:      &Cost{PayerID: activationFighterID, Profile: definitionOf(data, "tonic-1")},
	})
	require.NoError(t, err)
	require.Empty(t, again.UsedUp)
	left, listed := chargesLeft(again.DirtyCharacters[0], "tonic-1")
	require.True(t, listed)
	require.Zero(t, left)
}

func TestABudgetWithNoCostIsRefusedByPayAndCanPayAsResolveRefusesIt(t *testing.T) {
	in := &PayInput{Game: rulebookGame(), Character: seekerWithCopper(t, 5), Budget: &palmBudget{left: 1}}

	_, err := Pay(context.Background(), in)
	require.ErrorIs(t, err, ErrBadCost)
	require.ErrorContains(t, err, "budget was named with no cost")

	can, err := CanPay(context.Background(), in)
	require.ErrorIs(t, err, ErrBadCost)
	require.False(t, can)

	// The one check Resolve's validation also calls.
	require.ErrorContains(t, checkBudgetHasCost(nil, &palmBudget{left: 1}), "budget was named with no cost")
	require.NoError(t, checkBudgetHasCost(coinCost(seekerID, 1), &palmBudget{left: 1}), "positive first: with a cost it is fine")
}

func TestACharacterOutOfAFightPaysCoin(t *testing.T) {
	// Out of a fight: no action economy on the sheet at all.
	outOfAFight := func(copper int) *character.Data {
		data := scoreSeeker(t)
		data.Wallet = currency.FromCopper(copper)
		require.Nil(t, data.ActionEconomy, "this character is not in a fight")
		return data
	}
	mixed := &Cost{PayerID: seekerID, Profile: &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 10},
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
	}}
	ctx := context.Background()

	// Positive first: a cost that names only coin is paid with no turn.
	paid, err := Pay(ctx, &PayInput{Game: rulebookGame(), Character: outOfAFight(20), Cost: coinCost(seekerID, 20)})
	require.NoError(t, err)
	require.Len(t, paid.DirtyCharacters, 1)
	require.Zero(t, paid.DirtyCharacters[0].Wallet.Copper, "all of it was charged")

	// Then a cost that mixes coin with an action is refused whole.
	sheet := outOfAFight(20)
	before := asJSON(t, sheet)
	out, err := Pay(ctx, &PayInput{Game: rulebookGame(), Character: sheet, Cost: mixed})
	require.ErrorIs(t, err, ErrCannotPay)
	require.ErrorContains(t, err, "not in combat", "the reason is that an action needs a turn")
	require.Nil(t, out, "a refused payment returns no output, and no dirty sheet")
	require.Equal(t, before, asJSON(t, sheet), "the coin is unspent and nothing is dirty")

	// CanPay agrees with Pay for both, and changes nothing.
	can, err := CanPay(ctx, &PayInput{Game: rulebookGame(), Character: sheet, Cost: coinCost(seekerID, 20)})
	require.NoError(t, err)
	require.True(t, can)
	can, err = CanPay(ctx, &PayInput{Game: rulebookGame(), Character: sheet, Cost: mixed})
	require.NoError(t, err, "cannot pay is an answer, not an error")
	require.False(t, can)
	require.Equal(t, before, asJSON(t, sheet), "asking spent nothing")
}
