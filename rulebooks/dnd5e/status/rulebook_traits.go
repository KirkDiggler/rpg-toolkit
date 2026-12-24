// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// traitsStatuses is the monster traits as statuses: damage immunity, damage
// vulnerability, pack tactics, undead fortitude and nimble escape, each
// named by its old ref id (dnd5e:monster_traits:<id>) so stored ids and refs
// line up. None of them ends by itself: a monster holds its traits for as
// long as it exists.
func traitsStatuses() []Status {
	return []Status{traitImmunity, traitVulnerability, traitPackTactics, traitUndeadFortitude, traitNimbleEscape}
}

// traitImmunity is damage immunity to one damage type, the hole "$type"
// filled at the giving: damage of that type that the holder takes is
// answered with [Immunity], so [Taken] makes it nothing. A monster immune to
// several types holds one giving per type (Animated Armor: poison and
// psychic), so a second giving stacks.
//
// The courier fires [Damaged] once per damage component, each with its own
// FacetType, and applies [Taken] per component: one hit of slashing and
// poison loses only its poison.
//
// Again Stack: the old trait was built one value per type and each value
// answered the fold on its own (trait_immunity_test.go
// TestTwoImmunitiesAnswerOneHitOfBothTypes). Departure from the old code: two
// givings of the SAME type both answer here, where the old fold refused the
// second as a duplicate key "immunity:<type>" and failed the damage; the
// damage taken is nothing either way.
//
// Like the old trait, it reads the type only: 5e's "from nonmagical attacks"
// immunities are not written.
var traitImmunity = Status{
	Name:  "immunity",
	Title: "Damage Immunity",
	Again: effects.Stack,
	Effects: []Effect{{
		Name: "immune",
		On:   []effects.Subject{Damaged},
		When: []effects.When{{FacetType: {"$type"}}},
		Do:   []Do{Immunity{}},
	}},
}

// traitVulnerability is damage vulnerability to one damage type, the hole
// "$type" filled at the giving: damage of that type that the holder takes
// is answered with [Vulnerability], so [Taken] doubles it. It is
// [traitImmunity]'s shape with the other answer, per component the same
// way, and stacks for the same reason (trait_vulnerability_test.go
// TestTwoVulnerabilitiesAnswerOneHitOfBothTypes), with the same departure
// for two givings of one type: the old fold failed the damage, here both
// answer and the damage is doubled once.
var traitVulnerability = Status{
	Name:  "vulnerability",
	Title: "Damage Vulnerability",
	Again: effects.Stack,
	Effects: []Effect{{
		Name: "vulnerable",
		On:   []effects.Subject{Damaged},
		When: []effects.When{{FacetType: {"$type"}}},
		Do:   []Do{Vulnerability{}},
	}},
}

// traitPackTactics is advantage on the holder's attacks when an ally of the
// holder is within 5 feet of the target: [Attack] with
// FacetAllyBesideTarget Yes. The facts maker reads the ally as the old trait
// did: an allied stance, not merely "not hostile", so a neutral or unsided
// creature beside the target is no packmate, and within one cell of it.
//
// Departures from the 5e rules text, kept from the old code: the ally is
// not checked for being incapacitated (rpg-toolkit#1963; the facet's
// definition asks it, the facts maker does not yet answer it), so a downed
// packmate still counts.
//
// Changed meaning, the same outcome (C5): where the old trait failed the
// attack on a frame that could not answer (an unknown stance or distance,
// an incomplete or invalid frame), the fact is missing here, so asking says
// Depends and the courier refuses the firing.
//
// Again Ignore: the old trait refused a second Apply and kept the one it
// had (trait_pack_tactics.go Apply, CodeAlreadyExists); a second value on
// one owner failed every attack on the duplicate chain key "pack_tactics".
var traitPackTactics = Status{
	Name:   "pack_tactics",
	Title:  "Pack Tactics",
	Detail: "Has advantage on an attack roll against a creature when at least one of its allies is within 5 feet of that creature.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "packmate beside",
		On:   []effects.Subject{Attack},
		When: []effects.When{{FacetAllyBesideTarget: {Yes}}},
		Do:   []Do{Mode{Toward: ModeAdvantage}},
	}},
}

// traitUndeadFortitude is the INTENDED rule, not the old code: damage that
// would drop the holder to 0 hit points, unless it is radiant or from a
// critical hit, asks the holder for a Constitution save against 5 + the
// damage taken; on a pass the holder is left at 1 hit point instead
// ([LeaveAt] on the [SaveResult], which the courier applies to the damage
// still pending: C1).
//
// The old trait heard every damage received, rolled d20 + its config
// con_modifier against 5 + the amount, and discarded the result
// (trait_undead_fortitude.go:173: `_ = total >= dc`): it did nothing, so no
// behaviour of it is kept. Its con_modifier config is gone: the courier
// rolls the save with the holder's own Constitution.
//
// What the courier owes it: FacetToZero and FacetCritical on [Damaged]
// (critical No for damage no attack roll dealt, such as a failed save's, or
// the effect Depends and never fires), and the number "damage", which the
// DC is worked out from ([Fill]).
//
// Not determined, reported: the courier fires [Damaged] once per damage
// component, so "the damage" in the DC is one component's taken amount,
// not the whole hit's, and a two-type hit that drops the holder may ask
// for two saves or for none, by how FacetToZero is set per component.
//
// "Not radiant" is written as every other damage type, since a when cannot
// say "not"; an untyped component leaves FacetType out, and the effect
// Depends.
//
// Again Ignore: the old trait refused a second Apply and kept the one it
// had (trait_undead_fortitude.go Apply, CodeAlreadyExists).
var traitUndeadFortitude = Status{
	Name:  "undead_fortitude",
	Title: "Undead Fortitude",
	Again: effects.Ignore,
	Effects: []Effect{
		{
			Name: "holds on",
			On:   []effects.Subject{Damaged},
			When: []effects.When{{
				FacetToZero:   {Yes},
				FacetCritical: {No},
				FacetType: {Acid, Bludgeoning, Cold, Fire, Force, Lightning,
					Necrotic, Piercing, Poison, Psychic, Slashing, Thunder},
			}},
			Do: []Do{AskSave{To: "holder", Ability: Con, DC: 5, DCFrom: "damage", DCPlus: 5, For: "undead fortitude"}},
		},
		{
			Name: "stays up",
			On:   []effects.Subject{SaveResult},
			When: []effects.When{{FacetFor: {"undead fortitude"}, FacetSave: {Passed}}},
			Do:   []Do{LeaveAt{HP: 1}},
		},
	},
}

// traitNimbleEscape is a mark that changes nothing: holding it is the fact
// that the holder may take the Disengage action as a bonus action on each
// of its turns (rpg-toolkit#2032). Whoever drives the holder's turn reads
// it by name off what the holder holds, as the old seam read the ref off
// the stored sheet; spending the bonus action and giving disengaging are
// theirs.
//
// Departure from the 5e rules text, kept from the old code: the Hide half
// of the trait is not represented (there is no monster Hide verb), and the
// detail names only the Disengage half.
//
// Again Ignore: the old trait refused a second Apply and kept the one it
// had (trait_nimble_escape_test.go TestApplyTwiceIsRefusedAndRemoveReleases).
var traitNimbleEscape = Status{
	Name:   "nimble_escape",
	Title:  "Nimble Escape",
	Detail: "Can take the Disengage action as a bonus action on each of its turns.",
	Again:  effects.Ignore,
}
