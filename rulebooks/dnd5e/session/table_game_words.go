// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"unicode"
	"unicode/utf8"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_game_words.go is how a refusal says a game's own word for a thing: the author
// writes `words:` on a game (the pot, the hand, the button, the turn), the table carries
// them as written ([tableplay.Game.Words]), and a sentence that says one of those things
// asks here for the game's form of it. A game with no word for a thing says today's word,
// so its sentence is exactly what it always was.
//
// NOTHING IS DERIVED FROM A NAME. No plural, no article and no capital is made, but one:
// a name that starts a line has its first letter capitalised when it is a lower-case
// letter, and is otherwise left as written.

// A thing a game may name: a key of [tableplay.Game.Words].
const (
	thingHand = "hand"
	thingTurn = "turn"
)

// wordForm is which of a thing's forms a sentence wants.
type wordForm int

const (
	// formOne is the word as it reads mid-line ("this round").
	formOne wordForm = iota
	// formA is the word after "a" or "an", written whole ("a round").
	formA
)

// todaysWord is the word a game with no word for the thing says.
var todaysWord = map[string]map[wordForm]string{
	thingHand: {formOne: "hand", formA: "a hand"},
	thingTurn: {formOne: "turn"},
}

// gameWord is the sitting's game's word for a thing in the form asked, or today's word
// when the game wrote none. atLineStart says a name begins a line, so its first letter is
// capitalised if it is a lower-case letter.
func gameWord(sitting tableplay.SittingData, thing string, form wordForm, atLineStart bool) string {
	word := todaysWord[thing][form]
	if forms, ok := sitting.Settings.Game.Words[thing]; ok {
		switch {
		case form == formOne && forms.One != "":
			word = forms.One
		case form == formA && forms.A != "":
			word = forms.A
		}
	}
	if atLineStart {
		return capitalised(word)
	}

	return word
}

// capitalised is the word with its first letter in capitals when that letter is a
// lower-case one; a digit, a quote or a capital is left as written.
func capitalised(word string) string {
	first, size := utf8.DecodeRuneInString(word)
	if first == utf8.RuneError || !unicode.IsLower(first) {
		return word
	}

	return string(unicode.ToUpper(first)) + word[size:]
}
