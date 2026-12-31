// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"maps"
	"reflect"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// SpendProfile is what one action costs one actor: the price, compiled.
//
// It is DATA, and that is the whole design. A profile is compiled per actor by
// the rulebook — a level-5 fighter's Attack action banks two swings and a
// level-1 fighter's banks one — and by the time it reaches [Pay] the class
// table is gone. The gate charges a price; it never learns why the price is
// what it is. Nothing here executes, subscribes, or reaches a bus.
//
// # Keyed, never fielded
//
// Every currency is a map. The action economy already learned this the
// expensive way: it grew a named field per feature (AttacksRemaining, then
// OffHandAttacksRemaining, then FlurryStrikesRemaining) while its persisted
// twin moved to a keyed map, and the bridge between the two silently carried
// three of five keys. A profile with a field per capacity would rebuild that
// bridge, one feature at a time.
//
// # What is deliberately not here
//
// The per-unit cost of movement. A profile says "spend 25 feet"; what a
// particular path across a particular room costs is the path's business, and
// the profile is compiled before anyone has chosen one.
//
// # Pools, and the unexercised Requires
//
// [SpendProfile.Pools] is exercised: a spell's slot (spells.CastDefinition),
// a feature's own pool (Second Wind, Action Surge, ki for Step of the Wind)
// and coin ([CoinPool]) are compiled into it. [SpendProfile.Requires] is
// expressible and unexercised: nothing this rulebook compiles today emits
// it. It is here because the gate that will refuse a bonus strike from
// someone who did not take the Attack action must not need a different
// shape than the gate that charges an action — and because the alternative
// to carrying it is discovering the shape after there are call sites. Both
// are checked and charged exactly like the currencies: a field the gate did
// not read would be a profile that could lie about what it costs.
//
// # What Requires is, and what it is not
//
// [SpendProfile.Requires] is THE PRECONDITION SHAPE THE GATE CAN EVALUATE
// TODAY: a keyed quantity the ledger must already hold. It is not a general
// predicate language and must not be read as one. A precondition that needs to
// ask something the ledger does not keep — a declared trigger, a condition on
// the board, a fact about who is adjacent to whom — is a different shape, and
// deciding whether that vocabulary should be sealed is rpg-toolkit#1035's open
// question 8, deliberately left open. It arrives with the caller that forces
// it, the way every other shape in this package did.
//
// # What a price can give
//
// [SpendProfile.Grants] banks keyed capacity; [SpendProfile.GrantSlots] gives
// one of the turn's three slots. Action Surge is the second: a spent use buys
// one more action this turn. Both ADD, both land at the gate after every
// charge and in the same step as the charge, so a gift is never made for a
// price that was refused. The words for what a price gives are
// [GrantedWords].
//
// # Whether two prices are the same
//
// [SpendProfile.Differs] answers whether another price is this one and,
// if not, says in which parts and how. It walks the struct, so the list of
// what a price is made of lives here and nowhere else. A caller holding a
// description's cost and a payment sent for it asks Differs rather than
// listing fields.
//
// A nil *SpendProfile is a free action. So is an empty one.
type SpendProfile struct {
	// Slots is the per-turn cost in action, bonus action or reaction — the
	// three slots a turn actually holds. A free action has no entry here
	// rather than an entry costing nothing, and movement is not a slot: it is
	// keyed capacity, because movement is spent in feet across a turn rather
	// than taken once.
	Slots map[coreCombat.ActionType]int `json:"slots,omitempty"`

	// Capacity is the keyed capacity this action consumes: one banked attack
	// for a swing, feet of movement for a step.
	Capacity map[CapacityType]int `json:"capacity,omitempty"`

	// Grants is the keyed capacity this action banks. The Attack action's
	// entire effect on the economy is here — it buys 1+ExtraAttacks attacks —
	// and it ADDS to whatever is already banked, so a second Attack action in
	// one turn (Action Surge) buys more swings rather than resetting the bank
	// to the same number.
	Grants map[CapacityType]int `json:"grants,omitempty"`

	// GrantsInSpeeds is keyed capacity this action banks measured in its
	// payer's speed, not in feet: {movement: 1} is a Dash, one of the
	// payer's speed in movement (rpg-project#2072). The 2014 Dash's increase
	// "equals your speed, after applying any modifiers", which is the
	// payer's speed when it pays, so the price cannot carry the number: a
	// monk's Unarmored Movement or an exhaustion read changes it. Whoever
	// prices the spend fills it with the payer's speed now
	// ([SpendProfile.AtSpeed]), and [Pay] refuses a profile that still
	// carries it: a measure nobody filled is a Dash that banks nothing.
	// Movement is the one capacity measured so ([SpendProfile.Validate]).
	GrantsInSpeeds map[CapacityType]int `json:"grants_in_speeds,omitempty"`

	// GrantSlots is the turn's slots this action GIVES: Action Surge gives one
	// more action (rpg-project#1131). It ADDS to what the turn holds, for
	// [Grants]' reason, and it lands with Grants, after every charge. A slot
	// given is spent like any other and is gone when the turn's slots are next
	// reset.
	GrantSlots map[coreCombat.ActionType]int `json:"grant_slots,omitempty"`

	// Pools is the cost in keyed resource points, each a pool on the payer
	// by its key: a spell slot, ki, a feature's own pool (second_wind,
	// action_surge), coin. See the type doc.
	Pools map[coreResources.ResourceKey]int `json:"pools,omitempty"`

	// Requires is keyed capacity that must be PRESENT and is never spent — a
	// precondition rather than a price.
	//
	// It needs no new state, and that is the reason it is shaped this way. The
	// monk's bonus strike wants to know whether the Attack action was taken
	// this turn, and the sheet ALREADY RECORDS THAT as banked capacity: the
	// post-strike grant files it the moment the swing lands. So a requirement
	// reads evidence the ledger keeps for its own reasons, rather than asking
	// the ledger to remember something extra on a precondition's behalf.
	//
	// What it is not is a predicate vocabulary — see the type doc.
	// Expressible and unexercised in v1.
	Requires map[CapacityType]int `json:"requires,omitempty"`
}

