// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
)

// Place is where in a status an authored word may appear.
type Place string

const (
	// PlaceStatus is the status itself: name, changes, maintenance and
	// when_given; its other top-level word, again, has a place of its own.
	PlaceStatus Place = "status"
	// PlaceChange is one entry of changes: what the status does.
	PlaceChange Place = "change"
	// PlaceWhen is a change's when: what narrows it.
	PlaceWhen Place = "when"
	// PlaceMaintenance is one rule of maintenance: what ends the status.
	PlaceMaintenance Place = "maintenance rule"
	// PlaceAgain is again, a top-level word of the status, whose closed values
	// say what a second giving does.
	PlaceAgain Place = "again"
	// PlaceWhenGiven is one entry of when_given: something done when the
	// status is given, not while it is held: at a first giving; at a second only
	// when the status says again: starts over; at every giving when it holds
	// nothing.
	PlaceWhenGiven Place = "when given"
	// PlaceEndsAfterGiven is the object an ends_after_given rule holds: the
	// status it waits for, and either a count of its holder's turns or rounds.
	PlaceEndsAfterGiven Place = "ends after given"
	// PlaceSaveWhen is the object a save_when rule holds: when its keeper is
	// asked for a saving throw, which one, how hard, and which answer ends it.
	PlaceSaveWhen Place = "save when"
	// PlaceOccupants is the object occupants holds: what a place does to
	// whoever is in it, when, and the save that softens it.
	PlaceOccupants Place = "occupants"
	// PlaceOccupantDamage is the object an occupants' damage holds: the dice
	// rolled and the type of damage.
	PlaceOccupantDamage Place = "occupant damage"
	// PlaceOccupantSave is the object an occupants' save holds: the ability,
	// how hard, and what a success takes.
	PlaceOccupantSave Place = "occupant save"
	// PlaceCompelled is the object a compelled change holds: which way the
	// holder goes from the one who gave the status, how fast, and what it
	// does when it can get no farther ([Compelled]).
	PlaceCompelled Place = "compelled"
)

// Shape is what an authored word takes as its value.
type Shape string

const (
	// ShapeOneOf takes exactly one of the word's Values.
	ShapeOneOf Shape = "one of"
	// ShapeListOf takes a non-empty list of the word's Values, none repeated.
	ShapeListOf Shape = "list of"
	// ShapeWholeNumber takes a whole number other than zero, signed, from
	// -1000 to 1000.
	ShapeWholeNumber Shape = "whole number"
	// ShapePositiveWholeNumber takes a whole number from 1 to 1000.
	ShapePositiveWholeNumber Shape = "positive whole number"
	// ShapeText takes non-empty text.
	ShapeText Shape = "text"
	// ShapeList takes a list of entries. Each entry holds exactly one word of
	// the word's Holds place, plus any word marked Narrows beside it.
	ShapeList Shape = "list"
	// ShapeEntries takes an object of one or more words of the word's Holds
	// place, each once.
	ShapeEntries Shape = "entries"
	// ShapeNumberOrWords takes a whole number from 1 to 30, or one of the word's
	// Values (a phrase standing for a rule, such as half the damage).
	ShapeNumberOrWords Shape = "number or words"
	// ShapeAlone takes no value: the word is written alone, as the entry
	// itself (`- fade_out`).
	ShapeAlone Shape = "alone"
	// ShapeDice takes dice written NdM: N from 1 to 20 dice, each of M sides,
	// M one of 4, 6, 8, 10, 12 or 20 (2d6).
	ShapeDice Shape = "dice"
)

// Word is one word an author may write.
type Word struct {
	// Word is what the author writes.
	Word string
	// Place is where it may appear.
	Place Place
	// WrittenIn is the place whose object the word is written in. It equals
	// Place for every word except again, which is a word of its own place but
	// is written on the status itself.
	WrittenIn Place
	// Shape is what it takes as its value.
	Shape Shape
	// Values are the words it accepts, for a closed shape; nil otherwise.
	Values []Value
	// Holds is, for a list or entries word, the place whose words write each
	// entry; empty otherwise.
	Holds Place
	// Required is whether every status must write the word. Only name is: the
	// rest of a status depends on whether it writes changes (see RequiredWith
	// and [CompileStatus]).
	Required bool
	// RequiredWith is the word whose presence makes this one required and whose
	// absence refuses it: maintenance and again are written exactly when changes
	// is. Empty for a word that does not depend on another.
	RequiredWith string
	// Narrows is whether the word narrows the change it sits beside rather
	// than being a change itself.
	Narrows bool
	// When is the when words a change word may use, when that does not depend
	// on its value; nil for a word whose values say it (see Value.When) and
	// for words that take none.
	When []string
	// Bounds is the range a number word accepts; nil for any other shape.
	Bounds *Bounds
	// Label is how a studio reads it to a person, lower-case first, with
	// {value} where its value goes.
	Label string
}

