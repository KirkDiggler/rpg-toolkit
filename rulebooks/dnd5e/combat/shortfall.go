// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"
	"slices"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// ShortKind is what kind of entry a price is short of. A host branches on
// it, never on a [Short]'s words.
type ShortKind string

const (
	// ShortTurn is a price that touches the turn asked of a holder that is
	// not in combat: there is no economy to pay from.
	ShortTurn ShortKind = "turn"
	// ShortSlot is a turn slot: an action, a bonus action, a reaction.
	ShortSlot ShortKind = "slot"
	// ShortCapacity is a counted capacity: an attack, a flurry strike, feet
	// of movement.
	ShortCapacity ShortKind = "capacity"
	// ShortPool is a pool the holder keeps: ki, a spell slot, coin.
	ShortPool ShortKind = "pool"
	// ShortRequirement is something that must already be true this turn and
	// is not (the Attack action taken), read, never spent.
	ShortRequirement ShortKind = "requirement"
)

// Short is the first entry a price cannot pay, as the gate decides it
// (rpg-project#2082): typed, counted, and in words. [Pay] refuses with
// the same answer, and [CanPay] is false exactly when there is one.
type Short struct {
	// Kind is what kind of entry is short.
	Kind ShortKind
	// Which is the entry: the slot ("bonus_action"), the capacity
	// ("flurry_strike") or the pool ("ki") by its key. Empty for ShortTurn.
	Which string
	// Owed is how much the price asks of it.
	Owed int
	// Left is how much the holder has: what is left of a slot, capacity
	// or pool, what is present of a requirement.
	Left int
	// Words is the shortfall as a player reads it: "no bonus action
	// left", "2 attacks needed, 1 left", "no Attack action taken yet".
	Words string
	// SaidAsKey is true when Words says Which by its key, because it has
	// no title yet: every pool, until the pool lane gives a pool one
	// (rpg-project#2079, #1947), and a slot or capacity with no nouns.
	SaidAsKey bool
}

// Shortfall is the gate's check asked without paying: the first entry
// this ledger cannot pay of this price, and short true; short false when
// it can pay. It writes
// nothing. It is the one place a shortfall is decided and worded: [Pay]
// and [CanPay] ask it, so a host that shows why a price cannot be paid
// shows what Pay would refuse with.
//
// The first entry, in a fixed order: no turn, then slots (action, bonus
// action, reaction), then capacities, pools and requirements, each by key.
// A requirement is read only once every cost could be paid.
//
// Errors: a nil ledger, or a profile that does not validate: a price that
// cannot be asked about is not short of anything. A nil profile is free.
func Shortfall(l Ledger, p *SpendProfile) (Short, bool, error) {
	if l == nil {
		return Short{}, false, rpgerr.New(rpgerr.CodeNil, "no ledger to pay from")
	}
	if p == nil {
		return Short{}, false, nil
	}
	if err := p.Validate(); err != nil {
		return Short{}, false, err
	}
	if p.movesNothing() {
		return Short{}, false, nil
	}
	// A turn is asked for only when the price touches the turn. Coin, ki, an
	// item's charge are kept by the payer or a second budget and are paid with
	// no economy at all; the amounts below are still checked.
	if !l.InCombat() && !p.namesOnlyPools() {
		return Short{Kind: ShortTurn, Words: "no action economy to pay from: not in combat"}, true, nil
	}

	for _, slot := range slotOrder {
		if owed, left := p.Slots[slot], l.SlotsLeft(slot); left < owed {
			return slotShort(slot, owed, left), true, nil
		}
	}
	for _, slot := range sortedKeys(p.Slots) {
		if !slices.Contains(slotOrder, slot) {
			return slotShort(slot, p.Slots[slot], l.SlotsLeft(slot)), true, nil
		}
	}
	// A price may spend what the same price banks (rpg-project#2060): the
	// Attack action's first swing spends an attack its own action banks, so
	// what it banks of a key counts beside what is left of it.
	for _, key := range sortedKeys(p.Capacity) {
		if owed, left := p.Capacity[key], l.CapacityLeft(key)+p.Grants[key]; left < owed {
			return capacityShort(key, owed, left), true, nil
		}
	}
	for _, key := range sortedKeys(p.Pools) {
		if owed, left := p.Pools[key], l.PoolLeft(key); left < owed {
			return poolShort(key, owed, left), true, nil
		}
	}
	// Requirements are read against the same state the costs were, before
	// anything is spent. A precondition asks what was true when the action was
	// declared, not what is left after paying for it.
	for _, key := range sortedKeys(p.Requires) {
		if owed, present := p.Requires[key], l.CapacityLeft(key); present < owed {
			return requirementShort(key, owed, present), true, nil
		}
	}
	return Short{}, false, nil
}

