// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// ExhaustionLevel is the name of exhaustion's own resource: its level, 1
// to [ExhaustionMaxLevel]. Its effects ask it as a fact ("3+").
const ExhaustionLevel = "level"

// ExhaustionMaxLevel is the highest level exhaustion reaches; a giving at
// it changes nothing.
const ExhaustionMaxLevel = 6

// rulebookExhaustion is exhaustion, the 2014 rule: one status that carries
// its level in its own pool, never six statuses and never stacked copies.
//
// The first giving holds it at level 1. Its Again is [effects.Deepen] on
// its level by 1: a second giving taken by the leaf ([Held.Take]) adds no
// copy and raises the held level by one, up to 6, and [Game.RefusesGiving]
// does not refuse it for being held. Those are this module's doors.
// Resolution deepens it through every door that gives a status in play
// (GiveStatus, casts, failed saves, activations and its courier's apply
// step, rpg-toolkit#3197); the table is told the level with
// rpg-project#2000. The held copy keeps the first giving's link:
// ending by that link ends every level, and ending by a later giving's link
// takes none back (each link's share of the count is a later opt-in, a
// known gap named in resolution's ARCHITECTURE.md and pinned by its
// TestEndingByLinkTakesBackNoShareOfADeepenedCount, so Sickening
// Radiance's "levels caused by this spell go away" is not yet sayable).
//
// Finishing a long rest ([LongRestFinished]) lowers it by one, and at
// level 1 ends it, rested. The long rest passing ([LongRest]) leaves it:
// a level that an ending on the rest gives (frenzied's, when its rage
// ends) arrives first, and the finish takes one back (rpg-project#2048).
// Another status's drain on its level (the shape Greater
// Restoration takes) that empties it ends it Emptied. A short rest leaves
// it.
//
// The levels it applies, each including those before it:
//
//   - 1: disadvantage on ability checks.
//   - 2: speed halved ([Scale] on [Speed]; [SpeedOf] halves after every
//     addition).
//   - 3: disadvantage on attack rolls and saving throws.
//   - 5: speed 0 (a [Scale] of 0 on [Speed], so no addition outlasts it),
//     and the holder cannot move ([CanMove]). A Dash still banks the
//     race's speed (it banks GetSpeed, the speed before any status, 30
//     before and after); what stops the holder is that it cannot move.
//
// Not applied, because the vocabulary has no word for them yet: level 4's
// hit point maximum halved ([MaxHitPoints]
// takes only Bonus amounts; rpg-toolkit#3176), and level 6's death (no kind
// kills its holder; rpg-toolkit#3177). Nor is level 1 applied to
// initiative, which is a Dexterity check in 2014: the engine does not ask
// initiative as a check, so no Check answer reaches it (rpg-toolkit#3189).
// Nor does level 5 keep its holder prone: at speed 0 a creature cannot
// stand up, but standing up asks no movement question yet, so a level 5
// creature can still stand (rpg-toolkit#3175).
// The level still counts through them, and its Detail says only what it
// applies.
//
// 2024's "-2 per level to d20 tests" is not taken: that is an edition pick.
var rulebookExhaustion = Status{
	Name:  "exhaustion",
	Title: "Exhaustion",
	Detail: "Disadvantage on ability checks. From the second level, your speed is halved. From the third level, disadvantage on attack rolls and saving throws. " +
		"From the fifth, your speed is 0 and you cannot move. A long rest removes one level.",
	Again:         effects.Deepen,
	Deepens:       effects.Deepening{Resource: ExhaustionLevel, By: pools.Amount{N: 1}},
	Resources:     pools.Pool{ExhaustionLevel: {Max: ExhaustionMaxLevel, Have: 1}},
	EndsWhenEmpty: []string{ExhaustionLevel},
	Ends: []effects.Ending{
		{
			Name: "rested", On: []effects.Subject{LongRestFinished},
			When: []effects.When{{ExhaustionLevel: {"1"}}}, Why: ReasonRested,
		},
	},
	Effects: []Effect{
		{Name: "weary", On: []effects.Subject{Check}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{
			Name: "slowed", On: []effects.Subject{Speed},
			When: []effects.When{{ExhaustionLevel: {"2+"}}},
			Do:   []Do{Scale{Num: 1, Den: 2}},
		},
		{
			Name: "stopped", On: []effects.Subject{Speed},
			When: []effects.When{{ExhaustionLevel: {"5+"}}},
			Do:   []Do{Scale{Num: 0, Den: 1}},
		},
		{
			Name: "worn down", On: []effects.Subject{Attack, Save},
			When: []effects.When{{ExhaustionLevel: {"3+"}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage}},
		},
		{
			Name: "spent", On: []effects.Subject{Can},
			When: []effects.When{{FacetWhat: {CanMove}, ExhaustionLevel: {"5+"}}},
			Do:   []Do{Cannot{What: []effects.Value{CanMove}}},
		},
		{
			Name: "rests", On: []effects.Subject{LongRestFinished},
			Change: pools.Change{Drain: map[string]pools.Amount{ExhaustionLevel: {N: 1}}},
		},
	},
}

// exhaustionStatuses is exhaustion as the rulebook's statuses.
func exhaustionStatuses() []Status {
	return []Status{rulebookExhaustion}
}