// Value is one closed value of a word.
type Value struct {
	// Word is what the author writes.
	Word string
	// Label is how a studio reads the word with this value.
	Label string
	// When is, for an advantage value, the when words it may use; nil
	// otherwise.
	When []string
}

// Bounds is the range a number word accepts, both ends included.
type Bounds struct {
	Min, Max int
	// ZeroAllowed is whether zero is accepted inside the range.
	ZeroAllowed bool
}

// WordsInput asks for the table of words. It has no fields today.
type WordsInput struct{}

// WordsOutput is the table of words, in the table's order: the places in the
// order status, again, change, when, maintenance rule, when given,
// occupants, and each place's words in the order the table lists them.
//
// What a status must write: name always; then changes, when_given, or both. A
// status that writes changes also writes maintenance and again (their
// RequiredWith is changes); one that does not holds nothing, writes a when_given of at least one act, and
// writes neither.
type WordsOutput struct {
	Words []Word
}

// Words returns every word an author may write in a status AT A SITE, for a
// studio to draw from: the released words and values only. What is built in the
// rules and not yet released is on [HeldBackWords] and is in [AllWords].
func Words(_ *WordsInput) *WordsOutput { return wordsOf(false) }

// AllWords returns the whole table [CompileStatus] reads below the line, the held-back
// words and values included: for this module's own use (the story bench and the
// walk tests), never for a studio.
func AllWords(_ *WordsInput) *WordsOutput { return wordsOf(true) }

func wordsOf(all bool) *WordsOutput {
	out := &WordsOutput{}
	for _, entry := range table {
		if !all && isHeldWord(entry.place, entry.word) {
			continue
		}
		label := entry.label
		if !all && entry.roundsLabel != "" && isHeldWord(entry.holds, wordTurns) {
			label = entry.roundsLabel
		}
		word := Word{
			Word: entry.word, Place: entry.place, WrittenIn: entry.writtenIn(), Shape: entry.shape, Label: label,
			Holds: entry.holds, Required: entry.required, RequiredWith: entry.requiredWith, Narrows: entry.word == wordWhen && entry.place == PlaceChange,
		}
		if entry.place == PlaceChange {
			word.When = slices.Clone(changeWhen[entry.word])
		}
		if b, ok := numberBounds[entry.shape]; ok {
			word.Bounds = &Bounds{Min: b.min, Max: b.max, ZeroAllowed: b.zero}
		}
		for _, v := range entry.values {
			if !all && isHeldValue(entry.place, entry.word, v.word) {
				continue
			}
			word.Values = append(word.Values, Value{Word: v.word, Label: v.label, When: slices.Clone(v.when)})
		}
		out.Words = append(out.Words, word)
	}
	return out
}

