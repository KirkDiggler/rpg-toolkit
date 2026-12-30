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
// The first giving holds it at level 1. Its Again is Ignore, so a second
// giving adds no copy; the held one hears the giving first ([Given], which
// the courier fires at the recipient before it takes the status, whatever
// the Again) and raises its level by one, up to 6. A long rest lowers it by
// one, and a long rest at level 1 ends it, rested. A drain that empties the
// level by any other way ends it too, Emptied. A short rest leaves it.
//
// The levels it applies, each including those before it:
//
//   - 1: disadvantage on ability checks.
//   - 3: disadvantage on attack rolls and saving throws.
//   - 5: the holder cannot move ([CanMove]).
//
// Not applied, because the vocabulary has no word for them yet: level 2's
// speed halved (nothing answers [Speed] and a turn seeds base speed;
// rpg-toolkit#3175), level 4's hit point maximum halved ([MaxHitPoints]
// takes only Bonus amounts; rpg-toolkit#3176), and level 6's death (no kind
// kills its holder; rpg-toolkit#3177). The level still counts through them,
// and its Detail says only what it applies.
//
// 2024's "-2 per level to d20 tests" is not taken: that is an edition pick.
var rulebookExhaustion = Status{
	Name:  "exhaustion",
	Title: "Exhaustion",
	Detail: "Disadvantage on ability checks. From the third level, disadvantage on attack rolls and saving throws. " +
		"From the fifth, you cannot move. A long rest removes one level.",
	Again:         effects.Ignore,
	Resources:     pools.Pool{ExhaustionLevel: {Max: ExhaustionMaxLevel, Have: 1}},
	EndsWhenEmpty: []string{ExhaustionLevel},
	Ends: []effects.Ending{
		{
			Name: "rested", On: []effects.Subject{LongRest},
			When: []effects.When{{ExhaustionLevel: {"1"}}}, Why: ReasonRested,
		},
	},
	Effects: []Effect{
		{Name: "weary", On: []effects.Subject{Check}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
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
			Name: "deepens", On: []effects.Subject{Given},
			When:   []effects.When{{FacetStatus: {"exhaustion"}}},
			Change: pools.Change{Fill: map[string]pools.Amount{ExhaustionLevel: {N: 1}}},
		},
		{
			Name: "rests", On: []effects.Subject{LongRest},
			Change: pools.Change{Drain: map[string]pools.Amount{ExhaustionLevel: {N: 1}}},
		},
	},
}

// exhaustionStatuses is exhaustion as the rulebook's statuses.
func exhaustionStatuses() []Status {
	return []Status{rulebookExhaustion}
}
