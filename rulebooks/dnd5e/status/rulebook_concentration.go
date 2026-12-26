// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// ConcentratingID is the id of the rulebook's one status a creature holds
// while it keeps anything up by concentration: bless, bane, shield of
// faith, faerie fire, divine favor, guidance, resistance and true strike,
// and every author's status that writes concentration ([CompileStatus]).
// The casting gives it to the caster under the casting's link, With
// {"link": <the link>, "ability": "con"} (an author's status may name
// another ability), beside the spell's own statuses under the same link.
// Its marks name every holder the spell reached ([ReachPrefix],
// [ReachOf]).
const ConcentratingID = "concentrating"

// ConcentratingSpellRef and ConcentratingSpellName are what concentrating
// is given to say which spell it keeps up: the spell's ref as text
// ("dnd5e:spells:bless") and its display name ("Bless"). No effect reads
// them; a host does: the record's concentration-ended beat names the spell
// (read with [ConcentratingOn]) and [View]'s row shows its name. Both are
// required: [Game.Give] refuses concentrating without either, by name. A
// spell's casting gives them (spells.CastDefinition); an author's
// concentration ([CompileStatus]) gives its own status's ref and title.
const (
	ConcentratingSpellRef  = "spell_ref"
	ConcentratingSpellName = "spell_name"
)

// hostReads is, by rulebook status id, the given values no effect reads
// and a host does. A game takes them for the rulebook statuses it is built
// with ([NewGame]); [Game.Give] requires each, a non-empty text, and lets
// it pass the check that refuses a key the status has no use for, and
// [Game.Check]'s Apply rule asks an Apply of the status to carry them. A
// status written as data cannot say this (a hole is a value an effect
// reads), so the rulebook declares it beside its own Go value: a site
// status, even one that shares a name in a game without the rulebook, has
// none.
var hostReads = map[string][]string{ConcentratingID: {ConcentratingSpellRef, ConcentratingSpellName}}

// ConcentratingOn is the spell a saved status keeps up: its ref and name,
// as [ConcentratingSpellRef] and [ConcentratingSpellName] were given. ok is
// false for a status that is not concentrating or that carries neither
// as text.
func ConcentratingOn(saved Data) (ref, name string, ok bool) {
	if saved.ID != ConcentratingID {
		return "", "", false
	}
	ref, _ = saved.With[ConcentratingSpellRef].(string)
	name, _ = saved.With[ConcentratingSpellName].(string)
	return ref, name, ref != "" && name != ""
}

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
//     the fight's end) let it go, as the old last-member loss did.
//
// The old hold's other ends were the spell's own: its duration and a rest
// are the cast's maintenance, which is [SpellLastingID] on the caster
// under the same link (or, for true strike, the status's own clock); as it
// ends it ends the link, this one with it. No old rule broke concentration
// on incapacitation (nothing in the old concentration part or the
// resolution collector reads it), so this status has none; 5e's rule
// would need an incapacitated subject, which does not exist.
func concentrating() Status {
	return Status{Name: ConcentratingID, Title: "Concentrating",
		Detail: "Keeping a spell up. Taking damage asks a saving throw of 10 or half the damage, the higher; failing it, or dropping to 0 hit points, ends the spell.",
		Again:  effects.Replace,
		Ends: []effects.Ending{
			{Name: "lost", On: []effects.Subject{SaveResult},
				When: []effects.When{{FacetFor: {ForConcentration}, FacetSave: {Failed}}}, Why: ReasonDamaged},
			{Name: "down", On: []effects.Subject{DroppedToZero}, Why: ReasonDroppedToZero},
			linkEmptied(),
		},
		Effects: []Effect{
			{Name: "hit", On: []effects.Subject{Hurt}, Do: []Do{AskSave{To: "holder", Ability: "$" + AbilityHole,
				DC: 10, DCFrom: NumberDamage, DCHalf: true, For: ForConcentration}}},
			letsGo(ReasonConcentrationBroken),
		}}
}
