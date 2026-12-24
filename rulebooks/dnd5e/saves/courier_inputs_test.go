// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package saves

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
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

func (s *SavingThrowTestSuite) courierInput() *SavingThrowInput {
	return s.withSources(&SavingThrowInput{
		Roller: s.mockRoller, EventBus: s.bus, SaverID: "hero",
		Ability: abilities.DEX, DC: 15, Modifier: 2,
	})
}

// No subscriber is on the bus: advantage and a bonus arrive only as inputs.
func (s *SavingThrowTestSuite) TestTheCallersAdvantageAndBonusReachTheRollWithNoSubscriber() {
	s.mockRoller.EXPECT().RollN(s.ctx, 2, 20).Return([]int{6, 11}, nil)
	in := s.courierInput()
	in.Granted = []dnd5eEvents.RollSource{heldStatus("dodging")}
	in.Bonuses = []dnd5eEvents.SaveBonusSource{{
		SaveModifierSource: dnd5eEvents.SaveModifierSource{
			Name: "blessed", SourceType: "status", EntityID: "hero",
			SourceRef: heldStatus("blessed").Ref,
		},
		Bonus: 2,
	}}

	result, err := MakeSavingThrow(s.ctx, in)
	s.Require().NoError(err)

	s.Equal(11, result.Roll)
	s.Equal(15, result.Total, "11 + 2 modifier + 2 bonus")
	s.True(result.Success)
	s.Empty(result.AutoFailed)
	trace := s.d20Trace(result)
	s.Require().NotNil(trace.Keep)
	s.Equal(dnd5eEvents.KeepAdvantage, trace.Keep.Rule)
	s.Require().Len(trace.Keep.Granted, 1)
	s.Equal("dodging", trace.Keep.Granted[0].Name)
	s.Require().Len(result.BonusSources, 1)
	s.Equal("blessed", result.BonusSources[0].Name)
	s.Require().NoError(dnd5eEvents.ValidateRollCalculation(result.Calculation))
	s.Require().Len(result.Calculation.Components, 3)
	s.Equal(2, *result.Calculation.Components[2].Modifier)
}

func (s *SavingThrowTestSuite) TestAutoFailFailsWithoutChangingTheRecordedRoll() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(19, nil)
	in := s.courierInput()
	in.AutoFail = []dnd5eEvents.RollSource{heldStatus("paralyzed")}

	result, err := MakeSavingThrow(s.ctx, in)
	s.Require().NoError(err)

	s.Equal(19, result.Roll)
	s.Equal(21, result.Total, "the roll and its sum are recorded as rolled")
	s.False(result.Success, "21 meets DC 15, and still fails")
	s.Require().Len(result.AutoFailed, 1)
	s.Equal("paralyzed", result.AutoFailed[0].Name)
}

func (s *SavingThrowTestSuite) TestAnAutoFailSourceWithNoEntityIsRefusedBeforeAnyDie() {
	in := s.courierInput()
	bad := heldStatus("paralyzed")
	bad.SourceID = ""
	in.AutoFail = []dnd5eEvents.RollSource{bad}

	_, err := MakeSavingThrow(s.ctx, in)
	s.Require().Error(err)
	s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
}

// Both paths at once: the chain imposes, the caller grants; they cancel and
// the record names both, the caller's first.
func (s *SavingThrowTestSuite) TestTheCallersSourcesAndTheChainsMeet() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(9, nil)
	s.imposeSave("Restrained", refs.Conditions.Dodging(), "hero")
	in := s.courierInput()
	in.Granted = []dnd5eEvents.RollSource{heldStatus("dodging")}

	result, err := MakeSavingThrow(s.ctx, in)
	s.Require().NoError(err)

	trace := s.d20Trace(result)
	s.Require().NotNil(trace.Keep)
	s.Equal(dnd5eEvents.KeepCancelled, trace.Keep.Rule)
	s.Require().Len(trace.Keep.Granted, 1)
	s.Equal("dodging", trace.Keep.Granted[0].Name)
	s.Require().Len(trace.Keep.Imposed, 1)
	s.Equal("Restrained", trace.Keep.Imposed[0].Name)
}

func (s *SavingThrowTestSuite) TestTheCallersSourcesAreNotAliased() {
	s.mockRoller.EXPECT().Roll(s.ctx, 20).Return(19, nil)
	in := s.courierInput()
	in.AutoFail = []dnd5eEvents.RollSource{heldStatus("paralyzed")}

	result, err := MakeSavingThrow(s.ctx, in)
	s.Require().NoError(err)
	result.AutoFailed[0].Ref.ID = "changed"

	s.Equal("paralyzed", in.AutoFail[0].Ref.ID)
}
