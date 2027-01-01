// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// holder_facts.go is what a sheet question is asked with, written once
// (rpg-project#2072). The same table says what [Game.Check] lets an effect
// on a sheet question be narrowed by, what every asker puts on the question
// ([QuestionFacts]), and what a creature must be able to say to hold a
// status at all ([Holdable]): so an effect that passes the check is always
// answerable by every creature it can be given to.

// asked is what one sheet question is asked with: the facts it carries,
// and whether the holder's own numbers fill its steps.
type asked struct {
	facets  []effects.Facet
	numbers bool
}

// askedWith is every sheet question, which is folded strictly, now: an
// answer that waits on a fact the question does not carry cannot be given
// and refuses the whole read. A speed that refuses stops every turn
// crossing of its holder's fight; a can that refuses stops every offer,
// action and step it has.
//
//   - Armor class and speed are asked with armored and shield
//     ([FacetArmored], [FacetShield]), each as the sheet says it
//     ([SheetFacts]).
//   - How the creature is seen, what compels its turn, its initiative bonus,
//     its hit point maximum and what its spent hit dice heal are asked with
//     no facts.
//   - Sight is asked with no facts and no numbers ([ReadSheet]'s
//     blindsight).
//   - [Can] is asked with what alone for each of move, act, notice, see and
//     speak ([sheetCans]). Other doors ask it with more (a hand's slot when
//     a weapon is let go), and are told apart by their own what: the row
//     binds only an effect whose when admits one of those five, or names no
//     what ([sheetAsked]).
//
// A resource (the status's own, or one of the status it works from) is the
// status's own to answer, and is not a fact of the question.
var askedWith = map[effects.Subject]asked{
	ArmorClass:   {facets: []effects.Facet{FacetArmored, FacetShield}, numbers: true},
	Speed:        {facets: []effects.Facet{FacetArmored, FacetShield}, numbers: true},
	Appearance:   {numbers: true},
	Sheet:        {numbers: true},
	Initiative:   {numbers: true},
	MaxHitPoints: {numbers: true},
	HitDice:      {numbers: true},
	Sight:        {},
	Can:          {facets: []effects.Facet{FacetWhat}, numbers: true},
}

// sheetSays is what facts says of facet, for each facet a sheet question is
// asked with but what (which each asker puts on itself).
var sheetSays = map[effects.Facet]func(SheetFacts) Said{
	FacetArmored: func(f SheetFacts) Said { return f.Armored },
	FacetShield:  func(f SheetFacts) Said { return f.Shield },
}

// QuestionFacts is the facts subject is asked with, as facts says them: a
// fact the sheet leaves [Unsaid] is left out, so a status narrowed by it
// depends and its holder could not have been given it ([Holdable]). The
// askers of armor class and speed ([ReadSheet], and resolution's) build
// their facts here, so those questions carry exactly what [Game.Check] lets
// an effect on them read. The questions asked with no facts, Can (what
// alone) and Sight are built by their askers by hand, carrying nothing the
// table does not list. [Can]'s what
// is the asker's own and is not in it; a subject that is no sheet question
// has no facts here.
func QuestionFacts(subject effects.Subject, facts SheetFacts) effects.Facts {
	out := effects.Facts{}
	for _, facet := range askedWith[subject].facets {
		says, ok := sheetSays[facet]
		if !ok {
			continue
		}
		if said := says(facts); said != Unsaid {
			out[facet] = yesOrNo(said == SaysYes)
		}
	}
	return out
}

// sheetAsked is whether an effect on subject, narrowed by when, is bound by
// subject's row of [askedWith]. Every when on a sheet question is, but on
// [Can] only one that admits a what [ReadSheet] asks ([sheetCans]), or
// names no what: one naming only another door's what (unequip) is asked
// there, with that door's facts. A hole standing for the what may be any of
// them, so it is bound.
func sheetAsked(subject effects.Subject, when map[string]any) bool {
	if subject != Can {
		return true
	}
	what, named := when[string(FacetWhat)]
	if !named {
		return true
	}
	var values []any
	switch v := what.(type) {
	case []any:
		values = v
	default:
		values = []any{v}
	}
	for _, v := range values {
		s, _ := v.(string)
		if strings.HasPrefix(s, "$") || slices.Contains(sheetCans, effects.Value(s)) {
			return true
		}
	}
	return false
}

