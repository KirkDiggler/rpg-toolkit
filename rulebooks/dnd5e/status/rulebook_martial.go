// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// The barbarian, monk, rogue and champion features, written as data: what
// rulebooks/dnd5e/conditions does today for raging, brutal_critical,
// reckless_attack, unarmored_defense, martial_arts, sneak_attack and
// improved_critical. Each Name is the old condition's ref, so stored ids and
// refs line up; each Title and Detail is its old display name and detail.
// "Rest" in the old code is any rest (conditions/rest.go and raging's
// BeatRest), so a rest ending is both ShortRest and LongRest.
//
// Again, for all seven: the old code holds one of each per holder and never
// takes a second giving. Raging's recipe is machine.StacksByRef (one per ref
// per holder) and features/refuse_while_holding.go refuses a second rage
// ("already raging") before it is given; every other one refuses a second
// Apply ("already applied") and is granted once by its class or subclass.
// Ignore is that: a second giving changes nothing and the first keeps its
// pool and marks. The refusal message is the feature's, not the status's.

// martialRaging is raging as the old composition has it
// (conditions/raging_definition.go, composed.go): advantage on its holder's
// Strength checks and saves, the rage damage bonus on its holder's Strength
// melee weapon damage, and resistance to bludgeoning, piercing and slashing
// damage.
//
// It ends at its holder's turn end when the holder has neither attacked nor
// been damaged since its last one, but the turn end it was entered on is
// never checked (Grace; the house rule of 2026-08-27, against RAW 2014). It
// ends after ten rounds: the "rounds" pool is drained at each of its holder's
// turn ends, the first included, so it empties at the tenth turn end, which
// is the turn end of the round the old anchor reached ten rounds in. It ends
// when its holder drops to 0 hit points, at any rest, and when the fight
// ends.
//
// Departures from 5e kept from the old code: the first turn end is not
// checked; the activity check reads any attack the holder makes, hit or miss
// and at any target, where 5e asks for an attack on a hostile creature; and
// the damage bonus reads the attack's delivery (reach melee), not the
// weapon's category, so a thrown weapon gets nothing and a melee weapon
// used in melee with Strength gets it.
//
// What the old code does that this status cannot:
//   - the ten rounds were counted from the round the rage was anchored in,
//     so a turn end the rage never heard still counted; here only the turn
//     ends it hears count (resolution's [Lapsed] could carry a round count,
//     but no word starts one);
//   - a round going backwards (the clock reset under it) ended the rage
//     with "clock_reset"; nothing here reads the round, so that ending is
//     gone. A fight ending still ends it (FightEnd);
//   - the old reasons ("no_combat_activity", "duration_expired",
//     "unconscious", "rest", "combat_ended") are two here: Emptied for the
//     ten rounds, ByRule for every other;
//   - the activity check counted only positive damage applied to the holder;
//     here any Damaged the holder hears keeps the rage, whatever it comes to;
//   - the fixed damage bonus (bindings {"damage_bonus": {"fixed": n}}, used
//     by the NPC and item rages in session and resolution) is not here: a Go
//     value cannot hold a hole in Bonus.Amount, and Fill reads no number
//     from a giving's With. Only the barbarian-level steps are written.
//     Once Fill reads the numbers filled at the giving, the shape is one
//     Bonus{AmountFrom: "damage_bonus"} with every giving filling
//     damage_bonus (the rage feature from its level table, an NPC or item
//     its fixed number). A Bonus cannot say "this number when given, else
//     the steps": Fill adds AmountFrom first and By then overwrites Amount,
//     and a missing number fails the fill.
var martialRaging = Status{
	Name:  "raging",
	Title: "Raging",
	Detail: "Adds your rage damage bonus to melee weapon attacks that use Strength. Also grants advantage on " +
		"Strength-based skill checks and Strength saving throws, and resistance to bludgeoning, piercing, and slashing damage.",
	Again:         effects.Ignore,
	Resources:     pools.Pool{"rounds": {Max: 10, Have: 10}},
	EndsWhenEmpty: []string{"rounds"},
	Ends: []effects.Ending{
		{
			Name: "no combat activity", On: []effects.Subject{TurnEnd},
			Unless: []effects.Subject{Attack, Damaged}, Grace: true,
		},
		{On: []effects.Subject{DroppedToZero}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
		{On: []effects.Subject{FightEnd}},
	},
	Effects: []Effect{
		{
			Name: "a round", On: []effects.Subject{TurnEnd},
			Change: pools.Change{Drain: map[string]pools.Amount{"rounds": {N: 1}}},
		},
		{
			Name: "strong", On: []effects.Subject{Check, Save},
			When: []effects.When{{FacetAbility: {Str}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
		{
			Name: "hits harder", On: []effects.Subject{Damage},
			When: []effects.When{{FacetReach: {Melee}, FacetWeapon: {Yes}, FacetAbility: {Str}}},
			Do:   []Do{Bonus{By: &Steps{Number: "barbarian_level", Amount: map[int]int{1: 2, 9: 3, 16: 4}}}},
		},
		{
			Name: "shrugs it off", On: []effects.Subject{Damaged},
			When: []effects.When{{FacetType: {Bludgeoning, Piercing, Slashing}}},
			Do:   []Do{Resistance{}},
		},
	},
}

// martialBrutalCritical is brutal critical as the old code has it
// (conditions/brutal_critical.go): on its holder's critical hit with a
// weapon, one extra weapon damage die at barbarian 9, two at 13, three at 17,
// of the weapon's own die ("weapon_die", the size of the die the event's
// weapon rolls) and the damage's own type. The extra dice are not doubled by
// the critical (NoCrit), as the old trace marks them not critical.
//
// Departures from 5e kept from the old code: it does not ask for a melee
// attack (5e 2014 says melee); any weapon attack's critical counts.
//
// The old rule refused a holder without barbarian levels on every weapon
// attack it was asked about; here the level is read only when the effect
// applies (a critical), so a non-critical hit by such a holder is not
// refused.
var martialBrutalCritical = Status{
	Name:   "brutal_critical",
	Title:  "Brutal Critical",
	Detail: "Adds extra weapon damage dice when you score a critical hit.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "extra dice", On: []effects.Subject{Damage},
		When: []effects.When{{FacetWeapon: {Yes}, FacetCritical: {Yes}}},
		Do: []Do{Bonus{
			DieFrom: "weapon_die",
			By:      &Steps{Number: "barbarian_level", Count: map[int]int{9: 1, 13: 2, 17: 3}},
			NoCrit:  true,
		}},
	}},
}

// martialRecklessAttack is reckless attack as the old code has it
// (conditions/reckless_attack.go, weapon_effect_rules.go recklessAttackRule,
// target_held.go newRecklessHeldRule): advantage on its holder's melee
// attacks that are not opportunity attacks, and advantage on every attack
// against its holder. It ends at its holder's next turn start and at any
// rest.
//
// Departures from 5e kept from the old code: the holder's own advantage
// reads only that the attack is melee (by delivery) and not an opportunity
// attack: no Strength check (the old doc comment says Strength, the rule
// does not read it), no weapon check, and nothing about the first attack of
// the turn.
var martialRecklessAttack = Status{
	Name:   "reckless_attack",
	Title:  "Reckless Attack",
	Detail: "A reckless creature's melee attacks other than opportunity attacks have advantage until its next turn, and attacks against it have advantage.",
	Again:  effects.Ignore,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnStart}},
		{On: []effects.Subject{ShortRest}},
		{On: []effects.Subject{LongRest}},
	},
	Effects: []Effect{
		{
			Name: "reckless", On: []effects.Subject{Attack},
			When: []effects.When{{FacetReach: {Melee}, FacetOpportunity: {No}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
		{
			Name: "exposed", On: []effects.Subject{Attacked},
			Do: []Do{Mode{Toward: ModeAdvantage}},
		},
	},
}

// martialUnarmoredDefense is unarmored defense as the old code has it
// (conditions/unarmored_defense.go): while its holder wears no armor, its
// secondary ability modifier is added to the armor class the sheet already
// works out (10 + Dexterity unarmored). The old variant config is two holes
// filled at the giving:
//   - "$mod" is the number added: "con_mod" for the barbarian, "wis_mod"
//     for the monk;
//   - "$with_shield" is the shield value the bonus also accepts: "yes" for
//     the barbarian, who keeps it with a shield, and "no" for the monk, who
//     loses it (the FacetShield alternatives are then "no" alone).
//
// A giving that leaves either hole empty is refused, as the old config
// refused a missing variant; a giving with a wrong value (a "str_mod") is
// not refused, where the old config refused any variant but the two.
//
// This is the old chain's shape, a bonus on the sheet's own number, not a
// formula that competes with it ([Base], as the bench's fixture writes it):
// the old code adds the modifier on top of whatever the unarmored sheet
// worked out.
var martialUnarmoredDefense = Status{
	Name:  "unarmored_defense",
	Title: "Unarmored Defense",
	Again: effects.Ignore,
	Effects: []Effect{{
		Name: "unarmored", On: []effects.Subject{ArmorClass},
		When: []effects.When{{FacetArmored: {No}, FacetShield: {No, "$with_shield"}}},
		Do:   []Do{Bonus{AmountFrom: "$mod"}},
	}},
}

// martialImprovedCritical is improved critical as the old code has it
// (conditions/improved_critical.go): its holder's attack rolls are critical
// hits on a natural 19 or 20. [CritFrom] takes the lowest of every
// [CritRange], so it only ever lowers the threshold, as the old one did.
//
// Departures from 5e kept from the old code: it applies to every attack
// roll its holder makes, spell attacks included (attack_roll_rule.go reads
// only that the roll is an attack); 5e says weapon attacks.
//
// The old config's "threshold" (18 for Superior Critical) is not here: a Go
// value cannot hold a hole in CritRange.From. Nothing in the rulebook gives
// it with a threshold today, and the old default, 19, is what is written.
// Giving it as a number ("crit_from") needs a CritRange field naming a
// number and a Fill case for it; CritRange has neither today.
var martialImprovedCritical = Status{
	Name:   "improved_critical",
	Title:  "Improved Critical",
	Detail: "Your weapon attacks score a critical hit on a roll below 20 as well as on a 20.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "keen", On: []effects.Subject{Attack},
		Do: []Do{CritRange{From: 19}},
	}},
}

