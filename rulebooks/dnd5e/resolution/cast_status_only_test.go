// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// statusOnlyBladeWard is Blade Ward as the flipped root declares it: its
// one effect gives the blade_ward status and names no condition.
func (s *CastStatusTestSuite) statusOnlyBladeWard() *ActionInput {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.BladeWard, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	s.Require().Len(d.Cast.Effects, 1)
	s.Require().NotNil(d.Cast.Effects[0].Status)
	e := &d.Cast.Effects[0]
	e.Ref, e.Parameters, e.SaveDCKey, e.OptionKey, e.CounterpartKey = core.Ref{}, nil, "", "", ""
	return &ActionInput{ApplicationID: "ward-1", Definition: *d, AttackerID: courierClericID, Roller: dice.NewRoller()}
}

// TestACastThatGivesStatusesOnlyConstructsAndResolves: an effect with no
// condition ref is not prepared as a condition when the door is built, so
// the cast constructs and gives its status on the statuses path.
func (s *CastStatusTestSuite) TestACastThatGivesStatusesOnlyConstructsAndResolves() {
	machine, err := NewAction(s.statusOnlyBladeWard())
	s.Require().NoError(err, "nothing to prepare is not a refusal")
	out, err := s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal("ward-1", links(statusesOf(out, courierClericID))["blade_ward"])
	s.Equal(map[string][]string{courierClericID: {"blade_ward"}}, appliedIDs(s.castOf(out)))
}

// TestACastThatGivesStatusesOnlyIsRefusedOnTheLegacyPath: with no game
// there is nothing the legacy path could deliver, so the cast is refused
// by why the call is there, never run delivering nothing.
func (s *CastStatusTestSuite) TestACastThatGivesStatusesOnlyIsRefusedOnTheLegacyPath() {
	machine, err := NewAction(s.statusOnlyBladeWard())
	s.Require().NoError(err)
	game := s.scenes.game
	s.scenes.game = nil
	defer func() { s.scenes.game = game }()
	_, err = s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().Error(err)
	s.True(errors.Is(err, ErrNoGame) || errors.Is(err, ErrLegacyHeld), "refused by why the call is legacy: %v", err)
}

// TestASecondBladeWardStartsOverAndEndsNothing: the cleric casts Blade
// Ward over the ward her first cast gave. The new ward starts over in
// place of the old one, which she never stops holding, so the cast tells
// no ending of it (as the legacy path's recast of it told none); the
// first cast tells none either.
func (s *CastStatusTestSuite) TestASecondBladeWardStartsOverAndEndsNothing() {
	machine, err := NewAction(s.statusOnlyBladeWard())
	s.Require().NoError(err)
	first, err := s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Empty(endedReasons(first))

	machine, err = NewAction(s.statusOnlyBladeWard())
	s.Require().NoError(err)
	again, err := s.scenes.resolveWith(machine, dice.NewRoller(), s.party(first)...)
	s.Require().NoError(err)
	s.Equal(map[string][]string{courierClericID: {"blade_ward"}}, appliedIDs(s.castOf(again)), "the new ward is given")
	s.Empty(endedReasons(again), "the ward it replaced started over and is no ending")
}
