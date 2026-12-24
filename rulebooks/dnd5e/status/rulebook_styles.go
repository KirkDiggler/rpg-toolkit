// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The fighting styles, ported from rulebooks/dnd5e/conditions
// (fighting_style_*.go and weapon_effect_rules.go). Each is held for good:
// none of them has an ending, as none of the old conditions removed itself;
// only the sheet takes one off ([effects.Ended]).
//
// Again is Replace for every one. The evidence is the sheet's door
// (character.go, onConditionApplied, "ONE CONDITION PER IDENTITY"): a
// condition arriving at an address the sheet already holds replaces what is
// there, and conditions/applied_twice_test.go
// TestEveryBearingConditionAppliedTwiceLeavesOne pins it ("the replaced
// instance is detached"). The instance's own Apply refusing a second Apply
// (CodeAlreadyExists) guards one object against double subscription, not a
// second giving. A style holds nothing, so Replace and Ignore differ only in
// which giving is kept.

// stylesTwoWeaponFloor is the floor of two-weapon fighting's bonus: the
// modifier counts only when it is positive.
var stylesTwoWeaponFloor = 0

// fightingStyleArchery is +2 to its holder's attack rolls with a ranged
// weapon: the weapon's category (FacetWeaponKind), not the attack's
// delivery, so a thrown dagger gets nothing, and a spell attack (FacetWeapon
// No) gets nothing (fighting_style_archery.go archeryRule).
var fightingStyleArchery = Status{
	Name:   "fighting_style_archery",
	Title:  "Archery",
	Detail: "Adds 2 to attack rolls you make with ranged weapons.",
	Again:  effects.Replace,
	Effects: []Effect{{
		Name: "steady aim", On: []effects.Subject{Attack},
		When: []effects.When{{FacetWeapon: {Yes}, FacetWeaponKind: {Ranged}}},
		Do:   []Do{Bonus{Amount: 2}},
	}},
}

// fightingStyleDefense is +1 to its holder's armor class while it wears
// armor (fighting_style_defense.go onACChain, HasArmor).
var fightingStyleDefense = Status{
	Name:  "fighting_style_defense",
	Title: "Defense",
	Again: effects.Replace,
	Effects: []Effect{{
		Name: "armored", On: []effects.Subject{ArmorClass},
		When: []effects.When{{FacetArmored: {Yes}}},
		Do:   []Do{Bonus{Amount: 1}},
	}},
}

// fightingStyleDueling is +2 damage, of the weapon's own type, on its
// holder's attack with a melee weapon (the category, so a thrown dagger
// counts; an unarmed strike does not) held in one hand, with no weapon in
// the other hand; a shield or nothing there is fine (weapon_effect_rules.go
// duelingRule). The old code added it only beside a primary weapon
// component (fighting_style_dueling.go); that the bonus is added once per
// hit, not once per damage type, is the courier's (see the report).
var fightingStyleDueling = Status{
	Name:   "fighting_style_dueling",
	Title:  "Dueling",
	Detail: "Adds 2 damage when you wield a melee weapon in one hand and no other weapon.",
	Again:  effects.Replace,
	Effects: []Effect{{
		Name: "one blade", On: []effects.Subject{Damage},
		When: []effects.When{{
			FacetWeapon: {Yes}, FacetWeaponKind: {Melee}, FacetUnarmed: {No},
			FacetHands: {One}, FacetOtherHand: {Empty, Shield},
		}},
		Do: []Do{Bonus{Amount: 2}},
	}},
}

