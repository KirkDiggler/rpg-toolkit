// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"
	"strings"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// GrantedWords says what a price gives, as a person reads it: the turn slots
// it gives ([SpendProfile.GrantSlots]) and then the capacity it banks
// ([SpendProfile.Grants]), joined with " and ".
//
// Slots read "1 action", "2 actions", "1 bonus action", "1 reaction", in the
// order action, bonus action, reaction. Capacity reads in the order of
// [CapacityTypes], each counted: movement in feet ("1 foot of movement",
// "30 feet of movement"), every other capacity by its count ("2 attacks",
// "1 flurry strike"). Every capacity in the closed set has words; a record
// ([capacity.IsRecord]) is not said, because it is not given to spend. A
// grant measured in speeds reads after the same capacity's feet: "your
// speed in movement". A nil price and a price that gives nothing answer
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
		if capacity.IsRecord(key) {
			continue
		}
		if said := capacity.Words(key, p.Grants[key]); said != "" {
			parts = append(parts, said)
		}
		if said := speedsWords(key, p.GrantsInSpeeds[key]); said != "" {
			parts = append(parts, said)
		}
	}

	return strings.Join(parts, " and ")
}

// speedsWords is n of its payer's speed in capacity key, as a grant measured
// in speeds reads ([SpendProfile.GrantsInSpeeds]): "your speed in movement",
// "2 times your speed in movement"; empty for none.
func speedsWords(key CapacityType, n int) string {
	what := capacity.Words(key, 2)
	if _, unit, ok := strings.Cut(what, " "); ok {
		what = unit
	}
	what = strings.TrimPrefix(what, "feet of ")
	switch {
	case n <= 0:
		return ""
	case n == 1:
		return "your speed in " + what
	default:
		return fmt.Sprintf("%d times your speed in %s", n, what)
	}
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
