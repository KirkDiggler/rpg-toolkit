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
				return 0, fmt.Errorf("%w called %q", ErrNoNumber, name)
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

// ErrNoNumber is a number a status reads that the holder does not have:
// "no number called \"monk_level\"". [Fill] and [ArmorClassOf] wrap it, so
// a caller can tell an answer this holder cannot read (Martial Arts given
// to a creature with no monk level) from a broken sheet, and refuse only
// what needed the number.
var ErrNoNumber = errors.New("no number")

// ErrUseConflict is two statuses whose [Use] answers for one weapon offer
// different abilities or different dice. Competing offers on one attack
// are the player's choice (design ruling R22, 2026-10-06): shown as
// available, never resolved by the order they answered in or by the best
// ability, and failing closed without a pick, so [UseOf] refuses. It is
// also one status's own answers setting different dice. A [*UseConflict]
// carries who offered what.
var ErrUseConflict = errors.New("both change how this weapon attacks; the choice is yours and none was made")

// UseConflict is [ErrUseConflict] with the two sources that compete, in
// the order they offered. Its Error is the words a player reads on the
// action panel: "Martial Arts and Shillelagh both change how this weapon
// attacks; the choice is yours and none was made", each named by its
// Title (its Status when it has none), or "Giant Grip sets different dice
// for the same weapon (1d10 and 1d12)" when both are one status's own.
type UseConflict struct {
	First, Second SourcedUse
}

// Error is the conflict in a player's words.
func (c *UseConflict) Error() string {
	first, second := c.First.name(), c.Second.name()
	if c.First.Status == c.Second.Status {
		return fmt.Sprintf("%s sets different dice for the same weapon (%s and %s)", first, c.First.Use.Dice, c.Second.Use.Dice)
	}
	return fmt.Sprintf("%s and %s %s", first, second, ErrUseConflict)
}

// Is makes errors.Is(err, ErrUseConflict) true for a *UseConflict.
func (c *UseConflict) Is(target error) bool { return target == ErrUseConflict }

// name is what a player is shown for the source: its Title, or its Status
// in words ([NameOf]) when it has none.
func (u SourcedUse) name() string {
	if u.Title != "" {
		return u.Title
	}
	return NameOf(u.Status)
}

// UseOf is several sources' [Use] answers for one weapon as one: every
// Ability offered, each once in the order first offered; the Dice that any
// sets; the highest DiceAtLeast any sets; and Magical if any is.
//
// A replacement (Dice) and an at-least die (DiceAtLeast) are two stages of
// one attack, never rivals: the replacement is the weapon's normal damage
// and the at-least die is held against it ([Use.DamageDice]), so both are
// kept (Shillelagh's 1d8 and Martial Arts' die on one club). Two at-least
// dice fold to the higher by average, the first given on a tie (Tavern
// Brawler's d4 and the Unarmed Fighting style's d6 over one unarmed
// strike). One status's own answers always combine their abilities. Two
// statuses fold only when they offer the same abilities (in any order)
// and the same Dice; one that offers no ability, or no Dice, does not
// compete on it. DiceBy and DiceAtLeastBy are left for [Fill] to have
// read first: a Use whose step is still set is taken as setting no dice.
//
// Errors: two statuses offering different abilities or different Dice, or
// one status's own answers setting different Dice — a [*UseConflict]
// naming both ([ErrUseConflict]). Martial Arts' Dexterity and
// Shillelagh's Wisdom on one club is such a conflict: which ability the
// attack uses is the player's pick, never the rulebook's. An at-least die
// that is not dice ("NdM") is refused when there is another to weigh it
// against.
func UseOf(uses []SourcedUse) (Use, error) {
	var out Use
	var dice, ability *SourcedUse
	for i, u := range uses {
		if len(u.Use.Ability) > 0 {
			if ability == nil {
				ability = &uses[i]
			} else if ability.Status != u.Status && !sameAbilities(ability.Use.Ability, u.Use.Ability) {
				return Use{}, &UseConflict{First: *ability, Second: u}
			}
		}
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
		switch floor := u.Use.DiceAtLeast; {
		case floor == "" || floor == out.DiceAtLeast:
		case out.DiceAtLeast == "":
			out.DiceAtLeast = floor
		default:
			higher, err := higherDice(out.DiceAtLeast, floor)
			if err != nil {
				return Use{}, err
			}
			out.DiceAtLeast = higher
		}
		out.Magical = out.Magical || u.Use.Magical
	}
	return out, nil
}

// sameAbilities is whether a and b offer the same abilities, in any order.
func sameAbilities(a, b []effects.Value) bool {
	for _, v := range a {
		if !slices.Contains(b, v) {
			return false
		}
	}
	for _, v := range b {
		if !slices.Contains(a, v) {
			return false
		}
	}
	return true
}

// CannotAny reads the answers to [Can] asked with FacetWhat what: whether
// what is taken away, and the names of the statuses that take it, each
// once, in order. Only answers that apply count; a [Cannot] that does not
// name what takes nothing. Asked about reacting ([CanReact]), a Cannot
// that names acting ([CanAct]) takes it too: acting is actions, bonus
// actions and reactions.
func CannotAny(answers []Answer, what effects.Value) (bool, []string) {
	var by []string
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		for _, c := range Of[Cannot](a.Do) {
			takes := slices.Contains(c.What, what) || (what == CanReact && slices.Contains(c.What, CanAct))
			if takes && !slices.Contains(by, a.Status) {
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
