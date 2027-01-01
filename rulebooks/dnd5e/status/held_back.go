// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
)

// HeldBack is one word, object key, or value built in the rules and not yet
// released to sites. The compiler refuses it for a caller above the line, and
// [Words] does not list it. Place is where it is written; Value is empty for
// a whole word or key.
type HeldBack struct {
	Place Place
	Word  string
	Value string
}

// heldBack is the ONE list of what is held back. Releasing a word is deleting
// its line here, and the test that pins this list exactly. A word added to the
// table without a line here and without being in the released table fails a
// test that asks of every word and value which side it is on.
var heldBack = []HeldBack{
	{Place: PlaceEndsAfterGiven, Word: wordTurns},
	{Place: PlaceMaintenance, Word: wordTurnsHalve},
	// Until resolution's heal step gives [Heal.Regains]: today it heals the
	// Amount, which heal_to leaves zero (rpg-project#1949).
	{Place: PlaceWhenGiven, Word: wordHealTo},
	// Until the reaction offers ask [CanReact]: today they ask acting only,
	// so an authored "cannot react" would be told and not done
	// (rpg-project#1949).
	{Place: PlaceChange, Word: wordCannot, Value: "react"},
	// Until resolution's Obey and session's driver read a compulsion's data
	// ([Compelled]) rather than its word: today a compulsion with no word
	// would be driven and refused there (rpg-project#1949, call 21b).
	{Place: PlaceChange, Word: wordCompelled},
	{Place: PlaceCompelled, Word: wordMoves},
	{Place: PlaceCompelled, Word: wordPace},
	{Place: PlaceCompelled, Word: wordCornered},
	{Place: PlaceCompelled, Word: wordWhom},
}

// HeldBackWords returns the list of words and values held back from sites, in
// the order they are listed.
func HeldBackWords() []HeldBack { return slices.Clone(heldBack) }

// isHeldWord reports whether this word or object key is on the held list.
func isHeldWord(place Place, word string) bool {
	return slices.Contains(heldBack, HeldBack{Place: place, Word: word})
}

// isHeldValue is whether one value of a word is held back.
func isHeldValue(place Place, word, value string) bool {
	return slices.Contains(heldBack, HeldBack{Place: place, Word: word, Value: value})
}

// heldBackSentence is why a word is refused.
const heldBackSentence = "%s: %q is built in the rules and not yet released to sites"

// checkReleased refuses a held-back word or value at its path, reading changes,
// maintenance, then the status's own words. The compiler checks held keys as it
// reads their object, so an invalid choice of keys gets the object's diagnosis.
// A document this check cannot read is left to the compiler's own refusals.
func checkReleased(raw json.RawMessage) error {
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		return nil
	}
	var changes []map[string]json.RawMessage
	if json.Unmarshal(top[wordChanges], &changes) == nil {
		for i, change := range changes {
			for _, word := range slices.Sorted(maps.Keys(change)) {
				if isHeldWord(PlaceChange, word) {
					return refuse(pathAt(wordChanges, i, word, -1), heldBackSentence, pathAt(wordChanges, i, word, -1), word)
				}
			}
			var what []string
			if json.Unmarshal(change[wordCannot], &what) != nil {
				continue
			}
			for j, thing := range what {
				if isHeldValue(PlaceChange, wordCannot, thing) {
					return refuse(pathAt(wordChanges, i, wordCannot, j), heldBackSentence, pathAt(wordChanges, i, wordCannot, j), thing)
				}
			}
		}
	}
	var rules []map[string]json.RawMessage
	if json.Unmarshal(top[wordMaintenance], &rules) == nil {
		for i, rule := range rules {
			for _, word := range slices.Sorted(maps.Keys(rule)) {
				value := rule[word]
				if isHeldWord(PlaceMaintenance, word) {
					return refuse(pathAt(wordMaintenance, i, word, -1), heldBackSentence, pathAt(wordMaintenance, i, word, -1), word)
				}
				var written string
				if json.Unmarshal(value, &written) == nil && isHeldValue(PlaceMaintenance, word, written) {
					return refuse(pathAt(wordMaintenance, i, word, -1), heldBackSentence, pathAt(wordMaintenance, i, word, -1), written)
				}
			}
		}
	}
	var acts []json.RawMessage
	if json.Unmarshal(top[wordWhenGiven], &acts) == nil {
		for i, act := range acts {
			var alone string
			if json.Unmarshal(act, &alone) == nil {
				if isHeldWord(PlaceWhenGiven, alone) {
					return refuse(pathAt(wordWhenGiven, i, alone, -1), heldBackSentence, pathAt(wordWhenGiven, i, alone, -1), alone)
				}
				continue
			}
			var fields map[string]json.RawMessage
			if json.Unmarshal(act, &fields) != nil {
				continue
			}
			for _, word := range slices.Sorted(maps.Keys(fields)) {
				if isHeldWord(PlaceWhenGiven, word) {
					return refuse(pathAt(wordWhenGiven, i, word, -1), heldBackSentence, pathAt(wordWhenGiven, i, word, -1), word)
				}
			}
		}
	}
	for _, word := range slices.Sorted(maps.Keys(top)) {
		if isHeldWord(PlaceStatus, word) {
			return refuse(word, heldBackSentence, word, word)
		}
		var written string
		if json.Unmarshal(top[word], &written) == nil && isHeldValue(PlaceStatus, word, written) {
			return refuse(word, heldBackSentence, word, written)
		}
	}
	return nil
}

// pathAt is the path of an entry of a list, with the word written in it and,
// when index is not negative, the place in that word's own list.
func pathAt(list string, i int, word string, index int) string {
	path := list + "[" + strconv.Itoa(i) + "]." + word
	if index >= 0 {
		path += "[" + strconv.Itoa(index) + "]"
	}
	return path
}
