// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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

// saveStatus is "Held Fast", ending when its holder throws it off with a
// constitution save of 13 at the end of each of its turns, and also on the
// extras the test names (a count of turns, ...).
func (s *GiveStatusTestSuite) saveStatus(until *status.Until) json.RawMessage {
	return s.compiled(heldFastID, `{"name":"Held Fast","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, until)
}

// edgeStatus is a status that gives its holder an edge on saving throws
// ("advantage" or "disadvantage") and asks nothing.
func (s *GiveStatusTestSuite) edgeStatus(id, word string) json.RawMessage {
	return s.compiled(id, `{"name":"`+id+`","changes":[{"`+word+`":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, nil)
}

func (s *GiveStatusTestSuite) compiled(id, doc string, until *status.Until) json.RawMessage {
	out, err := status.Compile(&status.CompileInput{ID: id, Status: json.RawMessage(doc), Until: until})
	s.Require().NoError(err)

	return out.Library
}

// held gives the hero each status (its id with its library), one after the
// other, and returns the sheet that holds them all.
func (s *GiveStatusTestSuite) held(fixtures *ContestDamageTestSuite, hero *character.Data, libraries map[string]json.RawMessage, order ...string) *character.Data {
	for _, id := range order {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: s.interaction(fixtures, Participant{Character: hero}, Participant{Character: fixtures.bard(1)}),
			Member:      heroID, Library: libraries[id], StatusID: id,
			SourceID: "hall-1", Source: cookRef(), ApplicationID: id + ":" + heroID,
		})
		s.Require().NoError(err)
		hero = fixtures.sheet(out.Resolved, heroID)
	}

	return hero
}

// endsTurn is one turn end of subject, rolled with roller, over the hero (as
// given) and a bard who holds nothing. The output's sheets are the next state.
func (s *GiveStatusTestSuite) endsTurn(fixtures *ContestDamageTestSuite, hero *character.Data, subject string, roller dice.Roller) (*Output, error) {
	machine, err := NewBoundary(&BoundaryInput{
		Crossed: []encounter.Boundary{{Kind: encounter.TurnEnded, Subject: encounter.MemberID(subject), Round: 1}},
		Roller:  roller,
	})
	s.Require().NoError(err)
	interaction := s.interaction(fixtures, Participant{Character: hero}, Participant{Character: fixtures.bard(1)})
	interaction.Machine = machine

	return Resolve(s.ctx, interaction)
}

// after is the hero's sheet an interaction handed back, or the one it was given
// when nothing on it changed and so it did not come back dirty.
func (s *GiveStatusTestSuite) after(fixtures *ContestDamageTestSuite, out *Output, given *character.Data) *character.Data {
	for _, data := range out.DirtyCharacters {
		if data.ID == heroID {
			return fixtures.sheet(out, heroID)
		}
	}

	return given
}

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

// saveWithAnEdge holds Held Fast (the save) and a status named for the edge it
// gives on saving throws, ends the hero's turn with roller, and returns the one
// roll recorded.
func (s *GiveStatusTestSuite) saveWithAnEdge(edge string, roller dice.Roller) FollowUpOutcome {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14), map[string]json.RawMessage{
		heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}}),
		edge:       s.edgeStatus(edge, edge),
	}, heldFastID, edge)

	out, err := s.endsTurn(fixtures, hero, heroID, roller)
	s.Require().NoError(err)
	rolls := s.said(out).FollowUps
	s.Require().Len(rolls, 1, "one save was asked, so one was rolled")

	return rolls[0]
}

// endsTurnListening is the hero's turn end on a bus this test holds, with a
// subscriber on the checks topic that may append a follow-up of its own.
func (s *GiveStatusTestSuite) endsTurnListening(
	fixtures *ContestDamageTestSuite, hero *character.Data, roller dice.Roller,
	listen func(*dnd5eEvents.TurnEndChecksEvent),
) *Output {
	out, err := s.endsTurnListeningWith(fixtures, hero, roller, listen)
	s.Require().NoError(err)

	return out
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
