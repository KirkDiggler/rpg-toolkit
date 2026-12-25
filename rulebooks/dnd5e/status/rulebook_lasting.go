// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// SpellLastingID is the id of the rulebook status that keeps a maintained
// spell's duration: one per cast, given to the caster under the cast's
// link, With {"link": <the link>, "turn_ends": <the duration>} (and the
// giver, as every giving), beside the spell's own statuses under that link
// and, when the spell concentrates, beside [ConcentratingID]. Its marks
// name every holder the spell reached ([ReachPrefix], [ReachOf]).
const SpellLastingID = "spell_lasting"

// lastingStatuses is the rulebook's spell durations: the one spell_lasting
// status.
func lastingStatuses() []Status { return []Status{spellLasting()} }

// spellLasting is the old cast maintenance's duration and combat-end
// policy (spells/maintenance.go spellMaintenance: a count of the caster's
// turn ends, the fight's end, a rest, each ending the application), as one
// status on the caster under the cast's link, so a cast has one count
// however many targets its statuses are on:
//
//   - its "turns" are sized by [NumberTurnEnds] given with it (refused
//     when missing) and counted down on its holder's own turn ends, the
//     casting turn's end the first, as blade ward's are; the last ends it
//     expired. The cast gives the old duration plus the casting turn's end
//     when the old maintenance skipped it (bless's ten become 11), and
//     true strike's 2 ("the end of the caster's next turn") as written;
//   - the fight's end ends it (fight_ended), and so does a rest (rested);
//   - as it ends, for any reason, it ends everything on everyone that
//     carries its link, so the targets' statuses go with it, as
//     concentrating's ending does;
//   - it ends itself when nothing else carries its link (members_empty):
//     every target's status ended by its own rules, or concentration broken
//     (whose ending ends this too, through the link).
//
// Again is Stack: each cast has its own, under its own link.
func spellLasting() Status {
	return Status{Name: SpellLastingID, Title: "Lasting spell",
		Detail:    "Keeps a spell up for its duration: it ends when the duration runs out, when the fight ends, or on a rest, and the spell ends with it.",
		Again:     effects.Stack,
		Resources: pools.Pool{"turns": {From: NumberTurnEnds}},
		Ends: []effects.Ending{
			{Name: "duration", On: []effects.Subject{TurnEnd}, When: []effects.When{{"turns": {"1"}}}, Why: ReasonExpired},
			{Name: "fight", On: []effects.Subject{FightEnd}, Why: ReasonFightEnded},
			{Name: "short rest", On: []effects.Subject{ShortRest}, Why: ReasonRested},
			{Name: "long rest", On: []effects.Subject{LongRest}, Why: ReasonRested},
			linkEmptied(),
		},
		Effects: []Effect{
			{Name: "clock", On: []effects.Subject{TurnEnd}, Change: pools.Change{Drain: map[string]pools.Amount{"turns": {N: 1}}}},
			letsGo(WhyAsEnded),
		}}
}