// Validate reports whether this profile names a price anything could actually
// charge.
//
// It refuses rather than trims, and it refuses before any currency has moved,
// because the failure it exists for is silent: a cost keyed to something no
// ledger holds is not an expensive action, it is a FREE one, and nothing
// downstream would ever say so. Three ways to write one:
//
//   - a key outside the closed capacity vocabulary, [CapacityNone] included
//   - a slot that is not one of the three a turn holds
//   - an amount that is zero or negative, which is a cost that is not a cost
//
// A nil profile is a free action and validates.
func (p *SpendProfile) Validate() error {
	if p == nil {
		return nil
	}

	for slot, amount := range p.Slots {
		if !isTurnSlot(slot) {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"slot cost keyed to %q, which is not one of the turn's three slots", slot)
		}
		if amount <= 0 {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"slot cost of %d for %q is not a cost", amount, slot)
		}
	}

	for slot, amount := range p.GrantSlots {
		if !isTurnSlot(slot) {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"slot grant keyed to %q, which is not one of the turn's three slots", slot)
		}
		if amount <= 0 {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"slot grant of %d for %q is not a gift", amount, slot)
		}
	}

	if err := validateCapacities("capacity cost", p.Capacity, true); err != nil {
		return err
	}
	if err := validateCapacities("grant", p.Grants, false); err != nil {
		return err
	}
	if err := validateCapacities("requirement", p.Requires, false); err != nil {
		return err
	}
	if err := validateCapacities("grant in speeds", p.GrantsInSpeeds, false); err != nil {
		return err
	}
	for key := range p.GrantsInSpeeds {
		if key != CapacityMovement {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"grant in speeds keyed to %q: only movement is measured in speeds", key)
		}
	}

	for key, amount := range p.Pools {
		if key == "" {
			return rpgerr.New(rpgerr.CodeInvalidArgument, "pool cost with no pool named")
		}
		if amount <= 0 {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"pool cost of %d for %q is not a cost", amount, key)
		}
	}

	return p.validateOwnGrantSpends()
}

// validateOwnGrantSpends refuses a price that pays a spend wholly from what
// it banks itself and charges nothing else (rpg-toolkit#3285's review). The
// gate pays a capacity from the same price's grant first
// ([Pay], rpg-project#2060: the Attack action's first swing spends an attack
// its own action banks), which is honest only beside a real charge: the
// first swing also spends the action. Alone, such a price would be payable
// from an empty bank, write nothing of the key, and still say it spent.
// A slot, a pool, or a capacity spent beyond its own grant is a charge.
func (p *SpendProfile) validateOwnGrantSpends() error {
	if len(p.Slots) > 0 || len(p.Pools) > 0 {
		return nil
	}
	var covered []CapacityType
	for _, key := range CapacityTypes() {
		spent := p.Capacity[key]
		if spent == 0 {
			continue
		}
		if spent > p.Grants[key] {
			return nil
		}
		covered = append(covered, key)
	}
	if len(covered) == 0 {
		return nil
	}
	return rpgerr.Newf(rpgerr.CodeInvalidArgument,
		"the price spends %s from what it banks itself and charges nothing else: "+
			"a price may pay a spend from its own grant only beside a real charge", capacity.Words(covered[0], p.Capacity[covered[0]]))
}

