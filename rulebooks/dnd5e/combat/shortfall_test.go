// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// ShortfallSuite holds the gate's check asked without paying
// (rpg-project#2082): the first entry a price cannot pay, typed and in
// words, and Pay's refusal the same answer.
type ShortfallSuite struct{ suite.Suite }

func TestShortfallSuite(t *testing.T) { suite.Run(t, new(ShortfallSuite)) }

// A payable price has no shortfall, and asking wrote nothing.
func (s *ShortfallSuite) TestAPayablePriceIsShortOfNothing() {
	l := newSpyLedger()
	l.slots[coreCombat.ActionBonus] = 1
	l.pools["ki"] = 2

	_, short, err := combat.Shortfall(l, &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Pools: map[coreResources.ResourceKey]int{"ki": 1},
	})

	s.Require().NoError(err)
	s.False(short)
	s.Zero(l.writes)
}

// Each kind, typed and worded.
func (s *ShortfallSuite) TestEachKindIsTypedAndWorded() {
	cases := []struct {
		name    string
		profile *combat.SpendProfile
		want    combat.Short
	}{
		{"a slot", &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}},
			combat.Short{Kind: combat.ShortSlot, Which: "bonus_action", Owed: 1, Left: 0, Words: "no bonus action left"}},
		{"two of a slot", &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 2}},
			combat.Short{Kind: combat.ShortSlot, Which: "action", Owed: 2, Left: 0, Words: "2 actions needed, 0 left"}},
		{"a capacity", &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1}},
			combat.Short{Kind: combat.ShortCapacity, Which: "flurry_strike", Owed: 1, Left: 0, Words: "no flurry strike left"}},
		{"a pool, said by its key", &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{"ki": 1}},
			combat.Short{Kind: combat.ShortPool, Which: "ki", Owed: 1, Left: 0, Words: "ki: 1 needed, 0 left", SaidAsKey: true}},
		{"a requirement", &combat.SpendProfile{Requires: map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1}},
			combat.Short{Kind: combat.ShortRequirement, Which: "attack_action_taken", Owed: 1, Left: 0, Words: "no Attack action taken yet"}},
		{"two of a requirement", &combat.SpendProfile{Requires: map[combat.CapacityType]int{combat.CapacityAttack: 2}},
			combat.Short{Kind: combat.ShortRequirement, Which: "attack", Owed: 2, Left: 0, Words: "needs 2 attacks this turn, 0 so far"}},
		{"a requirement partly met", &combat.SpendProfile{Requires: map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 3}},
			combat.Short{Kind: combat.ShortRequirement, Which: "attack_action_taken", Owed: 3, Left: 1,
				Words: "needs 3 Attack actions taken this turn, 1 so far"}},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			l := newSpyLedger()
			if tc.want.Kind == combat.ShortRequirement {
				l.capacity[combat.CapacityType(tc.want.Which)] = tc.want.Left
			}
			short, isShort, err := combat.Shortfall(l, tc.profile)
			s.Require().NoError(err)
			s.Require().True(isShort)
			s.Equal(tc.want, short)

			payErr := combat.Pay(l, tc.profile)
			s.Require().Error(payErr)
			s.Equal(tc.want.Words, payErr.Error(), "Pay refuses in the same words")
			s.Zero(l.writes)
		})
	}
}

// Out of combat, a price that touches the turn is short of a turn.
func (s *ShortfallSuite) TestNoTurnIsAKind() {
	l := newSpyLedger()
	l.inCombat = false

	short, isShort, err := combat.Shortfall(l, &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}})

	s.Require().NoError(err)
	s.Require().True(isShort)
	s.Equal(combat.ShortTurn, short.Kind)
	s.Equal("no action economy to pay from: not in combat", short.Words)
}

