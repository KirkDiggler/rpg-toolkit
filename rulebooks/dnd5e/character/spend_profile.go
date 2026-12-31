// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// The cost compilers: where an action's price stops being a class table and
// becomes data.
//
// This is the only place in the economy that knows what a fighter is. The gate
// charges a [combat.SpendProfile] and cannot tell a level-5 fighter's Attack
// action from a level-1 fighter's — it sees a profile that banks two and a
// profile that banks one. Everything class-dynamic lives on this side of that
// line, and the line is what keeps the machinery that spends free of the
// rulebook that prices.
//
// They live in this package rather than in combat for the plainest of reasons:
// a compiler reads the SHEET, and combat cannot see a sheet — character imports
// combat, so the dependency only runs one way. It is the same force that puts
// [AssembleAttack] here: compilers stay beside the sheet and hand back neutral
// data.
//
// The conventions follow that compiler's. A concrete sheet in, a neutral
// profile out, nil refused by name, and only STATIC facts compiled — nothing
// here asks what the character is standing next to.

// CostOfAttack compiles what the Attack action costs this character.
//
// One action, and a bank of attacks to spend it on: 1 + whatever Extra Attack
// grants at this class and level, which is the table
// [Character.GetExtraAttacksCount] already keeps. A level-5 fighter's Attack
// action buys two swings; a level-1 fighter's buys one; a level-20 fighter's
// buys four. An eligible Martial Arts attack also banks its bonus unarmed
// strike. Otherwise, when [CanMakeOffHandAttack] is true, the action banks the
// one two-weapon bonus attack that a later bonus-action declaration may spend.
//
// Note what it does NOT cost: the swings themselves. The action banks capacity
// and [CostOfStrike] spends it, which is why the second swing needs no second
// action and the third is refused without anybody counting to three.
func CostOfAttack(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price the Attack action for")
	}

	grants := map[combat.CapacityType]int{
		combat.CapacityAttack: 1 + c.GetExtraAttacksCount(),
		// The record that the Attack action was taken this turn
		// (rpg-project#2060): nothing spends it, and the turn's end empties
		// it. A rule keyed on "when you take the Attack action" reads it.
		combat.CapacityAttackActionTaken: 1,
	}
	if CanMakeMartialArtsBonusAttack(c) {
		grants[combat.CapacityMartialArtsBonusAttack] = 1
	} else if CanMakeOffHandAttack(c) {
		grants[combat.CapacityOffHandAttack] = 1
	}

	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{
			coreCombat.ActionStandard: 1,
		},
		Grants: grants,
	}, nil
}

// CanMakeMartialArtsBonusAttack reports whether the sheet's current main-hand
// Attack satisfies the static Martial Arts bonus-attack rules. A granted
// capacity separately proves that the qualifying Attack action already
// completed; callers recheck this query before projecting or executing it.
func CanMakeMartialArtsBonusAttack(c *Character) bool {
	if c == nil {
		return false
	}

	if _, held := status.Find(c.statuses, refs.Statuses.MartialArts().ID); !held || c.HasShieldEquipped() {
		return false
	}
	if equippedArmor := c.GetEquippedSlot(SlotArmor); equippedArmor != nil &&
		equippedArmor.AsArmor() != nil {
		return false
	}

	weapon, _, err := equippedWeapon(c, SlotMainHand)
	if err != nil {
		return false
	}
	return weapon.ID == weapons.UnarmedStrike || weapons.IsMonkWeapon(weapon.ID)
}

// CostOfStrike compiles what one swing costs this character: a single banked
// attack and no slot at all.
//
// This is the capacity half of a shared attack definition's optional price,
// compiled as data the gate can charge rather than behavior an action object
// must expose through accessors.
//
// The sheet is not read today. It is taken anyway, because the price of a swing
// is a character question the moment anything makes it one, and a compiler that
// has to grow a parameter is a compiler every caller has to be found for.
func CostOfStrike(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price a strike for")
	}

	return &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{
			combat.CapacityAttack: 1,
		},
	}, nil
}

// CostOfOffHandAttack compiles the complete price of the bonus attack
// granted by two-weapon fighting: one bonus-action slot and one granted
// off-hand attack capacity.
func CostOfOffHandAttack(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price a two-weapon attack for")
	}
	if !CanMakeOffHandAttack(c) {
		return nil, rpgerr.New(
			rpgerr.CodeInvalidArgument, "two-weapon attack requires two light melee weapons",
		)
	}

	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{
			coreCombat.ActionBonus: 1,
		},
		Capacity: map[combat.CapacityType]int{
			combat.CapacityOffHandAttack: 1,
		},
	}, nil
}

