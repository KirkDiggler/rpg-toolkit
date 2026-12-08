// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// spyLedger is a ledger that counts writes, so "a refused payment changed
// nothing" can be asserted as NOTHING WAS WRITTEN rather than inferred from a
// state comparison that a compensating pair of writes would pass.
type spyLedger struct {
	inCombat bool
	slots    map[coreCombat.ActionType]int
	capacity map[combat.CapacityType]int
	pools    map[coreResources.ResourceKey]int

	writes int
	order  []string
}

func newSpyLedger() *spyLedger {
	return &spyLedger{
		inCombat: true,
		slots:    map[coreCombat.ActionType]int{},
		capacity: map[combat.CapacityType]int{},
		pools:    map[coreResources.ResourceKey]int{},
	}
}

func (l *spyLedger) InCombat() bool { return l.inCombat }

func (l *spyLedger) SlotsLeft(slot coreCombat.ActionType) int { return l.slots[slot] }

func (l *spyLedger) CapacityLeft(key combat.CapacityType) int { return l.capacity[key] }

func (l *spyLedger) PoolLeft(key coreResources.ResourceKey) int { return l.pools[key] }

func (l *spyLedger) SpendSlots(slot coreCombat.ActionType, n int) {
	l.writes++
	l.slots[slot] -= n
}

func (l *spyLedger) SpendCapacity(key combat.CapacityType, n int) {
	l.writes++
	l.capacity[key] -= n
}

func (l *spyLedger) SpendPool(key coreResources.ResourceKey, n int) {
	l.writes++
	l.order = append(l.order, "pool:"+string(key))
	l.pools[key] -= n
}

func (l *spyLedger) BankCapacity(key combat.CapacityType, n int) {
	l.writes++
	l.capacity[key] += n
}

func (l *spyLedger) GrantSlots(slot coreCombat.ActionType, n int) {
	l.writes++
	l.slots[slot] += n
	l.order = append(l.order, "grant:"+string(slot))
}

// GateTestSuite pins the gate's two pure functions: what they read, what they
// write, and — the property the whole slice turns on — that a refused payment
// is indistinguishable from one that was never attempted.
type GateTestSuite struct {
	suite.Suite
}

func TestGateSuite(t *testing.T) {
	suite.Run(t, new(GateTestSuite))
}

// mixed is a profile that costs three different currencies at once. Nothing in
// v1 compiles one — it is what the ki-spending monk's bonus strike will be —
// and it exists here because atomicity is only observable across currencies.
func (s *GateTestSuite) mixed() *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1},
		Pools:    map[coreResources.ResourceKey]int{"ki": 2},
	}
}

// A payment that cannot be met in one currency spends nothing in the others.
// The pool is short by one; the slot and the capacity are both affordable and
// both must survive untouched.
func (s *GateTestSuite) TestPayIsAtomicAcrossCurrencies() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionBonus] = 1
	ledger.capacity[combat.CapacityFlurryStrike] = 1
	ledger.pools["ki"] = 1

	s.False(combat.CanPay(ledger, s.mixed()))

	err := combat.Pay(ledger, s.mixed())
	s.Require().Error(err)

	s.Zero(ledger.writes, "a refused payment must not write")
	s.Equal(1, ledger.slots[coreCombat.ActionBonus])
	s.Equal(1, ledger.capacity[combat.CapacityFlurryStrike])
	s.Equal(1, ledger.pools["ki"])
}

// The affordable case debits every currency exactly once.
func (s *GateTestSuite) TestPayDebitsEveryCurrency() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionBonus] = 1
	ledger.capacity[combat.CapacityFlurryStrike] = 3
	ledger.pools["ki"] = 3

	s.True(combat.CanPay(ledger, s.mixed()))
	s.Require().NoError(combat.Pay(ledger, s.mixed()))

	s.Equal(0, ledger.slots[coreCombat.ActionBonus])
	s.Equal(2, ledger.capacity[combat.CapacityFlurryStrike])
	s.Equal(1, ledger.pools["ki"])
}

