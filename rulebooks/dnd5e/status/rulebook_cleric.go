// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// clericUses is a cleric feature's uses: one, refilled by a long rest.
//
// The old sheet sized the pool by the cleric's Wisdom modifier, at least 1
// (character/draft.go, resources WardingFlare and WrathOfTheStorm with
// ResetLongRest). A Go value cannot hold a per-giving number in a pool's
// max, and Rulebook passes no [GameInput] Sized, so the size is fixed at
// the minimum here; the number it would be sized by is "uses" (the Wisdom
// modifier, at least 1), written Sized{"<id>": {"uses": "uses"}} once the
// rulebook set carries Sized.
func clericUses() pools.Pool { return pools.Pool{"uses": {Max: 1, Have: 1}} }

// clericRefill is the effect that refills a feature's uses on a long rest.
func clericRefill() Effect {
	return Effect{
		Name: "refilled", On: []effects.Subject{LongRest},
		Change: pools.Change{Fill: map[string]pools.Amount{"uses": {All: true}}},
	}
}

// clericCost is what each offer of these features costs on a yes: the
// turn's reaction and one of the feature's own uses. The uses never end the
// feature (they are not EndsWhenEmpty), so the offer may cost them; a
// holder with no reaction or no use left cannot pay and is not asked.
func clericCost(id string) effects.Cost {
	return effects.Cost{TurnCost: {CostReaction: 1}, id: {"uses": 1}}
}

// clericWardingFlare is the Light Domain's Warding Flare on the cleric:
// when a creature the cleric can see attacks it, before the roll, the
// cleric is offered its reaction and a use to give that attack
// disadvantage (features/warding_flare.go onAttack). The offer hears
// [Attacked] and its yes comes back as a [Choice] whose [Mode] joins the
// attacker's pending roll; offering applies nothing and spends nothing.
//
// Again is Ignore: the old feature refused to attach twice (Apply: "already
// attached"), and giving it again must not refill the uses.
//
// What the old code checked that is not here:
//   - "within 30 feet": no fact carries the distance between the attacker
//     and the target beyond FacetWithin5ft. A fact or number for it is
//     missing; until then any seen attacker qualifies (a departure).
//   - the holder not down, able to react, not incapacitated: the reaction
//     cost is the courier's to price, and it does not ask a holder who
//     cannot pay or cannot act (Can, CanAct).
//   - a known sight: a missing FacetSeen answers Depends and offers
//     nothing, as the old unknown sight did.
var clericWardingFlare = Status{
	Name:      "warding_flare",
	Title:     "Warding Flare",
	Detail:    "As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet.",
	Again:     effects.Ignore,
	Resources: clericUses(),
	Effects: []Effect{
		{
			Name: "flare", On: []effects.Subject{Attacked},
			When: []effects.When{{FacetSeen: {Yes}}},
			Do:   []Do{Offer{To: "holder", For: "warding flare", Costs: clericCost("warding_flare")}},
		},
		{
			Name: "imposes", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"warding flare"}, FacetChoice: {Yes}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage}},
		},
		clericRefill(),
	},
}

// clericWrathOfTheStorm is the Tempest Domain's Wrath of the Storm on the
// cleric: when a creature the cleric can see within 5 feet hits it, the
// cleric is offered its reaction and a use to strike back with lightning or
// thunder; the attacker makes a Dexterity save against the cleric's DC
// (features/wrath_of_the_storm.go onHit). It hears [Hit], after the hit and
// before damage, as the old PostHitChain did.
//
// The DC is the number "save_dc" the giving carries (8 + proficiency bonus
// + Wisdom modifier, as the old code worked it out at each hit): the
// feature that gives the status works it out, and must give it again when
// it changes. The old offer was one offer with two options; an [Offer]
// has no options, so here it is two offers, one per damage type, each at
// the full cost: a yes to one spends the reaction, so the other cannot be
// paid and is not asked.
//
// MISSING, and not approximated: the damage. The old option dealt 2d8 of
// the chosen type, halved on a passed save. [DealDamage] has no dice and
// no half, so the steps on [SaveResult] name the type and whom, and carry
// no amount: a courier must not carry them until DealDamage can say "2d8,
// half on a save". Again is Ignore, as Warding Flare's.
//
// As for Warding Flare, the holder not down, able to react and not
// incapacitated is the courier's pricing of the reaction.
var clericWrathOfTheStorm = Status{
	Name:      "wrath_of_the_storm",
	Title:     "Wrath of the Storm",
	Detail:    "As a reaction when a creature you can see within 5 feet hits you, spend a use to deal 2d8 lightning or thunder damage to it. It makes a Dexterity saving throw and takes half damage on a success.",
	Again:     effects.Ignore,
	Resources: clericUses(),
	Effects: []Effect{
		{
			Name: "storm", On: []effects.Subject{Hit},
			When: []effects.When{{FacetSeen: {Yes}, FacetWithin5ft: {Yes}}},
			Do: []Do{
				Offer{To: "holder", For: "wrath of the storm: lightning", Costs: clericCost("wrath_of_the_storm")},
				Offer{To: "holder", For: "wrath of the storm: thunder", Costs: clericCost("wrath_of_the_storm")},
			},
		},
		{
			Name: "lightning", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"wrath of the storm: lightning"}, FacetChoice: {Yes}}},
			Do:   []Do{AskSave{To: "attacker", Ability: Dex, DCFrom: "save_dc", For: "wrath of the storm: lightning"}},
		},
		{
			Name: "thunder", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"wrath of the storm: thunder"}, FacetChoice: {Yes}}},
			Do:   []Do{AskSave{To: "attacker", Ability: Dex, DCFrom: "save_dc", For: "wrath of the storm: thunder"}},
		},
		{
			Name: "lightning lands", On: []effects.Subject{SaveResult},
			When: []effects.When{{FacetFor: {"wrath of the storm: lightning"}}},
			Do:   []Do{DealDamage{Type: Lightning, To: "saver"}},
		},
		{
			Name: "thunder lands", On: []effects.Subject{SaveResult},
			When: []effects.When{{FacetFor: {"wrath of the storm: thunder"}}},
			Do:   []Do{DealDamage{Type: Thunder, To: "saver"}},
		},
		clericRefill(),
	},
}

// clericStatuses is the cleric's reactions as the rulebook's statuses:
// Warding Flare and Wrath of the Storm, each named by the bare id of its
// old feature's ref. They were features on the strike's chains; they are
// statuses so one roll is never two systems (courier plan, decision Q1).
// The feature keeps granting them (giving the status, with "save_dc" for
// Wrath) and showing the uses on the sheet.
func clericStatuses() []Status {
	return []Status{clericWardingFlare, clericWrathOfTheStorm}
}
