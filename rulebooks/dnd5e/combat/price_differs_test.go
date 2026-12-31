// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
)

// The Dash's price: a ki point and a bonus action, banking 30 feet.
func dashPrice() *SpendProfile {
	return &SpendProfile{
		Slots:  map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Pools:  map[coreResources.ResourceKey]int{"ki": 1},
		Grants: map[CapacityType]int{CapacityMovement: 30},
	}
}

// A price is the same as itself, as a copy of itself, and nil and empty
// maps are the same; a nil price and an empty one are the same free action.
func TestAPriceIsTheSameAsItself(t *testing.T) {
	require.Empty(t, dashPrice().Differs(dashPrice()))

	withEmpties := dashPrice()
	withEmpties.Capacity = map[CapacityType]int{}
	withEmpties.GrantSlots = map[coreCombat.ActionType]int{}
	withEmpties.Requires = map[CapacityType]int{}
	require.Empty(t, dashPrice().Differs(withEmpties), "an empty map is nothing")
	require.Empty(t, withEmpties.Differs(dashPrice()))

	var free *SpendProfile
	require.Empty(t, free.Differs(nil))
	require.Empty(t, free.Differs(&SpendProfile{}), "nil and empty are both free")
	require.Empty(t, (&SpendProfile{Slots: map[coreCombat.ActionType]int{}}).Differs(nil))
}

// Each part that differs is said, as a reader reads it, in the profile's
// field order: what this price has, then what the other has.
func TestAPriceSaysWhatDiffers(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edit  func(*SpendProfile)
		words string
	}{
		{"another slot", func(p *SpendProfile) {
			p.Slots = map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}
		}, "spends 1 bonus action where the other spends 1 action"},
		{"no pool", func(p *SpendProfile) { p.Pools = nil },
			"costs 1 point of ki where the other costs nothing"},
		{"more of a pool", func(p *SpendProfile) { p.Pools = map[coreResources.ResourceKey]int{"ki": 2} },
			"costs 1 point of ki where the other costs 2 points of ki"},
		{"capacity spent", func(p *SpendProfile) { p.Capacity = map[CapacityType]int{CapacityAttack: 1} },
			"uses nothing where the other uses 1 attack"},
		{"a requirement", func(p *SpendProfile) { p.Requires = map[CapacityType]int{CapacityAttack: 1} },
			"requires nothing where the other requires 1 attack"},
		{"another bank", func(p *SpendProfile) { p.Grants = map[CapacityType]int{CapacityMovement: 60} },
			"banks 30 feet of movement where the other banks 60 feet of movement"},
		{"a slot given", func(p *SpendProfile) {
			p.GrantSlots = map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}
		}, "gives nothing where the other gives 1 action"},
		{"two parts", func(p *SpendProfile) {
			p.Slots = map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}
			p.Pools = nil
		}, "spends 1 bonus action where the other spends 1 action; costs 1 point of ki where the other costs nothing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			paid := dashPrice()
			tc.edit(paid)
			require.Equal(t, tc.words, dashPrice().Differs(paid))
		})
	}
}

// Several entries in one part read in a fixed order, joined with "and".
func TestAPartWithSeveralEntriesReadsInOrder(t *testing.T) {
	two := &SpendProfile{Slots: map[coreCombat.ActionType]int{
		coreCombat.ActionReaction: 1, coreCombat.ActionStandard: 1, coreCombat.ActionBonus: 2,
	}}
	require.Equal(t, "spends 1 action and 2 bonus actions and 1 reaction where the other spends nothing",
		two.Differs(nil))

	banks := &SpendProfile{Grants: map[CapacityType]int{CapacityFlurryStrike: 2, CapacityMovement: 30}}
	require.Equal(t, "banks 30 feet of movement and 2 flurry strikes where the other banks nothing",
		banks.Differs(nil), "capacity reads in the order of CapacityTypes, not by key")
}

// A zero entry is a malformed price that Validate refuses; Differs still
// says it, as zero, so it never reads as the same.
func TestAZeroEntryIsSaidAndNeverReadsAsTheSame(t *testing.T) {
	zero := dashPrice()
	zero.Grants[CapacityAttack] = 0
	require.Error(t, zero.Validate(), "a zero entry is the malformed-cost refusal")
	require.Equal(t,
		"banks 30 feet of movement where the other banks 0 attacks and 30 feet of movement",
		dashPrice().Differs(zero))
}

// Every field of SpendProfile is compared and said in words. The test walks
// the struct, so a field added tomorrow fails here until it has words: a
// difference in it alone is not the same, and is not said in Go syntax.
func TestEveryFieldOfASpendProfileIsComparedInWords(t *testing.T) {
	typ := reflect.TypeOf(SpendProfile{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		p := &SpendProfile{}
		populate(t, reflect.ValueOf(p).Elem().Field(i))

		said := (&SpendProfile{}).Differs(p)
		require.NotEmptyf(t, said, "%s alone differs from a free price", name)
		require.NotContainsf(t, said, "map[", "%s is said in words, not Go syntax", name)
		require.Falsef(t, strings.Contains(said, name), "%s is said by what it does, not its field name: %q", name, said)
		require.Emptyf(t, p.Differs(p), "%s is the same as itself", name)
	}
}

// A field nobody gave words to is still compared: the walk is closed, so
// such a field differs, and says only that it does.
func TestAFieldNobodyGaveWordsIsStillCompared(t *testing.T) {
	type grown struct {
		Slots   map[coreCombat.ActionType]int
		Mystery map[string]int
	}
	same := differsWalk(reflect.ValueOf(grown{Mystery: map[string]int{}}), reflect.ValueOf(grown{}))
	require.Empty(t, same, "empty and nil are the same")

	said := differsWalk(reflect.ValueOf(grown{}), reflect.ValueOf(grown{Mystery: map[string]int{"a": 1}}))
	require.Equal(t, "differs in Mystery, which has no words", said)
}

// Every capacity reads in its words in a price's Grants, one and several,
// zero included: the words come from package capacity, the vocabulary a
// status's grant reads in too, so a new capacity is never said by its key.
func TestEveryCapacityReadsInItsWordsInADiffer(t *testing.T) {
	banks := &SpendProfile{Grants: map[CapacityType]int{CapacityBonusMeleeAttack: 1}}
	require.Equal(t, "banks 1 bonus melee attack where the other banks nothing", banks.Differs(nil))
	two := &SpendProfile{Grants: map[CapacityType]int{CapacityBonusMeleeAttack: 2}}
	require.Equal(t, "banks 2 bonus melee attacks where the other banks 1 bonus melee attack", two.Differs(banks))

	for _, key := range CapacityTypes() {
		said := (&SpendProfile{Grants: map[CapacityType]int{key: 0}}).Differs(nil)
		require.NotContains(t, said, `"`+string(key)+`"`, "%q is said by its quoted key, the words of no capacity: %s", key, said)
	}
}
