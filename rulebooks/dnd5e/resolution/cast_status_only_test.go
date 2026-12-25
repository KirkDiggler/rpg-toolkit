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

// TestASecondBladeWardOverlapsAndEndsNothing: the cleric casts Blade Ward
// again (ward-2) over the ward her first cast gave (ward-1). Wards overlap:
// she holds both, each under its own link, and the cast tells no ending
// of the first; the first cast tells none either.
func (s *CastStatusTestSuite) TestASecondBladeWardOverlapsAndEndsNothing() {
	machine, err := NewAction(s.statusOnlyBladeWard())
	s.Require().NoError(err)
	first, err := s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Empty(endedReasons(first))

	second := s.statusOnlyBladeWard()
	second.ApplicationID = "ward-2"
	machine, err = NewAction(second)
	s.Require().NoError(err)
	again, err := s.scenes.resolveWith(machine, dice.NewRoller(), s.party(first)...)
	s.Require().NoError(err)
	s.Equal(map[string][]string{courierClericID: {"blade_ward"}}, appliedIDs(s.castOf(again)), "the new ward is given")
	var wards []string
	for _, d := range statusesOf(again, courierClericID) {
		if d.ID == "blade_ward" {
			wards = append(wards, d.Link)
		}
	}
	s.ElementsMatch([]string{"ward-1", "ward-2"}, wards, "both wards are held, each under its own link")
	s.Empty(endedReasons(again), "the first ward is not replaced: no ending")
}