// validateCapacities checks one of the three keyed-capacity maps. They have
// the same rules but one: a map that spends (the capacity cost) may not name
// a record ([capacity.IsRecord]), because spending the record of the Attack
// action would erase the fact it keeps; a grant banks it and a requirement
// reads it. The name is what makes the error say which map was wrong.
func validateCapacities(name string, costs map[CapacityType]int, spends bool) error {
	for key, amount := range costs {
		if !IsCapacity(key) {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"%s keyed to %q, which no ledger holds", name, key)
		}
		if spends && capacity.IsRecord(key) {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"%s keyed to %q, a record: a record is banked and read, never spent", name, key)
		}
		if amount <= 0 {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"%s of %d for %q is not a cost", name, amount, key)
		}
	}

	return nil
}

// movesNothing reports whether paying this profile would touch the ledger at
// all: EVERY field is empty, found by walking the struct, so a field added
// later and set alone is a cost, never a free action. A free action is payable by anyone, in combat or out of it, because
// there is nothing to take and nowhere for it to fail to land.
func (p *SpendProfile) movesNothing() bool {
	return p == nil || noFieldSet(reflect.ValueOf(p).Elem())
}

// namesOnlyPools reports whether this profile's whole price is pools: something
// is spent from a pool, and nothing else is slotted, counted, granted or
// required. A pool is kept by a sheet, an item or a game, not by a turn, so
// paying one needs no turn to be in — a character at a door pays coin whether
// or not a fight is going on. An action, a bonus action, a reaction, a counted
// capacity, a grant of either and a requirement are all read against a turn,
// and with no turn there is nothing to count them against.
//
// It is a closed rule rather than a list of the turn's fields: pools are the
// ONE field allowed to be set, and every other field, including one added
// after this was written, counts as touching the turn. A profile that grows a
// currency nobody taught this function is refused out of a fight, not paid,
// whether it is set beside a pool or alone ([SpendProfile.movesNothing] walks
// the struct the same way, so it is never read as free).
func (p *SpendProfile) namesOnlyPools() bool {
	if p == nil {
		return false
	}
	return onlyFieldSet(reflect.ValueOf(p).Elem(), "Pools")
}

// onlyFieldSet reports whether the named field of a struct is non-empty and
// every other field is empty. Empty is the zero value, or a map or slice with
// nothing in it: a profile whose Slots is an empty map has no slot cost.
func onlyFieldSet(v reflect.Value, name string) bool {
	typ := v.Type()
	named := false
	for i := 0; i < typ.NumField(); i++ {
		empty := fieldEmpty(v.Field(i))
		if typ.Field(i).Name == name {
			named = !empty
			continue
		}
		if !empty {
			return false
		}
	}

	return named
}

// noFieldSet reports whether every field of a struct is empty.
func noFieldSet(v reflect.Value) bool {
	for i := 0; i < v.NumField(); i++ {
		if !fieldEmpty(v.Field(i)) {
			return false
		}
	}

	return true
}

// fieldEmpty is the zero value, or a map or slice with nothing in it.
func fieldEmpty(f reflect.Value) bool {
	if f.Kind() == reflect.Map || f.Kind() == reflect.Slice {
		return f.Len() == 0
	}

	return f.IsZero()
}

// isTurnSlot reports whether an action type is one of the three per-turn slots
// a ledger keeps. Free is the absence of a slot cost rather than a slot that
// costs nothing, and movement is keyed capacity rather than a slot.
func isTurnSlot(slot coreCombat.ActionType) bool {
	switch slot {
	case coreCombat.ActionStandard, coreCombat.ActionBonus, coreCombat.ActionReaction:
		return true
	case coreCombat.ActionFree, coreCombat.ActionMovement:
		return false
	default:
		return false
	}
}

// AtSpeed is this price with its grants measured in speeds
// ([SpendProfile.GrantsInSpeeds]) filled from its payer's speed now, feet:
// each entry banks n times feet in [SpendProfile.Grants], added to what is
// banked there already, and the measure is gone. A speed of 0 (exhaustion 5)
// banks nothing and the price is still a price. It is a new profile whose
// maps are its own; p is not changed. A nil price (a free action) answers
// the empty profile, the same free action.
//
// Errors: a negative speed, which no read gives (CodeInvalidArgument).
func (p *SpendProfile) AtSpeed(feet int) (*SpendProfile, error) {
	if feet < 0 {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "a speed of %d feet is no speed to measure a grant in", feet)
	}
	if p == nil {
		return &SpendProfile{}, nil // a free action, measured, is a free action
	}
	out := *p
	out.Slots = maps.Clone(p.Slots)
	out.Capacity = maps.Clone(p.Capacity)
	out.Grants = maps.Clone(p.Grants)
	out.GrantSlots = maps.Clone(p.GrantSlots)
	out.Pools = maps.Clone(p.Pools)
	out.Requires = maps.Clone(p.Requires)
	out.GrantsInSpeeds = nil
	for key, n := range p.GrantsInSpeeds {
		if banked := n * feet; banked > 0 {
			if out.Grants == nil {
				out.Grants = map[CapacityType]int{}
			}
			out.Grants[key] += banked
		}
	}
	return &out, nil
}
