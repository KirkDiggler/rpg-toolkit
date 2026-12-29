// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// CastContinuedSuite pins [continuedHalf]: how session reads a resumed
// spell attack's outcome, and the one shape it refuses.
type CastContinuedSuite struct {
	suite.Suite
}

func TestCastContinuedSuite(t *testing.T) {
	suite.Run(t, new(CastContinuedSuite))
}

// continuedTarget is a target that is the Continued half of a hit told at
// the pause.
func continuedTarget() resolution.CastTargetOutcome {
	return resolution.CastTargetOutcome{Attack: &resolution.StrikeOutcome{Continued: true}}
}

// TestAContinuedHalfIsToldUnderTheCastAlreadyTold: a resume whose every target
// is a Continued half is told with no second cast beat.
func (s *CastContinuedSuite) TestAContinuedHalfIsToldUnderTheCastAlreadyTold() {
	told, err := continuedHalf(resolution.CastOutcome{Targets: []resolution.CastTargetOutcome{continuedTarget()}})
	s.Require().NoError(err)
	s.True(told)
}

// TestAnOrdinaryCastIsNotAContinuedHalf: a cast with no Continued target, and
// an outcome that is no cast, are told the ordinary way.
func (s *CastContinuedSuite) TestAnOrdinaryCastIsNotAContinuedHalf() {
	told, err := continuedHalf(resolution.CastOutcome{Targets: []resolution.CastTargetOutcome{{}}})
	s.Require().NoError(err)
	s.False(told, "a cast with no Continued target")

	told, err = continuedHalf(resolution.StrikeOutcome{})
	s.Require().NoError(err)
	s.False(told, "an outcome that is no cast")
}

// TestAResumeReachingATargetAfterTheContinuedHalfIsRefused: a resume holding
// a Continued half AND a target reached after the pause is refused with
// ErrInvalidWorld, never told as a second cast. The later target's strike or
// save would need a unit under the cast told at the pause, and encounter has
// no verb for it: what is missing is an encounter verb that tells a cast's
// further targets (their strike, save and results) with no cast beat, as
// TellActivationResults tells an activation's results with no activated beat.
// No spell reaches this today (TestNoSpellAttackReachesASecondTarget).
func (s *CastContinuedSuite) TestAResumeReachingATargetAfterTheContinuedHalfIsRefused() {
	_, err := continuedHalf(resolution.CastOutcome{Targets: []resolution.CastTargetOutcome{
		continuedTarget(), {Attack: &resolution.StrikeOutcome{}},
	}})
	s.Require().ErrorIs(err, ErrInvalidWorld)
	s.Contains(err.Error(), "1 target(s) after it")
}

// TestNoSpellAttackReachesASecondTarget is the tripwire for the refusal above:
// every spell this build can cast with an attack roll takes exactly one
// target, so a hit that pauses is always the cast's last target. The day a
// spell attack takes a second target (Scorching Ray, Eldritch Blast at a
// higher level) this fails, and the encounter verb named above is owed
// before that spell can pause on an earlier hit.
func (s *CastContinuedSuite) TestNoSpellAttackReachesASecondTarget() {
	var attacks []string
	for id := range spells.SpellData {
		def := spells.CastDefinition(spells.CastDefinitionInput{Spell: id, SpellSaveDC: 13})
		if def == nil || def.Cast == nil || def.Cast.Attack == nil {
			continue
		}
		s.LessOrEqual(def.Cast.MaxTargets, 1, "%s is a spell attack that reaches more than one target", id)
		attacks = append(attacks, string(id))
	}
	sort.Strings(attacks)
	s.Require().NotEmpty(attacks, "the tripwire reads the spell attacks this build casts")
	s.Contains(attacks, string(spells.GuidingBolt))
	s.T().Logf("spell attacks read: %v", attacks)
}
