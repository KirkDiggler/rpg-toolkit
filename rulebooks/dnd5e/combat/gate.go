// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"fmt"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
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
// no state in which one says yes and the other refuses, but one: a price
// still measured in speeds ([SpendProfile.GrantsInSpeeds]) is payable here
// and refused by Pay until whoever prices the spend fills it
// ([SpendProfile.AtSpeed]), because what a price banks never decides
// whether it can be paid.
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
// charge, in the same step. A capacity the profile both spends and banks is
// paid from the same payment's grant first (rpg-project#2060): the
// Attack action's first swing spends an attack its own action banks, and
// only the difference is written. A profile which charges a slot and gives the same
// slot is charged first (an action spent to surge needs an action to spend).
//
// A price that still banks capacity measured in speeds
// ([SpendProfile.GrantsInSpeeds]) is refused, before anything moves: its
// payer's speed was never filled in ([SpendProfile.AtSpeed]), and paying it
// would bank nothing for something. [CanPay] still answers for it, because
// whether a price can be paid does not depend on what it banks.
//
// What Pay does NOT do is decide whether the action should happen. It charges a
// price. Whether there was a target, whether the machine can run, whether the
// swing hits — all of that is somebody else's, and all of it happens after.
func Pay(l Ledger, p *SpendProfile) error {
	if err := check(l, p); err != nil {
		return err
	}
	if p != nil && len(p.GrantsInSpeeds) > 0 {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"the price banks %s, measured in a speed nobody filled: price the spend with its payer's speed (SpendProfile.AtSpeed)",
			GrantedWords(&SpendProfile{GrantsInSpeeds: p.GrantsInSpeeds}))
	}

	if p == nil {
		return nil
	}

	for slot, amount := range p.Slots {
		l.SpendSlots(slot, amount)
	}
	// A key the price both spends and banks is netted here, at the door, so
	// the price can say both (rpg-project#2060: the first swing spends an
	// attack) and the ledger is written once, with the difference.
	for key, amount := range p.Capacity {
		if spent := amount - min(amount, p.Grants[key]); spent > 0 {
			l.SpendCapacity(key, spent)
		}
	}
	for key, amount := range p.Pools {
		l.SpendPool(key, amount)
	}

	// Grants land last. A key the price also spends lands only what is left
	// of the grant after the spend, the other half of the netting above.
	for key, amount := range p.Grants {
		if banked := amount - min(amount, p.Capacity[key]); banked > 0 {
			l.BankCapacity(key, banked)
		}
	}

	// Slots given land with them, and for the same reason: a profile that
	// charges a slot and gives the same slot is charged first, so the gift
	// never pays for the price that bought it.
	for slot, amount := range p.GrantSlots {
		l.GrantSlots(slot, amount)
	}

	return nil
}

// check is the affordability question, asked in full: [Shortfall], with a
// short price as [Pay]'s refusal. Both gate functions go through it, so
// they cannot drift apart, and Pay runs it to completion before touching
// anything.
func check(l Ledger, p *SpendProfile) error {
	short, isShort, err := Shortfall(l, p)
	if err != nil {
		return err
	}
	if isShort {
		return short.refusal()
	}
	return nil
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