// The authored words. Every word, its place, its label and what it maps to
// lives here and only here.
const (
	wordName        = "name"
	wordChanges     = "changes"
	wordMaintenance = "maintenance"
	wordAgain       = "again"
	wordWhenGiven   = "when_given"
	wordKeptBy      = "kept_by"
	// wordTold is written on a status a player is never told of: its one
	// value is never ([ToldNever]).
	wordTold = "told"
	// wordWhenRefused is the words a refused second giving is told in,
	// written beside again.
	wordWhenRefused = "when_refused"

	wordAdvantage    = "advantage"
	wordDisadvantage = "disadvantage"
	wordResistance   = "resistance"
	wordDamage       = "damage"
	wordMaxHP        = "max_hit_points"
	wordInitiative   = "initiative"
	wordCannot       = "cannot"
	// wordBodyDoes and wordDrawnOn say how the holder is seen: what its body does
	// (one at a time) or what is drawn on it (these stack). Each takes an id.
	wordBodyDoes = "body_does"
	wordDrawnOn  = "drawn_on"
	// wordCompelled is a change that takes over the holder's turns
	// ([Compelled]): an object of moves, pace and cornered.
	wordCompelled = "compelled"
	wordMoves     = "moves"
	wordPace      = "pace"
	wordCornered  = "cornered"
	wordWhom      = "whom"

	wordHeal     = "heal"
	wordHealTo   = "heal_to"
	wordFadeOut  = "fade_out"
	wordWords    = "words"
	wordRounds   = "rounds"
	wordRelocate = "relocate"
	wordFadeIn   = "fade_in"

	wordWhen = "when"

	wordAbility = "ability"
	wordAttack  = "attack"
	// wordTargetHolds narrows a change on the holder's attack or damage to a
	// target that holds the status named by id ([TargetHolds]).
	wordTargetHolds = "target_holds"

	wordEndsOn = "ends_on"
	// wordEndsWhenGiven is a maintenance rule: the status ends when its holder
	// is given the status or condition named by id.
	wordEndsWhenGiven = "ends_when_given"
	// wordEndsAfterGiven is a maintenance rule: the status ends a number of
	// turns or rounds after its holder is given the one named by id. It takes
	// status and exactly one of turns and rounds.
	wordEndsAfterGiven = "ends_after_given"
	// wordTurnsHalve is a maintenance rule that is not an ending: each time its
	// holder is given the status or condition named by id, the turns the status
	// has left (the giver's count of turns) are halved.
	wordTurnsHalve = "turns_halve_when_given"
	// wordRoundsHalve asks world time to halve the giver's round count.
	wordRoundsHalve = "rounds_halve_when_given"
	// wordConcentration is a maintenance rule: the status is kept up by
	// concentration. Its value names the save its keeper makes when it takes damage.
	wordConcentration = "concentration"
	// wordOneAtATime is a maintenance rule that is not an ending: the status is
	// one its keeper keeps one of, in the group its value names.
	wordOneAtATime = "one_at_a_time"
	wordStatus     = "status"
	// wordSaveWhen is a maintenance rule: its keeper is asked for a saving throw
	// when something happens, and an answer ends the status. It holds four
	// words: on, ability, dc and ends_on.
	wordSaveWhen     = "save_when"
	wordOn           = "on"
	wordDC           = "dc"
	wordEndsOnAnswer = "ends_on"
	wordTurns        = "turns"

	// wordOccupants is written on a status a place holds: what the place does
	// to whoever is in it. It holds on, damage and save.
	wordOccupants = "occupants"
	// wordObscures is written on a status a place holds: what it takes away
	// from sight.
	wordObscures = "obscures"
	wordSave     = "save"
	wordDice     = "dice"
	wordType     = "type"
	wordSuccess  = "success"
)

// entry is one row of the table: a word, where it goes, what it takes, and
// what each value maps to in the engine's definition library.
type entry struct {
	place Place
	// in is the place whose object the word is written in, when that is not
	// its own place (again, written on the status).
	in     Place
	word   string
	shape  Shape
	label  string
	values []value
	// roundsLabel is the alternate read-back for ends_after_given in rounds.
	roundsLabel string
	// holds is the place whose words write each entry of a list or entries.
	holds Place
	// required is whether every status must write the word.
	required bool
	// requiredWith is the word that, when written, makes this one required, and
	// that, when not written, refuses this one.
	requiredWith string
	// names is whether the word's value is a status's id, which words say
	// as the game saying them has it ([Game.statusInWords]), never as
	// written: a status no player is told of is named nowhere.
	names bool
}

// writtenIn is the place whose object the word is written in.
func (e entry) writtenIn() Place {
	if e.in != "" {
		return e.in
	}
	return e.place
}

// value is one closed value and its engine mapping. For an advantage it is the
// part params and the when words it can use; for a when word, the fact value;
// for a maintenance rule, the beat and the reason it ends with.
type value struct {
	word   string
	label  string
	to     string
	reason string
	when   []string
}

