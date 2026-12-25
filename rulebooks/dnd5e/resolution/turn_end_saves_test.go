// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// The save a held status asks for at its holder's turn end is rolled
// (rpg-project#1695, on the rules half rpg-project#1694): the boundary publishes
// the checks topic after the turn's end and rolls each save asked with the real
// saving throw. A constitution save of 13 is the one asked throughout; the hero
// has constitution 14, so a plus 2 (a plus 4 when proficient).

const (
	heldFastID = "held-fast"
	conSaveDC  = 13
	// failingFace and passingFace are the d20 the tests script: with the hero's
	// plus 2 they total 7 and 17 against 13.
	failingFace = 5
	passingFace = 15
)

func (s *GiveStatusTestSuite) TestFollowUpRefusesAnUnreadableStatusNameEvenWhenItWouldStay() {
	fixtures := s.fixtures()
	_, err := s.endsTurnListeningWith(fixtures, fixtures.saver(14), fixedRoller{face: failingFace},
		func(event *dnd5eEvents.TurnEndChecksEvent) {
			source := StatusSourceRef("unheld")
			event.FollowUps = append(event.FollowUps, dnd5eEvents.FollowUp{
				SaverID: heroID, Ability: abilities.CON, DC: conSaveDC,
				Cause: dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerFeature, EffectRef: &source},
				OnSuccess: dnd5eEvents.Consequence{
					Owner: dnd5eEvents.ConditionAddress{
						MemberID: heroID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "unheld:hero",
					}, Reason: "saved",
				},
			})
		})
	s.EqualError(err, `resolution: the status ending on "hero" (unheld:hero) has no name that can be read, and the machinery's name is never told`)
}

func (s *GiveStatusTestSuite) endsTurnListeningWith(
	fixtures *ContestDamageTestSuite, hero *character.Data, roller dice.Roller,
	listen func(*dnd5eEvents.TurnEndChecksEvent),
) (*Output, error) {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: heroID, Round: 1}},
		Roller:  roller,
	})
	s.Require().NoError(err)
	interaction := s.interaction(fixtures, Participant{Character: hero}, Participant{Character: fixtures.bard(1)})
	interaction.Machine = machine
	bus := events.NewEventBus()
	_, err = dnd5eEvents.TurnEndChecksTopic.On(bus).Subscribe(s.ctx,
		func(_ context.Context, event *dnd5eEvents.TurnEndChecksEvent) error {
			listen(event)
			return nil
		})
	s.Require().NoError(err)

	return resolveOn(s.ctx, interaction, newSurface(bus))
}

// A FOLLOW-UP THAT SAYS NOTHING (neither consequence names an owner) is refused.
func (s *GiveStatusTestSuite) TestAFollowUpWithNeitherConsequenceIsRefused() {
	fixtures := s.fixtures()
	_, err := s.endsTurnListeningWith(fixtures, fixtures.saver(14), fixedRoller{face: failingFace},
		func(event *dnd5eEvents.TurnEndChecksEvent) {
			event.FollowUps = append(event.FollowUps, dnd5eEvents.FollowUp{
				SaverID: heroID, Ability: abilities.CON, DC: conSaveDC,
				Cause: dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerFeature, EffectRef: refs.Spells.ViciousMockery()},
			})
		})
	s.Require().ErrorIs(err, ErrBadAction)
	s.EqualError(err, `resolution: invalid action definition: a turn-end check by "hero" names no owner for either answer to end`)
}

// A TURN END WHERE NOBODY ASKS still publishes the checks topic once, after the turn's
// end and before the next crossing, with or without a roller. The existing boundary tests (TestEveryCrossingReachesTheBusInOrder
// and the rest of boundary_test.go, boundary_ended_test.go) are the proof that
// no roller and nobody asking is today's behaviour.
func (s *BoundaryTestSuite) TestTheChecksComeAfterTheTurnsEndAndBeforeTheNextCrossing() {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{
			{Kind: encounter.TurnEnded, Subject: "alice", Round: 1},
			{Kind: encounter.TurnStarted, Subject: "bob", Round: 1},
		},
		Roller: fixedRoller{face: passingFace},
	})
	s.Require().NoError(err)

	h := &heard{}
	bus := events.NewEventBus()
	h.listen(s.ctx, bus)
	var checks []dnd5eEvents.TurnEndChecksEvent
	_, err = dnd5eEvents.TurnEndChecksTopic.On(bus).Subscribe(s.ctx,
		func(_ context.Context, event *dnd5eEvents.TurnEndChecksEvent) error {
			checks = append(checks, *event)
			h.order = append(h.order, "checks:"+event.SubjectID)
			return nil
		})
	s.Require().NoError(err)

	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        s.world(),
		Participants: []Participant{{Character: probeSheet(heroID)}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(bus))
	s.Require().NoError(err)

	s.Equal([]string{"end:alice", "checks:alice", "start:bob"}, h.order,
		"the checks follow the turn's end at the same crossing, and only a turn's end")
	s.Require().Len(checks, 1)
	s.Equal(1, checks[0].Round)
	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok)
	s.Equal(2, boundary.Announced)
}
