// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// Ledger is the account an action is paid out of.
//
// Both halves of a fight's cast hold one on the sheet, and neither holds it
// the same way: a character's is persisted and reaches storage only if the
// sheet reports itself dirty, while a monster's is an [ActionEconomy] held as
// its sheet's Economy, where nil is a full turn and the first write creates the
// account (rpg-project#1131, 2026-11-26; before that a monster's was handed to
// the turn and thrown away after). The gate is not allowed to tell them apart.
// Nothing charges a monster a gated action yet — but a signature that could not
// accept one would have to be replaced rather than extended on the day they do.
//
// Every method is over state the holder already has. Nothing here takes a
// context, a bus or a repository: paying is arithmetic on a sheet the runner is
// already holding, which is what lets the gate stay somewhere a machine cannot
// reach it.
type Ledger interface {
	// InCombat reports whether there is an economy to spend from at all.
	//
	// A holder that is not in combat refuses every payment that needs a turn:
	// a slot, a counted capacity, a grant of either, a requirement. A grant
	// with nowhere to land is worse than a refusal: the caller is told the
	// action was paid for and the capacity is simply gone. A cost that names
	// only pools needs no turn and is paid in a fight or out of one (see
	// [SpendProfile]); the pools are the holder's, not the turn's.
	InCombat() bool

	// SlotsLeft reports how many of a per-turn slot remain. Only the three
	// slots a turn holds — action, bonus action, reaction — can answer;
	// anything else reports nothing left rather than unlimited, so a cost
	// keyed to it is refused instead of granted for free.
	SlotsLeft(slot coreCombat.ActionType) int

	// CapacityLeft reports how much of a keyed capacity remains. Every member
	// of [CapacityTypes] must answer, and must answer about the same state the
	// holder persists — a keyed view over a private copy is a spend that the
	// next write-back discards.
	CapacityLeft(key CapacityType) int

	// PoolLeft reports the points remaining in a keyed pool. A pool the holder
	// does not have reports zero, which refuses a cost in it; a monster with no
	// ki must not be able to pay for Flurry of Blows by not paying.
	PoolLeft(key coreResources.ResourceKey) int

	// SpendSlots debits per-turn slots. The gate calls it only after a
	// complete affordability check, so it takes no error return and must not
	// refuse — see [Pay] on why that is what makes a multi-currency debit
	// atomic.
	SpendSlots(slot coreCombat.ActionType, n int)

	// SpendCapacity debits keyed capacity, under the same contract as
	// [Ledger.SpendSlots].
	SpendCapacity(key CapacityType, n int)

	// SpendPool debits a keyed pool, under the same contract as
	// [Ledger.SpendSlots].
	SpendPool(key coreResources.ResourceKey, n int)

	// BankCapacity ADDS keyed capacity rather than assigning it, so an action
	// taken twice in one turn banks twice.
	BankCapacity(key CapacityType, n int)

	// GrantSlots ADDS per-turn slots, under the same contract as
	// [Ledger.BankCapacity]. Only the three slots a turn holds can be given;
	// the gate has already refused any other.
	GrantSlots(slot coreCombat.ActionType, n int)
}

// CanPay reports whether this ledger could pay this profile right now, without
// paying it.
//
// It is a pure read — no debit, no mark, nothing the caller has to undo — which
// is what makes it usable at a reaction moment: a wizard who has already spent
// their reaction has no Shield window to be offered, and asking must not be the
// thing that spends it. It answers from the same check [Pay] runs, so there is
// no state in which one says yes and the other refuses.
//
// A nil profile is a free action and is always payable.
func CanPay(l Ledger, p *SpendProfile) bool {
	return check(l, p) == nil
}

