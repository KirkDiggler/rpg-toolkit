// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// target_holds.go is the one check of a target's statuses
// (rpg-project#2066): a when may ask whether the target of an attack holds
// any status, by its id, and the event answers yes or no for every id the
// game's statuses ask. A status asking about one status by a word of its
// own (surprised, yet to act, a mark) is not a thing a status can say: the
// held list is the answer.

// FacetTargetHolds is the start of the facet a when asks whether the
// target holds a status with: [TargetHolds] of the status's id, Yes or No.
// It is written "target_holds:<id>" in a status's when, and target_holds:
// <id> in an author's.
const FacetTargetHolds effects.Facet = "target_holds"

// holdsSep is what parts [FacetTargetHolds] from the id it asks about. A
// status id names a ref ([CheckID]), and a ref's id holds no ":".
const holdsSep = ":"

// TargetHolds is the facet a when asks whether the target holds the
// status id with: Yes when it holds a copy of it, No when it holds none.
func TargetHolds(id string) effects.Facet {
	return FacetTargetHolds + holdsSep + effects.Facet(id)
}

// HoldsAsked is the status id facet asks the target holds, and whether
// facet is one of [TargetHolds]'s.
func HoldsAsked(facet effects.Facet) (string, bool) {
	id, ok := strings.CutPrefix(string(facet), string(FacetTargetHolds)+holdsSep)
	return id, ok && id != ""
}

// knownFacet is whether a when may name facet: one of the package's facets
// or one of [TargetHolds]'s.
func knownFacet(facet effects.Facet) bool {
	_, holds := HoldsAsked(facet)
	return facets[facet] || holds
}

// carriesTargetHolds is every event whose facts say, for every id a game
// asks ([Game.AsksHolding]), whether the target holds it: the events of an
// attack and of a blow, which have a target. A when that asks
// [TargetHolds] on any other event is refused when it is read ([Decode]):
// the fact would be missing every time, and the effect would depend, and
// refuse, every time it is asked.
var carriesTargetHolds = wordSet(Attack, DeclaresAttack, Attacked, AttackProceeds, Hit, OtherAttacked,
	Damage, Damaged, Hurt, DroppedToZero)

// holdsOnSubjects refuses a when asking [TargetHolds] of an effect or an
// ending on an event that does not carry it ([carriesTargetHolds]).
func holdsOnSubjects(on []effects.Subject, whens []effects.When) error {
	for _, when := range whens {
		for _, facet := range slices.Sorted(maps.Keys(when)) {
			id, ok := HoldsAsked(facet)
			if !ok {
				continue
			}
			for _, subject := range on {
				if !carriesTargetHolds[subject] {
					return fmt.Errorf("asks whether the target holds %q on %q, which has no target to ask: target_holds is asked on %s",
						id, subject, carriedWords(carriesTargetHolds))
				}
			}
		}
	}
	return nil
}

// carriedWords is set's subjects in order, joined for a refusal.
func carriedWords(set map[effects.Subject]bool) string {
	words := make([]string, 0, len(set))
	for _, s := range slices.Sorted(maps.Keys(set)) {
		words = append(words, string(s))
	}
	return strings.Join(words, ", ")
}

// TargetHoldsFacts is the facts an event carries about its target's
// statuses: for every id in asked ([Game.AsksHolding]), [TargetHolds] of
// it, Yes when target holds a copy of that status (inert or not; a held
// status a player is never told of counts, [Game.Quiet]) and No when it
// holds none. The held list is the whole of what the target holds, so the
// answer is never missing: an asked id is a real no, never unknown.
func TargetHoldsFacts(asked []string, target Held) effects.Facts {
	out := make(effects.Facts, len(asked))
	for _, id := range asked {
		holds := slices.ContainsFunc(target, func(st Status) bool { return st.Name == id })
		out[TargetHolds(id)] = yesOrNo(holds)
	}
	return out
}

// holdsWords is the words for [TargetHolds] of id said with g, under the
// leak guard: they name the status only when the attacker's sheet would
// show it. Today a sheet lists every status its holder holds, to every
// reader, but a quiet one ([Game.Quiet]); so "would show" is a status g
// has that is not quiet, named by its title as g has it (a world
// status's author's name included). A quiet status is said as something
// the attacker is not shown. A status g does not have (a world status, in
// words said with the rulebook's game alone) is said as a status of the
// target's, unnamed: true whether or not its sheet shows it. Deferred: a
// sheet that shows a status to one reader and not another (a veil,
// testimony), which would make "would show" a question of who is reading.
func (g *Game) holdsWords(id string) FactWords {
	switch {
	case !g.Has(id):
		return yesNoWords("Depends on a status of the target's",
			"The target holds a status this asks about", "The target does not hold a status this asks about")
	case g.Quiet(id):
		return yesNoWords("Depends on something about the target you are not shown",
			"Something about the target you are not shown is so", "Something about the target you are not shown is not so")
	}
	title, err := g.titleOf(id)
	if err != nil || title == "" {
		title = TitleOf(nil, id)
	}
	return yesNoWords("Depends on whether the target is under "+title,
		"The target is under "+title, "The target is not under "+title)
}

// statusInWords is e's label with id, the status e's value names, said as g
// has it, under [Game.holdsWords]' leak guard: a status g has that a
// player is told of by its title as g has it (a world status's author's
// name included); a quiet one ([Game.Quiet]) as something not shown; and
// one g does not have (a world status, said with the rulebook's game
// alone) by no name. A when asking [TargetHolds] says the quiet status as
// "something about the target you are not shown", as its fact's words do.
func (g *Game) statusInWords(e entry, id string) string {
	asks := e.word == wordTargetHolds
	switch {
	case g.Quiet(id) && asks:
		return "only when something about the target you are not shown is so"
	case g.Quiet(id):
		return strings.ReplaceAll(e.label, "{value}", "something you are not shown")
	case !g.Has(id) && asks:
		return strings.ReplaceAll(e.label, "{value}", "a status this asks about")
	case !g.Has(id):
		return strings.ReplaceAll(e.label, "{value}", "a status this names")
	}
	title, err := g.titleOf(id)
	if err != nil || title == "" {
		title = TitleOf(nil, id)
	}
	return strings.ReplaceAll(e.label, "{value}", title)
}

// factWordsOf is facet's words said with g: its entry in [factWords],
// [Game.holdsWords] for one of [TargetHolds]'s, and otherwise one of the
// status's own resources ([poolWords]).
func (g *Game) factWordsOf(facet effects.Facet) FactWords {
	if words, known := factWords[facet]; known {
		return words
	}
	if id, ok := HoldsAsked(facet); ok {
		return g.holdsWords(id)
	}
	return poolWords(facet)
}
