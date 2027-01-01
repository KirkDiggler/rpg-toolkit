// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// clericCost is what each offer of these features costs on a yes: the
// turn's reaction and one use of the pool called key on the payer's sheet
// ([PoolCost]). The uses are that pool, which the cleric's domain row
// brings (classes.GetPoolsForClassAndSubclass), sized by the Wisdom
// modifier, at least 1, and filled by a long rest; the status holds no
// count. A holder with no reaction or no use left cannot pay and is not
// asked.
func clericCost(key string) effects.Cost {
	return effects.Cost{TurnCost: {CostReaction: 1}, PoolCost: {key: 1}}
}

// clericLands is wrath of the storm's 2d8 of kind to the saver on the
// save for forWhat ending save: whole on a failed save, half on a passed
// one.
func clericLands(name string, forWhat effects.Value, kind effects.Value, save effects.Value) Effect {
	return Effect{
		Name: name, On: []effects.Subject{SaveResult},
		When: []effects.When{{FacetFor: {forWhat}, FacetSave: {save}}},
		Do:   []Do{DealDamage{Dice: "2d8", Half: save == Passed, Type: kind, To: "saver"}},
	}
}

// clericWardingFlare is the Light Domain's Warding Flare on the cleric:
// when a creature the cleric can see attacks it, before the roll, the
// cleric is offered its reaction and a use of its warding_flare pool to give that attack
// disadvantage (features/warding_flare.go onAttack). The offer hears
// [AttackProceeds], before the d20 and after any ward's save on [Attacked],
// so the cleric is never asked to spend a reaction on an attack a ward has
// stopped; its yes comes back as a [Choice] whose [Mode] joins the
// attacker's pending roll; offering applies nothing and spends nothing.
//
// Again is Ignore: the old feature refused to attach twice (Apply: "already
// attached"). The status holds no count: its uses are the sheet's pool.
//
// "A creature within 30 feet" is FacetWithin30ft, which the courier
// supplies on AttackProceeds; a missing one answers Depends and offers nothing.
//
// What the old code checked that is not here:
//   - the holder not down, able to react, not incapacitated: the reaction
//     cost is the courier's to price, and it does not ask a holder who
//     cannot pay or cannot act (Can, CanAct).
//   - a known sight: a missing FacetSeen answers Depends and offers
//     nothing, as the old unknown sight did.
var clericWardingFlare = Status{
	Name:   "warding_flare",
	Title:  "Warding Flare",
	Detail: "As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet.",
	Again:  effects.Ignore,
	Effects: []Effect{
		{
			Name: "flare", On: []effects.Subject{AttackProceeds},
			When: []effects.When{{FacetSeen: {Yes}, FacetWithin30ft: {Yes}}},
			Do: []Do{Offer{To: "holder", For: "warding flare", Costs: clericCost("warding_flare"),
				Label: "Warding Flare",
				Says:  "As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet."}},
		},
		{
			Name: "imposes", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"warding flare"}, FacetChoice: {Yes}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage}},
		},
	},
}

// clericWrathOfTheStorm is the Tempest Domain's Wrath of the Storm on the
// cleric: when a creature the cleric can see within 5 feet hits it, the
// cleric is offered its reaction and a use of its wrath_of_the_storm pool to strike back with lightning or
// thunder; the attacker makes a Dexterity save against the cleric's DC
// (features/wrath_of_the_storm.go onHit). It hears [Hurt] from a blow
// delivered by an attack roll (FacetBy ByAttackRoll): after the blow has
// landed, so the cleric is asked knowing the hit, its damage and what it
// set off (a concentration save), as the old reaction asked after the blow.
// It does not hear [Hit]: the hit can still be changed or stopped there
// and its damage is not yet rolled, so nothing past the roll could be told
// at the pause.
//
// The DC is the holder's current spell save DC (8 + proficiency bonus +
// Wisdom modifier, as the old code worked it out at each hit), read from
// the event's number "save_dc" ([NumberSaveDC]), which the courier puts on
// every event. The giving does not supply it, so a level-up or a new
// Wisdom score reaches the save with nothing given again. The old offer was one offer with two options; an [Offer]
// has no options, so here it is two offers, one per damage type, each at
// the full cost: a yes to one spends the reaction, so the other cannot be
// paid and is not asked.
//
// The damage is 2d8 of the chosen type to the saver, halved on a passed
// save: one [SaveResult] effect per outcome, as a save for half damage is
// written ([DealDamage] Dice, and Half on the passed one). Again is
// Ignore, as Warding Flare's.
//
// As for Warding Flare, the holder not down, able to react and not
// incapacitated is the courier's pricing of the reaction.
var clericWrathOfTheStorm = Status{
	Name:   "wrath_of_the_storm",
	Title:  "Wrath of the Storm",
	Detail: "As a reaction when a creature you can see within 5 feet hits you, spend a use to deal 2d8 lightning or thunder damage to it. It makes a Dexterity saving throw and takes half damage on a success.",
	Again:  effects.Ignore,
	Effects: []Effect{
		{
			Name: "storm", On: []effects.Subject{Hurt},
			When: []effects.When{{FacetBy: {ByAttackRoll}, FacetSeen: {Yes}, FacetWithin5ft: {Yes}}},
			Do: []Do{
				Offer{To: "holder", For: "wrath of the storm: lightning", Costs: clericCost("wrath_of_the_storm"),
					Label: "Lightning",
					Says:  "Deal 2d8 lightning damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."},
				Offer{To: "holder", For: "wrath of the storm: thunder", Costs: clericCost("wrath_of_the_storm"),
					Label: "Thunder",
					Says:  "Deal 2d8 thunder damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."},
			},
		},
		{
			Name: "lightning", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"wrath of the storm: lightning"}, FacetChoice: {Yes}}},
			Do:   []Do{AskSave{To: "attacker", Ability: Dex, DCFrom: NumberSaveDC, For: "wrath of the storm: lightning"}},
		},
		{
			Name: "thunder", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"wrath of the storm: thunder"}, FacetChoice: {Yes}}},
			Do:   []Do{AskSave{To: "attacker", Ability: Dex, DCFrom: NumberSaveDC, For: "wrath of the storm: thunder"}},
		},
		clericLands("lightning lands", "wrath of the storm: lightning", Lightning, Failed),
		clericLands("lightning halved", "wrath of the storm: lightning", Lightning, Passed),
		clericLands("thunder lands", "wrath of the storm: thunder", Thunder, Failed),
		clericLands("thunder halved", "wrath of the storm: thunder", Thunder, Passed),
	},
}

