// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package kits

import (
	"slices"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Place is where in a holder an authored word may appear.
type Place string

const (
	// PlaceCharges is the holder's charges.
	PlaceCharges Place = "charges"
	// PlaceRefills is when the charges come back.
	PlaceRefills Place = "refills"
	// PlaceLetsEntry is one entry of lets: one ability the holder lets its
	// user use.
	PlaceLetsEntry Place = "lets entry"
	// PlaceWith is the values an ability is used with. Its words belong to
	// the ability chosen and are on that `use` value's With; the table itself
	// has no rows of this place.
	PlaceWith Place = "with"
	// PlaceCost is what one use costs the holder.
	PlaceCost Place = "cost"
	// PlaceGive is the words an effect written in place is made of: what a
	// `give` entry gives its holder.
	PlaceGive Place = "give"
	// PlaceUntil is how long a status a `give` writes lasts. It is written only
	// beside `status`.
	PlaceUntil Place = "until"
	// PlaceDefined is the status a `give` writes, in full. Its words are the
	// status table's own (the status package's `Words`), and the table itself has
	// no rows of this place.
	PlaceDefined Place = "defined"
	// PlaceUses is an entry's own count: how many times it can be used and when
	// they come back.
	PlaceUses Place = "uses"
)

// Shape is what an authored word takes as its value. A shape that means what a
// status shape means is spelled the same, so a studio control built for one
// serves the other.
type Shape string

const (
	// ShapeOneOf takes exactly one of the word's Values.
	ShapeOneOf Shape = "one of"
	// ShapeListOf takes a non-empty list of the word's Values, none repeated.
	ShapeListOf Shape = "list of"
	// ShapeWholeNumber takes a whole number within the word's Bounds.
	ShapeWholeNumber Shape = "whole number"
	// ShapeText takes non-empty text.
	ShapeText Shape = "text"
	// ShapeTrueOrFalse takes true or false.
	ShapeTrueOrFalse Shape = "true or false"
	// ShapeList takes a non-empty list of entries, each written with the
	// words of the word's Holds place.
	ShapeList Shape = "list"
	// ShapeAmount takes a whole number within the word's Bounds, or dice with an
	// optional bonus ("2d4", "1d10+1").
	ShapeAmount Shape = "number or dice"
	// ShapeEntries takes an object of words of the word's Holds place.
	ShapeEntries Shape = "entries"
)

// Bounds is the range a number word accepts, both ends included.
type Bounds struct {
	Min int
	// Max is the most it takes. It means nothing when NoMax is true; a zero
	// Max never means "no limit".
	Max   int
	NoMax bool
}

// Value is one closed value of a word.
type Value struct {
	// Word is what the author writes.
	Word string
	// Label is how a studio reads the word with this value.
	Label string
	// With is, for a value of `use`, the words its `with` takes, in order;
	// nil for every other value.
	With []Word
	// NeedsCount is, for a value of `use`, whether an entry that uses it must
	// also write `uses` or a `cost`; false for every other value. A form that
	// draws the entry offers and requires one of the two when it is true.
	NeedsCount bool
}

// Word is one word an author may write.
type Word struct {
	// Word is what the author writes.
	Word string
	// Place is where it may appear.
	Place Place
	// Shape is what it takes as its value.
	Shape Shape
	// Values are the words it accepts, for a closed shape; nil otherwise.
	Values []Value
	// Holds is, for a list or entries word, the place whose words write each
	// entry; empty otherwise.
	Holds Place
	// Required is whether the holder must write the word.
	Required bool
	// Bounds is the range a number word accepts; nil for any other shape.
	Bounds *Bounds
	// Label is how a studio reads it to a person, lower-case first, with
	// {value} where its value goes.
	Label string
	// OrWord, when set, is the word of the same place that stands where this one
	// would: the holder writes exactly one of the two, so neither is Required
	// alone. Empty for a word with no such partner.
	OrWord string
}

// WordsInput asks for the table of words. It has no fields today.
type WordsInput struct{}

// WordsOutput is the table of words in the table's order: charges, refills, a
// lets entry and cost, each place's words in the order the table lists them.
type WordsOutput struct {
	Words []Word
}

// Words returns every word an author may write for a kit, for a studio to
// draw from. It is the same table [Compile] reads, and it does not hold the
// words of the holder itself (an item's `name`, `slot`, `unique`, and its
// `charges` and `lets` blocks): the holder lists those, and lists these after
// them. Each call returns its own copy.
//
// The `cost` word `charges` can be at most the kit's own `charges.max`. A
// table cannot say a limit that depends on another word, so it says there is no
// upper limit and [Compile] keeps refusing a cost the kit cannot pay.
func Words(_ *WordsInput) *WordsOutput {
	out := &WordsOutput{}
	for _, e := range table {
		out.Words = append(out.Words, e.public())
	}
	return out
}

// entry is one row of the table.
type entry struct {
	place    Place
	name     string
	shape    Shape
	label    string
	required bool
	values   []value
	holds    Place
	bounds   *Bounds
	orWord   string
}

// value is one closed value and what it maps to. The mapping is never shown to
// an author: a rest word to its reset type.
type value struct {
	word  string
	label string
	reset coreResources.ResetType
	with  []Word
	// needsCount is [Value.NeedsCount].
	needsCount bool
}

func (e entry) public() Word {
	w := Word{
		Word: e.name, Place: e.place, Shape: e.shape, Holds: e.holds,
		Required: e.required, Label: e.label, OrWord: e.orWord,
	}
	if e.bounds != nil {
		b := *e.bounds
		w.Bounds = &b
	}
	for _, v := range e.values {
		w.Values = append(w.Values, Value{Word: v.word, Label: v.label, With: cloneWords(v.with), NeedsCount: v.needsCount})
	}
	return w
}

func cloneWords(in []Word) []Word {
	if in == nil {
		return nil
	}
	out := make([]Word, len(in))
	for i, w := range in {
		out[i] = w
		if w.Bounds != nil {
			b := *w.Bounds
			out[i].Bounds = &b
		}
		out[i].Values = slices.Clone(w.Values)
	}
	return out
}

// table is every word an author may write for a kit. Every word, its place,
// its label and what it maps to lives here and only here. The order is the
// order a refusal offers the words in.
var table = []entry{
	{place: PlaceCharges, name: wordMax, shape: ShapeWholeNumber, required: true, bounds: &Bounds{Min: 1, Max: 1000}, label: "holds {value} charges"},
	{place: PlaceCharges, name: wordRefills, shape: ShapeEntries, holds: PlaceRefills, label: "when its charges come back"},

	{place: PlaceRefills, name: wordOn, shape: ShapeListOf, required: true, label: "back to full on {value}", values: []value{
		{word: "short rest", label: "a short rest", reset: coreResources.ResetShortRest},
		{word: "long rest", label: "a long rest", reset: coreResources.ResetLongRest},
	}},

	{place: PlaceLetsEntry, name: wordUse, shape: ShapeOneOf, orWord: wordGive, label: "lets its holder use {value}", values: abilityValues()},
	{place: PlaceLetsEntry, name: wordWith, shape: ShapeEntries, holds: PlaceWith, label: "the values the ability is used with"},
	{place: PlaceLetsEntry, name: wordCost, shape: ShapeEntries, holds: PlaceCost, label: "what one use costs the item"},
	{place: PlaceLetsEntry, name: wordUses, shape: ShapeEntries, holds: PlaceUses, label: "how many times it can be used before it comes back"},

	{place: PlaceLetsEntry, name: wordGive, shape: ShapeEntries, holds: PlaceGive, orWord: wordUse, label: "gives its holder an effect"},

	{place: PlaceCost, name: wordCharges, shape: ShapeWholeNumber, required: true, bounds: &Bounds{Min: 1, NoMax: true}, label: "costs {value} of the item's charges"},
	{place: PlaceCost, name: wordAction, shape: ShapeOneOf, label: "the action one use takes", values: []value{
		{word: features.HealActionBonus, label: "costs a bonus action"},
		{word: features.HealActionMain, label: "costs the turn's action"},
	}},

	{place: PlaceUses, name: wordMax, shape: ShapeWholeNumber, required: true, bounds: &Bounds{Min: 1, Max: 1000}, label: "can be used {value} times"},
	{place: PlaceUses, name: wordRefills, shape: ShapeEntries, holds: PlaceRefills, label: "when its uses come back"},

	{place: PlaceGive, name: wordHeal, shape: ShapeAmount, orWord: wordStatus, bounds: &Bounds{Min: features.HealFixedMin, Max: features.HealFixedMax}, label: "regains {value} hit points"},
	{place: PlaceGive, name: wordStatus, shape: ShapeText, orWord: wordHeal, label: "gives its holder the status {value}"},
	{place: PlaceGive, name: wordUntil, shape: ShapeEntries, holds: PlaceUntil, label: "how long this giving lasts"},
	{place: PlaceGive, name: wordDefined, shape: ShapeEntries, holds: PlaceDefined, label: "the status itself, in the words of a status"},

	{place: PlaceUntil, name: wordRounds, shape: ShapeWholeNumber, required: true, bounds: &Bounds{Min: status.UntilRoundsMin, Max: status.UntilRoundsMax}, label: "lasts {value} rounds"},
}

// abilityValues is every named ability as a value of `use`, each with the
// words its `with` takes, built from the rulebook's own list.
func abilityValues() []value {
	var out []value
	for _, ability := range features.AbilityWords(&features.AbilityWordsInput{}).Words {
		v := value{word: ability.Name, label: ability.Label, needsCount: ability.Counted}
		for _, av := range ability.Values {
			v.with = append(v.with, Word{
				Word: av.Word, Place: PlaceWith, Shape: ShapeWholeNumber, Required: av.Required,
				Bounds: &Bounds{Min: av.Min, Max: av.Max, NoMax: av.NoMax}, Label: av.Label,
			})
		}
		out = append(out, v)
	}
	return out
}

// wordsAt lists the words of one place, in table order.
func wordsAt(place Place) []string {
	var out []string
	for _, e := range table {
		if e.place == place {
			out = append(out, e.name)
		}
	}
	return out
}

// find returns the table row for a word of a place.
func find(place Place, word string) entry {
	for _, e := range table {
		if e.place == place && e.name == word {
			return e
		}
	}
	panic("kits: no table row for " + string(place) + " " + word)
}

// valueWords lists the closed values of a word, in table order.
func valueWords(place Place, word string) []string {
	var out []string
	for _, v := range find(place, word).values {
		out = append(out, v.word)
	}
	return out
}

// valueOf returns the closed value of a word an author wrote.
func valueOf(place Place, word, written string) (value, bool) {
	for _, v := range find(place, word).values {
		if v.word == written {
			return v, true
		}
	}
	return value{}, false
}
