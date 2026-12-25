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
		s.Contains(err.Error(), tc.words, tc.spell)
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

// TestASecondCastOnSeveralSkipsTheHolders: cast on the hero, who holds it,
// and the ally, who does not, the cast goes on: the ally takes it under the
// second link, and the hero is not given it (the cleric's first cast ends
// as its concentration moves to the second). On both holders it is
// refused.
func (s *CastStatusTestSuite) TestASecondCastOnSeveralSkipsTheHolders() {
	for _, tc := range []struct {
		spell spells.Spell
		held  string
	}{{spells.Guidance, "guided"}, {spells.Resistance, "resistance"}} {
		first, err := s.castIn(tc.spell, "first", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
		s.Require().NoError(err, tc.spell)

		second, err := s.castWide(tc.spell, "second", []string{heroID, allyID}, s.party(first)...)
		s.Require().NoError(err, tc.spell)
		s.NotEqual("second", links(s.keep(second, heroID, statusesOf(first, heroID)))[tc.held],
			"%s: the holder is skipped (her first ends with the cleric's concentration on it, not by this giving)", tc.spell)
		s.Equal("second", links(statusesOf(second, allyID))[tc.held], "%s: the other takes it", tc.spell)
		outcome, ok := second.Outcome.(CastOutcome)
		s.Require().True(ok, "%T", second.Outcome)
		for _, t := range outcome.Targets {
			if t.TargetID == heroID {
				s.Empty(t.Applied, "%s: nothing is applied to the holder", tc.spell)
			}
		}

		both, err := s.castWide(tc.spell, "both", []string{heroID, allyID}, s.party(nil)...)
		s.Require().NoError(err, tc.spell)
		_, err = s.castWide(tc.spell, "third", []string{heroID, allyID}, s.party(both)...)
		s.ErrorIs(err, ErrSecondGivingRefused, "%s: every target holds it", tc.spell)
	}
}
