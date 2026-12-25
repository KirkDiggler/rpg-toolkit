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

// IsMonsterTrait says whether the status called id is one of the
// rulebook's monster traits: damage immunity, damage vulnerability, pack
// tactics, undead fortitude and nimble escape, the old code's
// dnd5e:monster_traits refs. A host shows such a status as a monster
// trait (the damage source category "monster_trait", as the old trait
// conditions said), not as a condition; its title and labels are
// unchanged. It reads the rulebook's own family of traits, so a trait
// added there is one here. A site's status is never one: a site cannot
// take a rulebook id ([NewGame]).
func IsMonsterTrait(id string) bool {
	for _, st := range traitsStatuses() {
		if st.Name == id {
			return true
		}
	}
	return false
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
		Do:   []Do{Immunity{Label: "Immunity", Type: "$type"}},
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
		Do:   []Do{Vulnerability{Label: "Vulnerability", Type: "$type"}},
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
		Do:   []Do{Mode{Toward: ModeAdvantage, Label: "Pack Tactics - ally adjacent to target"}},
	}},
}

// traitUndeadFortitude is the INTENDED rule, not the old code: a blow that
// drops the holder to 0 hit points, unless any of it is radiant or it is a
// critical hit, asks the holder for a Constitution save against 5 + the
// damage taken; on a pass the holder is left at 1 hit point instead. The
// save is asked on [DroppedToZero], heard once per blow with the blow
// pending, so the [LeaveAt] its passed [SaveResult] answers applies to that
// blow (C1), and "the damage" in the DC is the whole blow's total.
//
// The old trait heard every damage received, rolled d20 + its config
// con_modifier against 5 + the amount, and discarded the result
// (trait_undead_fortitude.go:173: `_ = total >= dc`): it did nothing, so no
// behaviour of it is kept. Its con_modifier config is gone: the courier
// rolls the save with the holder's own Constitution.
//
// What the courier owes it: FacetRadiant (any radiant component in the
// blow) and FacetCritical (No for a blow no attack roll dealt) on
// DroppedToZero, or the effect Depends and never fires, and the number
// "damage", the blow's total, which the DC is worked out from ([Fill]).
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
			On:   []effects.Subject{DroppedToZero},
			When: []effects.When{{FacetRadiant: {No}, FacetCritical: {No}}},
			Do:   []Do{AskSave{To: "holder", Ability: Con, DC: 5, DCFrom: "damage", DCPlus: 5, For: "undead fortitude"}},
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