var table = []entry{
	{place: PlaceStatus, word: wordName, shape: ShapeText, label: "the name players see", required: true},
	{place: PlaceStatus, word: wordChanges, shape: ShapeList, holds: PlaceChange, label: "what the status changes"},
	{place: PlaceStatus, word: wordMaintenance, shape: ShapeList, holds: PlaceMaintenance, requiredWith: wordChanges, label: "what ends the status; any one rule ends it"},
	{place: PlaceStatus, word: wordWhenGiven, shape: ShapeList, holds: PlaceWhenGiven, label: "what happens when the status is given"},
	{place: PlaceAgain, in: PlaceStatus, requiredWith: wordChanges, word: wordAgain, shape: ShapeOneOf, label: "what a second giving does", values: []value{
		{word: string(AgainRefused), label: "a second giving is refused while it is held"},
		{word: string(AgainStartsOver), label: "a second giving does what a first does, and its count of rounds starts over"},
		{word: string(AgainStacks), label: "a second giving is held beside the first, and both count"},
		{word: string(AgainOneApplies), label: "a second giving is held beside the first, and only the first given counts while it lasts"},
	}},

	// when_refused is written on the status beside again: the words a door
	// tells a second giving it refuses in ("already feasted"), read by
	// Game.RefusesGiving before its "already holding" fallback. Only a
	// status whose second giving is refused writes it.
	{place: PlaceStatus, word: wordWhenRefused, shape: ShapeText, label: "a refused second giving is told: {value}"},

	// kept_by is written on the status: who holds the giving's own record, with
	// every ending the author wrote. Its one value is the one who gave it.
	{place: PlaceStatus, word: wordKeptBy, shape: ShapeOneOf, label: "who keeps it up", values: []value{
		{word: "giver", label: "kept up by the one who gave it"},
	}},

	// told is written on a mark a player is never told of: no sheet lists
	// it and no giving or ending of it is told; a when asks it of a target
	// (target_holds) as any status.
	{place: PlaceStatus, word: wordTold, shape: ShapeOneOf, label: "whether players are told of it", values: []value{
		{word: string(ToldNever), label: "never listed or told; others may ask whether a target holds it"},
	}},

	// occupants and obscures are written on a status a place holds; either
	// makes it a place's, which no creature holds ([Game.ForPlaces]).
	{place: PlaceStatus, word: wordOccupants, shape: ShapeEntries, holds: PlaceOccupants, label: "what the place does to whoever is in it"},
	{place: PlaceStatus, word: wordObscures, shape: ShapeOneOf, label: "the place {value}", values: []value{
		{word: string(VeilHeavy), label: "heavily obscures sight: nothing is seen through it", to: string(VeilHeavy)},
		{word: "light", label: "lightly obscures sight", to: "light"},
	}},

	{place: PlaceChange, word: wordAdvantage, shape: ShapeOneOf, label: "advantage on {value}", values: rollEdgeValues([4]string{
		"advantage on checks", "advantage on saving throws", "advantage on attacks", "attacks against the holder have advantage"})},
	{place: PlaceChange, word: wordDisadvantage, shape: ShapeOneOf, label: "disadvantage on {value}", values: rollEdgeValues([4]string{
		"disadvantage on checks", "disadvantage on saving throws", "disadvantage on attacks", "attacks against the holder have disadvantage"})},
	{place: PlaceChange, word: wordResistance, shape: ShapeListOf, label: "resistance to {value} damage", values: damageValues()},
	{place: PlaceChange, word: wordDamage, shape: ShapeWholeNumber, label: "{value} to the damage the holder deals"},
	{place: PlaceChange, word: wordMaxHP, shape: ShapePositiveWholeNumber, label: "raises the holder's hit point maximum by {value}"},
	{place: PlaceChange, word: wordInitiative, shape: ShapePositiveWholeNumber, label: "adds {value} to the holder's initiative"},
	{place: PlaceChange, word: wordCannot, shape: ShapeListOf, label: "the holder cannot {value}", values: []value{
		{word: "move", label: "cannot move by its own will", to: "move"},
		{word: "act", label: "cannot act", to: "act"},
		{word: "react", label: "cannot take reactions", to: "react"},

		{word: "notice", label: "notices nothing", to: "notice"},
		{word: "see", label: "cannot see", to: "see"},
		{word: "speak", label: "cannot speak", to: "speak"},
	}},
	// body_does and drawn_on take an id and no when: they are in force while held.
	{place: PlaceChange, word: wordBodyDoes, shape: ShapeText, label: "its body does {value}"},
	{place: PlaceChange, word: wordDrawnOn, shape: ShapeText, label: "drawn on it: {value}"},
	{place: PlaceChange, word: wordWhen, shape: ShapeEntries, holds: PlaceWhen, label: "narrows the change it sits beside"},
	// compelled is an object of three words, every one required, and no
	// when, with an optional whom: while held, the holder's turns are
	// taken over (call 21b). Whom is the one who gave it unless it names
	// another, so a status no one gave is refused at its giving.
	{place: PlaceChange, word: wordCompelled, shape: ShapeEntries, holds: PlaceCompelled,
		label: "its turns are compelled by {whom}: it goes {moves}, {pace}, and {cornered} when it can get no farther"},
	{place: PlaceCompelled, word: wordMoves, shape: ShapeOneOf, label: "which way it goes", values: []value{
		{word: "away", label: "away from whom it answers", to: string(CompelAway)},
		{word: "toward", label: "toward whom it answers", to: string(CompelToward)},
	}},
	{place: PlaceCompelled, word: wordWhom, shape: ShapeText,
		label: "whom it answers, and goes toward or away from: giver (the one who gave it, when whom is not written), a creature's id, or given <name>, a value its giving names (written lower-case; today a host or the rulebook's own content names that value, and no giving an author writes does). Two ids cannot be named here: one spelled giver in any case, and one whose first word is given in any case"},
	{place: PlaceCompelled, word: wordPace, shape: ShapeOneOf, label: "how fast it goes", values: []value{
		{word: "walk", label: "walking", to: string(PaceWalk)},
		{word: "dash", label: "dashing", to: string(PaceDash)},
	}},
	{place: PlaceCompelled, word: wordCornered, shape: ShapeOneOf, label: "what it does when it can get no farther", values: []value{
		{word: "dodge", label: "dodges", to: string(CorneredDodge)},
		{word: "stand", label: "stands still", to: string(CorneredStand)},
	}},

	{place: PlaceWhen, word: wordAbility, shape: ShapeOneOf, label: "only when the ability is {value}", values: whenAbilityValues()},
	{place: PlaceWhen, word: wordAttack, shape: ShapeOneOf, label: "only for {value} attacks", values: []value{
		{word: "melee", label: "only for melee attacks", to: "action.melee"},
	}},
	// target_holds' value is a status's id: the rulebook's or the world's.
	// The id is checked where the whole list is read (CheckWorld,
	// CheckAuthored), so a status may ask about another world status.
	{place: PlaceWhen, word: wordTargetHolds, shape: ShapeText, label: "only against a target under {value}", names: true},

	{place: PlaceMaintenance, word: wordEndsOn, shape: ShapeOneOf, label: "ends when {value}", values: []value{
		{word: "run", label: "ends when the run ends", to: "run_end", reason: "run_ended"},
		{word: "rest", label: "ends at the next rest", to: "rest", reason: "rested"},
		{word: "fight starts", label: "ends when a fight the holder is in starts", to: "combat_start", reason: "fight_started"},
		{word: "fight ends", label: "ends when the fight ends", to: "combat_end", reason: "fight_ended"},
		{word: "relocated", label: "ends when the holder is relocated", to: "relocated", reason: "relocated"},
		{word: "next turn", label: "ends when the holder's next turn starts or, outside a fight, after one world round", to: "turn_start", reason: "next_turn"},
		{word: "dropped to zero", label: "ends when the holder drops to zero hit points", to: "dropped_to_zero", reason: "dropped_to_zero"},
		{word: "damaged", label: "ends when its holder takes damage", to: "damage_received", reason: "damaged"},
		{word: "doused", label: "ends when it is put out with water", to: "doused", reason: "doused"},
	}},

	// ends_when_given's value is the id an author writes in `status: <id>`. This
	// package knows no other statuses: it takes any non-empty text, so the one
	// who lifts a status may be in another encounter.
	{place: PlaceMaintenance, word: wordEndsWhenGiven, shape: ShapeText, label: "ends when its holder is given {value}", names: true},

	// turns_halve_when_given takes any non-empty text for the same reason.
	{place: PlaceMaintenance, word: wordTurnsHalve, shape: ShapeText, label: "each time its holder is given {value}, the turns it has left are halved, an odd number rounding down, and with one left it ends", names: true},
	{place: PlaceMaintenance, word: wordRoundsHalve, shape: ShapeText, label: "each time its holder is given {value}, the rounds it has left are halved, an odd number rounding down, and with one left it ends", names: true},

	// ends_after_given is an object of two words. Like ends_when_given its
	// status takes any non-empty text: the one it waits for may be in another
	// encounter.
	{place: PlaceMaintenance, word: wordEndsAfterGiven, shape: ShapeEntries, holds: PlaceEndsAfterGiven,
		label: "ends {turns} of its holder's turns after its holder is given {status}", roundsLabel: "ends {rounds} rounds after its holder is given {status}"},
	// concentration is the status kept up by whoever holds the giving's own
	// record: its giver for a status kept_by giver, its receiver otherwise. Its
	// value is the save the keeper makes when it takes damage: any of the six abilities.
	{place: PlaceMaintenance, word: wordConcentration, shape: ShapeOneOf, label: "the one keeping it up concentrates; the value is the saving throw it makes when it takes damage", values: concentrationValues()},
	// one_at_a_time names a group. Any short id: two statuses are in one group
	// when they write the same name, and nothing declares a group elsewhere.
	{place: PlaceMaintenance, word: wordOneAtATime, shape: ShapeText, label: "a new giving of the group {value} by the same keeper replaces it"},
	// save_when is an object of four words, every one required: an author never
	// gets a silent default in what the status is.
	{place: PlaceMaintenance, word: wordSaveWhen, shape: ShapeEntries, holds: PlaceSaveWhen, label: "when {on}, it asks its holder for a {ability} saving throw against {dc}, and {ends_on} ends it"},
	{place: PlaceSaveWhen, word: wordOn, shape: ShapeOneOf, label: "when it asks", values: []value{
		{word: "turn ends", label: "its holder's turn ends", to: "turn_end"},
		{word: "damaged", label: "its holder takes damage", to: "damaged"},
	}},
	{place: PlaceSaveWhen, word: wordAbility, shape: ShapeOneOf, label: "the saving throw it asks for", values: saveAbilityValues()},
	{place: PlaceSaveWhen, word: wordDC, shape: ShapeNumberOrWords, label: "how hard the saving throw is: a number, or half the damage of the hit", values: []value{
		{word: "half the damage", label: "10 or half the damage, the higher", to: "damage"},
	}},
	{place: PlaceSaveWhen, word: wordEndsOnAnswer, shape: ShapeOneOf, label: "which answer ends the status", values: []value{
		{word: "success", label: "a success", to: "success"},
		{word: "failure", label: "a failure", to: "failure"},
	}},
	{place: PlaceEndsAfterGiven, word: wordStatus, shape: ShapeText, label: "the id of the status it waits for", names: true},
	{place: PlaceEndsAfterGiven, word: wordTurns, shape: ShapePositiveWholeNumber, label: "how many of its holder's turns it counts once it is given"},
	{place: PlaceEndsAfterGiven, word: wordRounds, shape: ShapePositiveWholeNumber, label: "how many rounds of the world pass once it is given"},

	{place: PlaceWhenGiven, word: wordHeal, shape: ShapePositiveWholeNumber, label: "heals the holder by {value} when given"},
	// heal_to heals up to a ceiling ([Ceiling]): a shrine that mends to half.
	// Held back until the heal step's carrier gives [Heal.Regains].
	{place: PlaceWhenGiven, word: wordHealTo, shape: ShapeOneOf, label: "heals the holder up to {value} when given", values: []value{
		{word: "half", label: "heals the holder up to half its hit point maximum when given", to: "half"},
	}},
	{place: PlaceWhenGiven, word: wordFadeOut, shape: ShapeAlone, label: "fades the holder's screen to black when given"},
	{place: PlaceWhenGiven, word: wordWords, shape: ShapeText, label: `shows the holder the words "{value}" when given`},
	{place: PlaceWhenGiven, word: wordRounds, shape: ShapePositiveWholeNumber, label: "lets {value} rounds of the world pass when given"},
	// relocate is written alone: the place is the giving's ([PlaceHole]), so a
	// status names no site's region. This package knows no places; the host
	// checks that the giving's names one.
	{place: PlaceWhenGiven, word: wordRelocate, shape: ShapeAlone, label: "sets the holder down in the place its giving names when given"},
	{place: PlaceWhenGiven, word: wordFadeIn, shape: ShapeAlone, label: "fades the holder's screen back in when given"},

	{place: PlaceOccupants, word: wordOn, shape: ShapeListOf, label: "when {value}", values: []value{
		{word: "entered", label: "a creature enters it", to: string(Entered)},
		{word: "turn starts", label: "a creature in it starts its turn and, outside a fight, at each round of the world", to: string(OccupantTurnStart)},
	}},
	{place: PlaceOccupants, word: wordDamage, shape: ShapeEntries, holds: PlaceOccupantDamage, label: "deals {dice} {type} damage to whoever is in it, once a turn"},
	{place: PlaceOccupants, word: wordSave, shape: ShapeEntries, holds: PlaceOccupantSave, label: "whoever is in it makes a {ability} saving throw against {dc}, and a success takes {success}"},
	{place: PlaceOccupantDamage, word: wordDice, shape: ShapeDice, label: "the dice rolled"},
	{place: PlaceOccupantDamage, word: wordType, shape: ShapeOneOf, label: "{value} damage", values: damageTypeValues()},
	{place: PlaceOccupantSave, word: wordAbility, shape: ShapeOneOf, label: "the saving throw it asks for", values: saveAbilityValues()},
	{place: PlaceOccupantSave, word: wordDC, shape: ShapeNumberOrWords, label: "how hard the saving throw is: a number from 1 to 30"},
	{place: PlaceOccupantSave, word: wordSuccess, shape: ShapeOneOf, label: "what a success takes", values: []value{
		{word: "half", label: "half the damage", to: "half"},
		{word: "nothing", label: "no damage", to: "nothing"},
	}},
}

