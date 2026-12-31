// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// The barbarian, monk, rogue and champion features, written as data: what
// rulebooks/dnd5e/conditions does today for raging, brutal_critical,
// reckless_attack, unarmored_defense, martial_arts, sneak_attack and
// improved_critical. Each Name is the old condition's ref, so stored ids and
// refs line up; each Title and Detail is its old display name and detail.
// "Rest" in the old code is any rest (conditions/rest.go and raging's
// BeatRest), so a rest ending is both ShortRest and LongRest. Danger Sense
// is the one written from the rulebook rather than ported: no old
// condition, ref, display name or detail stands behind it.
//
// Again, for all seven ported: the old code holds one of each per holder
// and never takes a second giving. Raging's recipe is machine.StacksByRef
// (one per ref per holder) and features/refuse_while_holding.go refuses a
// second rage ("already raging") before it is given; every other one
// refuses a second Apply ("already applied") and is granted once by its
// class or subclass. Ignore is that: a second giving changes nothing and
// the first keeps its pool and marks. The refusal message is the
// feature's, not the status's. Danger Sense takes the same Ignore: it is
// granted once, by the barbarian's level 2 row.

// martialRaging is raging as the old composition has it
// (conditions/raging_definition.go, composed.go): advantage on its holder's
// Strength checks and saves, the rage damage bonus on its holder's Strength
// melee weapon damage, and resistance to bludgeoning, piercing and slashing
// damage.
//
// It ends at its holder's turn end when the holder has neither attacked nor
// been damaged since its last one, but the turn end it was entered on is
// never checked (Grace; the house rule of 2026-08-27, against RAW 2014). It
// ends ten world rounds after it is given: on [effects.Taken] it starts a
// [Count] called "rage" of ten rounds, which the host keeps, in or out of a
// fight, and fires back as [Lapsed]. It ends when its holder drops to 0 hit
// points, at any rest, and when the fight ends. Each ending carries the old
// reason as its Why: no_combat_activity, expired (the old
// "duration_expired"), dropped_to_zero ("unconscious"), rested ("rest") and
// fight_ended ("combat_ended").
//
// The damage bonus is the number "damage_bonus" given with it
// ([FillFor]): every giving supplies it, the rage feature from its level
// table (2, 3 at 9th, 4 at 16th), an NPC or item rage its fixed number. A
// giving without it is refused at [Game.Give].
//
// Departures from 5e kept from the old code: the first turn end is not
// checked; the activity check reads any attack the holder makes, hit or miss
// and at any target, where 5e asks for an attack on a hostile creature; and
// the damage bonus reads the attack's delivery (reach melee), not the
// weapon's category, so a thrown weapon gets nothing and a melee weapon
// used in melee with Strength gets it.
//
// What the old code does that this status cannot:
//   - a round going backwards (the clock reset under it) ended the rage
//     with "clock_reset"; nothing here reads the round, so that ending is
//     gone. A fight ending still ends it (FightEnd);
//   - the activity check counted only positive damage applied to the holder;
//     here any Hurt the holder hears keeps the rage, whatever it comes to;
//   - BEHAVIOUR CHANGE, the ten rounds: the old rage counted them from an
//     anchor at its holder's first turn end and checked them only at its
//     holder's turn end, so it always ended at a turn end of its own. Here
//     the host's world-round count lapses whenever it runs out, at any point
//     in a round, so a rage can end mid-round, before its holder's tenth
//     turn end (TestTenRoundsLapseIt).
var martialRaging = Status{
	Name:  "raging",
	Title: "Raging",
	Detail: "Adds your rage damage bonus to melee weapon attacks that use Strength. Also grants advantage on " +
		"Strength-based skill checks and Strength saving throws, and resistance to bludgeoning, piercing, and slashing damage.",
	Again: effects.Ignore,
	Ends: []effects.Ending{
		{Name: "ten rounds", On: []effects.Subject{Lapsed}, When: []effects.When{{FacetCount: {"rage"}}}, Why: ReasonExpired},
		{
			Name: "no combat activity", On: []effects.Subject{TurnEnd}, Why: ReasonNoCombatActivity,
			Unless: []effects.Subject{Attack, Hurt}, Grace: true,
		},
		{On: []effects.Subject{DroppedToZero}, Why: ReasonDroppedToZero},
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
		{On: []effects.Subject{FightEnd}, Why: ReasonFightEnded},
	},
	Effects: []Effect{
		{
			Name: "rages", On: []effects.Subject{effects.Taken},
			Do: []Do{Count{Name: "rage", Rounds: 10}},
		},
		{
			Name: "strong", On: []effects.Subject{Check, Save},
			When: []effects.When{{FacetAbility: {Str}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
		{
			Name: "hits harder", On: []effects.Subject{Damage},
			When: []effects.When{{FacetReach: {Melee}, FacetWeapon: {Yes}, FacetAbility: {Str}}},
			Do:   []Do{Bonus{AmountFrom: NumberDamageBonus}},
		},
		{
			Name: "shrugs it off", On: []effects.Subject{Damaged},
			When: []effects.When{{FacetType: {Bludgeoning, Piercing, Slashing}}},
			Do:   []Do{Resistance{}},
		},
	},
}

// martialFrenzied is the Berserker's frenzy (Path of the Berserker, level 3,
// rpg-project#2014), given by Frenzy's use under its activation's link. It
// is the rage and the frenzy together: as it is taken it gives its holder
// raging with the rage bonus it was given, under its own link, so everything
// that asks whether she rages (Rage's refusal, a "from raging" resource)
// reads raging as it is. At each of its holder's turn starts it grants one
// bonus melee attack: a status taken mid-turn first hears the next turn
// start, which is the rule's "each of your turns after this one". It has no
// ending of its own: it ends when its link empties, that is when the raging
// it gave ends, for any of raging's reasons, and however it ends it gives
// its holder one level of exhaustion, unlinked, so a second frenzy's deepens
// the first's.
//
// Departures, named on rpg-project#2014: its holder departing the run ends
// it, with its exhaustion (5e is silent; the rage would end too). A long
// rest's own hearing drains exhaustion before frenzied's level arrives, so
// a rest taken frenzied with no exhaustion ends at 1, not 0
// (rpg-project#2048).
var martialFrenzied = Status{
	Name:   "frenzied",
	Title:  "Frenzied",
	Detail: "You can make one melee weapon attack as a bonus action on each of your turns. When your rage ends, you suffer one level of exhaustion.",
	Again:  effects.Ignore,
	Ends:   []effects.Ending{linkEmptied()},
	Effects: []Effect{
		{
			Name: "rages", On: []effects.Subject{effects.Taken},
			Do: []Do{Apply{Status: "raging", To: "holder", Link: "$" + LinkHole,
				With: map[string]any{NumberDamageBonus: "$" + NumberDamageBonus}}},
		},
		{
			Name: "strikes again", On: []effects.Subject{TurnStart},
			Do: []Do{Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}},
		},
		{
			Name: "spent", On: []effects.Subject{effects.Ends},
			Do: []Do{Apply{Status: "exhaustion", To: "holder"}},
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
			DieFrom: NumberWeaponDie,
			By:      &Steps{Number: "barbarian_level", Count: map[int]int{9: 1, 13: 2, 17: 3}},
			NoCrit:  true,
		}},
	}},
}