// CanPay is a read. Asking whether an action is affordable must never be the
// reason it stops being affordable.
func (s *GateTestSuite) TestCanPayWritesNothing() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionBonus] = 1
	ledger.capacity[combat.CapacityFlurryStrike] = 1
	ledger.pools["ki"] = 2

	s.True(combat.CanPay(ledger, s.mixed()))
	s.True(combat.CanPay(ledger, s.mixed()))

	s.Zero(ledger.writes)
	s.Equal(1, ledger.slots[coreCombat.ActionBonus])
	s.Equal(1, ledger.capacity[combat.CapacityFlurryStrike])
	s.Equal(2, ledger.pools["ki"])
}

// Banked capacity is added to what is already there, not assigned over it: a
// second Attack action in one turn (Action Surge) banks more attacks rather
// than resetting the bank to the same number.
func (s *GateTestSuite) TestGrantsBankOnTopOfWhatIsThere() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionStandard] = 2
	ledger.capacity[combat.CapacityAttack] = 1

	profile := &combat.SpendProfile{
		Slots:  map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Grants: map[combat.CapacityType]int{combat.CapacityAttack: 2},
	}

	s.Require().NoError(combat.Pay(ledger, profile))
	s.Equal(3, ledger.capacity[combat.CapacityAttack])
	s.Equal(1, ledger.slots[coreCombat.ActionStandard])
}

// A requirement is read and never debited. This is the monk's shape — the
// bonus strike needs the Attack action to have happened, and needs it to still
// be there afterwards for the second strike.
func (s *GateTestSuite) TestRequirementsAreCheckedAndNotSpent() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionBonus] = 1
	ledger.capacity[combat.CapacityAttack] = 1

	profile := &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}

	s.True(combat.CanPay(ledger, profile))
	s.Require().NoError(combat.Pay(ledger, profile))

	s.Equal(0, ledger.slots[coreCombat.ActionBonus])
	s.Equal(1, ledger.capacity[combat.CapacityAttack], "a requirement is not a cost")
}

// An unmet requirement refuses the whole payment, and refuses it the same way
// an unaffordable cost does: nothing written.
func (s *GateTestSuite) TestUnmetRequirementRefusesAndWritesNothing() {
	ledger := newSpyLedger()
	ledger.slots[coreCombat.ActionBonus] = 1

	profile := &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}

	s.False(combat.CanPay(ledger, profile))
	s.Require().Error(combat.Pay(ledger, profile))
	s.Zero(ledger.writes)
	s.Equal(1, ledger.slots[coreCombat.ActionBonus])
}

// A free action is a nil cost — the doc's own phrasing. It is always payable
// and moves nothing.
func (s *GateTestSuite) TestNilProfileIsFree() {
	ledger := newSpyLedger()

	s.True(combat.CanPay(ledger, nil))
	s.Require().NoError(combat.Pay(ledger, nil))
	s.Zero(ledger.writes)
}

// A profile that moves nothing is payable by anyone, in combat or out. There
// is nothing to take and nowhere for it to fail to land, so refusing it would
// mean a free action needs a turn to happen in.
func (s *GateTestSuite) TestAProfileThatMovesNothingIsPayableOutOfCombat() {
	ledger := newSpyLedger()
	ledger.inCombat = false

	s.True(combat.CanPay(ledger, &combat.SpendProfile{}))
	s.Require().NoError(combat.Pay(ledger, &combat.SpendProfile{}))

	s.True(combat.CanPay(ledger, nil))
	s.Require().NoError(combat.Pay(ledger, nil))

	s.Zero(ledger.writes)
}

// No ledger, no payment — including for a free action. A caller that reached
// the gate without an actor is a caller with a bug, and answering "yes, that
// was free" would hide it.
func (s *GateTestSuite) TestWithoutALedgerNothingIsPayable() {
	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
	}

	s.False(combat.CanPay(nil, profile))
	s.Require().Error(combat.Pay(nil, profile))

	s.False(combat.CanPay(nil, nil))
	s.Require().Error(combat.Pay(nil, nil))
}

// A ledger that is not in combat has no economy to spend from, and that has to
// refuse even a profile that only GRANTS — otherwise the grant lands nowhere
// and the caller is told it succeeded.
func (s *GateTestSuite) TestNotInCombatPaysNothing() {
	ledger := newSpyLedger()
	ledger.inCombat = false

	profile := &combat.SpendProfile{
		Grants: map[combat.CapacityType]int{combat.CapacityAttack: 2},
	}

	s.False(combat.CanPay(ledger, profile))
	s.Require().Error(combat.Pay(ledger, profile))
	s.Zero(ledger.writes)
}

