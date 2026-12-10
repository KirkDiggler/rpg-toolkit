// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"slices"
	"strconv"
)

// HeldBack is one word, or one value of a word, that is built in the rules and
// not yet released to sites: the status compiler refuses it from a caller that
// does not work below the line, and [Words] does not list it. Place is where it
// is written; Value is empty when the whole word is held back.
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
	{Place: PlaceMaintenance, Word: wordEndsWhenGiven},
	{Place: PlaceMaintenance, Word: wordEndsAfterGiven},
	{Place: PlaceMaintenance, Word: wordTurnsHalve},
	{Place: PlaceMaintenance, Word: wordEndsOn, Value: "hurt"},
	{Place: PlaceChange, Word: wordCannot, Value: "act"},
	{Place: PlaceChange, Word: wordCannot, Value: "notice"},
	{Place: PlaceChange, Word: wordCannot, Value: "speak"},
	{Place: PlaceStatus, Word: wordKeptBy},
	{Place: PlaceMaintenance, Word: wordConcentration},
	{Place: PlaceMaintenance, Word: wordOneAtATime},
	{Place: PlaceMaintenance, Word: wordSaveWhen},
	{Place: PlaceChange, Word: wordBodyDoes},
	{Place: PlaceChange, Word: wordDrawnOn},
}

// HeldBackWords returns the list of words and values held back from sites, in
// the order they are listed.
func HeldBackWords() []HeldBack { return slices.Clone(heldBack) }

// isHeldWord is whether the whole word is held back, or the place is the object
// a held-back word holds (the words an ends_after_given is written with).
func isHeldWord(place Place, word string) bool {
	if place == PlaceEndsAfterGiven || place == PlaceSaveWhen {
		return true
	}
	return slices.Contains(heldBack, HeldBack{Place: place, Word: word})
}

// isHeldValue is whether one value of a word is held back.
func isHeldValue(place Place, word, value string) bool {
	return slices.Contains(heldBack, HeldBack{Place: place, Word: word, Value: value})
}

// heldBackSentence is why a word is refused.
const heldBackSentence = "%s: %q is built in the rules and not yet released to sites"

// checkReleased refuses the first held-back word or value the author wrote, at
// its path, in the order a status is read: changes, maintenance, then the
// status's own words. A document it cannot read is left to the compiler's own
// refusals.
func checkReleased(raw json.RawMessage) error {
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		return nil
	}
	var changes []map[string]json.RawMessage
	if json.Unmarshal(top[wordChanges], &changes) == nil {
		for i, change := range changes {
			for word := range change {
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
			for word, value := range rule {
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
	for word := range top {
		if isHeldWord(PlaceStatus, word) {
			return refuse(word, heldBackSentence, word, word)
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
