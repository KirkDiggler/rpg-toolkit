// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// SequencePerSwingTestSuite pins the operator's per-hit ruling on the
// statuses path: a multiattack's concentration checks and breaks are told
// behind the blow that made them, swing by swing (struck, saved, struck,
// saved), never gathered on the last swing.
type SequencePerSwingTestSuite struct{ suite.Suite }

// TestSequencePerSwingSuite runs [SequencePerSwingTestSuite].
func TestSequencePerSwingSuite(t *testing.T) { suite.Run(t, new(SequencePerSwingTestSuite)) }

// claws is the wolf's two-claw multiattack at the hero on roller.
func (s *SequencePerSwingTestSuite) claws(roller *sequenceRoller) Machine {
	machine, err := NewAction(&ActionInput{
		Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
		Components: []combatActions.Definition{twoClawSequence, claw("1d6")}, Roller: roller,
	})
	s.Require().NoError(err)
	return machine
}

// TestEachSwingsCheckRidesItsOwnSwing: both claws hit the concentrating
// hero and she makes both saves; each swing carries the one check its own
// blow asked, and the output carries none beside them.
func (s *SequencePerSwingTestSuite) TestEachSwingsCheckRidesItsOwnSwing() {
	out, err := wolfStrikesHero(s.T(), concentratingHero(), s.claws(&sequenceRoller{singles: []int{15, 15, 15, 15}, pair: []int{6, 6}}))
	s.Require().NoError(err)
	seq, ok := out.Outcome.(SequenceOutcome)
	s.Require().True(ok, "%T", out.Outcome)
	s.Require().Len(seq.Steps, 2)
	for i, step := range seq.Steps {
		s.Require().Len(step.ConcentrationChecks, 1, "swing %d tells its own check", i)
		s.Empty(step.ConcentrationBreaks)
	}
	s.Empty(out.ConcentrationChecks, "one place for each check: its swing")
}

// TestABreakOnTheFirstSwingIsToldOnTheFirstSwing: the first claw breaks
// the hero's concentration (she rolls a 1); the break is told behind the
// first blow, and the second blow, landing on a hero who keeps nothing,
// asks no check and tells no break.
func (s *SequencePerSwingTestSuite) TestABreakOnTheFirstSwingIsToldOnTheFirstSwing() {
	out, err := wolfStrikesHero(s.T(), concentratingHero(), s.claws(&sequenceRoller{singles: []int{15, 1, 15}, pair: []int{6, 6}}))
	s.Require().NoError(err)
	seq, ok := out.Outcome.(SequenceOutcome)
	s.Require().True(ok, "%T", out.Outcome)
	s.Require().Len(seq.Steps, 2)
	s.Require().Len(seq.Steps[0].ConcentrationBreaks, 1, "the first blow broke it")
	s.Equal("damaged", seq.Steps[0].ConcentrationBreaks[0].Reason)
	s.Empty(seq.Steps[1].ConcentrationChecks)
	s.Empty(seq.Steps[1].ConcentrationBreaks, "the second blow broke nothing")
	s.Empty(out.ConcentrationBreaks)
}
