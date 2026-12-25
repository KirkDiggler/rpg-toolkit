// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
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

// ErrUseConflict is two [Use] answers for one weapon that set different
// dice: which die the attack deals is a rules call nothing here makes, so
// [UseOf] refuses rather than letting the order pick. A [*UseConflict]
// carries who offered what.
var ErrUseConflict = errors.New("set different dice for the same weapon")

// UseConflict is [ErrUseConflict] with the two sources that disagree, in
// the order they offered. Its Error is the words a player reads on the
// action panel: "Martial Arts (1d6) and Shillelagh (1d8) set different
// dice for the same weapon", each named by its Title (its Status when it
// has none), or "Martial Arts sets different dice for the same weapon
// (1d4 and 1d6)" when both are one status's own.
type UseConflict struct {
	First, Second SourcedUse
}

// Error is the conflict in a player's words.
func (c *UseConflict) Error() string {
	first, second := c.First.name(), c.Second.name()
	if c.First.Status == c.Second.Status {
		return fmt.Sprintf("%s sets different dice for the same weapon (%s and %s)", first, c.First.Use.Dice, c.Second.Use.Dice)
	}
	return fmt.Sprintf("%s (%s) and %s (%s) %s", first, c.First.Use.Dice, second, c.Second.Use.Dice, ErrUseConflict)
}

// Is makes errors.Is(err, ErrUseConflict) true for a *UseConflict.
func (c *UseConflict) Is(target error) bool { return target == ErrUseConflict }

// name is what a player is shown for the source: its Title, or its Status
// when it has none.
func (u SourcedUse) name() string {
	if u.Title != "" {
		return u.Title
	}
	return u.Status
}

// UseOf is several sources' [Use] answers for one weapon as one: every
// Ability offered, each once in the order first offered, so the best can be
// taken; the Dice that any sets; and Magical if any is (Martial Arts and
// Shillelagh on one club: Shillelagh's 1d8, Dexterity or Wisdom, magical).
// Two that set the same Dice fold. DiceBy is left for [Fill] to have read
// first: a Use whose DiceBy is still set is taken as setting no Dice.
//
// Errors: two that set different Dice, a [*UseConflict] naming both
// ([ErrUseConflict]).
func UseOf(uses []SourcedUse) (Use, error) {
	var out Use
	var dice *SourcedUse
	for i, u := range uses {
		for _, a := range u.Use.Ability {
			if !slices.Contains(out.Ability, a) {
				out.Ability = append(out.Ability, a)
			}
		}
		if u.Use.Dice != "" {
			if dice == nil {
				dice, out.Dice = &uses[i], u.Use.Dice
			} else if dice.Use.Dice != u.Use.Dice {
				return Use{}, &UseConflict{First: *dice, Second: u}
			}
		}
		out.Magical = out.Magical || u.Use.Magical
	}
	return out, nil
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
