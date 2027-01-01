// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Potency is how a [MostPotent] giving's value compares with the held
// copy's, the value each names by PotentBy in Given:
//
//   - two whole numbers compare by value (an int, or a float64 or
//     json.Number with no fraction, as a saved status reads back);
//   - two dice, written "NdS" or "dS" (at least one die of at least one
//     side), compare by their average, N*(S+1)/2: a d8 beats a d6, and 2d4
//     (5) beats 1d8 (4.5);
//   - a number and dice cannot be compared (is a flat 3 more than 1d4?),
//     nor can a missing value or anything else ("1d6+1", 2.5): the giving
//     is refused, in words, and nothing changes.
//
// It is the greater-than of the two: a tie is not greater, so the first
// is kept.
func Potency(held, given any) (bool, error) {
	h, hDice, hok := potencyOf(held)
	g, gDice, gok := potencyOf(given)
	switch {
	case !hok:
		return false, fmt.Errorf("%s is neither a whole number nor dice like \"1d6\"", sayValue(held))
	case !gok:
		return false, fmt.Errorf("%s is neither a whole number nor dice like \"1d6\"", sayValue(given))
	case hDice != gDice:
		return false, fmt.Errorf("%s is %s and %s is %s", sayValue(held), kindWord(hDice), sayValue(given), kindWord(gDice))
	}
	return g > h, nil
}

// potencyOf is v's potency, twice over so dice averages stay whole (a
// number n is 2n; NdS is N*(S+1)), whether v is dice, and whether it can
// be compared at all.
func potencyOf(v any) (int, bool, bool) {
	switch v := v.(type) {
	case int:
		return 2 * v, false, true
	case int64:
		return 2 * int(v), false, true
	case float64:
		if v == math.Trunc(v) {
			return 2 * int(v), false, true
		}
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return 2 * int(n), false, true
		}
	case string:
		count, size, ok := strings.Cut(v, "d")
		if !ok {
			return 0, false, false
		}
		if count == "" {
			count = "1"
		}
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 || strings.HasPrefix(count, "+") {
			return 0, false, false
		}
		s, err := strconv.Atoi(size)
		if err != nil || s < 1 || strings.HasPrefix(size, "+") {
			return 0, false, false
		}
		return n * (s + 1), true, true
	}
	return 0, false, false
}

// kindWord is what a comparable value is, in words.
func kindWord(dice bool) string {
	if dice {
		return "dice"
	}
	return "a number"
}

// sayValue is v as a refusal shows it: a text quoted, anything else as
// written.
func sayValue(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(s)
	}
	return fmt.Sprint(v)
}

// Outranks reports what [Held.Take] does with given when given's Again is
// MostPotent: true when nothing of its name is held, or when its value
// (Given[PotentBy]) is greater than the first held copy's ([Potency]), so
// the giving lands; false when the held copy is kept. It is false, with no
// error, for a status whose Again is not MostPotent. It changes nothing.
//
// It fails, as Take then does, when either value is missing or the two
// cannot be compared, naming the status and the value.
func (h Held[D]) Outranks(given Status[D]) (bool, error) {
	if given.Again != MostPotent {
		return false, nil
	}
	at := -1
	for i, st := range h {
		if st.Name == given.Name {
			at = i
			break
		}
	}
	if at < 0 {
		return true, nil
	}
	refuse := func(why string) error {
		return fmt.Errorf("%s's %q cannot be compared: %s", given.Name, given.PotentBy, why)
	}
	held, ok := h[at].Given[given.PotentBy]
	if !ok {
		return false, refuse(fmt.Sprintf("the held copy has no %q", given.PotentBy))
	}
	giving, ok := given.Given[given.PotentBy]
	if !ok {
		return false, refuse(fmt.Sprintf("the giving has no %q", given.PotentBy))
	}
	wins, err := Potency(held, giving)
	if err != nil {
		return false, refuse(err.Error())
	}
	return wins, nil
}
