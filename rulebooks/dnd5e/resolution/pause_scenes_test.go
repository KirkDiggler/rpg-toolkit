// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// heroStepsPastWolf announces the hero stepping out of the wolf's reach, in
// the action world, with the wolf's own opportunity attack attached for real.
func heroStepsPastWolf(
	t *testing.T, hero *character.Data, wolf *monster.Data, machine Machine,
) (*Output, error) {
	t.Helper()
	if len(twinHeld(wolf.Statuses, "opportunity_attack")) == 0 {
		wolf.Statuses = append(wolf.Statuses, status.FreeReactions()...)
	}
	bus := events.NewEventBus()
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: wolf}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
}

// heroStep is the hero's step out of the wolf's reach, swung at by anybody
// the capability lets swing.
func heroStep(t *testing.T, reactions ReactionAttacks, roller dice.Roller) Machine {
	t.Helper()
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: reactions, Roller: roller,
	})
	require.NoError(t, err)
	return machine
}

// dirtyMonster is the wolf as the output handed it back to be saved.
func dirtyMonster(t *testing.T, out *Output, id string) *monster.Data {
	t.Helper()
	for _, data := range out.DirtyMonsters {
		if data.ID == id {
			return data
		}
	}
	require.Failf(t, "no dirty monster", "%q did not come back to be saved", id)
	return nil
}

// TestAMonstersOpportunityAttackSpendsItsReactionAtTheDoor: the wolf swings
// at a hero leaving its reach, and the door charges its one reaction through
// Monster.SpendReaction — exactly once, or the second charge would have failed
// the walk.
func TestAMonstersOpportunityAttackSpendsItsReactionAtTheDoor(t *testing.T) {
	out, err := heroStepsPastWolf(t, actionHero(), monsters.NewWolf(wolfID).ToData(),
		heroStep(t, &everyoneSwings{}, &actionRoller{singles: []int{15}, damage: [][]int{{3}}}))
	require.NoError(t, err)
	moved := out.Outcome.(MovementOutcome)
	require.Len(t, moved.Reactions, 1, "the wolf swung")
	require.Equal(t, wolfID, moved.Reactions[0].ReactorID)

	spent := dirtyMonster(t, out, wolfID)
	require.Zero(t, spent.SlotsLeft(coreCombat.ActionReaction), "the meter is on the monster's own sheet")
	reloaded, err := monster.LoadFromData(context.Background(), spent, events.NewEventBus())
	require.NoError(t, err)
	require.False(t, reloaded.CanReact())
}

// TestADrivenReactorWhoCannotPayDoesNotReact: a monster whose reaction was
// spent before the step is passed over rather than vetoing it: its
// opportunity attack status offers nothing it cannot pay. Nothing rolls,
// nothing is told, and the step settles.
func TestADrivenReactorWhoCannotPayDoesNotReact(t *testing.T) {
	cast, wolf := monsterCast(t)
	require.NoError(t, payAtTheDoor(context.Background(), reactionCost(wolfID), cast))
	roller := &actionRoller{}
	out, err := heroStepsPastWolf(t, actionHero(), wolf.ToData(), heroStep(t, &everyoneSwings{}, roller))
	require.NoError(t, err, "an unpayable driven reactor is a reaction that did not happen")
	moved := out.Outcome.(MovementOutcome)
	require.Empty(t, moved.Reactions)
	require.Zero(t, roller.calls, "the charge comes before any dice")
	require.Equal(t, spatial.Position{X: 5, Y: 1}, moved.To, "the step settles")
}

// askEveryone answers every reactor with a question.
type askEveryone struct{}

func (askEveryone) AttackFor(string) (combatActions.Definition, ReactionAnswer) {
	return validMeleeDefinition(), ReactionAsk
}

// askedStep is the wolf stepping out of alice's and zara's reach, with both
// players asked.
func (s *MovementTestSuite) askedStep() *Output {
	in := s.stepInput()
	in.Reactions = askEveryone{}
	out, err := s.runStep(in, nil, "alice", "zara")
	s.Require().NoError(err)
	return out
}

// TestATakenOpportunityThatCannotPayIsRefused: a player's Take is the whole
// of its call, so a reaction spent in the meantime refuses the answer with
// ErrCannotPay rather than passing it over. Alice comes back still holding
// what offered the swing, so the yes lands ([payIfLands]), and with her
// reaction spent.
func (s *MovementTestSuite) TestATakenOpportunityThatCannotPayIsRefused() {
	asked := s.askedStep().Outcome.(MovementOutcome).Asked[0]
	machine, err := Resume(&ResumeInput{Pause: asked, Answer: Take(""), Roller: dice.NewRoller()})
	s.Require().NoError(err)

	in := s.input(machine, "alice", "zara")
	for _, p := range in.Participants {
		if p.Character != nil && p.Character.ID == "alice" {
			p.Character.ActionEconomy.ReactionsRemaining = 0
		}
	}
	_, err = resolveOn(s.ctx, in, newSurface(events.NewEventBus()))
	s.Require().ErrorIs(err, ErrCannotPay)
}

// TestDecliningAnOpportunitySpendsNothing: the step lands with nothing to
// report, and nobody's meter moves.
func (s *MovementTestSuite) TestDecliningAnOpportunitySpendsNothing() {
	asked := s.askedStep().Outcome.(MovementOutcome).Asked[0]

	machine, err := Resume(&ResumeInput{Pause: asked, Answer: Decline(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	out, err := s.runMachine(machine, nil, "alice", "zara")
	s.Require().NoError(err)

	moved := out.Outcome.(MovementOutcome)
	s.Equal(wolfID, moved.Mover)
	s.Equal(spatial.Position{X: 5, Y: 1}, moved.To, "the step lands")
	s.Empty(moved.Reactions)
	s.Equal(reactorReactions, reactionsLeft(out, "alice"))
	s.Equal(reactorReactions, reactionsLeft(out, "zara"))
}

// allyID is a second target standing beside the hero, holding a Resistance
// die so its save pauses the cast after the hero's has resolved.
const allyID = "ally-1"