// refusal is the error [Pay] refuses a short price with: the shortfall's
// words, under a code by its kind.
func (s Short) refusal() error {
	switch s.Kind {
	case ShortTurn:
		return rpgerr.New(rpgerr.CodeInvalidState, s.Words)
	case ShortRequirement:
		return rpgerr.New(rpgerr.CodePrerequisiteNotMet, s.Words)
	default:
		return rpgerr.New(rpgerr.CodeResourceExhausted, s.Words)
	}
}

// slotShort is a turn slot running short, in a player's words from the
// slot's own nouns ([slotWords]): "no bonus action left", "2 actions
// needed, 1 left". A slot with no words is said as itself; validation
// admits only the three that have them.
func slotShort(slot coreCombat.ActionType, owed, left int) Short {
	short := Short{Kind: ShortSlot, Which: string(slot), Owed: owed, Left: left}
	if words, ok := slotWords[slot]; ok {
		short.Words = shortfallWords(words, owed, left)
	} else {
		short.Words, short.SaidAsKey = keyWords(string(slot), owed, left, "left"), true
	}
	return short
}

// capacityShort is a capacity running short, in a player's words from the
// capacity's own nouns: "no flurry strike left", "2 flurry strikes needed,
// 1 left", "15 feet of movement needed, 10 left". A key with no words is
// said as itself.
func capacityShort(key CapacityType, owed, left int) Short {
	short := Short{Kind: ShortCapacity, Which: string(key), Owed: owed, Left: left}
	noun := capacity.Nouns(key)[0]
	switch {
	case noun == "":
		short.Words, short.SaidAsKey = keyWords(string(key), owed, left, "left"), true
	case owed == 1 && left <= 0:
		short.Words = "no " + noun + " left"
	default:
		short.Words = fmt.Sprintf("%s needed, %d left", capacity.Words(key, owed), left)
	}
	return short
}

// poolShort is a pool running short, said by its key: "ki: 1 needed, 0
// left". A pool has no title the gate can read; its noun is the pool
// lane's (rpg-project#2079), and coin's words with it (#1947).
func poolShort(key coreResources.ResourceKey, owed, left int) Short {
	return Short{
		Kind: ShortPool, Which: string(key), Owed: owed, Left: left,
		Words: keyWords(string(key), owed, left, "left"), SaidAsKey: true,
	}
}

// requirementShort is a requirement not met, in words from the capacity's
// nouns: "no Attack action taken yet" when one is needed and none is
// present, else "needs 2 attacks this turn, 1 so far" ("needs 2 Attack
// actions taken this turn, 0 so far"). A key with no words is said
// as itself.
func requirementShort(key CapacityType, owed, present int) Short {
	short := Short{Kind: ShortRequirement, Which: string(key), Owed: owed, Left: present}
	noun := capacity.Nouns(key)[0]
	switch {
	case noun == "":
		short.Words, short.SaidAsKey = keyWords(string(key), owed, present, "present"), true
	case owed == 1 && present <= 0:
		short.Words = "no " + noun + " yet"
	default:
		short.Words = fmt.Sprintf("needs %s this turn, %d so far", capacity.Words(key, owed), present)
	}
	return short
}

// keyWords is a shortfall said by its key: "ki: 1 needed, 0 left".
func keyWords(key string, owed, have int, state string) string {
	return fmt.Sprintf("%s: %d needed, %d %s", key, owed, have, state)
}

// sortedKeys is m's keys in order.
func sortedKeys[K ~string, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