// martialRecklessAttack is reckless attack as the old code has it
// (conditions/reckless_attack.go, weapon_effect_rules.go recklessAttackRule,
// target_held.go newRecklessHeldRule): advantage on its holder's melee
// attacks that are not opportunity attacks, and advantage on every attack
// against its holder. It ends at its holder's next turn start, after one
// world round for a holder who takes no turn (outside a fight, or once its
// fight ends: [nextTurnCounts]), and at any rest.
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
		{On: []effects.Subject{TurnStart}, Why: ReasonNextTurn},
		nextTurnLapses(countNextTurn),
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: append(nextTurnCounts(countNextTurn), []Effect{
		{
			Name: "reckless", On: []effects.Subject{Attack},
			When: []effects.When{{FacetReach: {Melee}, FacetOpportunity: {No}}},
			Do:   []Do{Mode{Toward: ModeAdvantage, Label: "Reckless Attack"}},
		},
		{
			Name: "exposed", On: []effects.Subject{Attacked},
			Do: []Do{Mode{Toward: ModeAdvantage, Label: "Target is reckless"}},
		},
	}...),
}

// martialDangerSense is the barbarian's Danger Sense (level 2): advantage
// on a Dexterity saving throw when its holder sees the creature the save
// came from. The save's seen fact says that (rpg-project#1988): yes when
// she can see the caster, the attacker or the maker of a spell's place; no
// when she cannot (blinded, a wall between) and when no creature is behind
// the save; left out when a creature is and the sight cannot say, and then
// the effect depends and nothing is fired (law 9).
//
// Departures from 5e (it reads "effects that you can see, such as traps
// and spells"; not while blinded, deafened or incapacitated):
//   - traps: a trap or a place an author put in the room is no creature, so
//     its save says seen no and Danger Sense does not apply;
//   - deafened: there is no deafened status in the rulebook, so it is not
//     checked;
//   - incapacitated: there is no incapacitated subject or facet
//     (rpg-toolkit#1963), so it is not checked.
//
// Blinded needs no check of its own: a blinded holder sees nothing, so her
// saves say seen no.
var martialDangerSense = Status{
	Name:   "danger_sense",
	Title:  "Danger Sense",
	Detail: "Advantage on Dexterity saving throws against an effect from a creature you can see.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "sees it coming", On: []effects.Subject{Save},
		When: []effects.When{{FacetAbility: {Dex}, FacetSeen: {Yes}}},
		Do:   []Do{Mode{Toward: ModeAdvantage}},
	}},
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

