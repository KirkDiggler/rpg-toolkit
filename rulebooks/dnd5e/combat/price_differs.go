// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// Differs says how other differs from p as a price, in words a person reads,
// and answers empty when they are the same price. Whoever holds a price and
// is handed another (a description's cost and the payment sent for it) asks
// here, so the list of what a price is made of lives with the type.
//
// Every part that differs is said, in the profile's field order, joined
// with "; ". Each reads "<verb> <p's> where the other <verb> <other's>":
// "spends 1 bonus action where the other spends 1 action", "costs 1 point
// of ki where the other costs nothing", "banks 30 feet of movement where the
// other banks 60 feet of movement". Entries in one part are joined with
// " and ", slots in the order action, bonus action, reaction, capacity in
// the order of [CapacityTypes], pools by key.
//
// It walks the struct, so a part added to the profile later is compared
// the day it is added, before anyone gives it words; until then it reads
// "differs in <Field>, which has no words". A nil profile and an empty one
// are the same free action, and a nil map is the same as an empty one. An
// entry at zero is compared as written and said as zero ("0 attacks"):
// it is a malformed price, which [SpendProfile.Validate] refuses, and here it
// never reads as the same.
func (p *SpendProfile) Differs(other *SpendProfile) string {
	return differsWalk(reflect.ValueOf(orFree(p)), reflect.ValueOf(orFree(other)))
}

// orFree is p, or the empty profile for nil: both are a free action.
func orFree(p *SpendProfile) SpendProfile {
	if p == nil {
		return SpendProfile{}
	}
	return *p
}

// differsWalk compares two structs of one type field by field and says each
// field that differs, by its words in [partWords] or, for a field nobody gave
// words to, by its name.
func differsWalk(a, b reflect.Value) string {
	typ := a.Type()
	var said []string
	for i := 0; i < typ.NumField(); i++ {
		x, y := a.Field(i), b.Field(i)
		if sameField(x, y) {
			continue
		}
		name := typ.Field(i).Name
		words, ok := partWords[name]
		if !ok {
			said = append(said, fmt.Sprintf("differs in %s, which has no words", name))
			continue
		}
		said = append(said, fmt.Sprintf("%s %s where the other %s %s",
			words.verb, words.say(x), words.verb, words.say(y)))
	}
	return strings.Join(said, "; ")
}

// sameField is two values of one field being equal, a nil map or slice
// being the same as an empty one.
func sameField(x, y reflect.Value) bool {
	if fieldEmpty(x) && fieldEmpty(y) {
		return true
	}
	return reflect.DeepEqual(x.Interface(), y.Interface())
}

// part is how one field of a price is said: its verb, how one entry reads,
// and the order its entries read in.
type part struct {
	verb  string
	entry func(key string, n int) string
	rank  func(key string) int
}

// say words a map field's entries in order, joined with " and ", or
// "nothing" when it has none.
func (w part) say(m reflect.Value) string {
	if m.Len() == 0 {
		return "nothing"
	}
	keys := make([]string, 0, m.Len())
	counts := make(map[string]int, m.Len())
	for _, k := range m.MapKeys() {
		keys = append(keys, k.String())
		counts[k.String()] = int(m.MapIndex(k).Int())
	}
	slices.SortFunc(keys, func(a, b string) int {
		if ra, rb := w.rank(a), w.rank(b); ra != rb {
			return ra - rb
		}
		return strings.Compare(a, b)
	})
	said := make([]string, len(keys))
	for i, k := range keys {
		said[i] = w.entry(k, counts[k])
	}
	return strings.Join(said, " and ")
}

// partWords is the words for each field of [SpendProfile], by field name.
// TestEveryFieldOfASpendProfileIsComparedInWords fails for a field missing
// here.
var partWords = map[string]part{
	"Slots":    {verb: "spends", entry: slotEntry, rank: slotRank},
	"Capacity": {verb: "uses", entry: capacityEntry, rank: capacityRank},
	"Grants":   {verb: "banks", entry: capacityEntry, rank: capacityRank},
	"GrantsInSpeeds": {verb: "banks", entry: func(key string, n int) string {
		return speedsWords(CapacityType(key), n)
	}, rank: capacityRank},
	"GrantSlots": {verb: "gives", entry: slotEntry, rank: slotRank},
	"Pools":      {verb: "costs", entry: poolEntry, rank: func(string) int { return 0 }},
	"Requires":   {verb: "requires", entry: capacityEntry, rank: capacityRank},
}

// slotOrder is the turn's three slots in the order they read.
var slotOrder = []coreCombat.ActionType{coreCombat.ActionStandard, coreCombat.ActionBonus, coreCombat.ActionReaction}

// slotWords is each turn slot's singular and plural.
var slotWords = map[coreCombat.ActionType][2]string{
	coreCombat.ActionStandard: {"action", "actions"},
	coreCombat.ActionBonus:    {"bonus action", "bonus actions"},
	coreCombat.ActionReaction: {"reaction", "reactions"},
}

// slotEntry is n of a slot: "1 bonus action", "2 actions".
func slotEntry(key string, n int) string {
	return countedEntry(key, n, slotWords[coreCombat.ActionType(key)])
}

// slotRank is a slot's place in [slotOrder]; another key reads after them.
func slotRank(key string) int {
	return rankIn(slices.Index(slotOrder, coreCombat.ActionType(key)), len(slotOrder))
}

// capacityEntry is n of a capacity: "1 attack", "30 feet of movement".
func capacityEntry(key string, n int) string {
	return countedEntry(key, n, capacity.Nouns(CapacityType(key)))
}

// capacityRank is a capacity's place in [CapacityTypes]; another key reads
// after them.
func capacityRank(key string) int {
	order := CapacityTypes()
	return rankIn(slices.Index(order, CapacityType(key)), len(order))
}

// poolEntry is n points of a pool: "1 point of ki", "2 points of
// spell_slot_1".
func poolEntry(key string, n int) string {
	return countedEntry(key, n, [2]string{"point of " + key, "points of " + key})
}

// rankIn is an index, or after every one of n known places when it is -1.
func rankIn(index, n int) int {
	if index < 0 {
		return n
	}
	return index
}

// countedEntry is n of a thing by its singular and plural, every count said,
// zero and below included ("0 attacks"). A key with no words reads as n of
// the key, quoted.
func countedEntry(key string, n int, words [2]string) string {
	switch {
	case words[0] == "":
		return fmt.Sprintf("%d of %q", n, key)
	case n == 1:
		return fmt.Sprintf("%d %s", n, words[0])
	default:
		return fmt.Sprintf("%d %s", n, words[1])
	}
}