// fightingStyleGreatWeaponFighting rerolls each 1 or 2 on its holder's
// weapon's own damage dice, once, keeping the new face, on an attack with a
// melee weapon (the category) held in both hands
// (weapon_effect_rules.go greatWeaponFightingRule,
// fighting_style_great_weapon_fighting.go onDamageChain).
//
// Departure from 5e, kept: it reads the grip (FacetHands Two), never the
// weapon's two-handed or versatile property.
var fightingStyleGreatWeaponFighting = Status{
	Name:   "fighting_style_great_weapon_fighting",
	Title:  "Great Weapon Fighting",
	Detail: "Rerolls weapon damage dice that roll a 1 or 2 when you attack with a melee weapon held in both hands.",
	Again:  effects.Replace,
	Effects: []Effect{{
		Name: "two hands", On: []effects.Subject{Damage},
		When: []effects.When{{FacetWeapon: {Yes}, FacetWeaponKind: {Melee}, FacetHands: {Two}}},
		Do:   []Do{Reroll{Below: 2, Weapon: true}},
	}},
}

// fightingStyleProtection offers its holder, when someone makes a melee
// attack on another creature within 5 feet of the holder while the holder
// has a shield in hand, to spend its reaction to give that attack
// disadvantage. The offer hears [OtherAttacked], after any ward has let
// the attack proceed and before the attacker's roll, and costs the turn's
// reaction ([TurnCost], [CostReaction]), so a holder with no reaction left
// is not asked (law 10); its yes comes back as
// a [Choice] whose [Mode] the courier puts on the attacker's pending roll
// (fighting_style_protection.go onAttackChain, CanReact and
// publishSpendRequested).
//
// The old code fired without asking: it spent the reaction itself
// whenever it could (:230). The door's default chooser answers yes, which
// keeps that behaviour (courier plan decision Q5); a player who is asked
// may now decline.
//
// Departures from 5e, kept:
//   - melee attacks only (:156);
//   - no sight check: FacetSeen is not read;
//   - the one attacked need not be an ally: FacetTargetAlly is not read
//     (:147 excludes only the holder).
var fightingStyleProtection = Status{
	Name:  "fighting_style_protection",
	Title: "Protection",
	Again: effects.Replace,
	Effects: []Effect{
		{
			Name: "shield raised", On: []effects.Subject{OtherAttacked},
			When: []effects.When{{FacetReach: {Melee}, FacetBesideHolder: {Yes}, FacetShield: {Yes}}},
			// The old style asked nothing (it imposed disadvantage and took
			// the reaction unasked), so it had no words to keep: the label
			// is its display name, the sentence written here.
			Do: []Do{Offer{To: "holder", For: "protection", Costs: effects.Cost{TurnCost: {CostReaction: 1}},
				Label: "Protection",
				Says:  "Use your reaction to impose disadvantage on this attack roll against a creature within 5 feet of you."}},
		},
		{
			Name: "imposes", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"protection"}, FacetChoice: {Yes}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage}},
		},
	},
}

// fightingStyleTwoWeaponFighting adds the attack's ability modifier to the
// damage of its holder's off-hand weapon attack, only when it is positive
// (AtLeast 0: a modifier of 0 or less adds 0; the old rule answered "does
// not apply" there, with the same damage) (weapon_effect_rules.go
// twoWeaponFightingRule).
var fightingStyleTwoWeaponFighting = Status{
	Name:   "fighting_style_two_weapon_fighting",
	Title:  "Two-Weapon Fighting",
	Detail: "Adds your ability modifier to the damage of your off-hand attack.",
	Again:  effects.Replace,
	Effects: []Effect{{
		Name: "off hand", On: []effects.Subject{Damage},
		When: []effects.When{{FacetWeapon: {Yes}, FacetOffHand: {Yes}}},
		Do:   []Do{Bonus{AmountFrom: "ability_mod", AtLeast: &stylesTwoWeaponFloor}},
	}},
}

// stylesStatuses is the fighting styles as the rulebook's statuses: archery,
// defense, dueling, great weapon fighting, protection and two-weapon
// fighting, each named by the bare id of its old condition's ref.
func stylesStatuses() []Status {
	return []Status{
		fightingStyleArchery,
		fightingStyleDefense,
		fightingStyleDueling,
		fightingStyleGreatWeaponFighting,
		fightingStyleProtection,
		fightingStyleTwoWeaponFighting,
	}
}