// numberBound is the range a number shape accepts. Every authored whole
// number is bounded here, by its shape, and only here: an unbounded one would
// overflow the sheet it lands on (a maximum or a heal wrapping negative).
type numberBound struct {
	min, max int
	// zero is whether zero is allowed inside the range.
	zero bool
	// says is the refusal's wording, with the bound in it.
	says string
}

var numberBounds = map[Shape]numberBound{
	ShapeWholeNumber:         {min: -1000, max: 1000, says: "must be a whole number other than zero, from -1000 to 1000, such as 2 or -1"},
	ShapePositiveWholeNumber: {min: 1, max: 1000, says: "must be a whole number of one or more, at most 1000, such as 1 or 2"},
}

// changeWhen is which when words each change word may use, for a change whose
// when words do not depend on its value.
var changeWhen = map[string][]string{
	wordResistance: nil,
	wordDamage:     {wordAbility, wordAttack, wordTargetHolds},
	wordMaxHP:      nil,
	wordInitiative: nil,
	wordCannot:     nil,
	wordBodyDoes:   nil,
	wordDrawnOn:    nil,
	wordCompelled:  nil,
}

// changeKind is the effect part kind each fixed-number change word maps to.
var changeKind = map[string]string{
	wordDamage:     "damage_bonus",
	wordMaxHP:      "hit_point_maximum",
	wordInitiative: "initiative_bonus",
}