// martialUnarmoredMovement is the monk's Unarmored Movement (2014 monk 2):
// while the holder wears no armor and holds no shield, its speed is 10 feet
// more, rising with the monk level (15 at 6, 20 at 10, 25 at 14, 30 at
// 18). It answers [Speed], so it is read wherever speed is asked
// ([ReadSheet]), never stored. Not applied: moving along vertical surfaces
// and across liquids at 9th level; no question asks it, and its Detail
// does not claim it.
var martialUnarmoredMovement = Status{
	Name:   "unarmored_movement",
	Title:  "Unarmored Movement",
	Detail: "While you wear no armor and hold no shield, your speed increases by 10 feet, more as your monk level rises.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "unarmored", On: []effects.Subject{Speed},
		When: []effects.When{{FacetArmored: {No}, FacetShield: {No}}},
		Do: []Do{Bonus{By: &Steps{Number: "monk_level",
			Amount: map[int]int{2: 10, 6: 15, 10: 20, 14: 25, 18: 30}}}},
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
// The threshold is the number "crit_from" given with it ([FillFor]): the
// feature gives 19, Superior Critical 18 (the old config's "threshold").
// A giving without it is refused when the range is read.
var martialImprovedCritical = Status{
	Name:   "improved_critical",
	Title:  "Improved Critical",
	Detail: "Your weapon attacks score a critical hit on a roll below 20 as well as on a 20.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "keen", On: []effects.Subject{Attack},
		Do: []Do{CritRange{FromNumber: NumberCritFrom}},
	}},
}

// martialOpenHandTechnique is the Way of the Open Hand monk's level 3
// feature, given by its subclass row (rpg-project#2056). It is a mark: a
// title and a detail, no effect and no ending. What it does rides the hits
// of Flurry of Blows (a Dexterity save or prone, a Strength save or pushed
// 15 feet, or no reactions until the end of the monk's next turn), and
// nothing on an attack says yet that a strike came from a flurry, the fact
// its effects would be heard on. Statuses are read live from the rulebook,
// so its effects join this same status when that fact exists; a monk who
// holds it then holds them, with nothing to migrate. Until then its detail
// says it is not in play, the rulebook's one convention for a status that
// plays nothing; the "Not yet implemented." sentence goes with the effects.
var martialOpenHandTechnique = Status{
	Name:  "open_hand_technique",
	Title: "Open Hand Technique",
	Detail: "Not yet implemented. Will let you impose one effect when you hit a creature with an attack from your Flurry of Blows: " +
		"it makes a Dexterity saving throw or is knocked prone, it makes a Strength saving throw or is pushed up to 15 feet away from you, " +
		"or it cannot take reactions until the end of your next turn.",
	Again: effects.Ignore,
}

