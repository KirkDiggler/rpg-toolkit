// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// A capacity that runs short is refused in a player's words, read from the
// capacity's own nouns (rpg-toolkit#3239's review): "no flurry strike left"
// when one is owed and none is held, and the count otherwise. Never the key.
func TestACapacityShortfallIsSaidInPlayerWords(t *testing.T) {
	for _, tc := range []struct {
		key        combat.CapacityType
		owed, held int
		want       string
	}{
		{combat.CapacityFlurryStrike, 1, 0, "no flurry strike left"},
		{combat.CapacityBonusMeleeAttack, 1, 0, "no bonus melee attack left"},
		{combat.CapacityFlurryStrike, 2, 1, "2 flurry strikes needed, 1 left"},
		{combat.CapacityAttack, 2, 0, "2 attacks needed, 0 left"},
		{combat.CapacityMovement, 15, 10, "15 feet of movement needed, 10 left"},
	} {
		ledger := newSpyLedger()
		ledger.capacity[tc.key] = tc.held
		price := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{tc.key: tc.owed}}

		err := combat.Pay(ledger, price)

		require.Error(t, err, tc.want)
		require.Equal(t, rpgerr.CodeResourceExhausted, rpgerr.GetCode(err), tc.want)
		require.EqualError(t, err, tc.want)
		require.Zero(t, ledger.writes, "a refusal writes nothing")
	}
}

// A turn slot that runs short is refused in a player's words, from the
// slot's own nouns: "no bonus action left" when one is owed and none is
// held, and the count otherwise. Never the slot's key ("bonus_action: 1
// needed, 0 left").
func TestASlotShortfallIsSaidInPlayerWords(t *testing.T) {
	for _, tc := range []struct {
		slot       coreCombat.ActionType
		owed, held int
		want       string
	}{
		{coreCombat.ActionStandard, 1, 0, "no action left"},
		{coreCombat.ActionBonus, 1, 0, "no bonus action left"},
		{coreCombat.ActionReaction, 1, 0, "no reaction left"},
		{coreCombat.ActionStandard, 2, 1, "2 actions needed, 1 left"},
		{coreCombat.ActionBonus, 2, 0, "2 bonus actions needed, 0 left"},
		{coreCombat.ActionReaction, 2, 1, "2 reactions needed, 1 left"},
	} {
		ledger := newSpyLedger()
		ledger.slots[tc.slot] = tc.held
		price := &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{tc.slot: tc.owed}}

		err := combat.Pay(ledger, price)

		require.Error(t, err, tc.want)
		require.Equal(t, rpgerr.CodeResourceExhausted, rpgerr.GetCode(err), tc.want)
		require.EqualError(t, err, tc.want)
		require.Zero(t, ledger.writes, "a refusal writes nothing")
	}
}
