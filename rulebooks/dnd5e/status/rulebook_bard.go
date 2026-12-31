// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The bard's features at levels 2 and 3 that have no tool yet are marks:
// given by their rows, on the sheet, each saying it does not play
// (rpg-project#1949). What each waits on:
//
//   - Jack of All Trades (bard 2): a check made without proficiency, and
//     half the proficiency bonus as a number.
//   - Song of Rest (bard 2): hit dice spent at a short rest.
//   - Bonus Proficiencies (College of Lore 3): a question that follows the
//     college chosen at the same level.
//   - Cutting Words (College of Lore 3): an offer on another creature's roll.

// bardJackOfAllTrades is the bard's level 2 Jack of All Trades, a mark.
var bardJackOfAllTrades = Status{
	Name:  "jack_of_all_trades",
	Title: "Jack of All Trades",
	Detail: NotInPlayWords + " Will add half your proficiency bonus, rounded down, to any ability check " +
		"you make that doesn't already include your proficiency bonus.",
	Again: effects.Ignore,
}

// bardSongOfRest is the bard's level 2 Song of Rest, a mark.
var bardSongOfRest = Status{
	Name:  "song_of_rest",
	Title: "Song of Rest",
	Detail: NotInPlayWords + " Will let you and friendly creatures who hear your performance regain an extra 1d6 " +
		"hit points when you spend hit dice at the end of a short rest.",
	Again: effects.Ignore,
}

// bardLoreBonusProficiencies is the College of Lore's level 3 Bonus
// Proficiencies, a mark: three skills of the bard's choice.
var bardLoreBonusProficiencies = Status{
	Name:   "lore_bonus_proficiencies",
	Title:  "Bonus Proficiencies",
	Detail: NotInPlayWords + " Will let you choose three skills to gain proficiency in.",
	Again:  effects.Ignore,
}

// bardCuttingWords is the College of Lore's level 3 Cutting Words, a mark.
var bardCuttingWords = Status{
	Name:  "cutting_words",
	Title: "Cutting Words",
	Detail: NotInPlayWords + " Will let you use your reaction and a Bardic Inspiration use, when a creature you can see " +
		"within 60 feet makes an attack roll, an ability check or a damage roll, to subtract the die from its roll.",
	Again: effects.Ignore,
}

// bardStatuses is the bard's features as the rulebook's statuses: Jack of
// All Trades and Song of Rest at bard 2, and the College of Lore's Bonus
// Proficiencies and Cutting Words at bard 3.
func bardStatuses() []Status {
	return []Status{bardJackOfAllTrades, bardSongOfRest, bardLoreBonusProficiencies, bardCuttingWords}
}
