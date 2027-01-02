// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The bard's features at levels 2 and 3 (rpg-project#1949). Jack of All
// Trades, Song of Rest and the College of Lore's Cutting Words all play;
// Lore's Bonus Proficiencies (three skills) is a question on the
// college's requirement row, not a status.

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
// her ([PartHearers], the bard among them) and is on her side (Only
// [FacetRecipientAlly] yes, call 27a: "you or any friendly creatures who can hear
// your performance"; she always receives it), with her die by bard level:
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
		Do: []Do{Apply{Status: RestSongID, To: PartHearers, Only: effects.When{FacetRecipientAlly: {Yes}}, Link: "song_of_rest",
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
//     keeping the greater die waits on mechanics/effects ranking an
//     Overlap status's copies by potency (rpg-toolkit#3309).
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

// bardCuttingWords is the College of Lore's level 3 Cutting Words: when a
// creature the bard can see within 60 feet, not her ally, makes an attack
// roll or an ability check, she is offered, after the d20 is seen and before the
// outcome is known, her reaction and one Bardic Inspiration use to
// subtract her Bardic Inspiration die from that creature's roll. The offer
// hears [OtherRolled] (Kirk's ruling of 2026-12-31 on call C1: attack
// rolls and ability checks now, damage later); its yes comes back as a
// [Choice] whose subtracted [Bonus] the courier puts on the ROLLER's
// pending roll. Offering applies nothing and spends nothing.
//
//   - The cost is the turn's reaction and one use of the "inspiration"
//     pool on her sheet ([PoolCost]), the pool Bardic Inspiration spends:
//     a bard with no reaction or no use left is not asked. The status
//     holds no count.
//   - The die is her Bardic Inspiration die, read from her bard level each
//     time ([Steps] on "bard_level": 1d6, 1d8 at 5, 1d10 at 10, 1d12 at
//     15), so a level-up reaches it with nothing given again.
//   - "You can see", "within 60 feet" and "a creature that can hear you"
//     are [FacetSeen], [FacetWithin60ft] and [FacetHolderHeard]; a fact the
//     courier leaves out answers Depends, and the courier refuses that
//     firing in words (law 9), never offering on a guess.
//   - "Not her ally" is [FacetRollerAlly] No: both bard designs
//     (ideas/bard/level-1, and the post-roll design's R5 and shelf) have
//     Cutting Words as "a hostile bard on an enemy's roll", so her own
//     allies' rolls never prompt her. 2014 lets her cut any creature's
//     roll; the designs' narrowing is the one played.
//   - What she is shown when offered is the roll's kind and its d20 face
//     ([NumberRoll]), never its total, what it is rolled against nor
//     whether it succeeds ([OtherRolled] says why).
//
// Not here, each named:
//   - Damage rolls: not yet, and its words say so. A damage roll is not a
//     d20: it needs a pending-damage moment a bystander hears (the dealer's
//     own form is Valor's Combat Inspiration), which is not written.
//   - "Creatures that are immune to being charmed are immune": there is no
//     charm-immunity fact to read, so a charm-immune roller is offered
//     against like any other. Not invented here.
var bardCuttingWords = Status{
	Name:  "cutting_words",
	Title: "Cutting Words",
	Detail: "When a creature you can see within 60 feet, not your ally, that can hear you makes an attack roll or an ability check, " +
		"you may use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from its roll, " +
		"after it rolls and before you know whether it succeeds. Damage rolls: not yet.",
	Again: effects.Ignore,
	Effects: []Effect{
		{
			Name: "cut", On: []effects.Subject{OtherRolled},
			When: []effects.When{{FacetRollKind: {RollAttack, RollCheck}, FacetRollerAlly: {No},
				FacetSeen: {Yes}, FacetWithin60ft: {Yes}, FacetHolderHeard: {Yes}}},
			Do: []Do{Offer{To: "holder", For: "cutting words",
				Costs: effects.Cost{TurnCost: {CostReaction: 1}, PoolCost: {"inspiration": 1}},
				Label: "Cutting Words",
				Says: "Use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from this roll. " +
					"You see the d20's face, not the roll's total, nor yet whether it succeeds."}},
		},
		{
			Name: "subtracts", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"cutting words"}, FacetChoice: {Yes}}},
			Do: []Do{Bonus{Subtract: true, By: &Steps{Number: "bard_level",
				Dice: map[int]string{1: "1d6", 5: "1d8", 10: "1d10", 15: "1d12"}}}},
		},
	},
}

// bardStatuses is the bard's features as the rulebook's statuses: Jack of
// All Trades and Song of Rest at bard 2, the song Song of Rest gives, and
// the College of Lore's Cutting Words at bard 3: all playing. Lore's Bonus
// Proficiencies is a question, asked by the college's requirement row
// (rpg-project#1949), not a mark.
func bardStatuses() []Status {
	return []Status{bardJackOfAllTrades, bardSongOfRest, bardRestSong, bardCuttingWords}
}
