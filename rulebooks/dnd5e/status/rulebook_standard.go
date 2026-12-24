// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// The standard conditions and actions, written as data: what
// rulebooks/dnd5e/conditions does today for prone, poisoned, dodging,
// disengaging, hidden, helped and the opportunity attack. Each Name is the
// old condition's ref, so stored ids and refs line up; each Title and Detail
// is its old display name and detail. "Rest" in the old code is any rest
// (conditions/rest.go subscribeRemoveOnRest), so a rest ending is both
// ShortRest and LongRest.

// standardProne is prone as the old code has it (conditions/prone.go,
// conditions/target_held.go newProneHeldRule): its holder's own attacks
// are at disadvantage at any range; an attack against it is at advantage
// from within 5 feet and at disadvantage from beyond, read from
// FacetWithin5ft and never from FacetReach (a glaive is melee at ten feet).
// An unknown distance depends, so the courier refuses the attack, as the
// old code failed it (R13).
//
// Departures from 5e kept from the old code: nothing about movement
// (crawling at half speed, standing up for half the movement;
// rpg-toolkit#961). It ends at any rest. The StoodUp ending is the one
// thing the old code lacks: it had no standing up at all, and nobody
// raises StoodUp until the movement half lands, so until then it changes
// nothing.
var standardProne = Status{
	Name:   "dnd5e:conditions:prone",
	Title:  "Prone",
	Detail: "A prone creature's attacks have disadvantage; attacks against it from within 5 feet have advantage, otherwise disadvantage.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{StoodUp}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{
			Name: "on the floor", On: []effects.Subject{Attack},
			Do: []Do{Mode{Toward: ModeDisadvantage}},
		},
		{
			Name: "stood over", On: []effects.Subject{Attacked},
			When: []effects.When{{FacetWithin5ft: {Yes}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
		{
			Name: "shot at lying down", On: []effects.Subject{Attacked},
			When: []effects.When{{FacetWithin5ft: {No}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage}},
		},
	},
}

// standardPoisoned is poisoned as the old code has it (conditions/poisoned.go
// poisonedParts): disadvantage on its holder's attacks and ability checks,
// and it ends when its holder is given "antidote" (the old PoisonedCure).
// It holds no length of its own: how long it lasts is its giver's, through
// the link the giving shares (the giver's status ends it with an [End] on
// the link). It does not end at a rest and puts nothing on saving throws,
// as the old parts do not.
//
// Again is Overlap: the old keeper replaced a second poisoning at the same
// address (member, ref and giver; conditions/applied_twice_test.go) and kept
// two givers' poisonings side by side, each with its own length
// (resolution/contest.go replaceSameAddress). The leaf keys a second giving
// by name only, so a second poisoning by the same giver is now held beside
// the first rather than replacing it; the answers are the same, and the
// poisoning lasts until the later of the two links ends.
var standardPoisoned = Status{
	Name:   "dnd5e:conditions:poisoned",
	Title:  "Poisoned",
	Detail: "Disadvantage on attack rolls and ability checks.",
	Again:  effects.Overlap,
	Ends: []effects.Ending{
		{Name: "cured", On: []effects.Subject{Given}, When: []effects.When{{FacetStatus: {"antidote"}}}},
	},
	Effects: []Effect{
		{Name: "attacks", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{Name: "checks", On: []effects.Subject{Check}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
	},
}

// standardDodging is dodging as the old code has it (conditions/dodging.go
// dodgingParts): disadvantage on every attack against its holder, melee or
// ranged, and advantage on its holder's Dexterity saving throws. It ends at
// its holder's next turn start and at any rest.
//
// Departure from 5e kept from the old code: it reads no sight. The 5e text
// gives disadvantage only to "an attacker you can see"; the old code
// flagged that for a ruling and did not build it, so this has no
// FacetSeen (the bench's dodging adds one).
var standardDodging = Status{
	Name:   "dnd5e:conditions:dodging",
	Title:  "Dodging",
	Detail: "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnStart}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{Name: "harder to hit", On: []effects.Subject{Attacked}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{
			Name: "dex saves", On: []effects.Subject{Save},
			When: []effects.When{{FacetAbility: {Dex}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
	},
}

// standardDisengaging is disengaging as the old code has it
// (conditions/disengaging.go): its holder's own movement provokes no
// opportunity attack. The old code put a prevention source on its holder's
// movement chain and resolution dropped the movement's opportunity-attack
// triggers after the fold; here its holder answers LeavingReach with a
// [Stop], which the courier reads as "this move provokes nothing from that
// creature". It ends at its holder's turn end and at any rest.
var standardDisengaging = Status{
	Name:  "dnd5e:conditions:disengaging",
	Title: "Disengaging",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnEnd}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{Name: "slips away", On: []effects.Subject{LeavingReach}, Do: []Do{Stop{}}},
	},
}

// standardHidden is hidden as the old code has it (conditions/hidden.go,
// conditions/target_held.go newHiddenHeldRule): advantage on its holder's
// attacks and disadvantage on every attack against it. Its holder's own
// attack ends it, and that attack still has the advantage: the courier asks
// the attack before it fires it, and the firing returns the advantage with
// the ending. It ends at any rest.
//
// Departures from 5e kept from the old code: attacks against it are at
// disadvantage whether or not the attacker can see it, and being seen or
// found does not end it (nothing models being noticed).
var standardHidden = Status{
	Name:   "dnd5e:conditions:hidden",
	Title:  "Hidden",
	Detail: "A hidden creature's attacks have advantage, and attacks against it have disadvantage. Attacking ends it.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{Attack}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{Name: "unseen strike", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeAdvantage}}},
		{Name: "unseen", On: []effects.Subject{Attacked}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
	},
}

// standardHelped is helped as the old code has it (conditions/helped.go):
// advantage on its holder's next attack, against any target, used up by
// that attack. The old helper_id is the giving's giver ($giver): the Help
// action is given by the helper. It also ends at the helper's next turn
// start, the old safety net, and at any rest.
//
// Departures from 5e kept from the old code: the attack need not be against
// a creature within 5 feet of the helper, and helping an ability check is
// not built.
var standardHelped = Status{
	Name:   "dnd5e:conditions:helped",
	Title:  "Helped",
	Detail: "Your next attack roll has advantage.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{Attack}},
		{On: []effects.Subject{OtherTurnStart}, When: []effects.When{{FacetWhose: {"$" + GiverHole}}}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{Name: "a helping hand", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeAdvantage}}},
	},
}