// A malformed profile is refused rather than partly honoured. Each of these
// names a cost the ledger has no way to charge, and silently charging nothing
// is how an action becomes free by accident.
func (s *GateTestSuite) TestMalformedProfilesAreRefused() {
	rich := func() *spyLedger {
		l := newSpyLedger()
		l.slots[coreCombat.ActionStandard] = 9
		l.slots[coreCombat.ActionBonus] = 9
		l.capacity[combat.CapacityAttack] = 9
		l.pools["ki"] = 9
		return l
	}

	cases := map[string]*combat.SpendProfile{
		"capacity keyed to none": {
			Capacity: map[combat.CapacityType]int{combat.CapacityNone: 1},
		},
		"grant keyed to none": {
			Grants: map[combat.CapacityType]int{combat.CapacityNone: 1},
		},
		"requirement keyed to none": {
			Requires: map[combat.CapacityType]int{combat.CapacityNone: 1},
		},
		"capacity outside the vocabulary": {
			Capacity: map[combat.CapacityType]int{combat.CapacityType("arcane_recovery_die"): 1},
		},
		"grant outside the vocabulary": {
			Grants: map[combat.CapacityType]int{combat.CapacityType("arcane_recovery_die"): 1},
		},
		"slot keyed to free": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionFree: 1},
		},
		"slot keyed to movement": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionMovement: 1},
		},
		"pool with no key": {
			Pools: map[coreResources.ResourceKey]int{"": 1},
		},
		"zero slot cost": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 0},
		},
		"zero capacity cost": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 0},
		},
		"zero grant": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: 0},
		},
		"zero requirement": {
			Requires: map[combat.CapacityType]int{combat.CapacityAttack: 0},
		},
		"zero pool cost": {
			Pools: map[coreResources.ResourceKey]int{"ki": 0},
		},
		"negative requirement": {
			Requires: map[combat.CapacityType]int{combat.CapacityAttack: -1},
		},
		"negative capacity cost": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: -1},
		},
		"negative grant": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: -1},
		},
		"negative pool cost": {
			Pools: map[coreResources.ResourceKey]int{"ki": -1},
		},
	}

	for name, profile := range cases {
		s.Run(name, func() {
			ledger := rich()
			s.False(combat.CanPay(ledger, profile))
			s.Require().Error(combat.Pay(ledger, profile))
			s.Zero(ledger.writes)
		})
	}
}

// CanPay and Pay answer from the same check, so there is no state in which one
// says yes and the other refuses.
func (s *GateTestSuite) TestCanPayAndPayAgree() {
	for available := 0; available <= 2; available++ {
		ledger := newSpyLedger()
		ledger.slots[coreCombat.ActionStandard] = available

		profile := &combat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		}

		can := combat.CanPay(ledger, profile)
		err := combat.Pay(ledger, profile)
		s.Equal(can, err == nil, "available=%d", available)
	}
}

// A cost that names only pools is kept by the sheet, an item or a game, not by
// a turn, so it is paid whether or not the payer is in a fight.
func (s *GateTestSuite) TestAPoolOnlyCostIsPaidOutOfCombat() {
	ledger := newSpyLedger()
	ledger.inCombat = false
	ledger.pools[combat.CoinPool] = 20
	profile := &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 20},
	}

	s.True(combat.CanPay(ledger, profile))
	s.Zero(ledger.writes, "asking spends nothing")

	s.Require().NoError(combat.Pay(ledger, profile))
	s.Equal(0, ledger.pools[combat.CoinPool])
	s.Equal(1, ledger.writes)
}

// Out of a fight the pool amounts are still checked: short of coin is refused
// for the amount, not for the turn.
func (s *GateTestSuite) TestAPoolOnlyCostOutOfCombatIsRefusedForTheAmount() {
	ledger := newSpyLedger()
	ledger.inCombat = false
	ledger.pools[combat.CoinPool] = 10
	profile := &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 20},
	}

	s.False(combat.CanPay(ledger, profile))
	err := combat.Pay(ledger, profile)
	s.Require().Error(err)
	s.True(rpgerr.IsResourceExhausted(err), "the reason is the amount: %v", err)
	s.Contains(err.Error(), "coin")
	s.Contains(err.Error(), "20 needed")
	s.Contains(err.Error(), "10 left")
	s.NotContains(err.Error(), "not in combat")
	s.Equal(10, ledger.pools[combat.CoinPool])
	s.Zero(ledger.writes)
}