// rollEdgeValues is the four values of advantage and of disadvantage: the same
// words, the same engine routes and the same when words, with the labels of the
// direction. The two words share these values because the two kinds share one
// implementation; only the label says which way.
func rollEdgeValues(labels [4]string) []value {
	return []value{
		{word: "checks", label: labels[0], to: `{"on":"ability_check"}`, when: []string{wordAbility}},
		{word: "saves", label: labels[1], to: `{"on":"saving_throw"}`, when: []string{wordAbility}},
		{word: "attacks", label: labels[2], to: `{"on":"attack","side":"by_holder"}`, when: []string{wordAbility, wordAttack, wordTargetHolds}},
		{word: "attacks against you", label: labels[3], to: `{"on":"attack","side":"against_holder"}`, when: []string{wordAbility, wordAttack}},
	}
}

// concentrationValues is each ability an author may name for concentration, with
// the plain label of the ending it makes.
func concentrationValues() []value {
	out := abilityValues()
	for i, v := range out {
		ability, err := abilities.GetByID(v.to)
		if err != nil {
			panic(err)
		}
		out[i].label = "ends when the one keeping it up takes damage and then fails a " + ability.Display() + " saving throw (10 or half the damage, the higher), or drops to zero hit points"
	}
	return out
}

// saveAbilityValues is each ability a status may ask a saving throw with, by its
// word, saying itself as its name.
func saveAbilityValues() []value {
	out := abilityValues()
	for i, v := range out {
		ability, err := abilities.GetByID(v.to)
		if err != nil {
			panic(err)
		}
		out[i].label = strings.ToLower(ability.Display())
	}
	return out
}

