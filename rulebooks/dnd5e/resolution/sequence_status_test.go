// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// twoDaggers is a sequence of two dagger swings at one target, the second
// at disadvantage.
func twoDaggers() (combatActions.Definition, []combatActions.Definition) {
	d := dagger()
	return combatActions.Definition{
		Ref: sequenceRef, Name: "Multiattack",
		Sequence: &combatActions.SequenceProfile{Steps: []combatActions.SequenceStep{
			{Action: d.Ref}, {Action: d.Ref, Disadvantage: secondSwingReason},
		}},
	}, []combatActions.Definition{d}
}

// TestASequencePausedOnAStatusesSwingResumes: the hero's two swings at the
// ally, who holds warding flare and is asked with no chooser: the first
// swing pauses at her offer on the statuses path, and the answer resumes
// the sequence there; taken, the first swing rolls at the flare's
// disadvantage, and the second swing follows without asking again.
func (s *StrikeCourierTestSuite) TestASequencePausedOnAStatusesSwingResumes() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	cast := func() []Participant {
		return []Participant{s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID)}
	}
	seq, components := twoDaggers()
	machine, err := NewAction(&ActionInput{Definition: seq, AttackerID: heroID, TargetID: allyID,
		Components: components, Roller: s.roller})
	s.Require().NoError(err)
	out, err := s.run(machine, cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the first swing paused at the offer")
	s.Equal(PauseStatusOffer, out.Posed.Kind)

	s.roll(16, 4, 1, 16, 16, 1)
	resumed, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(resumed, cast()...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed, "the flare is spent: the second swing asks nothing")
	done, ok := out.Outcome.(SequenceOutcome)
	s.Require().True(ok, "a sequence outcome, not %T", out.Outcome)
	s.Require().Len(done.Steps, 2)
	s.Equal(4, done.Steps[0].Strike.Roll, "the flare's disadvantage")
	s.Equal(0, reactionsOf(out, allyID), "the reaction is paid on the take")
}