// askedWithWords is the facts subject is asked with, as a refusal says them.
func askedWithWords(subject effects.Subject) string {
	given := askedWith[subject].facets
	if len(given) == 0 {
		return "it is asked with no facts"
	}
	words := make([]string, 0, len(given))
	for _, f := range given {
		words = append(words, string(f))
	}
	return "it is asked with " + strings.Join(words, " and ")
}

// ErrCannotHold is a status a creature cannot be given, because an answer
// it makes to a sheet question reads a fact the creature's sheet does not
// say, or a number it does not have ([Holdable]).
var ErrCannotHold = errors.New("status: its holder cannot answer it")

// Holdable is whether a creature whose sheet says facts can hold st: for
// every effect of st on a sheet question ([askedWith]), each fact its when
// narrows by is one the sheet says ([QuestionFacts]), and each number its
// steps read is one of the sheet's own numbers or st's given ones
// ([FillFor]). A status that fails it would refuse every read of that
// question for as long as it is held, so a giving door refuses it here,
// when it is given, and never at each later read.
//
// Errors: [ErrCannotHold], naming st, its effect, the question and what is
// missing; a caller puts the holder in front.
func Holdable(st Status, facts SheetFacts) error {
	for i, effect := range st.Effects {
		for _, subject := range effect.On {
			row, strict := askedWith[subject]
			if !strict {
				continue
			}
			bound := len(effect.When) == 0
			said := QuestionFacts(subject, facts)
			for _, when := range effect.When {
				if !sheetAsked(subject, whenWords(when)) {
					continue
				}
				bound = true
				for _, facet := range slices.Sorted(maps.Keys(when)) {
					if facet == FacetWhat || !slices.Contains(row.facets, facet) {
						continue
					}
					if _, ok := said[facet]; !ok {
						return fmt.Errorf("%w: %s's %s on %q reads whether its holder is %s, which its sheet does not say",
							ErrCannotHold, st.Name, effectName(effect, i), subject, facet)
					}
				}
			}
			if !bound {
				continue
			}
			numbers := map[string]int(nil)
			if row.numbers {
				numbers = facts.Numbers
			}
			if _, err := FillFor(st, effect.Do, numbers); err != nil {
				return fmt.Errorf("%w: %s's %s on %q: %w", ErrCannotHold, st.Name, effectName(effect, i), subject, err)
			}
		}
	}
	return nil
}

// AnyoneCanHold is whether every creature can hold st, whatever its sheet:
// [Holdable] for the least a sheet says, which a monster's stat block is
// (armored unsaid, its six ability modifiers and its proficiency, no
// levels). A giving that names no holder of its own (a thing's give, a
// site's apply_status) may give only such a status; one that reads a class
// level or what its holder wears is given by the door that knows its
// holder.
//
// Errors: as [Holdable].
func AnyoneCanHold(st Status) error {
	return Holdable(st, leastSheet())
}

// leastSheet is the least a creature's sheet says: armored unsaid, shield
// said, and only the numbers every creature has.
func leastSheet() SheetFacts {
	numbers := map[string]int{"proficiency": 2, NumberHalfProficiency: 1}
	for _, ability := range []string{"str", "dex", "con", "int", "wis", "cha"} {
		numbers[ability+"_mod"] = 0
	}
	return SheetFacts{Shield: SaysNo, Numbers: numbers}
}

// whenWords is when as the check reads a written when: facets by name.
func whenWords(when effects.When) map[string]any {
	out := make(map[string]any, len(when))
	for facet, values := range when {
		list := make([]any, 0, len(values))
		for _, v := range values {
			list = append(list, string(v))
		}
		out[string(facet)] = list
	}
	return out
}

// effectName is effect i as a refusal names it: its name, or its place.
func effectName(effect Effect, i int) string {
	if effect.Name != "" {
		return fmt.Sprintf("%q", effect.Name)
	}
	return fmt.Sprintf("effect %d", i)
}
