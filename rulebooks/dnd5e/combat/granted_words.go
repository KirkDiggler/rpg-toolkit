// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"
	"strings"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
)

// GrantedWords says what a price gives, as a person reads it: the turn slots
// it gives ([SpendProfile.GrantSlots]) and then the capacity it banks
// ([SpendProfile.Grants]), joined with " and ".
//
// Slots read "1 action", "2 actions", "1 bonus action", "1 reaction", in the
// order action, bonus action, reaction. Capacity reads in the order of
// [CapacityTypes]: movement as feet ("30 feet of movement"), every other
// capacity as a count ("2 attacks", "1 flurry strike"). Every capacity in the
// closed set has words. A nil price and a price that gives nothing answer
// empty; capacity a price spends ([SpendProfile.Capacity]) is a charge and
// is not said.
//
// The old combat abilities word their own banked capacity in the character
// package (describeGrantedCapacity); that path is left as it is.
func GrantedWords(p *SpendProfile) string {
	if p == nil {
		return ""
	}

	var parts []string
	for _, entry := range []struct {
		slot             coreCombat.ActionType
		singular, plural string
	}{
		{coreCombat.ActionStandard, "action", "actions"},
		{coreCombat.ActionBonus, "bonus action", "bonus actions"},
		{coreCombat.ActionReaction, "reaction", "reactions"},
	} {
		if said := counted(p.GrantSlots[entry.slot], entry.singular, entry.plural); said != "" {
			parts = append(parts, said)
		}
	}
	for _, key := range CapacityTypes() {
		n := p.Grants[key]
		if n <= 0 {
			continue
		}
		if key == CapacityMovement {
			parts = append(parts, fmt.Sprintf("%d feet of movement", n))
			continue
		}
		words := capacityWords[key]
		parts = append(parts, counted(n, words[0], words[1]))
	}

	return strings.Join(parts, " and ")
}

// capacityWords is each counted capacity's singular and plural, for
// [GrantedWords]. Movement is said in feet and is not here.
var capacityWords = map[CapacityType][2]string{
	CapacityAttack:                 {"attack", "attacks"},
	CapacityOffHandAttack:          {"off-hand attack", "off-hand attacks"},
	CapacityMartialArtsBonusAttack: {"Martial Arts bonus attack", "Martial Arts bonus attacks"},
	CapacityFlurryStrike:           {"flurry strike", "flurry strikes"},
	CapacityDeathSave:              {"death save", "death saves"},
	CapacityObjectInteraction:      {"object interaction", "object interactions"},
}

// counted is n of a thing, singular or plural, and empty for none.
func counted(n int, singular, plural string) string {
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return fmt.Sprintf("%d %s", n, singular)
	default:
		return fmt.Sprintf("%d %s", n, plural)
	}
}
