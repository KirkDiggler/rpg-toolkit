// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// swingOnEmpty is the Attack action's first swing as one price
// (rpg-project#2060): the action, one attack spent, and the action's two
// attacks banked by the same payment.
func swingOnEmpty() *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 2, combat.CapacityAttackActionTaken: 1},
	}
}

// Catches a gate that counts only the bank when a price spends what the
// same price banks: the first swing spends an attack its own Attack action
// banks, so it is payable from an empty bank (rpg-project#2060).
func (s *GateTestSuite) TestAPriceMaySpendWhatTheSamePriceBanks() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 1

	s.True(combat.CanPay(ledger, swingOnEmpty()))
	_, short, err := combat.Shortfall(ledger, swingOnEmpty())
	s.Require().NoError(err)
	s.False(short)
}

// Catches a gate that charges the spent attack twice, or banks the whole
// grant on top of it: paid, the bank ends where a netted price ended it,
// one attack left of two, and the attack itself is written once, as the
// banking of what is left (the price nets at the door, not in the price).
func (s *GateTestSuite) TestAPriceThatSpendsWhatItBanksEndsWithTheDifference() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 1

	s.Require().NoError(combat.Pay(ledger, swingOnEmpty()))

	s.Equal(1, ledger.capacity[combat.CapacityAttack], "two banked, one spent")
	s.Equal(1, ledger.capacity[combat.CapacityAttackActionTaken])
	s.Equal(0, ledger.slots[coreCombat.ActionStandard])
	s.Equal(3, ledger.writes, "the action, the attack's difference, the record: one write each")
}

// Catches a price whose spend and bank cancel still touching the bank: a
// level-1 fighter's first swing spends the one attack it banks, and the
// attack is not written at all, as before.
func (s *GateTestSuite) TestASpendTheSamePriceBanksWhollyTouchesNothing() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 1
	price := swingOnEmpty()
	price.Grants[combat.CapacityAttack] = 1

	s.Require().NoError(combat.Pay(ledger, price))

	_, written := ledger.capacity[combat.CapacityAttack]
	s.False(written, "nothing left over, nothing written")
	s.Equal(2, ledger.writes, "the action and the record")
}

// Catches a gate that lets a price spend more than the bank and the same
// price's grant together: two attacks spent against one banked by the price
// and none held is short, in the bank's words, and nothing moves.
func (s *GateTestSuite) TestAPriceCannotSpendMoreThanItAndTheBankHold() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 1
	price := swingOnEmpty()
	price.Capacity[combat.CapacityAttack] = 3

	s.False(combat.CanPay(ledger, price))
	err := combat.Pay(ledger, price)
	s.Require().EqualError(err, "3 attacks needed, 2 left")
	s.Zero(ledger.writes)
}

// Catches a spend counted against a grant of another key: the grant of the
// record does not pay for an attack.
func (s *GateTestSuite) TestAGrantPaysOnlyForItsOwnKey() {
	ledger := newSpyLedger()
	price := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityOffHandAttack: 1},
	}

	s.False(combat.CanPay(ledger, price))
}

// Catches a gate that credits one key's grant to every capacity (the
// mutant that survived rpg-toolkit#3285's review): an off-hand attack
// spent against a price that banks only an attack, from an empty bank, is
// short; the attack grant pays for attacks alone.
func (s *GateTestSuite) TestAnAttackGrantPaysForNoOtherCapacity() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 1
	price := &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityOffHandAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}

	s.False(combat.CanPay(ledger, price))
	s.Require().EqualError(combat.Pay(ledger, price), "no off-hand attack left")
	s.Zero(ledger.writes)
}

// Catches a price that pays a spend wholly from its own grant and charges
// nothing else (rpg-toolkit#3285's review): payable from an empty bank, it
// would write nothing and still say it spent. Such a price is refused as
// malformed, at Validate, before anything is asked of a ledger; the first
// swing, which also charges the action, is a price.
func (s *GateTestSuite) TestAPriceThatSpendsOnlyWhatItBanksIsNotAPrice() {
	for name, price := range map[string]*combat.SpendProfile{
		"spends what it banks": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
		},
		"spends less than it banks": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 2, combat.CapacityAttackActionTaken: 1},
		},
	} {
		err := price.Validate()
		s.Require().Error(err, name)
		s.Contains(err.Error(), "charges nothing else", name)

		ledger := newSpyLedger()
		s.False(combat.CanPay(ledger, price), name)
		s.Require().Error(combat.Pay(ledger, price), name)
		s.Zero(ledger.writes, name)
	}

	s.Require().NoError(swingOnEmpty().Validate(), "the first swing charges the action beside it")
	beyond := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 2},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}
	s.Require().NoError(beyond.Validate(), "a spend beyond its own grant charges the bank")
	withPool := &combat.SpendProfile{
		Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Grants:   map[combat.CapacityType]int{combat.CapacityAttack: 1},
		Pools:    map[coreResources.ResourceKey]int{"ki": 1},
	}
	s.Require().NoError(withPool.Validate(), "a pool is a charge")
}
