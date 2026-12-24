// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Tallied is what several [Bonus] answers come to, split the way the
// courier needs them.
type Tallied struct {
	// Amount is the flat amounts of untyped bonuses, added up; a Subtract
	// bonus's amount is taken away.
	Amount int
	// Dice is the untyped dice that add, in order, which a critical hit
	// doubles.
	Dice []string
	// Kept is the untyped dice that add and that a critical hit does not
	// double (NoCrit), in order.
	Kept []string
	// Minus is the untyped dice a Subtract bonus takes away, in order.
	Minus []string
	// Typed is every bonus with a Type, as written: each is damage of its
	// own type, dealt beside the rest.
	Typed []Bonus
}

// Tally is how 5e combines bonuses, for the courier: flat amounts summed,
// dice to add, dice to keep from a critical's doubling, dice to take away,
// and typed damage set apart. It reads filled bonuses (see [Fill]): a
// DieFrom still set is not counted. Every slice is non-nil.
func Tally(pushes []Bonus) Tallied {
	t := Tallied{Dice: []string{}, Kept: []string{}, Minus: []string{}, Typed: []Bonus{}}
	for _, p := range pushes {
		if p.Type != "" {
			t.Typed = append(t.Typed, p)
			continue
		}
		sign := 1
		if p.Subtract {
			sign = -1
		}
		t.Amount += sign * p.Amount
		switch {
		case p.Dice == "":
		case p.Subtract:
			t.Minus = append(t.Minus, p.Dice)
		case p.NoCrit:
			t.Kept = append(t.Kept, p.Dice)
		default:
			t.Dice = append(t.Dice, p.Dice)
		}
	}
	return t
}

// ArmorClassOf is the holder's armor class from the sheet's own (sheet)
// and what its statuses said to [ArmorClass]: the highest of sheet and
// every [Base] in said, plus the amounts of the untyped [Bonus]es in said.
// numbers are the holder's own (such as "dex_mod"). It fails on a number
// a Base names that numbers does not have.
func ArmorClassOf(sheet int, said []Do, numbers map[string]int) (int, error) {
	best := sheet
	for _, base := range Of[Base](said) {
		n := base.Amount
		for _, name := range base.AmountFrom {
			v, ok := numbers[name]
			if !ok {
				return 0, fmt.Errorf("no number called %q", name)
			}
			n += v
		}
		best = max(best, n)
	}
	return best + Tally(Of[Bonus](said)).Amount, nil
}

// CritFrom is the lowest natural roll that is a critical hit, given what
// the holder's statuses said to [Attack]: the lowest From of any
// [CritRange] in said, and 20 when there is none.
func CritFrom(said []Do) int {
	from := 20
	for _, c := range Of[CritRange](said) {
		if c.From > 0 {
			from = min(from, c.From)
		}
	}
	return from
}

// UseOf is several [Use] answers as one: every Ability offered, each once
// in the order first offered; the Dice of the last that sets any; and
// Magical if any is. DiceBy is left for [Fill] to have read first: a Use
// whose DiceBy is still set is taken as setting no Dice.
func UseOf(uses []Use) Use {
	var out Use
	for _, u := range uses {
		for _, a := range u.Ability {
			if !slices.Contains(out.Ability, a) {
				out.Ability = append(out.Ability, a)
			}
		}
		if u.Dice != "" {
			out.Dice = u.Dice
		}
		out.Magical = out.Magical || u.Magical
	}
	return out
}

// CannotAny reads the answers to [Can] asked with FacetWhat what: whether
// what is taken away, and the names of the statuses that take it, each
// once, in order. Only answers that apply count; a [Cannot] that does not
// name what takes nothing.
func CannotAny(answers []Answer, what effects.Value) (bool, []string) {
	var by []string
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		for _, c := range Of[Cannot](a.Do) {
			if slices.Contains(c.What, what) && !slices.Contains(by, a.Status) {
				by = append(by, a.Status)
			}
		}
	}
	return len(by) > 0, by
}

// SeenDoing is one thing a held status says its holder's body does: the
// activity id and the status that says so.
type SeenDoing struct {
	Activity string
	Status   string
}

// SeenDrawn is one visual drawn on the holder's body and every status that
// draws it, in the order they answered.
type SeenDrawn struct {
	Visual   string
	Statuses []string
}

// Seen is how a holder is seen.
type Seen struct {
	// Body is every status that says what the body does, the one that
	// plays first first: the one given LAST. When it ends, the next plays.
	Body []SeenDoing
	// Drawn is everything drawn on the body, each visual once, in the order
	// first drawn.
	Drawn []SeenDrawn
}

// SeenFrom is how a holder is seen, from its answers to [Appearance] in the
// order its statuses were given (as Held.Ask returns them): the [Show]
// answers that apply, Does into Body (last given first) and Drawn into
// Drawn (each visual once, naming its statuses). It is the old
// conditions.SeenAs on the new shape.
func SeenFrom(answers []Answer) Seen {
	var out Seen
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		for _, show := range Of[Show](a.Do) {
			if show.Does != "" {
				out.Body = append(out.Body, SeenDoing{Activity: show.Does, Status: a.Status})
			}
			if show.Drawn == "" {
				continue
			}
			at := slices.IndexFunc(out.Drawn, func(d SeenDrawn) bool { return d.Visual == show.Drawn })
			if at < 0 {
				out.Drawn = append(out.Drawn, SeenDrawn{Visual: show.Drawn})
				at = len(out.Drawn) - 1
			}
			if !slices.Contains(out.Drawn[at].Statuses, a.Status) {
				out.Drawn[at].Statuses = append(out.Drawn[at].Statuses, a.Status)
			}
		}
	}
	slices.Reverse(out.Body)
	return out
}

// CompelledBy is what compels the holder's turn, from its answers to
// [Sheet] in the order its statuses were given: the first [Compelled] that
// applies (the first command given wins), the status it came from, and
// whether there is one at all.
func CompelledBy(answers []Answer) (Compelled, string, bool) {
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		if c := Of[Compelled](a.Do); len(c) > 0 {
			return c[0], a.Status, true
		}
	}
	return Compelled{}, "", false
}
