// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package checks

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// heldStatus is a source the way the courier hands one in: a held status's
// ref, its name and the creature holding it.
func heldStatus(id string) dnd5eEvents.RollSource {
	return dnd5eEvents.RollSource{
		Ref:  &core.Ref{Module: refs.Module, Type: refs.TypeRules, ID: id},
		Name: id, Label: "status", SourceID: "hero",
	}
}

// A flat bonus and a dice bonus arrive only as inputs; no subscriber is on
// the bus.
func (s *AbilityCheckTestSuite) TestTheCallersBonusesReachTheCheckWithNoSubscriber() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(7, nil)
	s.mockRoller.EXPECT().RollN(s.ctx, 1, 4).Return([]int{3}, nil)
	in := s.stealthInput(15, 4)
	in.Bonuses = []dnd5eEvents.CheckBonusSource{{
		CheckModifierSource: dnd5eEvents.CheckModifierSource{
			Name: "focused", SourceType: "status", EntityID: "hero", SourceRef: heldStatus("focused").Ref,
		},
		Bonus: 1,
	}}
	in.Contributions = []dnd5eEvents.DiceContribution{{Source: heldStatus("guided"), Dice: "1d4"}}

	result, err := MakeAbilityCheck(s.ctx, in)
	s.Require().NoError(err)

	s.Equal(15, result.Total, "7 + 4 modifier + 1 bonus + 3 from the d4")
	s.True(result.Success)
	s.Require().Len(result.BonusSources, 1)
	s.Equal("focused", result.BonusSources[0].Name)
	s.Require().NoError(dnd5eEvents.ValidateRollCalculation(result.Calculation))
	s.Require().Len(result.Calculation.Components, 4)
	s.Equal([]int{3}, result.Calculation.Components[3].Dice.FinalRolls)
}

func (s *AbilityCheckTestSuite) TestAutoFailFailsWithoutChangingTheRecordedRoll() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(20, nil)
	in := s.stealthInput(15, 4)
	in.AutoFail = []dnd5eEvents.RollSource{heldStatus("blinded")}

	result, err := MakeAbilityCheck(s.ctx, in)
	s.Require().NoError(err)

	s.Equal(20, result.Roll)
	s.Equal(24, result.Total)
	s.False(result.Success, "24 meets DC 15, and still fails")
	s.Require().Len(result.AutoFailed, 1)
	s.Equal("blinded", result.AutoFailed[0].Name)
}

func (s *AbilityCheckTestSuite) TestInvalidCallerSourcesAreRefusedBeforeAnyDie() {
	in := s.stealthInput(15, 4)
	in.AutoFail = []dnd5eEvents.RollSource{{Name: "no ref", SourceID: "hero"}}
	_, err := MakeAbilityCheck(s.ctx, in)
	s.Require().Error(err)

	in = s.stealthInput(15, 4)
	in.Contributions = []dnd5eEvents.DiceContribution{{Source: heldStatus("guided"), Dice: "+2"}}
	_, err = MakeAbilityCheck(s.ctx, in)
	s.Require().Error(err)
}

// Both paths at once: the chain imposes, the caller grants, and they cancel;
// the caller's flat bonus still counts.
func (s *AbilityCheckTestSuite) TestTheCallersBonusAndTheChainsMeet() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(10, nil)
	s.subscribeModifier(false, "Poisoned", refs.Conditions.FightingStyleDefense(), "hero")
	in := s.stealthInput(15, 4)
	in.Granted = []dnd5eEvents.CheckModifierSource{situation("Watched")}
	in.Bonuses = []dnd5eEvents.CheckBonusSource{{
		CheckModifierSource: dnd5eEvents.CheckModifierSource{
			Name: "focused", SourceType: "status", EntityID: "hero", SourceRef: heldStatus("focused").Ref,
		},
		Bonus: 1,
	}}

	result, err := MakeAbilityCheck(s.ctx, in)
	s.Require().NoError(err)

	s.Equal(15, result.Total)
	trace := s.d20Trace(result)
	s.Require().NotNil(trace.Keep)
	s.Equal(dnd5eEvents.KeepCancelled, trace.Keep.Rule)
}
