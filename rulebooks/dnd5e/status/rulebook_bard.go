// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The bard's features at levels 2 and 3 (rpg-project#1949). Jack of All
// Trades and Cutting Words play; Song of Rest has no tool yet and is a
// mark: given by its row, on the sheet, saying it does not play. It waits
// on hit dice spent at a short rest.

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

// bardSongOfRest is the bard's level 2 Song of Rest, a mark.
var bardSongOfRest = Status{
	Name:  "song_of_rest",
	Title: "Song of Rest",
	Detail: NotInPlayWords + " Will let you and friendly creatures who hear your performance regain an extra 1d6 " +
		"hit points when you spend hit dice at the end of a short rest.",
	Again: effects.Ignore,
}

// bardCuttingWords is the College of Lore's level 3 Cutting Words: when a
// creature the bard can see within 60 feet makes an attack roll or an
// ability check, she is offered, after the d20 is seen and before the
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
//   - What she is shown when offered is the roll as the roller has it (its
//     kind, its face, its total so far: [NumberRoll], [NumberRollTotal]),
//     never what it is rolled against nor whether it succeeds.
//
// Not here, each named:
//   - Damage rolls: not yet, and its words say so. A damage roll is not a
//     d20: it needs a pending-damage moment a bystander hears (the dealer's
//     own form is Valor's Combat Inspiration), which is not written.
//   - "Creatures that are immune to being charmed are immune": there is no
//     charm-immunity fact to read, so a charm-immune roller is offered
//     against like any other. Not invented here.
//   - Whether the roller is her ally is carried ([FacetRollerAlly]) and
//     not read: 2014 lets her cut any creature's roll.
var bardCuttingWords = Status{
	Name:  "cutting_words",
	Title: "Cutting Words",
	Detail: "When a creature you can see within 60 feet that can hear you makes an attack roll or an ability check, " +
		"you may use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from its roll, " +
		"after it rolls and before you know whether it succeeds. Damage rolls: not yet.",
	Again: effects.Ignore,
	Effects: []Effect{
		{
			Name: "cut", On: []effects.Subject{OtherRolled},
			When: []effects.When{{FacetRollKind: {RollAttack, RollCheck}, FacetSeen: {Yes}, FacetWithin60ft: {Yes}, FacetHolderHeard: {Yes}}},
			Do: []Do{Offer{To: "holder", For: "cutting words",
				Costs: effects.Cost{TurnCost: {CostReaction: 1}, PoolCost: {"inspiration": 1}},
				Label: "Cutting Words",
				Says: "Use your reaction and a Bardic Inspiration use to subtract your Bardic Inspiration die from this roll. " +
					"You see the roll, not yet whether it succeeds."}},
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
// All Trades (playing) and Song of Rest at bard 2, and the College of
// Lore's Cutting Words (playing) at bard 3. Lore's Bonus Proficiencies is a question,
// asked by the college's requirement row (rpg-project#1949), not a mark.
func bardStatuses() []Status {
	return []Status{bardJackOfAllTrades, bardSongOfRest, bardCuttingWords}
}