// Pay's refusal carries a code by kind, so a host can branch on it.
func (s *ShortfallSuite) TestPaysRefusalCarriesACodeByKind() {
	l := newSpyLedger()
	cases := map[rpgerr.Code]*combat.SpendProfile{
		rpgerr.CodeResourceExhausted:  {Pools: map[coreResources.ResourceKey]int{"ki": 1}},
		rpgerr.CodePrerequisiteNotMet: {Requires: map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1}},
	}
	for code, profile := range cases {
		err := combat.Pay(l, profile)
		var rerr *rpgerr.Error
		s.Require().True(errors.As(err, &rerr), "%v", err)
		s.Equal(code, rerr.Code)
	}
	l.inCombat = false
	err := combat.Pay(l, &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}})
	var rerr *rpgerr.Error
	s.Require().True(errors.As(err, &rerr))
	s.Equal(rpgerr.CodeInvalidState, rerr.Code)
}

// A price short of two entries names the same one every time: slots in a
// turn's order (action, bonus action, reaction), then capacities, pools
// and requirements each by key.
func (s *ShortfallSuite) TestTheFirstShortEntryIsAlwaysTheSame() {
	profile := &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1, coreCombat.ActionBonus: 1, coreCombat.ActionStandard: 1},
		Pools: map[coreResources.ResourceKey]int{"zz": 1, "aa": 1, "mm": 1},
	}
	for range 50 {
		l := newSpyLedger()
		short, _, err := combat.Shortfall(l, profile)
		s.Require().NoError(err)
		s.Equal("action", short.Which)

		l.slots[coreCombat.ActionStandard] = 1
		short, _, _ = combat.Shortfall(l, profile)
		s.Equal("bonus_action", short.Which)

		l.slots[coreCombat.ActionBonus] = 1
		l.slots[coreCombat.ActionReaction] = 1
		short, _, _ = combat.Shortfall(l, profile)
		s.Equal("aa", short.Which)

		l.pools["aa"] = 1
		short, _, _ = combat.Shortfall(l, profile)
		s.Equal("mm", short.Which)
	}
	capacities := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{
		combat.CapacityOffHandAttack: 1, combat.CapacityAttack: 1, combat.CapacityFlurryStrike: 1,
	}}
	for range 50 {
		short, _, _ := combat.Shortfall(newSpyLedger(), capacities)
		s.Equal("attack", short.Which)
	}
}

// A price that cannot be asked about is an error, not a shortfall.
func (s *ShortfallSuite) TestAnUnaskablePriceIsAnError() {
	_, _, err := combat.Shortfall(nil, &combat.SpendProfile{})
	s.Error(err)

	_, _, err = combat.Shortfall(newSpyLedger(), &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{"lair": 1}})
	s.Error(err)

	_, short, err := combat.Shortfall(newSpyLedger(), nil)
	s.NoError(err)
	s.False(short, "a nil price is free")
}

// Between kinds the order is fixed too: a price short of every kind names
// the slot, then with the slot paid the capacity, then the pool, then the
// requirement.
func (s *ShortfallSuite) TestTheOrderBetweenKindsIsFixed() {
	profile := &combat.SpendProfile{
		Slots:    map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
		Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1},
		Pools:    map[coreResources.ResourceKey]int{"ki": 1},
		Requires: map[combat.CapacityType]int{combat.CapacityAttackActionTaken: 1},
	}
	l := newSpyLedger()
	for _, step := range []struct {
		kind combat.ShortKind
		fill func()
	}{
		{combat.ShortSlot, func() { l.slots[coreCombat.ActionBonus] = 1 }},
		{combat.ShortCapacity, func() { l.capacity[combat.CapacityFlurryStrike] = 1 }},
		{combat.ShortPool, func() { l.pools["ki"] = 1 }},
		{combat.ShortRequirement, func() { l.capacity[combat.CapacityAttackActionTaken] = 1 }},
	} {
		short, isShort, err := combat.Shortfall(l, profile)
		s.Require().NoError(err)
		s.Require().True(isShort, step.kind)
		s.Equal(step.kind, short.Kind)
		step.fill()
	}
	_, isShort, err := combat.Shortfall(l, profile)
	s.Require().NoError(err)
	s.False(isShort, "paid in full")
}