// whenAbilityValues is each value a when may narrow a change's ability to:
// the six scores and "no ability" ([NoAbility], a roll tied to no score).
// Only a when takes it; every word that names a score is abilityValues.
func whenAbilityValues() []value {
	return append(abilityValues(), value{word: "no ability", label: "only when no ability is used", to: string(NoAbility)})
}

func abilityValues() []value {
	names := []struct {
		word string
		id   abilities.Ability
	}{
		{"strength", abilities.STR}, {"dexterity", abilities.DEX}, {"constitution", abilities.CON},
		{"intelligence", abilities.INT}, {"wisdom", abilities.WIS}, {"charisma", abilities.CHA},
	}
	out := make([]value, 0, len(names))
	for _, n := range names {
		out = append(out, value{word: n.word, label: "only when the ability is " + n.word, to: string(n.id)})
	}
	return out
}

// damageTypeValues is each type of damage an author may name a place's
// damage by, saying itself.
func damageTypeValues() []value {
	out := damageValues()
	for i := range out {
		out[i].label = out[i].word
	}
	return out
}

func damageValues() []value {
	var out []value
	for id, kind := range damage.All {
		if kind == damage.None {
			continue
		}
		out = append(out, value{word: id, label: "resistance to " + id + " damage", to: string(kind)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].word < out[j].word })
	return out
}