// martialMartialArts is martial arts as the old code has it
// (conditions/martial_arts.go): while its holder's weapon attack is
// assembled, an unarmed strike may use Dexterity and deals the Martial Arts
// die for the holder's monk level (1d4, 1d6 from 5th, 1d8 from 11th, 1d10
// from 17th), and a monk weapon may use Dexterity and keeps its own die. A
// holder with no monk level cannot fill the unarmed die, and is refused, as
// the old assembly was; zero is never read as level one.
//
// The bench's fixture (kinds_conditions_as_go_test.go) writes the same two
// effects; this one adds the old name, title and detail.
var martialMartialArts = Status{
	Name:   "martial_arts",
	Title:  "Martial Arts",
	Detail: "Unarmed strikes and monk weapons can use Dexterity, and unarmed strikes deal your Martial Arts die.",
	Again:  effects.Ignore,
	Effects: []Effect{
		{
			Name: "unarmed", On: []effects.Subject{Wield},
			When: []effects.When{{FacetUnarmed: {Yes}}},
			Do: []Do{Use{Ability: []effects.Value{Dex},
				DiceBy: &Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6", 11: "1d8", 17: "1d10"}}}},
		},
		{
			Name: "monk weapon", On: []effects.Subject{Wield},
			When: []effects.When{{FacetMonkWeapon: {Yes}}},
			Do:   []Do{Use{Ability: []effects.Value{Dex}}},
		},
	},
}

// martialSneakAttack is sneak attack as the old code has it
// (conditions/sneak_attack.go): on its holder's weapon damage, with a
// finesse weapon or a weapon of the ranged category, given advantage or
// another enemy of the target within 5 feet of it, ceil(rogue level / 2) d6
// of the damage's own type, doubled on a critical hit. Once used, it is not
// used again until its holder's own turn ends or its holder finishes a long
// rest: OncePer TurnEnd and LongRest is the old UsedThisTurn flag and the
// two places that cleared it.
//
// Departures from 5e kept from the old code:
//   - the once-per resets only at the holder's own turn end, so a use on
//     another creature's turn blocks the holder's next use until its own
//     turn ends, and a use on the holder's turn blocks a reaction use on the
//     next creature's turn; 5e is once per any turn;
//   - the path through another enemy beside the target does not read the
//     attack's mode, so it applies with disadvantage too (sneak_attack.go
//     reads no disadvantage there);
//   - it reads the weapon (finesse, or the ranged category), never the
//     ability or the delivery, so a Strength finesse attack qualifies
//     (rpg-toolkit#1929).
var martialSneakAttack = Status{
	Name:   "sneak_attack",
	Title:  "Sneak Attack",
	Detail: "Once per turn, adds extra damage to a qualifying attack when you have advantage or another enemy of the target is within 5 feet.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "sneak attack", On: []effects.Subject{Damage},
		OncePer: effects.Subjects{TurnEnd, LongRest},
		When: []effects.When{
			{FacetWeapon: {Yes}, FacetFinesse: {Yes}, FacetMode: {ModeAdvantage}},
			{FacetWeapon: {Yes}, FacetWeaponKind: {Ranged}, FacetMode: {ModeAdvantage}},
			{FacetWeapon: {Yes}, FacetFinesse: {Yes}, FacetEnemyBesideTarget: {Yes}},
			{FacetWeapon: {Yes}, FacetWeaponKind: {Ranged}, FacetEnemyBesideTarget: {Yes}},
		},
		Do: []Do{Bonus{By: &Steps{Number: "rogue_level", Dice: map[int]string{
			1: "1d6", 3: "2d6", 5: "3d6", 7: "4d6", 9: "5d6", 11: "6d6", 13: "7d6", 15: "8d6", 17: "9d6", 19: "10d6",
		}}}},
	}},
}

// martialStatuses is the barbarian, monk, rogue and champion features as the
// rulebook's statuses, in the order the inventory lists them: raging, brutal
// critical, reckless attack, unarmored defense, improved critical, martial
// arts and sneak attack. Each is a fresh copy of its Go value's top level;
// the slices and maps inside are shared and must not be changed.
func martialStatuses() []Status {
	return []Status{
		martialRaging,
		martialBrutalCritical,
		martialRecklessAttack,
		martialUnarmoredDefense,
		martialImprovedCritical,
		martialMartialArts,
		martialSneakAttack,
	}
}
