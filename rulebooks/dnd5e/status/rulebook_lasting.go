// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// SpellLastingID is the id of the rulebook status that keeps a maintained
// spell's duration: one per cast, given to the caster under the cast's
// link, With {"link": <the link>, "rounds": <the duration>} ([NumberRounds])
// (and the giver, as every giving), beside the spell's own statuses under
// that link and, when the spell concentrates, beside [ConcentratingID]. Its
// marks name every holder the spell reached ([ReachPrefix], [ReachOf]).
const SpellLastingID = "spell_lasting"

// countLasting is the name of spell_lasting's count of rounds.
const countLasting = "lasting"

// lastingStatuses is the rulebook's spell durations: the one spell_lasting
// status.
func lastingStatuses() []Status { return []Status{spellLasting()} }

// spellLasting is a maintained spell's duration as one status on the caster
// under the cast's link, so a cast has one count however many targets its
// statuses are on (rpg-project#1932: nobody loses Bless without the
// others):
//
//   - as it is taken it starts a count of rounds called "lasting", sized by
//     [NumberRounds] given with it (refused when missing): the caster's
//     clock counts it, a fight's rounds in a fight and the world's rounds in
//     free roam, carrying what is left across a change of clock. Its lapse
//     ends it expired. The cast gives the spell's time in rounds, one
//     minute being ten (Bless 10, Shield of Faith 100, Fog Cloud 600);
//   - a fight's end does not end it: a minute's spell outlasts the fight it
//     was cast in, on the world clock. A rest ends it (rested);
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
		Detail: "Keeps a spell up for its duration: it ends when the duration runs out or on a rest, and the spell ends with it.",
		Again:  effects.Stack,
		Ends: []effects.Ending{
			{Name: "duration", On: []effects.Subject{Lapsed}, When: []effects.When{{FacetCount: {countLasting}}}, Why: ReasonExpired},
			{Name: "short rest", On: []effects.Subject{ShortRest}, Why: ReasonRested},
			{Name: "long rest", On: []effects.Subject{LongRest}, Why: ReasonRested},
			linkEmptied(),
		},
		Effects: []Effect{
			{Name: "clock", On: []effects.Subject{effects.Taken}, Do: []Do{Count{Name: countLasting, RoundsFrom: NumberRounds}}},
			letsGo(WhyAsEnded),
		}}
}