// A pool-only cost against a second budget is paid out of combat too, and the
// budget is what is debited.
func (s *GateTestSuite) TestABudgetOnlyCostIsPaidOutOfCombat() {
	base := newSpyLedger()
	base.inCombat = false
	source := newSpySource()
	source.pools["palm-uses"] = 2
	profile := &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{"palm-uses": 1},
	}

	s.True(combat.CanPay(combat.WithPools(base, source), profile))
	s.Require().NoError(combat.Pay(combat.WithPools(base, source), profile))

	s.Equal(1, source.pools["palm-uses"])
	s.Equal(1, source.writes)
	s.Zero(base.writes, "the payer's own sheet is untouched")
}

// turnTouchingCosts is every way a cost can touch the turn. A pool in the same
// cost does not make it payable out of a fight: the whole cost is refused and
// the pool is not spent.
func turnTouchingCosts() map[string]*combat.SpendProfile {
	coin := map[coreResources.ResourceKey]int{combat.CoinPool: 1}
	return map[string]*combat.SpendProfile{
		"an action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		},
		"a bonus action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		},
		"a reaction": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1},
		},
		"an attack": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		},
		"movement": {
			Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 5},
		},
		"a capacity grant": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		},
		"a slot grant": {
			GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		},
		"a requirement": {
			Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
		},
		"a pool with an action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
			Pools: coin,
		},
		"a pool with a bonus action": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: coin,
		},
		"a pool with a reaction": {
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1},
			Pools: coin,
		},
		"a pool with an attack": {
			Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Pools:    coin,
		},
		"a pool with a capacity grant": {
			Grants: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Pools:  coin,
		},
		"a pool with a slot grant": {
			GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
			Pools:      coin,
		},
		"a pool with a requirement": {
			Requires: map[combat.CapacityType]int{combat.CapacityAttack: 1},
			Pools:    coin,
		},
	}
}

// richLedger can afford every one of turnTouchingCosts, so a refusal is about
// the turn and nothing else.
func richLedger(inCombat bool) *spyLedger {
	l := newSpyLedger()
	l.inCombat = inCombat
	l.slots[coreCombat.ActionStandard] = 2
	l.slots[coreCombat.ActionBonus] = 2
	l.slots[coreCombat.ActionReaction] = 2
	l.capacity[combat.CapacityAttack] = 2
	l.capacity[combat.CapacityMovement] = 30
	l.pools[combat.CoinPool] = 5
	return l
}

func (s *GateTestSuite) TestACostThatTouchesTheTurnIsRefusedOutOfCombatAndNothingIsSpent() {
	for name, profile := range turnTouchingCosts() {
		ledger := richLedger(false)

		s.Falsef(combat.CanPay(ledger, profile), "%s", name)
		err := combat.Pay(ledger, profile)
		s.Require().Errorf(err, "%s", name)
		s.Truef(rpgerr.GetCode(err) == rpgerr.CodeInvalidState, "%s: %v", name, err)
		s.Containsf(err.Error(), "not in combat", "%s", name)
		s.Zerof(ledger.writes, "%s", name)
		s.Equalf(5, ledger.pools[combat.CoinPool], "%s: the pool is not spent", name)
	}
}

// The same costs, in a fight, are paid as they always were.
func (s *GateTestSuite) TestACostThatTouchesTheTurnIsPaidInCombat() {
	for name, profile := range turnTouchingCosts() {
		ledger := richLedger(true)

		s.Truef(combat.CanPay(ledger, profile), "%s", name)
		s.Require().NoErrorf(combat.Pay(ledger, profile), "%s", name)
	}
}

// A pool-only cost is paid in a fight too: the rule widens who may pay, it
// does not move the payment.
func (s *GateTestSuite) TestAPoolOnlyCostIsPaidInCombat() {
	ledger := richLedger(true)
	profile := &combat.SpendProfile{
		Pools: map[coreResources.ResourceKey]int{combat.CoinPool: 2},
	}

	s.Require().NoError(combat.Pay(ledger, profile))
	s.Equal(3, ledger.pools[combat.CoinPool])
}
