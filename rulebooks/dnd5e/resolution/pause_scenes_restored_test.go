// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Restored from adddf575 pause_scenes_test.go, the post-hit reaction ported
// to the wrath_of_the_storm status ([wrathHero]) and the opportunity offer's
// source to the opportunity_attack status.

// TestAPostHitInsideAMovementReportsTheSettledReactionWithThePause: the
// wolf's opportunity attack hits, and the hero's post-hit reaction pauses the
// step. The hit is told with the pause, on the movement outcome, and its
// payer is charged with it: the wolf comes back spent on the paused output.
// Resuming with that spent sheet tells only the continued half and charges
// nobody again.
func TestAPostHitInsideAMovementReportsTheSettledReactionWithThePause(t *testing.T) {
	out, err := heroStepsPastWolf(t, wrathHero(t), monsters.NewWolf(wolfID).ToData(),
		// The script carries the dice a reaction answered without asking would
		// throw (the wolf's save, the storm's 2d8), so a pause that does not
		// come shows as the finding it is rather than as a short script.
		heroStep(t, &everyoneSwings{}, &actionRoller{singles: []int{15, 5}, damage: [][]int{{5, 5}, {3}}}))
	require.NoError(t, err)
	require.NotNil(t, out.Posed, "the hero is asked about the storm: the step pauses")
	assert.Equal(t, PausePostHit, out.Posed.Kind)

	settled, ok := out.Outcome.(MovementOutcome)
	require.True(t, ok, "the settled reaction is the paused output's outcome")
	require.Len(t, settled.Reactions, 1)
	require.Equal(t, wolfID, settled.Reactions[0].ReactorID)
	require.True(t, settled.Reactions[0].Struck.Hit, "the hit settled before the pause")
	require.Positive(t, settled.Reactions[0].Struck.Damage, "and dealt its damage")
	spent := dirtyMonster(t, out, wolfID)
	require.Zero(t, spent.SlotsLeft(coreCombat.ActionReaction), "the reaction told at the pause is paid at the pause")

	machine, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: dice.NewRoller()})
	require.NoError(t, err)
	var hero *character.Data
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == heroID {
			hero = sheet
		}
	}
	require.NotNil(t, hero)
	resumed, err := heroStepsPastWolf(t, hero, spent, machine)
	require.NoError(t, err, "the paused reaction is not charged a second time")
	require.Nil(t, resumed.Posed)
	moved := resumed.Outcome.(MovementOutcome)
	require.Len(t, moved.Reactions, 1, "only the paused reaction's continuation")
	require.True(t, moved.Reactions[0].Struck.Continued)
	require.Zero(t, moved.Reactions[0].Struck.Damage, "the hit is not told twice")
}

// TestAnOpportunityAskIsAPauseWithItsPrice: the step asks both players at
// once, one PauseOpportunity each, priced at one reaction and naming what
// offers it — and the ask stops the step (E8): the output does not report the
// mover as moved.
func (s *MovementTestSuite) TestAnOpportunityAskIsAPauseWithItsPrice() {
	out := s.askedStep()
	s.Nil(out.Posed, "the asks ride the outcome, all standing at once")
	moved := out.Outcome.(MovementOutcome)
	s.Empty(moved.Reactions, "nobody swung yet")
	s.Equal(spatial.Position{}, moved.From, "an asked step has not settled")
	s.Equal(spatial.Position{}, moved.To, "so the mover is not reported as moved")
	s.Require().Len(moved.Asked, 2)
	for i, reactor := range []string{"alice", "zara"} {
		asked := moved.Asked[i]
		s.Equal(PauseOpportunity, asked.Kind)
		s.Equal(reactor, asked.Ask.Audience)
		s.Equal("Opportunity Attack", asked.Ask.Offer.Name)
		s.Equal(status.RefOf("opportunity_attack").String(), asked.Ask.Offer.Ref.String(),
			"the offer names its source")
		s.Equal(reactionCost(reactor, ""), asked.Cost, "one reaction")
		_, err := readFrozen(asked.Frozen)
		s.Require().NoError(err)
	}
	s.Equal(reactorReactions, reactionsLeft(out, "alice"), "asking costs nothing")
	s.Equal(reactorReactions, reactionsLeft(out, "zara"))
}

// TestTakingAnOpportunitySpendsTheReactorsReaction: alice takes hers, resumed
// in the world before the step. She swings, then the step lands; exactly one
// of her reactions is spent through the door; the reaction names its source;
// and zara — asked too, answering nothing — keeps hers.
func (s *MovementTestSuite) TestTakingAnOpportunitySpendsTheReactorsReaction() {
	asked := s.askedStep().Outcome.(MovementOutcome).Asked[0]

	machine, err := Resume(&ResumeInput{Pause: asked, Answer: Take(""), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err := s.runMachine(machine, nil, "alice", "zara")
	s.Require().NoError(err, "reach is measured in the pre-step world, where the wolf still stands")

	moved := out.Outcome.(MovementOutcome)
	s.Require().Len(moved.Reactions, 1, "the swing")
	s.Equal("alice", moved.Reactions[0].ReactorID)
	s.Equal(wolfID, moved.Reactions[0].Against)
	s.Equal(status.RefOf("opportunity_attack").String(), moved.Reactions[0].ConditionRef)
	s.Equal("Opportunity Attack", moved.Reactions[0].ConditionName)
	s.Equal(spatial.Position{X: 2, Y: 1}, moved.From, "then the step")
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To)
	s.Empty(moved.Asked, "a taken question asks nobody again")
	s.Equal(reactorReactions-1, reactionsLeft(out, "alice"), "exactly one reaction")
	s.Equal(reactorReactions, reactionsLeft(out, "zara"), "only the payer is billed")
}
