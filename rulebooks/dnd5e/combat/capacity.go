// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"

// CapacityType identifies what capacity an action consumes.
//
// This is the toolkit's cost vocabulary. A shared action definition may carry
// a compiled [SpendProfile] that keys its costs, grants and requirements by it,
// and [Ledger] is where those keys are read and
// written. It is deliberately keyed rather than fielded: the action economy
// grew a named field per feature once already, and the persisted twin had to
// replace them with a map when the bridge between the two turned out to carry
// three of the five keys that existed.
//
// It is an alias of [capacity.Type], and the Capacity constants below are
// aliases of that package's: the vocabulary lives there, beneath both this
// package and status, so a held status's step ([status.Grant]) names the very
// capacities a price's Grants does. Status cannot import combat (combat
// reaches status through events), and a second spelling of the set in status
// would be two vocabularies for one thing.
//
// The set is closed on purpose: [SpendProfile.Validate] refuses a key that is
// not in it, because a capacity no ledger has agreed to store is a grant that
// vanishes and a cost that is free, and neither reports anything. Growing it is
// a constant in package capacity plus whatever each ledger needs to hold it —
// and the round-trip tests fail until every ledger does.
type CapacityType = capacity.Type

// CapacityType constants, aliases of package capacity's (see there for what
// each is).
const (
	// CapacityNone means the action has no capacity requirement.
	CapacityNone = capacity.None

	// CapacityAttack means the action consumes one attack from AttacksRemaining.
	CapacityAttack = capacity.Attack

	// CapacityMovement means the action consumes movement from MovementRemaining.
	CapacityMovement = capacity.Movement

	// CapacityOffHandAttack means the action consumes one off-hand attack.
	CapacityOffHandAttack = capacity.OffHandAttack

	// CapacityMartialArtsBonusAttack means the action consumes the unarmed
	// bonus attack granted by a qualifying Martial Arts Attack action.
	CapacityMartialArtsBonusAttack = capacity.MartialArtsBonusAttack

	// CapacityFlurryStrike means the action consumes one flurry strike.
	CapacityFlurryStrike = capacity.FlurryStrike

	// CapacityDeathSave means the action consumes the one death save granted
	// to a Dying character for its current turn.
	CapacityDeathSave = capacity.DeathSave

	// CapacityObjectInteraction is the one free object interaction a turn
	// holds: drawing a weapon into an empty hand, in this rulebook's equip
	// price (rpg-project#542 R1). It is seeded with the turn, like the three
	// slots, rather than granted by an action — a turn simply has one.
	//
	// It is capacity rather than a fourth slot because nothing about it is a
	// slot: no action is "an object interaction action", and the 2014 letter's
	// second interaction is not a second unit of this but the Use an Object
	// action, which is the action slot. The equip price says so by charging the
	// action once this is spent (see character.Character.PriceEquipment).
	CapacityObjectInteraction = capacity.ObjectInteraction

	// CapacityBonusMeleeAttack means the action consumes one melee weapon
	// attack made as a bonus action, which a held status's step grants
	// (Frenzy; Great Weapon Master's attack after a critical hit or a kill).
	CapacityBonusMeleeAttack = capacity.BonusMeleeAttack

	// CapacityAttackActionTaken is the record that the Attack action was
	// taken this turn ([capacity.AttackActionTaken]): banked by the Attack
	// action's price, spent by nothing, read by Flurry of Blows.
	CapacityAttackActionTaken = capacity.AttackActionTaken
)

// CapacityTypes returns every capacity a profile may name and every capacity a
// ledger must be able to hold ([capacity.Types]). Callers get a fresh slice, so
// the vocabulary cannot be edited by reading it.
//
// It exists so a ledger implementation can be pinned TOTAL rather than trusted
// to be: a test walks this list rather than the keys the rulebook happens to
// compile today, and a new member breaks every ledger that cannot store it.
func CapacityTypes() []CapacityType {
	return capacity.Types()
}

// IsActionBankedCapacity reports whether only an action, a bonus action or a
// held status's step banks this capacity: spending it is that action still
// being taken ([capacity.IsActionBanked]). Movement (even after Dash), the
// free object interaction and death saves are separate.
func IsActionBankedCapacity(key CapacityType) bool {
	return capacity.IsActionBanked(key)
}

// IsCapacity reports whether a key names a capacity that can be held
// ([capacity.Is]).
func IsCapacity(key CapacityType) bool {
	return capacity.Is(key)
}

// AdjacentCells is "within 5 feet" expressed in the units a grid answers in:
// one cell.
//
// Every grid in tools/spatial reports distance in cells and a cell is 5 feet.
// The product runs on hex — encounter/compilefield.go compiles an AxialHexGrid
// and nothing else — where distance is the cube formula and comes back
// integral. Square (Chebyshev: max(|dx|,|dy|), so a diagonal neighbour is 1)
// and gridless (Euclidean) remain supported by tools/spatial but nothing in
// the game builds them.
//
// So comparing against 1 is the correct reading of the rule rather than an
// approximation of it.
//
// It lives here because three rules had independently written it down and one
// of them had it wrong: prone said 1.0, while sneak attack said 1.5 "to include
// diagonals" — a correction no integral-distance grid needs. On hex and square
// the two are indistinguishable, since no distance falls between 1 and 1.5,
// which is why it survived. On a gridless room 1.5 cells is 7.5 feet and it
// was a live over-inclusion. Two copies that agree are a coincidence waiting to
// end; this is the constant they should all have been reading
// (rpg-toolkit#1255 review).
const AdjacentCells = 1.0
