// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// ConcentratingID is the id of the rulebook's one status a creature holds
// while it keeps anything up by concentration: bless, bane, shield of
// faith, faerie fire, divine favor, guidance, resistance and true strike,
// and every author's status that writes concentration ([CompileStatus]).
// The casting gives it to the caster under the casting's link, With
// {"link": <the link>, "ability": "con", "turn_ends": <the spell's
// duration>} (an author's status may name another ability), beside the
// spell's own statuses under the same link.
const ConcentratingID = "concentrating"

// concentrationStatuses is the rulebook's concentration: the one
// concentrating status.
func concentrationStatuses() []Status { return []Status{concentrating()} }

// concentrating is the status a keeper holds while keeping something up by
// concentration, as the old concentration part and the cast's
// coordinator held it (effects/concentration_part.go, the casting's
// replace of an earlier hold in resolution/cast_application.go):
//
//   - hurt, it asks its holder for a saving throw of the giving's ability
//     (Constitution, unless an author named another) against 10 or half
//     the damage, the higher; a failure ends it (damaged, the old
//     "damage");
//   - dropping to zero hit points ends it (the old "caster_down"), and the
//     blow that does it asks no save;
//   - one at a time: again replace, so a second concentration ends the
//     first (the leaf's replaced, the old "recast");
//   - as it ends, for any reason, it ends everything on everyone that
//     carries its link;
//   - it ends itself when nothing else carries its link (members_empty):
//     the spell's statuses ended by their own rules (a rest, their count,
//     the fight's end) let it go, as the old last-member loss did;
//   - it carries the cast's one duration count: [NumberTurnEnds] given
//     with it (refused when missing) is how many of its holder's turn ends
//     after the casting turn's it lasts, the old maintenance's duration
//     (spells/maintenance.go: that many of the caster's turn ends, the
//     first skipped). The casting turn's end drains only "casting turn";
//     each later one drains "turns", and the last ends it expired, which
//     ends the targets' statuses through the link. The targets' statuses
//     count nothing of their own. An author's concentration
//     ([CompileStatus]) is given the most an until can name, so its own
//     until governs.
//
// The old maintenance's combat-end policy (the spell ended with the fight)
// is here when the giving turns it on: [NumberEndsWithFight] given 1 (a
// spell's casting) ends it on the fight's end, fight_ended, and the link
// takes the targets' statuses; given 0 (an author's concentration, which
// the old concentration part never ended with the fight) it holds.
//
// No old rule broke concentration
// on incapacitation (nothing in the old concentration part or the
// resolution collector reads it), so this status has none; 5e's rule
// would need an incapacitated subject, which does not exist.
func concentrating() Status {
	return Status{Name: ConcentratingID, Title: "Concentrating",
		Detail: "Keeping a spell up. Taking damage asks a saving throw of 10 or half the damage, the higher; failing it, or dropping to 0 hit points, ends the spell.",
		Again:  effects.Replace,
		Resources: pools.Pool{
			"turns":        {From: NumberTurnEnds},
			"casting turn": {Max: 1, Have: 1},
			"fight":        {From: NumberEndsWithFight},
		},
		Ends: []effects.Ending{
			{Name: "duration", On: []effects.Subject{TurnEnd},
				When: []effects.When{{"casting turn": {"0"}, "turns": {"1"}}}, Why: ReasonExpired},
			{Name: "fight", On: []effects.Subject{FightEnd}, When: []effects.When{{"fight": {"1"}}}, Why: ReasonFightEnded},
			{Name: "lost", On: []effects.Subject{SaveResult},
				When: []effects.When{{FacetFor: {ForConcentration}, FacetSave: {Failed}}}, Why: ReasonDamaged},
			{Name: "down", On: []effects.Subject{DroppedToZero}, Why: ReasonDroppedToZero},
			linkEmptied(),
		},
		Effects: []Effect{
			{Name: "hit", On: []effects.Subject{Hurt}, Do: []Do{AskSave{To: "holder", Ability: "$" + AbilityHole,
				DC: 10, DCFrom: NumberDamage, DCHalf: true, For: ForConcentration}}},
			{Name: "casting turn", On: []effects.Subject{TurnEnd}, When: []effects.When{{"casting turn": {"1"}}},
				Change: pools.Change{Drain: map[string]pools.Amount{"casting turn": {N: 1}}}},
			{Name: "duration", On: []effects.Subject{TurnEnd}, When: []effects.When{{"casting turn": {"0"}}},
				Change: pools.Change{Drain: map[string]pools.Amount{"turns": {N: 1}}}},
			letsGo(),
		}}
}
