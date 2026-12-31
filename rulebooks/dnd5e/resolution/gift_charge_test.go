// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"maps"

	coreCombatType "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// gift_charge_test.go: a description that is only its price is paid with
// exactly its price (rpg-project#2005). The gift machine holds the payment
// to what the description charges as well as what it gives, and a
// refusal says what differs. Nothing is paid when it refuses.

// dashCharging is the Dash's own cost with its charge replaced: slots and
// pools (nil: none of that kind).
func (s *ActivateStatusTestSuite) dashCharging(slots map[coreCombatType.ActionType]int, pools map[coreResources.ResourceKey]int) *combat.SpendProfile {
	own := s.dashOption(s.fixtures.monk(2)).Cost
	payment := *own
	payment.Slots, payment.Pools, payment.Grants = slots, pools, maps.Clone(own.Grants)
	return &payment
}

// refusedForItsCharge asserts payment for the monk's Dash is refused as a
// bad action saying what the description charges and what the payment
// charges, before anything is paid.
func (s *ActivateStatusTestSuite) refusedForItsCharge(payment *combat.SpendProfile, words string) {
	monk := s.fixtures.monk(2)
	monk.ActionEconomy.MovementRemaining = 30
	monk.ActionEconomy.ActionsRemaining = 1
	out, err := s.payDash(monk, payment)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), words)
	s.Nil(out, "nothing comes back to save")
	s.Equal(2, monk.Resources[resources.Ki].Current, "the ki is not spent")
	s.Equal(1, monk.ActionEconomy.BonusActionsRemaining, "nor the bonus action")
	s.Equal(1, monk.ActionEconomy.ActionsRemaining, "nor the action")
	s.Equal(30, monk.ActionEconomy.MovementRemaining, "and nothing is banked")
}

// TestAGiftPaidWithTheActionInsteadOfTheBonusActionIsRefused: the Dash
// paid with the action where it charges the bonus action would bank its
// 30 feet at the wrong price. It is refused, nothing paid, in words that
// name both charges.
func (s *ActivateStatusTestSuite) TestAGiftPaidWithTheActionInsteadOfTheBonusActionIsRefused() {
	s.refusedForItsCharge(s.dashCharging(
		map[coreCombatType.ActionType]int{coreCombatType.ActionStandard: 1},
		map[coreResources.ResourceKey]int{resources.Ki: 1},
	), "charges slots map[bonus_action:1] and its payment charges slots map[action:1]")
}

// TestAGiftPaidWithNoKiIsRefused: the Dash paid with its bonus action and
// no ki would bank its 30 feet for free of ki. It is refused, nothing paid.
func (s *ActivateStatusTestSuite) TestAGiftPaidWithNoKiIsRefused() {
	s.refusedForItsCharge(s.dashCharging(
		map[coreCombatType.ActionType]int{coreCombatType.ActionBonus: 1}, nil,
	), "charges pools map[ki:1] and its payment charges pools map[]")
}

// TestAGiftPaymentWithAZeroEntryIsRefusedInTheCostsWords: a payment naming
// an attack at 0 beside the Dash's 30 feet is no gift that differs; it is
// a price the door below refuses as malformed ("grant of 0 … is not a
// cost"), which reads as what it is, never as two equal gifts.
func (s *ActivateStatusTestSuite) TestAGiftPaymentWithAZeroEntryIsRefusedInTheCostsWords() {
	monk := s.fixtures.monk(2)
	monk.ActionEconomy.MovementRemaining = 30
	payment := s.dashPaidWith(monk, map[combat.CapacityType]int{combat.CapacityMovement: 30, combat.CapacityAttack: 0})
	out, err := s.payDash(monk, payment)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Require().ErrorIs(err, ErrBadCost, "the cost's own refusal")
	s.Contains(err.Error(), `grant of 0 for "attack" is not a cost`)
	s.NotContains(err.Error(), "gives "+dashWords+" and its payment gives "+dashWords, "never reads as a match")
	s.Nil(out)
	s.Equal(2, monk.Resources[resources.Ki].Current, "nothing is paid")
}

// TestActionSurgeIsHeldToWhatItCharges: the test surge (one use of the
// captain's pool in, one action out) paid with two uses, with a bonus
// action instead of its use, or with its use and a bonus action, is
// refused, nothing charged or given, in words naming both charges.
func (s *ActivationTestSuite) TestActionSurgeIsHeldToWhatItCharges() {
	pool := monster.PoolKey(secondWindKey)
	gives := map[coreCombatType.ActionType]int{coreCombatType.ActionStandard: 1}
	for _, tc := range []struct {
		name    string
		payment *combat.SpendProfile
		words   string
	}{
		{"two uses against one", &combat.SpendProfile{
			Pools: map[coreResources.ResourceKey]int{pool: 2}, GrantSlots: gives,
		}, "charges pools map[kit:second-wind:1] and its payment charges pools map[kit:second-wind:2]"},
		{"a bonus action instead of its use", &combat.SpendProfile{
			Slots: map[coreCombatType.ActionType]int{coreCombatType.ActionBonus: 1}, GrantSlots: gives,
		}, "charges slots map[] and its payment charges slots map[bonus_action:1]"},
		{"its use and a bonus action", &combat.SpendProfile{
			Slots: map[coreCombatType.ActionType]int{coreCombatType.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{pool: 1}, GrantSlots: gives,
		}, "charges slots map[] and its payment charges slots map[bonus_action:1]"},
	} {
		s.Run(tc.name, func() {
			data, _ := s.captain(5)
			definition := surge(pool)
			cost := s.surgeCost(definition, captainID)
			cost.Profile = tc.payment

			out, err := s.runSurgeOn(data, definition, captainID, cost)

			s.Require().ErrorIs(err, ErrBadAction)
			s.Contains(err.Error(), tc.words)
			s.Nil(out)
			s.Equal(1, data.Left[secondWindKey], "nothing was charged")
			s.Equal(1, data.SlotsLeft(coreCombatType.ActionStandard), "nothing was given")
		})
	}
}

// TestAGiftPaidWithMoreThanItChargesIsRefused: the Dash's own cost with a
// banked attack spent beside it, or with an attack it requires, charges
// what the Dash does not. Each is refused, nothing paid.
func (s *ActivateStatusTestSuite) TestAGiftPaidWithMoreThanItChargesIsRefused() {
	spending := s.dashPaidWith(s.fixtures.monk(2), s.dashOption(s.fixtures.monk(2)).Cost.Grants)
	spending.Capacity = map[combat.CapacityType]int{combat.CapacityAttack: 1}
	s.refusedForItsCharge(spending, "charges capacity map[] and its payment charges capacity map[attack:1]")

	requiring := s.dashPaidWith(s.fixtures.monk(2), s.dashOption(s.fixtures.monk(2)).Cost.Grants)
	requiring.Requires = map[combat.CapacityType]int{combat.CapacityAttack: 1}
	s.refusedForItsCharge(requiring, "charges requirements map[] and its payment charges requirements map[attack:1]")
}