// lookup returns the entry for a word at a place.
func lookup(place Place, word string) (entry, bool) {
	for _, e := range table {
		if e.place == place && e.word == word {
			return e, true
		}
	}
	return entry{}, false
}

// lex is which words a refusal may name: true is the whole table (a caller that
// works below the line), false the released words only (a site). A refusal that
// lists the allowed words or values never names one a site may not write.
type lex bool

// allWords is the whole table, for the places where no site is asking (the
// story bench's reading of a status the compiler already accepted).
const allWords lex = true

// shows is whether a refusal may name this word.
func (l lex) shows(e entry) bool { return bool(l) || !isHeldWord(e.place, e.word) }

// wordsAt lists the words allowed at a place, for a refusal.
func (l lex) wordsAt(place Place) string {
	var words []string
	for _, e := range table {
		if e.place == place && l.shows(e) {
			words = append(words, e.word)
		}
	}
	return strings.Join(words, ", ")
}

// changeKinds lists the words that name a change, for a refusal: every change
// word but when, which narrows one.
func (l lex) changeKinds() string {
	var words []string
	for _, e := range table {
		if e.place == PlaceChange && e.word != wordWhen && l.shows(e) {
			words = append(words, e.word)
		}
	}
	return strings.Join(words, ", ")
}

// topWords lists the words a status itself is written with, for a refusal:
// every word written in the status place, again among them.
func (l lex) topWords() string {
	var words []string
	for _, e := range table {
		if e.writtenIn() == PlaceStatus && l.shows(e) {
			words = append(words, e.word)
		}
	}
	return strings.Join(words, ", ")
}

// isTopWord reports whether word is written on the status itself.
func isTopWord(word string) bool {
	for _, e := range table {
		if e.writtenIn() == PlaceStatus && e.word == word {
			return true
		}
	}
	return false
}

// valueOf returns the value entry a word accepts.
func (e entry) valueOf(word string) (value, bool) {
	i := slices.IndexFunc(e.values, func(v value) bool { return v.word == word })
	if i < 0 {
		return value{}, false
	}
	return e.values[i], true
}

// valueWords lists the values a word accepts, for a refusal.
func (l lex) valueWords(e entry) string {
	words := make([]string, 0, len(e.values))
	for _, v := range e.values {
		if !bool(l) && isHeldValue(e.place, e.word, v.word) {
			continue
		}
		words = append(words, `"`+v.word+`"`)
	}
	return strings.Join(words, ", ")
}
