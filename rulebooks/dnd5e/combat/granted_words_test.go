// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

func TestGrantedWordsSaysWhatAPriceGives(t *testing.T) {
	gives := func(slots map[coreCombat.ActionType]int) *combat.SpendProfile {
		return &combat.SpendProfile{GrantSlots: slots}
	}

	require.Equal(t, "1 action", combat.GrantedWords(gives(map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1})))
	require.Equal(t, "2 actions", combat.GrantedWords(gives(map[coreCombat.ActionType]int{coreCombat.ActionStandard: 2})))
	require.Equal(t, "1 bonus action", combat.GrantedWords(gives(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1})))
	require.Equal(t, "1 reaction", combat.GrantedWords(gives(map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1})))
	require.Equal(t, "1 action and 1 bonus action", combat.GrantedWords(gives(map[coreCombat.ActionType]int{
		coreCombat.ActionBonus: 1, coreCombat.ActionStandard: 1,
	})))
	require.Equal(t, "1 action and 1 bonus action and 2 reactions", combat.GrantedWords(gives(map[coreCombat.ActionType]int{
		coreCombat.ActionReaction: 2, coreCombat.ActionBonus: 1, coreCombat.ActionStandard: 1,
	})))

	require.Empty(t, combat.GrantedWords(nil))
	require.Empty(t, combat.GrantedWords(&combat.SpendProfile{}))
	require.Empty(t, combat.GrantedWords(&combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 30},
	}), "capacity spent is a charge, not a gift")
}

func TestGrantedWordsSayMovement(t *testing.T) {
	banks := func(grants map[combat.CapacityType]int) *combat.SpendProfile {
		return &combat.SpendProfile{Grants: grants}
	}

	require.Equal(t, "30 feet of movement", combat.GrantedWords(banks(map[combat.CapacityType]int{combat.CapacityMovement: 30})))
	require.Equal(t, "1 bonus action", combat.GrantedWords(&combat.SpendProfile{
		GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
	}), "slot words are unchanged")
	require.Equal(t, "1 action and 30 feet of movement", combat.GrantedWords(&combat.SpendProfile{
		GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Grants:     map[combat.CapacityType]int{combat.CapacityMovement: 30},
	}))
	require.Equal(t, "2 attacks", combat.GrantedWords(banks(map[combat.CapacityType]int{combat.CapacityAttack: 2})))
	require.Equal(t, "2 attacks and 30 feet of movement", combat.GrantedWords(banks(map[combat.CapacityType]int{
		combat.CapacityMovement: 30, combat.CapacityAttack: 2,
	})), "in the closed set's order, whatever the map's")
}

// Every capacity a price may bank has its words, one and several: the
// table lists every key of the closed set, so a new key fails here.
func TestEveryCapacityHasGrantedWords(t *testing.T) {
	words := map[combat.CapacityType][2]string{
		combat.CapacityAttack:                 {"1 attack", "2 attacks"},
		combat.CapacityMovement:               {"1 foot of movement", "2 feet of movement"},
		combat.CapacityOffHandAttack:          {"1 off-hand attack", "2 off-hand attacks"},
		combat.CapacityMartialArtsBonusAttack: {"1 Martial Arts bonus attack", "2 Martial Arts bonus attacks"},
		combat.CapacityFlurryStrike:           {"1 flurry strike", "2 flurry strikes"},
		combat.CapacityDeathSave:              {"1 death save", "2 death saves"},
		combat.CapacityObjectInteraction:      {"1 object interaction", "2 object interactions"},
		combat.CapacityBonusMeleeAttack:       {"1 bonus melee attack", "2 bonus melee attacks"},
		// A record is not something the price gives the player to spend:
		// it is not said ([capacity.IsRecord]).
		combat.CapacityAttackActionTaken: {"", ""},
	}
	require.Len(t, words, len(combat.CapacityTypes()))
	for _, key := range combat.CapacityTypes() {
		for i, n := range []int{1, 2} {
			said := combat.GrantedWords(&combat.SpendProfile{Grants: map[combat.CapacityType]int{key: n}})
			require.Equal(t, words[key][i], said, "%s %d", key, n)
		}
	}
}
