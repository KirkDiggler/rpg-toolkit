// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 sanctuary_test.go, the ward ported to the
// sanctuary status ([ward]) and the cooldown to sanctuary_immune, on
// [CastTwinTestSuite.strikeOnHero]'s scene.

// wolfStatuses is what out wrote back of the wolf's statuses, and whether
// it wrote the wolf at all.
func wolfStatuses(out *Output) ([]status.Data, bool) {
	for _, m := range out.DirtyMonsters {
		if m.ID == wolfID {
			return m.Statuses, true
		}
	}
	return nil, false
}

func (s *CastTwinTestSuite) TestSanctuaryBlocksAnAttackOnAFailedWardSave() {
	target := actionHero()
	target.Statuses = []status.Data{ward()}

	roller := &actionRoller{singles: []int{5}} // wolf's WIS save: low, fails against the ward's DC
	out, err := s.strikeOnHero(target, roller, Participant{Character: clericWarder()})
	s.Require().NoError(err)

	outcome := out.Outcome.(StrikeOutcome)
	s.Require().NotNil(outcome.Warded)
	s.Equal("cleric-1", outcome.Warded.SourceID)
	s.Require().NotNil(outcome.Warded.Save)
	s.False(outcome.Warded.Save.Success)
	s.Zero(outcome.Roll, "no attack roll happened")
	s.Zero(outcome.Damage, "no damage happened")
	s.Equal(1, roller.calls, "only the ward save was ever rolled")
}

func (s *CastTwinTestSuite) TestSanctuarySaveSuccessDoesNotGrantAttackerImmunity() {
	target := actionHero()
	target.Statuses = []status.Data{ward()}

	roller := &actionRoller{singles: []int{20, 15}, damage: [][]int{{4}}}
	out, err := s.strikeOnHero(target, roller, Participant{Character: clericWarder()})
	s.Require().NoError(err)

	outcome := out.Outcome.(StrikeOutcome)
	s.Nil(outcome.Warded)
	s.NotZero(outcome.Roll, "the attack proceeded exactly as if there were no ward")

	held, _ := wolfStatuses(out)
	s.Empty(twinHeld(held, "sanctuary_immune"), "a made ward save grants the attacker nothing")
}

func (s *CastTwinTestSuite) TestRecipientCooldownDoesNotSkipWardSaves() {
	target := actionHero()
	target.Statuses = []status.Data{ward()}
	wolf := s.fixtures.wolfData()
	wolf.Statuses = []status.Data{{ID: "sanctuary_immune", With: map[string]any{status.GiverHole: "cleric-1"}}}

	// A recipient cooldown must not bypass the aggressor's ward save.
	roller := &actionRoller{singles: []int{20, 15}, damage: [][]int{{4}}}
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	s.Require().NoError(err)
	out, err := s.resolveIn(actionWorld(s.T(), 2), machine, roller, nil,
		Participant{Monster: wolf}, Participant{Character: target}, Participant{Character: clericWarder()})
	s.Require().NoError(err)

	outcome := out.Outcome.(StrikeOutcome)
	s.Nil(outcome.Warded)
	s.NotZero(outcome.Roll)
	s.Equal(3, roller.calls, "ward save, attack and damage all roll")
}

func (s *CastTwinTestSuite) TestAttackingEndsTheAttackersOwnSanctuary() {
	wolf := s.fixtures.wolfData()
	wolf.Statuses = []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: "cleric-1", status.NumberCasterSaveDC: wardDC}}}

	roller := &actionRoller{singles: []int{15}, damage: [][]int{{4}}}
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	s.Require().NoError(err)
	out, err := s.resolveIn(actionWorld(s.T(), 2), machine, roller, nil,
		Participant{Monster: wolf}, Participant{Character: actionHero()}, Participant{Character: clericWarder()})
	s.Require().NoError(err)

	held, written := wolfStatuses(out)
	s.Require().True(written, "the wolf came back to be saved")
	s.Empty(twinHeld(held, "sanctuary"), "the wolf's own Sanctuary ended the moment it attacked")
}

// A harmful cast's ward decides from the authoritative stance and fails
// the cast when it cannot (R13): a stance it cannot answer is an error,
// never a skipped ward. On statuses the stance is the harms fact.
func (s *CastTwinTestSuite) TestCastWardGateFailsClosedOnAnUnknownStance() {
	cast := &Participants{order: []string{bardID, heroID}}
	m := &castMachine{casterID: bardID, cast: cast}

	_, err := m.statusHarms(installTruth(context.Background(), nil, cast, nil), heroID)
	s.ErrorIs(err, contributions.ErrRuleCannotAnswer, "a stance no run answered cannot leave the ward unasked: the cast fails rather than skip it")

	_, err = m.statusHarms(context.Background(), heroID)
	s.ErrorIs(err, ErrBadWorld, "no cast installed is no answer, not a skipped ward")

	harms, err := m.statusHarms(context.Background(), bardID)
	s.Require().NoError(err, "a cast on oneself needs no stance")
	s.Equal(status.No, harms)
}

// A cast with no run loaded proves nothing about sides: every pair is an
// unknown stance, never the known no side.
func (s *CastTwinTestSuite) TestAuthoritativeStanceWithNoRunIsUnknown() {
	view := &castView{cast: &Participants{order: []string{bardID, heroID}}}
	s.Equal(contributions.Unknown[contributions.Stance](), authoritativeStance(view, bardID, heroID))
}

// FAIL CLOSED at the ward. A ward that carries no DC would be a save
// against DC 0 that always succeeds, so the strike is refused.
func (s *CastTwinTestSuite) TestAWardWithNoDCRefusesTheStrike() {
	target := actionHero()
	target.Statuses = []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: "cleric-1"}}}
	roller := &actionRoller{singles: []int{20}}
	_, err := s.strikeOnHero(target, roller, Participant{Character: clericWarder()})
	s.Require().Error(err, "a ward with no DC is refused")
	s.ErrorContains(err, heroID, "the error names the ward's holder")
	s.Zero(roller.calls, "no save was rolled against a DC of zero")
}