// Pay debits every currency the profile names, or none of them.
//
// ATOMIC IS THE POINT. The whole affordability check runs first, over every
// currency, and only then does anything move — so a bonus strike that needs a
// bonus action AND a ki point cannot take the bonus action and then discover
// there is no ki. That is why [Ledger]'s debit methods return no error: by the
// time one is called the check has already passed, and a debit that could
// refuse would put a partial payment back on the table.
//
// A refused payment is indistinguishable from one that was never attempted. On
// a character's sheet that includes the dirty flag: nothing moved, so there is
// nothing to save, and the sheet stays exactly as clean as it was found.
//
// What a profile GIVES — banked capacity and turn slots — lands after every
// charge, in the same step. A profile which charges a slot and gives the same
// slot is charged first (an action spent to surge needs an action to spend).
//
// What Pay does NOT do is decide whether the action should happen. It charges a
// price. Whether there was a target, whether the machine can run, whether the
// swing hits — all of that is somebody else's, and all of it happens after.
func Pay(l Ledger, p *SpendProfile) error {
	if err := check(l, p); err != nil {
		return err
	}

	if p == nil {
		return nil
	}

	for slot, amount := range p.Slots {
		l.SpendSlots(slot, amount)
	}
	for key, amount := range p.Capacity {
		l.SpendCapacity(key, amount)
	}
	for key, amount := range p.Pools {
		l.SpendPool(key, amount)
	}

	// Grants land last so a profile that spends and banks the same capacity —
	// a hypothetical action that trades one attack for two — nets out the same
	// way whichever order the maps happen to iterate in.
	for key, amount := range p.Grants {
		l.BankCapacity(key, amount)
	}

	// Slots given land with them, and for the same reason: a profile that
	// charges a slot and gives the same slot is charged first, so the gift
	// never pays for the price that bought it.
	for slot, amount := range p.GrantSlots {
		l.GrantSlots(slot, amount)
	}

	return nil
}

// check is the affordability question, asked in full. Both gate functions go
// through it, so they cannot drift apart, and [Pay] runs it to completion
// before touching anything.
func check(l Ledger, p *SpendProfile) error {
	if l == nil {
		return rpgerr.New(rpgerr.CodeNil, "no ledger to pay from")
	}
	if p == nil {
		return nil
	}
	if err := p.Validate(); err != nil {
		return err
	}
	if p.movesNothing() {
		return nil
	}
	// A turn is asked for only when the price touches the turn. Coin, ki, an
	// item's charge are kept by the payer or a second budget and are paid with
	// no economy at all; the amounts below are still checked.
	if !l.InCombat() && !p.namesOnlyPools() {
		return rpgerr.New(rpgerr.CodeInvalidState,
			"no action economy to pay from: not in combat")
	}

	for slot, amount := range p.Slots {
		if l.SlotsLeft(slot) < amount {
			return rpgerr.New(rpgerr.CodeResourceExhausted, slotShortfall(slot, amount, l.SlotsLeft(slot)))
		}
	}
	for key, amount := range p.Capacity {
		if left := l.CapacityLeft(key); left < amount {
			return rpgerr.New(rpgerr.CodeResourceExhausted, capacityShortfall(key, amount, left))
		}
	}
	for key, amount := range p.Pools {
		if l.PoolLeft(key) < amount {
			return rpgerr.ResourceExhaustedf("%s: %d needed, %d left",
				key, amount, l.PoolLeft(key))
		}
	}

	// Requirements are read against the same state the costs were, before
	// anything is spent. A precondition asks what was true when the action was
	// declared, not what is left after paying for it.
	for key, amount := range p.Requires {
		if l.CapacityLeft(key) < amount {
			return rpgerr.PrerequisiteNotMetf("%s: %d needed, %d present",
				key, amount, l.CapacityLeft(key))
		}
	}

	return nil
}

// slotShortfall is a turn slot running short, in a player's words from the
// slot's own nouns ([slotWords]): "no bonus action left" when one is owed
// and none is held, else the count owed and the count left ("2 actions
// needed, 1 left"). A slot with no words is said as itself; validation
// admits only the three that have them.
func slotShortfall(slot coreCombat.ActionType, owed, left int) string {
	words, ok := slotWords[slot]
	if !ok {
		return fmt.Sprintf("%s: %d needed, %d left", slot, owed, left)
	}
	return shortfallWords(words, owed, left)
}

// shortfallWords is the shortfall sentence from a singular and a plural:
// "no <one> left" when one is owed and none is held, else "<n> <many>
// needed, <left> left". It is said only of a shortfall (left below owed),
// so one owed is always "no <one> left" and the count form is always
// plural.
func shortfallWords(words [2]string, owed, left int) string {
	if owed == 1 && left <= 0 {
		return "no " + words[0] + " left"
	}
	return fmt.Sprintf("%d %s needed, %d left", owed, words[1], left)
}

// capacityShortfall is a capacity running short, in a player's words from
// the capacity's own nouns: "no flurry strike left" when one is owed and
// none is held, else the count owed and the count left ("2 flurry strikes
// needed, 1 left", "15 feet of movement needed, 10 left"). A key with no
// words is said as itself.
func capacityShortfall(key CapacityType, owed, left int) string {
	noun := capacity.Nouns(key)[0]
	if noun == "" {
		return fmt.Sprintf("%s: %d needed, %d left", key, owed, left)
	}
	if owed == 1 && left <= 0 {
		return "no " + noun + " left"
	}
	return fmt.Sprintf("%s needed, %d left", capacity.Words(key, owed), left)
}