// CostOfIntimidate compiles what threatening somebody costs this character:
// the standard action, and nothing else (rpg-project#454,
// ideas/shenanigans/intimidate.md).
//
// IT BANKS NOTHING, which is the difference from [CostOfAttack]. An Attack
// action buys a bank of swings because Extra Attack is a class table; a
// threat is one thing said once, and there is no feature in this rulebook
// that grants a second one. A shenanigan that ever does brings its own
// grant, the way Extra Attack brought Attack's.
//
// It lives here rather than beside the session verb for the reason every
// compiler in this file does: a price is a question about the SHEET, and
// this is the only side of the seam that can see one. The sheet is not read
// today and is taken anyway — [CostOfStrike]'s argument, which held: the
// price of a threat is a character question the moment anything makes it
// one, and a compiler that has to grow a parameter is a compiler every
// caller has to be found for.
//
// Whether the FIRST threat of a fight should be free the way a warning
// shout is at the table is open item 3 on rpg-project#454. It would be a
// grant here, not a special case at the door.
func CostOfIntimidate(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price an Intimidate for")
	}

	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{
			coreCombat.ActionStandard: 1,
		},
	}, nil
}

// CostOfPersuade compiles what talking somebody round costs this character:
// the standard action, and nothing else — [CostOfIntimidate]'s price, for
// [CostOfIntimidate]'s reasons (rpg-project#458,
// ideas/shenanigans/front-room-goblin.md).
//
// THE SAME PRICE, NOT A SHARED FUNCTION. Persuade is Intimidate's twin on the
// same machine, and the twin is the point: the day one of them is priced
// differently — a bard's silver tongue, a first threat that is free the way a
// warning shout is at the table (open item 3 on rpg-project#454) — the change
// belongs to one verb and must not silently move the other. Two compilers
// that agree today is the shape that lets them disagree tomorrow without a
// caller hunt.
//
// FREE ON THE WORLD CLOCK, and that is not this compiler's doing. A price is
// what the action costs when there is an action to spend; the world clock has
// no economy at all, so the session pays nothing there (move.go's rule). This
// compiler is never asked on that path.
func CostOfPersuade(c *Character) (*combat.SpendProfile, error) {
	if c == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no character to price a Persuade for")
	}

	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{
			coreCombat.ActionStandard: 1,
		},
	}, nil
}

// CostOfSwing composes the Attack action and one Strike into the single atomic
// price charged for a swing. An already-banked attack costs only its capacity;
// otherwise the first swing is the Attack action and the strike in one price:
// the action, the attack the strike spends, and everything the action banks.
func CostOfSwing(c *Character) (*combat.SpendProfile, error) {
	strike, err := CostOfStrike(c)
	if err != nil {
		return nil, err
	}
	if combat.CanPay(c, strike) {
		return strike, nil
	}

	action, err := CostOfAttack(c)
	if err != nil {
		return nil, err
	}
	return asOnePayment(action, strike), nil
}

// asOnePayment is two prices paid as one: every part of both, summed. The
// strike's attack is spent from the attacks the same payment banks, which
// the gate allows and nets when it pays ([combat.Pay]), so the price says
// what the swing spends (rpg-project#2060: the first swing spends an attack,
// [combatActions.Definition.SpentCapacity]) and the bank ends as it would
// have: the action's grant less the one attack.
func asOnePayment(action, strike *combat.SpendProfile) *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots:    sum(action.Slots, strike.Slots),
		Capacity: sum(action.Capacity, strike.Capacity),
		Pools:    sum(action.Pools, strike.Pools),
		Requires: larger(action.Requires, strike.Requires),
		Grants:   sum(action.Grants, strike.Grants),
		// What either gives, the one payment gives: a merge that dropped it
		// would be a price that charged and never gave.
		GrantSlots: sum(action.GrantSlots, strike.GrantSlots),
	}
}

func sum[K ~string](a, b map[K]int) map[K]int {
	var out map[K]int
	for key, quantity := range a {
		out = put(out, key, quantity)
	}
	for key, quantity := range b {
		out = put(out, key, out[key]+quantity)
	}
	return out
}

func larger[K ~string](a, b map[K]int) map[K]int {
	var out map[K]int
	for key, quantity := range a {
		out = put(out, key, quantity)
	}
	for key, quantity := range b {
		if quantity > out[key] {
			out = put(out, key, quantity)
		}
	}
	return out
}

func put[K ~string](values map[K]int, key K, quantity int) map[K]int {
	if values == nil {
		values = make(map[K]int)
	}
	values[key] = quantity
	return values
}
