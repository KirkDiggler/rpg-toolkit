// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package healing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

type HealingSuite struct{ suite.Suite }

func TestHealingSuite(t *testing.T) { suite.Run(t, new(HealingSuite)) }

type fixedRoller struct {
	face  int
	calls int
	err   error
}

func (r *fixedRoller) Roll(context.Context, int) (int, error) { r.calls++; return r.face, r.err }
func (r *fixedRoller) RollN(_ context.Context, n, _ int) ([]int, error) {
	r.calls++
	out := make([]int, n)
	for i := range out {
		out[i] = r.face
	}
	return out, r.err
}

func source() events.RollSource {
	ref := *refs.Spells.CureWounds()
	return events.RollSource{Ref: &ref, Name: "Cure Wounds", SourceID: "cleric"}
}

func (s *HealingSuite) TestSourcesAndNonnegativeTotal() {
	for _, modifier := range []int{3, 0, -5} {
		d := healing.Declaration{Dice: "1d8", Modifiers: []healing.Modifier{{Source: events.RollSource{Ref: refs.Abilities.Wisdom(), Name: "Wisdom"}, Amount: modifier}}}
		roll := &fixedRoller{face: 1}
		result, err := healing.Resolve(context.Background(), d, source(), roll)
		s.Require().NoError(err)
		s.Equal(max(0, 1+modifier), result.Total)
		s.Equal(1, roll.calls)
		s.NoError(events.ValidateRollCalculation(result))
		s.Equal(modifier, *result.Components[1].Modifier)
		result.Components[1].Source.Ref.ID = "changed"
		s.Equal("wis", d.Modifiers[0].Source.Ref.ID)
	}
}

func (s *HealingSuite) TestInvalidDeclarationDoesNotRollAndBadDiceCannotBecomeHealing() {
	for _, notation := range []string{"", "-1d8", "1d8+3", "0d8", "1d0"} {
		roll := &fixedRoller{face: 5}
		_, err := healing.Resolve(context.Background(), healing.Declaration{Dice: notation}, source(), roll)
		s.Error(err)
		s.Zero(roll.calls)
	}
	for _, roll := range []*fixedRoller{{face: 0}, {face: 9}, {err: errors.New("dice failed")}} {
		result, err := healing.Resolve(context.Background(), healing.Declaration{Dice: "1d8"}, source(), roll)
		s.Error(err)
		s.Nil(result)
	}
}

func (s *HealingSuite) TestDiscipleOfLifeIsNotUniversalHealing() {
	s.Empty(features.DiscipleOfLife(healing.Context{}, "cleric"))
	s.Empty(features.DiscipleOfLife(healing.Context{Spell: true}, "cleric"))
	s.Empty(features.DiscipleOfLife(healing.Context{SpellLevel: 1}, "cleric"))
	for _, level := range []int{1, 3} {
		bonus := features.DiscipleOfLife(healing.Context{Spell: true, SpellLevel: level}, "cleric")
		s.Require().Len(bonus, 1)
		s.Equal(2+level, bonus[0].Amount)
		s.Equal("cleric", bonus[0].Source.SourceID)
		s.Equal(refs.Features.DiscipleOfLife(), bonus[0].Source.Ref)
	}
}

// A roller that fails the test when it is asked for anything: a fixed heal
// rolls no die.
type forbiddenRoller struct{ s *HealingSuite }

func (r forbiddenRoller) Roll(context.Context, int) (int, error) {
	r.s.Fail("a fixed heal asked the roller for a die")
	return 0, errors.New("asked")
}

func (r forbiddenRoller) RollN(context.Context, int, int) ([]int, error) {
	r.s.Fail("a fixed heal asked the roller for dice")
	return nil, errors.New("asked")
}

func itemSource() events.RollSource {
	ref := *refs.Actions.Heal()
	return events.RollSource{Ref: &ref, Name: "Salve", SourceID: "salve-1"}
}

// A declaration with no dice and a bonus heals exactly the bonus, and the roller
// is never asked. The same declaration with dice is shown to ask the roller.
func (s *HealingSuite) TestAFixedHealRollsNoDieAndHealsExactlyItsBonus() {
	asked := &fixedRoller{face: 3}
	rolled, err := healing.Resolve(context.Background(),
		healing.Declaration{Dice: "1d4", Modifiers: []healing.Modifier{{Source: itemSource(), Amount: 5}}}, itemSource(), asked)
	s.Require().NoError(err)
	s.Equal(8, rolled.Total, "dice show the roller is asked when there are dice")
	s.Equal(1, asked.calls)
	s.Require().Len(rolled.Components, 2, "the dice resolve holds a dice component and the bonus")
	s.Require().NotNil(rolled.Components[0].Dice, "the dice component is there to be found by the same reader")

	fixed := healing.Declaration{Modifiers: []healing.Modifier{{Source: itemSource(), Amount: 5}}}
	s.Require().NoError(fixed.Validate())
	result, err := healing.Resolve(context.Background(), fixed, itemSource(), forbiddenRoller{s: s})
	s.Require().NoError(err)
	s.Equal(5, result.Total)
	s.Require().Len(result.Components, 1, "only the bonus is traced; no dice component")
	s.Nil(result.Components[0].Dice)
	s.Equal(5, *result.Components[0].Modifier)
	s.NoError(events.ValidateRollCalculation(result))
}

// A declaration with no dice and no bonus heals nothing and is refused; one
// bonus is shown to make the same declaration valid.
func (s *HealingSuite) TestADeclarationWithNeitherDiceNorBonusIsStillRefused() {
	s.Require().NoError(healing.Declaration{Modifiers: []healing.Modifier{{Source: itemSource(), Amount: 1}}}.Validate())
	s.Error(healing.Declaration{}.Validate())
	_, err := healing.Resolve(context.Background(), healing.Declaration{}, itemSource(), forbiddenRoller{s: s})
	s.Error(err)
}
