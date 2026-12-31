// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package capacity is the turn's capacity vocabulary: what a turn can hold
// a count of besides its three slots (attacks, movement, an off-hand
// attack...), and the words a person reads for each.
//
// It is the one vocabulary for "this gives capacity", wherever the giving
// is written. A price banks it ([combat.SpendProfile]'s Grants, worded by
// [combat.GrantedWords]); a held status's step banks it ([status.Grant]).
// It lives beneath both because status cannot import combat (combat reaches
// status through events), and a status that had to spell capacities in its
// own words would be a second vocabulary for the same thing. Combat keeps
// its names ([combat.CapacityType] and the Capacity constants) as aliases of
// these, so every caller reads the same values.
//
// The set is closed on purpose: a capacity no ledger has agreed to store is
// a grant that vanishes and a cost that is free, and neither reports
// anything. Growing it is a constant here, its words, and whatever each
// ledger needs to hold it; the ledgers' round-trip tests walk [Types].
package capacity

import "fmt"

// Type identifies a capacity a turn can hold a count of.
type Type string

// The capacities.
const (
	// None means no capacity: the answer an action gives about itself, not
	// a currency anything can hold.
	None Type = ""

	// Attack is one attack from the bank the Attack action fills.
	Attack Type = "attack"

	// Movement is feet of movement, seeded with the turn from speed.
	Movement Type = "movement"

	// OffHandAttack is the one two-weapon bonus attack a qualifying Attack
	// action banks: the off-hand light weapon.
	OffHandAttack Type = "off_hand_attack"

	// MartialArtsBonusAttack is the unarmed bonus attack a qualifying
	// Martial Arts Attack action banks.
	MartialArtsBonusAttack Type = "martial_arts_bonus_attack"

	// FlurryStrike is one strike of Flurry of Blows.
	FlurryStrike Type = "flurry_strike"

	// DeathSave is the one death save a Dying character's turn holds.
	DeathSave Type = "death_save"

	// ObjectInteraction is the turn's one free object interaction, seeded
	// with the turn like the three slots (rpg-project#542 R1).
	ObjectInteraction Type = "object_interaction"

	// BonusMeleeAttack is one melee weapon attack made as a bonus action,
	// with the main-hand weapon (an unarmed strike counts, as in 2014). A
	// held status's step banks it (Frenzy; Great Weapon Master's attack
	// after a critical hit or a kill), not an action. It is not the
	// off-hand attack, which is the other hand's light weapon banked by the
	// Attack action, nor the Martial Arts bonus attack, which is an unarmed
	// strike banked by a qualifying Attack action: each is spent on its own
	// assembly, so a creature holding two of them spends the one it uses.
	BonusMeleeAttack Type = "bonus_melee_attack"

	// AttackActionTaken is the record that the Attack action was taken this
	// turn (rpg-project#2060): the Attack action's price and the Attack
	// ability bank one, no cost may spend it (a profile costing it does not
	// validate), no status may grant it (a grant of it does not decode), and
	// the turn's end empties it with the rest of the bank. A
	// rule keyed on "when you take the Attack action" reads it (Flurry of
	// Blows; in time two-weapon fighting, the Martial Arts bonus attack,
	// Polearm Master and War Priest). It is a record ([IsRecord]), not
	// capacity to spend, and is not action-banked: a creature that cannot
	// act still took the action it took.
	//
	// Its two writers bank different things with it. The price
	// (character.CostOfAttack, the path resolution pays) also banks the
	// Martial Arts bonus attack, or else the off-hand attack, when the sheet
	// qualifies; the Attack combat ability (combatabilities.Attack) banks
	// only the attacks and this record. The ability's path is test-only
	// today: session's offers skip it and rpg-api has no ActivateAbility
	// call. Each banks one record per Attack action.
	//
	// It is the wrong home for a fact that outlives its holder's own turn.
	// Sneak Attack's once per turn counts every creature's turn, but the
	// bank is replaced at the holder's turn start, so a record banked on one
	// enemy's turn would refuse a legal Sneak Attack on the next enemy's.
	// "Has not taken a turn in this fight" (rpg-project#2069) lasts the
	// fight, and every turn's end empties the bank.
	AttackActionTaken Type = "attack_action_taken"
)

// types is every capacity, in the order a person reads them.
var types = []Type{
	Attack,
	Movement,
	OffHandAttack,
	MartialArtsBonusAttack,
	FlurryStrike,
	DeathSave,
	ObjectInteraction,
	BonusMeleeAttack,
	AttackActionTaken,
}

// words is each capacity's singular and plural. Movement is counted in
// feet.
var words = map[Type][2]string{
	Attack:                 {"attack", "attacks"},
	Movement:               {"foot of movement", "feet of movement"},
	OffHandAttack:          {"off-hand attack", "off-hand attacks"},
	MartialArtsBonusAttack: {"Martial Arts bonus attack", "Martial Arts bonus attacks"},
	FlurryStrike:           {"flurry strike", "flurry strikes"},
	DeathSave:              {"death save", "death saves"},
	ObjectInteraction:      {"object interaction", "object interactions"},
	BonusMeleeAttack:       {"bonus melee attack", "bonus melee attacks"},
	AttackActionTaken:      {"Attack action taken", "Attack actions taken"},
}

// Types returns every capacity, in the order a person reads them. Callers
// get a fresh slice, so the vocabulary cannot be edited by reading it. A
// ledger's round-trip test walks it, so a new member breaks every ledger
// that cannot store it.
func Types() []Type {
	return append([]Type(nil), types...)
}

// Is reports whether t names a capacity that can be held. None is not one.
func Is(t Type) bool {
	_, ok := words[t]
	return ok
}

// IsActionBanked reports whether t is spent as part of an action or a bonus
// action: an attack, an off-hand or Martial Arts or bonus melee attack, a
// flurry strike. Only those are banked, by an action or a held status's
// step, and a holder that cannot act has none of them to spend. Movement
// (even after Dash), the free object interaction and the death save are the
// turn's own, seeded with it, and are not.
func IsActionBanked(t Type) bool {
	switch t {
	case Attack, OffHandAttack, MartialArtsBonusAttack, FlurryStrike, BonusMeleeAttack:
		return true
	default:
		return false
	}
}

// IsRecord reports whether t is a record of something done this turn
// rather than capacity to spend: banked by a price, never a cost (a spend
// profile costing it does not validate), read
// by a later price or check, emptied with the turn. A price's words do not
// say it ([combat.GrantedWords]): it is not something the player is given.
// The Attack action taken is the one record.
func IsRecord(t Type) bool { return t == AttackActionTaken }

// Nouns is t's singular and plural ("attack", "attacks"; movement in feet,
// "foot of movement"), for a caller that says its own count, zero included
// ([combat.SpendProfile.Differs]). Both are empty for a t that is not a
// capacity.
func Nouns(t Type) [2]string {
	return words[t]
}

// Words is n of t as a person reads it: "1 attack", "2 off-hand attacks",
// "30 feet of movement". It is empty for n of zero or less, and for a t
// that is not a capacity.
func Words(t Type, n int) string {
	w, ok := words[t]
	switch {
	case !ok || n <= 0:
		return ""
	case n == 1:
		return fmt.Sprintf("%d %s", n, w[0])
	default:
		return fmt.Sprintf("%d %s", n, w[1])
	}
}