// martialAssassinate is the Assassin rogue's level 3 Assassinate, given by
// its subclass row (rpg-project#2065). It is a mark: a title and a detail,
// no effect and no ending, because both its halves read facts nothing makes
// yet: advantage on attack rolls against a creature that has not taken a
// turn in the combat (rpg-project#2069), and a hit on a surprised creature
// being a critical hit, which needs only surprise a rule can read
// (rpg-project#2066): the critical itself is a crit range from 2 under that
// condition ([CritRange]; resolution crits a hit whose face reaches the
// range, and only a natural 20 always hits). Statuses are read live from
// the rulebook, so its effects join this same status as those land; until
// then its detail says it is not in play.
var martialAssassinate = Status{
	Name:  "assassinate",
	Title: "Assassinate",
	Detail: "Not yet implemented. Will give you advantage on attack rolls against any creature that has not taken a turn in the combat yet, " +
		"and make any hit you score against a creature that is surprised a critical hit.",
	Again: effects.Ignore,
}

// martialAssassinBonusProficiencies is the Assassin rogue's level 3 Bonus
// Proficiencies, given by its subclass row (rpg-project#2065). It is a mark
// standing for the two tool proficiencies the row cannot grant yet:
// advancement refuses a level whose row grants proficiencies
// (rpg-project#2068). When it can, the row grants the disguise kit and the
// poisoner's kit and this mark goes.
var martialAssassinBonusProficiencies = Status{
	Name:   "assassin_bonus_proficiencies",
	Title:  "Bonus Proficiencies",
	Detail: "Not yet implemented. Will give you proficiency with the disguise kit and the poisoner's kit.",
	Again:  effects.Ignore,
}

// martialMartialArts is martial arts (2014): while its holder's weapon
// attack is assembled, an unarmed strike or a monk weapon may use
// Dexterity and rolls the Martial Arts die for the holder's monk level
// (1d4, 1d6 from 5th, 1d8 from 11th, 1d10 from 17th) or its own damage die,
// whichever is higher ([Use.DamageDice]; rpg-project#2036). One effect
// says it for both, as the rule does. An unarmed strike's own die is 1d1,
// so it always takes the Martial Arts die. A holder with no monk level
// cannot fill the die, and is refused; zero is never read as level one.
//
// THE HIGHER DIE IS THE DEFAULT, NOT THE RULE: the rule says the monk "can"
// roll the die in place of the weapon's, so the choice is the player's.
// Nothing asks for the smaller die today; rpg-project#2041's wield
// preference is where that choice would be said. A monk weapon is the
// weapon's own data ([weapons.IsMonkWeapon]), read into FacetMonkWeapon by
// whoever asks.
var martialMartialArts = Status{
	Name:   "martial_arts",
	Title:  "Martial Arts",
	Detail: "Unarmed strikes and monk weapons can use Dexterity, and deal your Martial Arts die when it is higher than their own.",
	Again:  effects.Ignore,
	Effects: []Effect{{
		Name: "unarmed strike or monk weapon", On: []effects.Subject{Wield},
		When: []effects.When{{FacetUnarmed: {Yes}}, {FacetMonkWeapon: {Yes}}},
		Do: []Do{Use{Ability: []effects.Value{Dex},
			DiceAtLeastBy: &Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6", 11: "1d8", 17: "1d10"}}}},
	}},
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
		OncePer: []effects.Subject{TurnEnd, LongRest},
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
// rulebook's statuses: raging, the Berserker's frenzied, brutal critical, reckless attack, danger
// sense, unarmored defense, improved critical, martial arts and sneak
// attack (the inventory's order, with danger sense, which the inventory
// does not list, after reckless attack), then the Way of the Open Hand's
// open hand technique, then the Assassin's assassinate and bonus
// proficiencies. Each is a fresh copy of its Go value's top level;
// the slices and maps inside are shared and must not be changed.
func martialStatuses() []Status {
	return []Status{
		martialRaging,
		martialFrenzied,
		martialBrutalCritical,
		martialRecklessAttack,
		martialDangerSense,
		martialUnarmoredDefense,
		martialUnarmoredMovement,
		martialImprovedCritical,
		martialMartialArts,
		martialSneakAttack,
		martialOpenHandTechnique,
		martialAssassinate,
		martialAssassinBonusProficiencies,
	}
}
