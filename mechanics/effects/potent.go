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

// tieGoesToTheLater is which of two equally potent copies answers: the
// later given. It follows the PHB errata to "Combining Magical Effects"
// ("or the most recent effect applies if the castings are equally potent
// and their durations overlap") as a reviewer remembers it; we are fairly
// sure of the wording and have not checked it against the printed text.
// Setting it false makes the first given answer on a tie instead.
const tieGoesToTheLater = true

// potencyBound is the largest whole number, and the most dice and sides,
// a value may have and still be compared: larger ones are refused rather
// than overflowing.
const potencyBound = 1_000_000

// Potency is whether given is more potent than held, two values a status's
// PotentBy names in Given:
//
//   - two whole numbers compare by value: an int, an int64, a float64 or a
//     json.Number, each with no fraction ("3.0" is 3), finite, and at most
//     a million either way;
//   - two dice, written "NdS" or "dS" (1 to a million dice of 1 to a
//     million sides), compare by their average, N*(S+1)/2: a d8 beats a
//     d6, and 2d4 (5) beats 1d8 (4.5);
//   - a number and dice cannot be compared (is a flat 3 more than 1d4?),
//     nor can anything else ("1d6+1", 2.5, "1d0", +Inf): it fails, in
//     words.
//
// A tie is not more potent.
func Potency(held, given any) (bool, error) {
	c, err := comparePotency(held, given)
	return c > 0, err
}

// comparePotency is given against held: 1 when given is more potent, 0
// when equal, -1 when less, with Potency's refusals.
func comparePotency(held, given any) (int, error) {
	h, hDice, hok := potencyOf(held)
	g, gDice, gok := potencyOf(given)
	switch {
	case !hok:
		return 0, fmt.Errorf("%s is neither a whole number nor dice like \"1d6\" within a million", sayValue(held))
	case !gok:
		return 0, fmt.Errorf("%s is neither a whole number nor dice like \"1d6\" within a million", sayValue(given))
	case hDice != gDice:
		return 0, fmt.Errorf("%s is %s and %s is %s", sayValue(held), kindWord(hDice), sayValue(given), kindWord(gDice))
	}
	switch {
	case g > h:
		return 1, nil
	case g < h:
		return -1, nil
	}
	return 0, nil
}

// potencyOf is v's potency, twice over so dice averages stay whole (a
// number n is 2n; NdS is N*(S+1)), whether v is dice, and whether it can
// be compared at all.
func potencyOf(v any) (int, bool, bool) {
	whole := func(f float64) (int, bool, bool) {
		// NaN is never its own Trunc, and an infinity is past the bound.
		if f != math.Trunc(f) || math.Abs(f) > potencyBound {
			return 0, false, false
		}
		return 2 * int(f), false, true
	}
	switch v := v.(type) {
	case int:
		return whole(float64(v))
	case int64:
		return whole(float64(v))
	case float64:
		return whole(v)
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return 0, false, false
		}
		return whole(f)
	case string:
		count, size, ok := strings.Cut(v, "d")
		if !ok {
			return 0, false, false
		}
		if count == "" {
			count = "1"
		}
		n, nok := diceCount(count)
		s, sok := diceCount(size)
		if !nok || !sok {
			return 0, false, false
		}
		return n * (s + 1), true, true
	}
	return 0, false, false
}

// diceCount is text as a count of dice or of sides: digits only, 1 to a
// million.
func diceCount(text string) (int, bool) {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 || n > potencyBound {
		return 0, false
	}
	return n, true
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

// ranked reports whether st's copies are ranked by potency: an Overlap
// status with a PotentBy.
func ranked[D any](st Status[D]) bool { return st.Again == Overlap && st.PotentBy != "" }

// answering is, for every Overlap status held, by name, the index of the
// copy that answers: the first given, or, when the first copy held ranks
// its copies ([ranked]), the most potent by its PotentBy, the later on a
// tie ([tieGoesToTheLater]). When two copies cannot be compared, or one
// lacks the value, no copy of that name answers and why says so: it fails
// closed, every copy telling why (Take refuses such a giving, so only a
// Held built by hand reaches it).
func (h Held[D]) answering() map[string]overlapAnswer {
	out := map[string]overlapAnswer{}
	for i, st := range h {
		if st.Again != Overlap {
			continue
		}
		a, seen := out[st.Name]
		if !seen {
			a = overlapAnswer{at: -1, key: st.PotentBy} // the first copy's ranking holds for the name
		}
		switch {
		case a.why != "":
		case a.key == "":
			if !seen {
				a.at = i
			}
		default:
			a = rankNext(a, h, i)
		}
		out[st.Name] = a
	}
	return out
}

// overlapAnswer is which copy of an Overlap status answers (at), or -1
// with why no copy can; key is the value its copies are ranked by, empty
// when they are not.
type overlapAnswer struct {
	at       int
	key, why string
}

// rankNext is a with the copy at i of h ranked against the copy
// answering so far: it answers when more potent, or equal and
// [tieGoesToTheLater]. A copy lacking the value, or one the other cannot
// be compared with, leaves no copy answering, with why.
func rankNext[D any](a overlapAnswer, h Held[D], i int) overlapAnswer {
	st := h[i]
	value, ok := st.Given[a.key]
	if !ok {
		return overlapAnswer{at: -1, key: a.key, why: refusal(st.Name, a.key, fmt.Sprintf("a held copy has no %q", a.key))}
	}
	if a.at < 0 {
		a.at = i
		return a
	}
	c, err := comparePotency(h[a.at].Given[a.key], value)
	if err != nil {
		return overlapAnswer{at: -1, key: a.key, why: refusal(st.Name, a.key, err.Error())}
	}
	if c > 0 || (c == 0 && tieGoesToTheLater) {
		a.at = i
	}
	return a
}

// refusal is why name's copies cannot be ranked by key.
func refusal(name, key, why string) string {
	return fmt.Sprintf("%s's %q cannot be compared: %s", name, key, why)
}

// Outranks reports whether given, once taken, would be the copy that
// answers, when given ranks its copies (an Overlap status with a
// PotentBy): true when nothing of its name is held, or when its value is
// at least as potent as every held copy's ([Potency]; a tie goes to the
// later, [tieGoesToTheLater]); false when a held copy is more potent and
// given would wait. Either way Take holds it. It is false, with no error,
// for a status that does not rank its copies. It changes nothing.
//
// It fails, as Take then does, when given or a held copy lacks the value,
// or the two cannot be compared, naming the status and the value.
func (h Held[D]) Outranks(given Status[D]) (bool, error) {
	if !ranked(given) {
		return false, nil
	}
	giving, ok := given.Given[given.PotentBy]
	if !ok {
		return false, fmt.Errorf("%s", refusal(given.Name, given.PotentBy, fmt.Sprintf("the giving has no %q", given.PotentBy)))
	}
	wins := true
	for _, st := range h {
		if st.Name != given.Name {
			continue
		}
		held, ok := st.Given[given.PotentBy]
		if !ok {
			return false, fmt.Errorf("%s", refusal(given.Name, given.PotentBy, fmt.Sprintf("a held copy has no %q", given.PotentBy)))
		}
		c, err := comparePotency(held, giving)
		if err != nil {
			return false, fmt.Errorf("%s", refusal(given.Name, given.PotentBy, err.Error()))
		}
		if c < 0 || (c == 0 && !tieGoesToTheLater) {
			wins = false
		}
	}
	return wins, nil
}