// standardOpportunityAttack is the opportunity attack as the old code has
// it (conditions/opportunity_attack.go): when someone leaves its holder's
// reach and its holder can see them, its holder attacks them. The old code
// fires without asking (the autofire ruling: nobody is prompted), so this is
// a [MakeAttack] on LeftReach, not an [Offer].
//
// What the old condition checked that this leaves to the courier, which
// raises LeftReach: that the mover is not its holder; that the mover was in
// reach and leaves it, with reach fixed at 5 feet (one cell); that the
// holder is not down and has its reaction (the keeper's meter); that the
// holder is readied for it; and that a room is there to measure in. The old
// condition never spent the reaction: resolution billed it once the swing
// had run, and the courier still must. A mover whose LeavingReach answered
// [Stop] (disengaging) provokes nothing, so no LeftReach is raised for it.
//
// One departure from the old code: an unknown sight let the old trigger
// through ("not known unseen"), where here a missing FacetSeen depends and
// the swing is refused (law 9).
//
// An offer would change three things: the holder would be asked and could
// decline; the offer would state its cost (the turn's reaction) so nobody is
// asked who cannot pay (law 10), moving the reaction gate from the courier
// into the status; and the yes would come back as a Choice that needs the
// mover carried through to its MakeAttack.
var standardOpportunityAttack = Status{
	Name:   "dnd5e:conditions:opportunity_attack",
	Title:  "Opportunity Attack",
	Detail: "Use your reaction to make one melee attack against a creature that leaves your reach.",
	Again:  effects.Replace,
	Effects: []Effect{
		{
			Name: "swing", On: []effects.Subject{LeftReach},
			When: []effects.When{{FacetSeen: {Yes}}},
			Do:   []Do{MakeAttack{To: "mover"}},
		},
	},
}

// standardStatuses is the standard conditions and actions as the rulebook's
// statuses: prone, poisoned, dodging, disengaging, hidden, helped and the
// opportunity attack, each named by its old condition's ref.
func standardStatuses() []Status {
	return []Status{
		standardProne, standardPoisoned, standardDodging, standardDisengaging,
		standardHidden, standardHelped, standardOpportunityAttack,
	}
}
