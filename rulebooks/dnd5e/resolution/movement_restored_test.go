// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 movement_test.go. The bus stand-ins that
// prevented the opportunity attack are the mover's disengaging status; the
// reaction's source is the opportunity_attack status.

// runStepHolding is [MovementTestSuite.runStep] with held added to the
// named participants' statuses.
func (s *MovementTestSuite) runStepHolding(in *MovementInput, held map[string][]status.Data, reactors ...string) (*Output, error) {
	machine, err := NewMovement(in)
	s.Require().NoError(err)
	input := s.input(machine, reactors...)
	for i, p := range input.Participants {
		if p.Character != nil {
			input.Participants[i].Character.Statuses = append(input.Participants[i].Character.Statuses, held[p.Character.ID]...)
		}
	}
	return resolveOn(s.ctx, input, newSurface(events.NewEventBus()))
}

// disengaged is the wolf holding disengaging.
func disengaged() map[string][]status.Data {
	return map[string][]status.Data{wolfID: {{ID: "disengaging"}}}
}

func (s *MovementTestSuite) TestAReactionThatSwingsIsBilledOnce() {
	out, err := s.runStep(s.stepInput(), nil, heroID)
	s.Require().NoError(err)
	moved := out.Outcome.(MovementOutcome)
	s.Require().Len(moved.Reactions, 1, "the swing is the thing being billed")

	s.Equal(reactorReactions-1, reactionsLeft(out, heroID), "one swing, exactly one reaction, off the reactor's meter")
	s.Equal(status.RefOf("opportunity_attack").String(), moved.Reactions[0].ConditionRef,
		"the reaction names its source, which the bill no longer carries")
}

func (s *MovementTestSuite) TestATriggeredReactionSwingsWithinTheSameInteraction() {
	out, err := s.runStep(s.stepInput(), nil, heroID)
	s.Require().NoError(err)

	moved, ok := out.Outcome.(MovementOutcome)
	s.Require().True(ok, "a movement interaction reports a movement outcome")
	s.Require().Len(moved.Reactions, 1)

	got := moved.Reactions[0]
	s.Equal(heroID, got.ReactorID)
	s.Equal(wolfID, got.Against, "the reaction answers the mover")
	s.Equal(status.RefOf("opportunity_attack").String(), got.ConditionRef)
	s.Equal(heroID, got.Struck.AttackerID, "the strike really ran; this is its outcome")
	s.Equal(wolfID, got.Struck.TargetID)
	s.Positive(got.Struck.Total, "a strike that never rolled is not a strike")
}

func (s *MovementTestSuite) TestAReactorWithNoAttackIsSkippedNotFailed() {
	in := s.stepInput()
	empty := &nobodySwings{}
	in.Reactions = empty

	out, err := s.runStep(in, nil, heroID)
	s.Require().NoError(err, "an empty-handed reactor must not break the walk")

	moved := out.Outcome.(MovementOutcome)
	s.Empty(moved.Reactions, "nothing was swung, so nothing is reported as swung")
	s.Equal([]string{heroID}, empty.asked, "the capability was still asked, per reactor")
}

func (s *MovementTestSuite) TestASuppressedStepBillsNobody() {
	out, err := s.runStepHolding(s.stepInput(), disengaged(), heroID)
	s.Require().NoError(err)

	s.Equal(reactorReactions, reactionsLeft(out, heroID), "a suppressed reaction never happened, so nobody pays for it")
}

func (s *MovementTestSuite) TestASuppressedStepProvokesNothing() {
	swings := &everyoneSwings{}
	in := s.stepInput()
	in.Reactions = swings

	out, err := s.runStepHolding(in, disengaged(), heroID)
	s.Require().NoError(err)

	moved := out.Outcome.(MovementOutcome)
	s.True(moved.OAPrevented, "the step still reports that it was suppressed")
	s.Empty(moved.Reactions, "a prevented opportunity attack does not roll")
	s.Empty(swings.asked, "and the capability is never even asked what it would swing")
}

func (s *MovementTestSuite) TestASuppressedStepReportsItsSuppression() {
	out, err := s.runStepHolding(s.stepInput(), disengaged())
	s.Require().NoError(err)

	s.True(out.Outcome.(MovementOutcome).OAPrevented,
		"the outcome is read off what the mover holds, not echoed from the input")
}

func (s *MovementTestSuite) TestAForcedStepProvokesNothingAndTheFoldNamesWhatForcedIt() {
	swings := &everyoneSwings{}
	in := s.stepInput()
	in.Reactions = swings
	in.ForcedBy = refs.Spells.Thunderwave()

	out, err := s.runStep(in, nil, heroID)
	s.Require().NoError(err)

	moved := out.Outcome.(MovementOutcome)
	s.True(moved.OAPrevented, "a shove reports its suppression exactly as Disengage does")
	s.Empty(moved.Reactions, "nothing swings at a creature that was pushed")
	s.Empty(swings.asked, "and the capability is never even asked what it would swing")
}

// TestAnOpportunityAttackSwingsAsOne: the reaction the movement machine runs
// is an opportunity attack — the fact Reckless Attack reads to refuse it.
// A reckless reactor's opportunity swing rolls one die.
func (s *MovementTestSuite) TestAnOpportunityAttackSwingsAsOne() {
	in := s.stepInput()
	in.Reactions = strengthSwings{}
	roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}}}
	in.Roller = roller
	out, err := s.runStepHolding(in, map[string][]status.Data{heroID: {{ID: "reckless_attack"}}}, heroID)
	s.Require().NoError(err)
	moved := out.Outcome.(MovementOutcome)
	s.Require().Len(moved.Reactions, 1)
	s.Equal(15, moved.Reactions[0].Struck.Roll, "an opportunity attack is not reckless: one die, no pair")
	s.Empty(roller.singles)
}

// strengthSwings answers every reactor with a Strength melee swing, the
// attack Reckless Attack reads.
type strengthSwings struct{}

// AttackFor swings validMeleeDefinition with Strength.
func (strengthSwings) AttackFor(string) (combatActions.Definition, ReactionAnswer) {
	d := validMeleeDefinition()
	d.Attack.Ability = &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 0}
	d.Attack.Damage[0].Properties = []damage.Property{damage.AddsAttackAbilityModifier}
	return d, ReactionSwing
}
