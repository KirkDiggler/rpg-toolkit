// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAStoppedSwingsWardSaveCarriesItsCalculation: the hero, holding a
// Resistance die, swings at the warded ally and takes the die on the
// ward's save, and fails it anyway (2, Wisdom and the die's 1 against DC
// 13). The ward outcome's save carries its whole calculation: the d20,
// the hero's modifier, and the Resistance die, adding up to its total.
func (s *StrikeCourierTestSuite) TestAStoppedSwingsWardSaveCarriesItsCalculation() {
	ward := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	in := s.strike()
	in.Chooser = answersOnly{audience: heroID}
	s.roll(2, 1)
	o, out := s.strikeAt(in, s.member(heroID, status.Data{ID: "resistance"}), s.member(allyID, ward), caster(s.member(courierClericID)))
	s.Empty(s.roller.faces)
	s.Require().NotNil(o.Warded)
	save := o.Warded.Save
	s.Require().NotNil(save)
	s.False(save.Success)
	s.Require().NotNil(save.Calculation)
	s.Equal(save.Total, save.Calculation.Total)
	s.Equal(2, save.Roll)
	refs := refsOf(save.Calculation)
	s.Equal(status.RefOf("sanctuary").String(), refs[0], "the d20, sourced to the ward")
	s.Contains(refs, status.RefOf("resistance").String(), "the die taken is a part of the save")
	s.Empty(out.Saved)
}

// TestAStoppedCastsWardSaveCarriesItsCalculation: the cleric, holding a
// Resistance die, casts Toll the Dead at the warded hero, takes the die on
// the ward's save and fails it anyway. The ward outcome's save carries its
// whole calculation, the die among its parts.
func (s *CastStatusTestSuite) TestAStoppedCastsWardSaveCarriesItsCalculation() {
	s.scenes.game = s.scenes.gameOf(wardingSite())
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "warding"})
	party[2] = caster(s.scenes.member(courierClericID, status.Data{ID: "marker"}, status.Data{ID: "resistance"}))
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.TollTheDead, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{
		Definition: *d, AttackerID: courierClericID, TargetIDs: []string{heroID},
		Roller: facedRoller{d20: 2, other: 1}, StaleTargetPolicy: StaleTargetRefuse,
		Chooser: answersOnly{audience: courierClericID},
	})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(machine, facedRoller{d20: 2, other: 1}, party...)
	s.Require().NoError(err)
	targets := s.castOf(out).Targets
	s.Require().Len(targets, 1)
	s.Require().NotNil(targets[0].Warded)
	save := targets[0].Warded.Save
	s.Require().NotNil(save)
	s.False(save.Success)
	s.Require().NotNil(save.Calculation)
	s.Equal(save.Total, save.Calculation.Total)
	s.Contains(refsOf(save.Calculation), status.RefOf("resistance").String(),
		"the die taken is a part of the save")
	s.Empty(out.Saved)
}