// clericWarPriest is the War Domain's War Priest (2014, cleric 1), given by
// its subclass row (rpg-project#2084). It is a mark: a title and a detail,
// no effect and no ending. Its working shape is an offer answering its
// holder's Attack action that pays a use of a pool (the Wisdom modifier,
// at least 1, back on a long rest) and the bonus action for one more
// weapon attack: a strike banked for an action to make, which nothing
// makes yet (rpg-project#2060, the gap Flurry of Blows waits on). No pool
// is given while nothing spends it. Until then its detail says it is not
// in play.
var clericWarPriest = Status{
	Name:  "war_priest",
	Title: "War Priest",
	Detail: NotInPlayWords + " Will let you make one weapon attack as a bonus action when you take the Attack action, " +
		"as many times as your Wisdom modifier (at least once), all of them back when you finish a long rest.",
	Again: effects.Ignore,
}

// clericDiscipleOfLife is the Life Domain's Disciple of Life (2014, cleric
// 1), given by its subclass row (rpg-project#2084). It is a mark that
// plays: a cast reads it by its id ([character.Character.CastDefinition]
// adds 2 + the spell's level to a healing spell of 1st level or higher
// cast by its holder). A status that changes a cast is casting's own story
// (rpg-project#1951); until it lands the cast reads the mark.
var clericDiscipleOfLife = Status{
	Name:   "disciple_of_life",
	Title:  "Disciple of Life",
	Detail: "When a spell of 1st level or higher that you cast restores hit points, it restores 2 + the spell's level more.",
	Again:  effects.Ignore,
}

// clericTurned is what the cleric's Turn Undead gives an undead that
// fails its save (2014 PHB p.59; rpg-project#1949), and the paladin's Turn
// the Unholy, its second giver, a fiend or undead. It is given with the
// turner as its giver. While held:
//
//   - its turn is compelled ([Compelled], read off the sheet by whoever
//     drives the turn), as data: away from its giver, Dashing, and Dodging
//     when it has nowhere farther to go (2014: "it must use its action to
//     Dash or to try to escape from an effect that prevents it from moving;
//     if there's nowhere to move, the creature can use the Dodge action").
//     Its word "turned" stays beside the data until resolution's Obey and
//     session's driver read the data; nothing here moves it. "Cannot
//     willingly move to a space within 30 feet" is read as its end, not its
//     path: the walk ends as far as it can get (call 21x, a gap named).
//     A second gap beside it: "or try to escape from an effect that
//     prevents it from moving" is not in the data, so a grappled turned
//     creature, with nowhere to go, would Dodge where 2014 tries the
//     escape first; Cornered can grow an "escape" word later;
//   - it cannot take reactions ([CanReact]), and may still move and act;
//   - it lasts ten rounds (one minute), the host's world-round count,
//     started as it is taken, as raging's is; and it ends when its holder
//     takes any damage ([Hurt], as an author's ends_on damaged).
//
// Again is Replace: a second turning starts the minute over, and the later
// turner is whom it runs from.
var clericTurned = Status{
	Name:  "turned",
	Title: "Turned",
	Detail: "Turned: you spend your turns moving as far from the one who turned you as you can, Dashing, " +
		"and Dodge when there is nowhere to go; you cannot take reactions. It ends after a minute, or when you take damage.",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{Name: "a minute", On: []effects.Subject{Lapsed}, When: []effects.When{{FacetCount: {"turned"}}}, Why: ReasonExpired},
		{Name: "hurt", On: []effects.Subject{Hurt}, Why: ReasonDamaged},
	},
	Effects: []Effect{
		{Name: "turns", On: []effects.Subject{effects.Taken}, Do: []Do{Count{Name: "turned", Rounds: 10}}},
		{Name: "runs", On: []effects.Subject{Sheet}, Do: []Do{Compelled{
			Word: "turned", By: "$giver", Direction: CompelAway, Pace: PaceDash, Cornered: CorneredDodge,
		}}},
		{Name: "no reactions", On: []effects.Subject{Can}, Do: []Do{Cannot{What: []effects.Value{CanReact}}}},
	},
}

// clericStatuses is the cleric's reactions as the rulebook's statuses:
// Warding Flare and Wrath of the Storm, each named by the bare id of its
// old feature's ref. They were features on the strike's chains; they are
// statuses so one roll is never two systems (courier plan, decision Q1).
// The character is given them at creation with nothing but what it came
// from; the uses are a pool on the sheet each offer's cost names
// ([PoolCost]), and Wrath's DC comes from the event. Then the domains'
// level 1 marks: the War Domain's War Priest, not in play, and the Life
// Domain's Disciple of Life, which a cast reads. Then turned, what Turn
// Undead gives.
func clericStatuses() []Status {
	return []Status{clericWardingFlare, clericWrathOfTheStorm, clericWarPriest, clericDiscipleOfLife, clericTurned}
}
