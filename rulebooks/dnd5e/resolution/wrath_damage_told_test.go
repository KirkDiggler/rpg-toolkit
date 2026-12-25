// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// stormActs is out's acts that are a taking or damage dealt, in order.
func stormActs(out *Output) []StatusAct {
	var acts []StatusAct
	for _, act := range out.Acts {
		if act.Taken != nil || act.Damage != nil {
			acts = append(acts, act)
		}
	}
	return acts
}

// stormRow is the damage-applied row the storm's 2d8 of kind, rolled 4 and
// 6, tells: the hero at 14 takes amount.
func stormRow(kind string, amount int) encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind: encounter.ResultDamageApplied, Target: encounter.MemberID(heroID),
		Ref: status.RefOf("wrath_of_the_storm").String(), Name: "Wrath of the Storm", DamageType: kind,
		Amount: amount, Requested: amount, Before: 14, After: 14 - amount,
	}
}

// assertStormTold holds out's storm acts to the taking of choice (label),
// aimed at the hero, followed by the damage row of kind and amount, the
// ally's, with its calculation totalling the amount.
func (s *StrikeCourierTestSuite) assertStormTold(out *Output, choice, label, kind string, amount int) {
	acts := stormActs(out)
	s.Require().Len(acts, 2, "the taking, then the damage it caused")
	s.Equal(taken(allyID, "wrath_of_the_storm", "Wrath of the Storm", choice, label, heroID), acts[0])
	dealt := acts[1]
	s.Equal(allyID, dealt.Holder, "whose status dealt it")
	s.Equal("wrath_of_the_storm", dealt.Status)
	s.Require().NotNil(dealt.Damage)
	row := *dealt.Damage
	s.Require().NotNil(row.Calculation, "the 2d8 is explained")
	s.Equal(amount, row.Calculation.Total)
	s.NotEmpty(row.Calculation.Components)
	row.Calculation = nil
	s.Equal(stormRow(kind, amount), row)
}

// TestTheStormsDamageIsToldAsARow: Wrath of the Storm taken against the
// hero's hit, each choice, answered at once by the strike's chooser and on
// a resume, the hero's Dexterity save failed (the whole 2d8 of 10) and
// made (half, 5): the call's acts tell the taking, aimed at the hero, and
// then the damage-applied row of the choice's type, with the hero's hit
// points before and after.
func (s *StrikeCourierTestSuite) TestTheStormsDamageIsToldAsARow() {
	for _, choice := range []struct{ id, label, kind string }{
		{stormLightning, "Lightning", "lightning"}, {stormThunder, "Thunder", "thunder"},
	} {
		for _, save := range []struct {
			name   string
			face   int
			amount int
		}{{"save failed", 5, 10}, {"save made", 18, 5}} {
			s.Run(choice.label+" at once, "+save.name, func() {
				in := s.strike()
				in.Chooser = takesTheChoice{option: choice.id}
				s.roll(15, save.face, 4, 6, 3)
				out, err := s.run(NewStrike(in), s.stormed()...)
				s.Require().NoError(err)
				s.Require().Nil(out.Posed)
				s.assertStormTold(out, choice.id, choice.label, choice.kind, save.amount)
			})
			s.Run(choice.label+" on a resume, "+save.name, func() {
				posed := s.stormPause()
				s.roll(save.face, 4, 6, 3)
				m, err := Resume(&ResumeInput{Pause: posed, Answer: Take(choice.id), Roller: s.roller})
				s.Require().NoError(err)
				out, err := s.run(m, s.stormed()...)
				s.Require().NoError(err)
				s.Require().Nil(out.Posed)
				s.assertStormTold(out, choice.id, choice.label, choice.kind, save.amount)
			})
		}
	}
}
