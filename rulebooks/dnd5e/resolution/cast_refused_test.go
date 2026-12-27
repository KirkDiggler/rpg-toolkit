// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// cast_refused_test.go is a second Guidance or Resistance cast on a
// creature that holds it (rpg-project#1932): refused in words before it
// is paid when every target holds it; the holders skipped when some do not.

// TestASecondGuidanceOrResistanceOnTheHolderIsRefused: the cleric's
// Guidance (and Resistance) on the hero lands; cast again on her it is
// refused whole, in the status's words, and nothing changes.
func (s *CastStatusTestSuite) TestASecondGuidanceOrResistanceOnTheHolderIsRefused() {
	for _, tc := range []struct {
		spell spells.Spell
		held  string
		words string
	}{
		{spells.Guidance, "guided", "already guided"},
		{spells.Resistance, "resistance", "already"},
	} {
		first, err := s.castIn(tc.spell, "first", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
		s.Require().NoError(err, tc.spell)
		s.Require().Equal("first", links(statusesOf(first, heroID))[tc.held], tc.spell)

		_, err = s.castIn(tc.spell, "second", []string{heroID}, "", dice.NewRoller(), s.party(first)...)
		s.Require().ErrorIs(err, ErrSecondGivingRefused, tc.spell)
		var refused *SecondGivingRefusedError
		s.Require().ErrorAs(err, &refused, "%s: the words are read, not cut out of the text", tc.spell)
		s.Contains(refused.Words, tc.words, tc.spell)
		s.NotContains(refused.Words, "resolution:", "%s: the words are the status's alone", tc.spell)
	}
}

// castWide is castIn with the spell let reach several targets, as a
// higher-level or widened cast would.
func (s *CastStatusTestSuite) castWide(spell spells.Spell, app string, targets []string, cast ...Participant) (*Output, error) {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spell, SpellSaveDC: castStatusDC, SpellAttackBonus: 5})
	s.Require().NotNil(d)
	d.Cast.Target, d.Cast.RangeFeet, d.Cast.MaxTargets = combatActions.CastTargetOneCreature, 60, len(targets)
	machine, err := NewAction(&ActionInput{
		ApplicationID: app, Definition: *d, AttackerID: courierClericID,
		TargetIDs: targets, Roller: dice.NewRoller(), StaleTargetPolicy: StaleTargetRefuse,
	})
	if err != nil {
		return nil, err
	}
	return s.scenes.resolveWith(machine, dice.NewRoller(), cast...)
}

// TestASecondCastOnSeveralReachesTheFirstsHolderAgain: cast on the hero, who holds it,
// and the ally, who does not, the cast goes on. Casting it ends the
// cleric's first concentration at once (recast,
// [castMachine.statusLetGo]), and the hero's first with it, before the
// cast reaches anyone: so the hero no longer holds it and takes it again
// under the second link, as the ally does. On both holders it is refused
// before anything is charged or ended.
func (s *CastStatusTestSuite) TestASecondCastOnSeveralReachesTheFirstsHolderAgain() {
	for _, tc := range []struct {
		spell spells.Spell
		held  string
	}{{spells.Guidance, "guided"}, {spells.Resistance, "resistance"}} {
		first, err := s.castIn(tc.spell, "first", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
		s.Require().NoError(err, tc.spell)

		second, err := s.castWide(tc.spell, "second", []string{heroID, allyID}, s.party(first)...)
		s.Require().NoError(err, tc.spell)
		s.Equal("second", links(s.keep(second, heroID, statusesOf(first, heroID)))[tc.held],
			"%s: her first ended with the cleric's first concentration, so she takes the second", tc.spell)
		s.Equal("second", links(statusesOf(second, allyID))[tc.held], "%s: the other takes it", tc.spell)
		s.Require().Len(second.ConcentrationBreaks, 1, "%s: the first concentration ends", tc.spell)
		s.Equal("recast", second.ConcentrationBreaks[0].Reason)

		both, err := s.castWide(tc.spell, "both", []string{heroID, allyID}, s.party(nil)...)
		s.Require().NoError(err, tc.spell)
		_, err = s.castWide(tc.spell, "third", []string{heroID, allyID}, s.party(both)...)
		s.ErrorIs(err, ErrSecondGivingRefused, "%s: every target holds it", tc.spell)
	}
}
