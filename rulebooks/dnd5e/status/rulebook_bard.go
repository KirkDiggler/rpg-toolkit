// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The bard's features at levels 2 and 3 (rpg-project#1949). Jack of All
// Trades and Song of Rest play; the rest have no tool yet and are marks:
// given by their rows, on the sheet, each saying it does not play. What
// each waits on:
//
//   - Bonus Proficiencies (College of Lore 3): a question that follows the
//     college chosen at the same level.
//   - Cutting Words (College of Lore 3): an offer on another creature's roll.

// bardJackOfAllTrades is the bard's level 2 Jack of All Trades: half her
// proficiency bonus, rounded down ([NumberHalfProficiency]), on every
// ability check that does not already add her proficiency bonus
// ([FacetProficient] No), and on initiative, which is a Dexterity check no
// one is proficient in. It is one effect per question, read by the roll and
// by the sheet's skills and passive Perception alike ([ReadCheck]), so the
// number shown is the number added. It never stacks with proficiency: a
// check that adds it is No, and the effect does not apply.
var bardJackOfAllTrades = Status{
	Name:  "jack_of_all_trades",
	Title: "Jack of All Trades",
	Detail: "Add half your proficiency bonus, rounded down, to any ability check you make that doesn't " +
		"already include your proficiency bonus, initiative included.",
	Again: effects.Ignore,
	Effects: []Effect{
		{
			Name: "untrained checks", On: []effects.Subject{Check},
			When: []effects.When{{FacetProficient: {No}}},
			Do:   []Do{Bonus{AmountFrom: NumberHalfProficiency}},
		},
		{
			Name: "initiative", On: []effects.Subject{Initiative},
			Do: []Do{Bonus{AmountFrom: NumberHalfProficiency}},
		},
	},
}

// bardSongOfRest is the bard's level 2 Song of Rest (rpg-project#1949,
// Kirk's ruling of 2026-12-31: party wide for now). As the bard's short
// rest is taken ([ShortRest]) it gives [RestSongID] to everyone who hears
// her ([PartHearers], the bard among them), with her die by bard level:
// 1d6, 1d8 at 9, 1d10 at 13, 1d12 at 17. The song is then each hearer's
// to use when their own hit dice are rolled. Only this giving moment is
// the party rest's: a Perform act that sings the song before the rest
// replaces this one effect and keeps the song as it is, the hour it
// lasts included. The giving carries the link "song_of_rest", so the
// song's hour can be counted and lapsed by holder and link.
var bardSongOfRest = Status{
	Name:  "song_of_rest",
	Title: "Song of Rest",
	Detail: "When you take a short rest, you and friendly creatures who hear your performance regain an extra " +
		"1d6 hit points if you spend hit dice at the end of it (1d8 at bard 9, 1d10 at 13, 1d12 at 17).",
	Again: effects.Ignore,
	Effects: []Effect{{
		Name: "sings",
		On:   []effects.Subject{ShortRest},
		Do: []Do{Apply{Status: RestSongID, To: PartHearers, Link: "song_of_rest",
			WithBy: map[string]Steps{"die": {Number: "bard_level",
				Dice: map[int]string{1: "1d6", 9: "1d8", 13: "1d10", 17: "1d12"}}}}},
	}},
}

// RestSongID is the song a bard's Song of Rest gives its hearers. Given
// with "die" (the bard's die) and "giver" (the bard), it:
//
//   - answers the holder's [HitDice] with the die, so a hearer who spends
//     at least one hit die heals it once more, a line of the healing named
//     Song of Rest and sourced to the bard;
//   - ends when the holder's short rest is finished ([ShortRestFinished]),
//     after the dice are rolled, or on a long rest, rested;
//   - as it is taken starts a count of 600 rounds (an hour), whose lapse
//     ends it expired: with the party rest it is given and used in one
//     rest, so the count never runs out; it is for a song given before the
//     rest it is used in;
//   - is refused a second time while held: the first song is kept. Until
//     bard 9 every song is a d6, so which one is kept changes no number;
//     keeping the greater die waits on a mode of [effects.Again] that
//     keeps the greater, which mechanics/effects does not have yet.
//
// The sheet shows it as Song of Rest, from its giver (its row's Giver).
const RestSongID = "rest_song"

// countRestSong is the name of rest_song's hour count.
const countRestSong = "song of rest"

// bardRestSong is [RestSongID].
var bardRestSong = Status{
	Name:   RestSongID,
	Title:  "Song of Rest",
	Detail: "Heard a bard's Song of Rest: if you spend hit dice at the end of this short rest, you regain the song's die in hit points once more. Lasts until the rest is finished, or an hour.",
	Again:  effects.Ignore,
	Ends: []effects.Ending{
		{Name: "rest finished", On: []effects.Subject{ShortRestFinished}, Why: ReasonRested},
		{Name: "long rest", On: []effects.Subject{LongRest}, Why: ReasonRested},
		{Name: "an hour", On: []effects.Subject{Lapsed}, When: []effects.When{{FacetCount: {countRestSong}}}, Why: ReasonExpired},
	},
	Effects: []Effect{
		{Name: "an hour", On: []effects.Subject{effects.Taken}, Do: []Do{Count{Name: countRestSong, Rounds: 600}}},
		{Name: "heals", On: []effects.Subject{HitDice}, Do: []Do{Bonus{Dice: "$die"}}},
	},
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
// All Trades and Song of Rest at bard 2, the song Song of Rest gives, and
// the College of Lore's Bonus Proficiencies and Cutting Words at bard 3.
func bardStatuses() []Status {
	return []Status{bardJackOfAllTrades, bardSongOfRest, bardRestSong, bardLoreBonusProficiencies, bardCuttingWords}
}
