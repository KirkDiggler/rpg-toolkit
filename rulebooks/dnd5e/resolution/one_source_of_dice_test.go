// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// errCallsDice is what the call's roller answers: a door's die thrown
// with it came from the wrong source.
var errCallsDice = errors.New("the call's roller threw a door's die")

// callsDice is a call's capability roller that refuses every die: it only
// reconstitutes effects at attach, and a door that rolls carries its own.
type callsDice struct{}

// Roll refuses.
func (callsDice) Roll(context.Context, int) (int, error) { return 0, errCallsDice }

// RollN refuses.
func (callsDice) RollN(context.Context, int, int) ([]int, error) { return nil, errCallsDice }

// TestAStrikeRollsWithItsOwnRoller: a strike scripted through its input's
// roller alone throws the scripted dice on the statuses path, the d20, a
// status's bonus die on it (blessed) and the damage, and none from the
// call's.
func (s *StrikeCourierTestSuite) TestAStrikeRollsWithItsOwnRoller() {
	in := s.strike()
	s.roll(15, 4, 3)
	out, err := s.resolveWith(NewStrike(in), callsDice{},
		s.member(heroID, status.Data{ID: "blessed"}), s.member(allyID), caster(s.member(courierClericID)))
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Equal(15, o.Roll)
	s.True(o.Hit)
	s.Equal(6, o.Damage, "1d4 of 3 and Dexterity's 3")
	s.Empty(s.roller.faces, "the d20, bless's d4 and the damage die, all the strike's")
}

// TestACastsSaveAndAWardsSaveRollWithTheCastsRoller: Bane cast at a hero
// Sanctuary wards throws the ward's save (the cleric's) and the spell's
// own save (the hero's) with the cast's roller, never the call's.
func (s *CastStatusTestSuite) TestACastsSaveAndAWardsSaveRollWithTheCastsRoller() {
	ward := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: allyID, status.NumberCasterSaveDC: 13}}
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	machine, err := NewAction(&ActionInput{
		ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID, TargetIDs: []string{heroID},
		Roller: facedRoller{d20: 20, other: 1}, StaleTargetPolicy: StaleTargetRefuse,
	})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(machine, callsDice{},
		s.scenes.member(heroID, ward), s.scenes.member(allyID), caster(s.scenes.member(courierClericID, status.Data{ID: "marker"})))
	s.Require().NoError(err)
	cast := s.castOf(out)
	s.Require().Len(cast.Targets, 1)
	s.Nil(cast.Targets[0].Warded, "a 20 makes the ward's save")
	s.Require().NotNil(cast.Targets[0].Save)
	s.True(cast.Targets[0].Save.Succeeded, "and a 20 makes Bane's")
}
