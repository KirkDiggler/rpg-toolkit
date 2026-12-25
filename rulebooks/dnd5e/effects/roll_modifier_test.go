// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"encoding/json"

	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

func (s *partsSuite) TestRollModifierKeepsSaverAndOutgoingActorDistinct() {
	input := partInput("dice", dndfx.KindRollModifier, `{"dice":"1d4","group":"bless","rolls":["attack","saving_throw"]}`)
	input.Declaration.OnTerminal = fx.EndPart
	input.HolderID = "holder"
	part := s.bind(input)
	composed, err := fx.Compose(part.Compose)
	s.Require().NoError(err)
	bound := composed.CurrentOutputs()[0]
	frame := attackFrame(0)
	frame.Action.Roll = contributions.Known(contributions.RollKindSavingThrow)
	answer, err := dndfx.Assess(&dndfx.AssessInput{Query: dndfx.Query{Action: &frame}, Output: bound, Origin: input.Origin, DisplayName: input.DisplayName})
	s.Require().NoError(err)
	s.Equal(contributions.StateDoesNotApply, answer.Effect.State, "casting a save-shaped action is not making its saving throw")
	answer, err = dndfx.Assess(&dndfx.AssessInput{Query: dndfx.Query{Roll: &dndfx.RollQuery{MemberID: "other", Kind: contributions.RollKindSavingThrow}}, Output: bound, Origin: input.Origin, DisplayName: input.DisplayName})
	s.Require().NoError(err)
	s.Equal(contributions.StateDoesNotApply, answer.Effect.State)
	rows, err := composed.Rows(dndfx.Query{Roll: &dndfx.RollQuery{MemberID: "holder", Kind: contributions.RollKindSavingThrow}})
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Require().NotNil(rows[0].Amount)
	s.Equal("1d4", rows[0].Amount.Dice)
	s.Nil(rows[0].Amount.Scalar)
}

func (s *partsSuite) TestRollModifierRefusesMalformedBindingsAndInspectsCurrentState() {
	input := partInput("dice", dndfx.KindRollModifier, `{"dice":"1d4","group":"bless","rolls":["attack"]}`)
	input.Declaration.OnTerminal = fx.EndPart
	part := s.bind(input)
	composed, err := fx.Compose(part.Compose)
	s.Require().NoError(err)
	info, err := dndfx.InspectPart(&dndfx.InspectPartInput{Declaration: input.Declaration, Snapshot: composed.Snapshot()})
	s.Require().NoError(err)
	s.False(info.Concentration)
	s.Nil(info.Duration)
	for _, params := range []string{
		`{"dice":"bad","group":"bless","rolls":["attack"]}`,
		`{"dice":"1d4","group":"","rolls":["attack"]}`,
		`{"dice":"1d4","group":"bless","rolls":[]}`,
		`{"dice":"1d4","group":"bless","rolls":["attack","attack"]}`,
		`{"dice":"1d4","group":"bless","rolls":["damage"]}`,
	} {
		input.Declaration.Params = json.RawMessage(params)
		got, err := dndfx.BindPart(input)
		s.Error(err)
		s.Nil(got)
	}
}
