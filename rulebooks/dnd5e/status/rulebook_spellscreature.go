// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// spellscreatureRests are the endings of every status in this family that
// the old code removed on rest: subscribeRemoveOnRest (conditions/rest.go)
// removes on any rest, short or long, and none of these asked for long rest
// only.
// countInspiration is the name of inspired's ten-minute [Count].
const countInspiration = "inspiration"

func spellscreatureRests() []effects.Ending {
	return []effects.Ending{{On: []effects.Subject{ShortRest}, Why: ReasonRested}, {On: []effects.Subject{LongRest}, Why: ReasonRested}}
}

// spellscreatureStatuses is the rulebook's spells and inspiration that sit
// on a creature: blessed, baned, shield of faith, faerie fire, divine favor,
// guided, resistance (the cantrip's die) and inspired. Each Name is the old
// condition's bare id (its ref's ID, such as "blessed"), and Title and
// Detail are its old display name and detail.
//
// Concentration is by link. None of these statuses knows its caster's
// concentration: the casting gives each one under the casting's link, and
// concentrating ([ConcentratingID], the rulebook's), given to the caster
// under the same link, ends everyone holding that link when it ends. So the casting must give, for bless:
//
//	Apply{Status: "blessed", To: "targets", Link: "$link"}
//	Apply{Status: "concentrating", To: "holder", Link: "$link", With: {"link": "$link", "ability": "con"}}
//
// and the same for bane (baned), shield of faith, faerie fire, divine favor
// (To "holder": the caster is its recipient), guidance (guided) and the
// resistance cantrip (resistance). Inspired is not concentration: bardic
// inspiration gives it with its die, With {"die": "1d6"}.
func spellscreatureStatuses() []Status {
	return []Status{
		// blessed is bless on one of its targets. Again is Overlap: the old
		// roll selection kept the oldest contribution of the "bless" group
		// (roll_selection.go; blessed_test.go
		// TestTwoBlessesDoNotStackAndBaneRemainsIndependent), so two
		// castings add one 1d4 and removing the older exposes the other.
		// The die is left for whoever rolls it, as the old contribution was.
		{
			Name:   "blessed",
			Title:  "Blessed",
			Detail: "Adds 1d4 to attack rolls and saving throws. Multiple Bless effects do not add extra dice to the same roll.",
			Again:  effects.Overlap,
			Ends:   spellscreatureRests(),
			Effects: []Effect{{
				Name: "bless",
				On:   []effects.Subject{Attack, Save},
				Do:   []Do{Bonus{Dice: "1d4"}},
			}},
		},
		// baned is bane on one of its targets: blessed's shape with the die
		// taken away, its own group ("bane"), so it stands beside a bless.
		// Again is Overlap for the same reason as blessed (baned_test.go
		// TestDescribeSelectedRollContributionsKeepsOldestPerConditionGroup).
		{
			Name:   "baned",
			Title:  "Baned",
			Detail: "Subtracts 1d4 from attack rolls and saving throws. Multiple Bane effects do not subtract extra dice from the same roll.",
			Again:  effects.Overlap,
			Ends:   spellscreatureRests(),
			Effects: []Effect{{
				Name: "bane",
				On:   []effects.Subject{Attack, Save},
				Do:   []Do{Bonus{Dice: "1d4", Subtract: true}},
			}},
		},
		// shield of faith is +2 armor class, armored or not. Again is
		// Overlap: each caster's condition stayed subscribed and the AC
		// chain skipped a second Shield of Faith component
		// (shield_of_faith.go onACChain), so two castings give +2 and
		// removing one leaves the other.
		{
			Name:   "shield_of_faith",
			Title:  "Shield of Faith",
			Detail: "Adds 2 to your Armor Class while the caster keeps concentrating.",
			Again:  effects.Overlap,
			Ends:   spellscreatureRests(),
			Effects: []Effect{{
				Name: "shielded",
				On:   []effects.Subject{ArmorClass},
				Do:   []Do{Bonus{Amount: 2}},
			}},
		},
		// faerie fire is advantage on attacks against the outlined holder by
		// an attacker who can see it (FacetHolderSeen); losing sight
		// suppresses it without ending it, and attacks never use it up.
		// Again is Overlap: each caster's condition stood with its own
		// address and each added the same advantage, which does not stack.
		//
		// Departures, kept from the old code: RAW's "can't benefit from
		// being invisible" is not built. And where the old code failed the
		// attack on an unknown sight (target_held.go: Depends was an
		// error), the leaf answers Depends and skips the effect: that
		// failing closed is the courier's to do (inventory: "fail closed on
		// unknown fact").
		{
			Name:   "faerie_fire",
			Title:  "Faerie Fire",
			Detail: "Attack rolls against an outlined creature have advantage if the attacker can see it.",
			Again:  effects.Overlap,
			Ends:   spellscreatureRests(),
			Effects: []Effect{{
				Name: "outlined",
				On:   []effects.Subject{Attacked},
				When: []effects.When{{FacetHolderSeen: {Yes}}},
				Do:   []Do{Mode{Toward: ModeAdvantage}},
			}},
		},
		// divine favor is 1d4 radiant on the caster's own weapon damage,
		// doubled on a critical hit as the old code rolled two dice
		// (Bonus.NoCrit left false). Again is Replace: the old condition's
		// recipient had to be its caster, so its address (member, ref,
		// source = member) admits one per creature.
		//
		// Departures: the old code read "an attack roll with a weapon pool"
		// from the frame; this reads FacetWeapon alone, which the facts
		// maker sets only for an attack's damage (save damage leaves it out
		// and answers Depends, where the old answer was "does not apply").
		// The old code failed the damage when the frame said weapon but no
		// primary weapon component was marked; that check is the courier's.
		{
			Name:   "divine_favor",
			Title:  "Divine Favor",
			Detail: "Your weapon attacks deal an extra 1d4 radiant damage.",
			Again:  effects.Replace,
			Ends:   spellscreatureRests(),
			Effects: []Effect{{
				Name: "favored",
				On:   []effects.Subject{Damage},
				When: []effects.When{{FacetWeapon: {Yes}}},
				Do:   []Do{Bonus{Dice: "1d4", Type: Radiant}},
			}},
		},
		// guided is a guidance die: offered after the holder's own ability
		// check d20 is seen, and spent only when taken; the yes adds 1d4 to
		// that check and ends the status, emptied. The offer costs nothing:
		// the die is drained on the choice, so the yes is heard before the
		// status ends. Again is Ignore, refused in its own words ("already
		// guided"): a creature holds one Guidance die at a time, and a cast
		// asking [Game.RefusesGiving] of its target refuses before anything
		// is paid, so the first die and its caster's concentration stay
		// (rpg-project#1932).
		{
			Name:          "guided",
			Title:         "Guidance",
			Detail:        "Holds a Guidance die. After seeing your ability check roll you may add it; the die is spent only when you take it.",
			Again:         effects.Ignore,
			Resources:     pools.Pool{"die": {Max: 1, Have: 1}},
			EndsWhenEmpty: []string{"die"},
			Ends:          spellscreatureRests(),
			Effects: []Effect{
				{
					Name: "offer",
					On:   []effects.Subject{Rolled},
					When: []effects.When{{FacetRollKind: {RollCheck}}},
					Do: []Do{Offer{To: "holder", For: "guidance", Label: "Guidance", Adds: "1d4",
						Says: "After seeing the roll, add the die to this ability check. It is spent only when you take it."}},
				},
				{
					Name:   "taken",
					On:     []effects.Subject{Choice},
					When:   []effects.When{{FacetFor: {"guidance"}, FacetChoice: {Yes}}},
					Change: pools.Change{Drain: map[string]pools.Amount{"die": {N: 1}}},
					Do:     []Do{Bonus{Dice: "1d4"}},
				},
			},
		},
		// resistance is the resistance cantrip's die: guided's shape on the
		// holder's own saving throw. Again is Ignore, refused as "already
		// holding a Resistance die", as guided's is.
		{
			Name:          "resistance",
			Title:         "Resistance",
			Detail:        "Holds a Resistance die. After seeing your saving throw roll you may add it; the die is spent only when you take it.",
			Again:         effects.Ignore,
			Resources:     pools.Pool{"die": {Max: 1, Have: 1}},
			EndsWhenEmpty: []string{"die"},
			Ends:          spellscreatureRests(),
			Effects: []Effect{
				{
					Name: "offer",
					On:   []effects.Subject{Rolled},
					When: []effects.When{{FacetRollKind: {RollSave}}},
					Do: []Do{Offer{To: "holder", For: "resistance", Label: "Resistance", Adds: "1d4",
						Says: "After seeing the roll, add the die to this saving throw. It is spent only when you take it."}},
				},
				{
					Name:   "taken",
					On:     []effects.Subject{Choice},
					When:   []effects.When{{FacetFor: {"resistance"}, FacetChoice: {Yes}}},
					Change: pools.Change{Drain: map[string]pools.Amount{"die": {N: 1}}},
					Do:     []Do{Bonus{Dice: "1d4"}},
				},
			},
		},
		// inspired is a bardic inspiration die, its size given as $die:
		// offered after the holder's own attack roll, ability check or
		// saving throw d20 is seen, spent only when taken, as 2014 has it
		// (rpg-project#1949; the old code left out saves). Again is Ignore,
		// refused in its own words ("already inspired"): a creature holds
		// one inspiration die at a time, and a door asking
		// [Game.RefusesGiving] of the creature to be inspired refuses before
		// the bard pays, so a second bard keeps their use (rpg-project#1932).
		//
		// It lasts ten minutes: taken, it starts a [Count] called
		// "inspiration" of 100 rounds, which the host keeps in or out of a
		// fight, as Rage's ten and a lasting spell's; a fight's end leaves
		// it, and its count's [Lapsed] ends it, expired. A rest, an hour or
		// more, ends it too. The old code defaulted an empty die to 1d6;
		// here the giving must fill $die.
		{
			Name:          "inspired",
			Title:         "Bardic Inspiration",
			Detail:        "Holds a Bardic Inspiration die for ten minutes. After seeing your attack roll, ability check or saving throw you may add it; the die is spent only when you take it.",
			Again:         effects.Ignore,
			Resources:     pools.Pool{"die": {Max: 1, Have: 1}},
			EndsWhenEmpty: []string{"die"},
			Ends: append([]effects.Ending{{Name: "ten minutes", On: []effects.Subject{Lapsed},
				When: []effects.When{{FacetCount: {countInspiration}}}, Why: ReasonExpired}}, spellscreatureRests()...),
			Effects: []Effect{
				{Name: "ten minutes", On: []effects.Subject{effects.Taken}, Do: []Do{Count{Name: countInspiration, Rounds: 100}}},
				{
					Name: "offer",
					On:   []effects.Subject{Rolled},
					When: []effects.When{{FacetRollKind: {RollAttack, RollCheck, RollSave}}},
					Do: []Do{Offer{To: "holder", For: "bardic inspiration", Label: "Bardic Inspiration", Adds: "$die",
						Says: "After seeing the roll, add the die to this attack roll, ability check or saving throw. It is spent only when you take it."}},
				},
				{
					Name:   "taken",
					On:     []effects.Subject{Choice},
					When:   []effects.When{{FacetFor: {"bardic inspiration"}, FacetChoice: {Yes}}},
					Change: pools.Change{Drain: map[string]pools.Amount{"die": {N: 1}}},
					Do:     []Do{Bonus{Dice: "$die"}},
				},
			},
		},
	}
}
