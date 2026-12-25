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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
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

// THE HEADLINE. A die that fails leaves the status held and records the roll;
// the next turn end, with a die that succeeds, throws it off with the reason
// saved and records the roll as a success.
func (s *GiveStatusTestSuite) TestAFailedSaveAtTheTurnEndLeavesItAndASuccessThrowsItOff() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)
	holding := fixtures.conditionRefs(hero)
	s.Require().NotEmpty(holding, "the hero holds the status before any turn ends")

	failed, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: failingFace})
	s.Require().NoError(err)
	rolls := s.said(failed).FollowUps
	s.Require().Len(rolls, 1, "one save was asked, so one was rolled")
	s.Equal(heroID, rolls[0].SaverID)
	s.Equal(abilities.CON, rolls[0].Ability)
	s.Equal(failingFace+2, rolls[0].Save.Result.Total, "a 5 with the hero's plus 2")
	s.Equal(conSaveDC, rolls[0].Save.Result.DC)
	s.False(rolls[0].Save.Result.Success)
	heroAfterFail := s.after(fixtures, failed, hero)
	s.Equal(holding, fixtures.conditionRefs(heroAfterFail), "a failed save leaves the exact held status")

	passed, err := s.endsTurn(fixtures, heroAfterFail, heroID, fixedRoller{face: passingFace})
	s.Require().NoError(err)
	ended := s.said(passed).Ended
	s.Require().Len(ended, 1, "the success throws off the one status")
	s.Equal("saved", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	saved := s.said(passed).FollowUps
	s.Require().Len(saved, 1)
	s.Equal(passingFace+2, saved[0].Save.Result.Total)
	s.True(saved[0].Save.Result.Success)
	s.Empty(fixtures.conditionRefs(s.after(fixtures, passed, heroAfterFail)), "the status is gone from the sheet handed back")
	// The failed turn end ended nothing: read after the one that did.
	s.Empty(s.said(failed).Ended, "a failed save ends nothing")
}

func (s *GiveStatusTestSuite) TestFollowUpNamesStatusKeptByFailedTurnEndSave() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	held := s.recordsOn(hero)
	s.Require().NotEmpty(held)

	out, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: failingFace})
	s.Require().NoError(err)
	rolls := s.said(out).FollowUps
	s.Require().Len(rolls, 1)
	s.rolled(rolls[0], heroID, abilities.CON, failingFace+2, conSaveDC)
	s.Require().Less(rolls[0].Save.Result.Total, rolls[0].Save.Result.DC)
	s.Equal(held, s.recordsOn(s.after(fixtures, out, hero)))
	proof, err := json.Marshal(rolls[0])
	s.Require().NoError(err)
	s.T().Logf("Failed save that leaves a status: %s", proof)
	s.Equal(encounter.SpellIdentity{Ref: "site:statuses:well-fed", Name: "Held Fast"}, rolls[0].Source)
}

func (s *GiveStatusTestSuite) TestFollowUpNamesStatusEndedByPassedTurnEndSave() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	out, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: passingFace})
	s.Require().NoError(err)
	boundary := s.said(out)
	s.Require().Len(boundary.FollowUps, 1)
	s.Require().True(boundary.FollowUps[0].Save.Result.Success)
	s.told(boundary.Ended, heroID, "Held Fast", "saved")
	s.Equal(encounter.SpellIdentity{Ref: "site:statuses:well-fed", Name: "Held Fast"}, boundary.FollowUps[0].Source)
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

// A turn end of ANOTHER member rolls nothing for the holder.
func (s *GiveStatusTestSuite) TestAnotherMembersTurnEndRollsNothingForTheHolder() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	own, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: failingFace})
	s.Require().NoError(err)
	s.Require().Len(s.said(own).FollowUps, 1, "the holder's own turn end rolls once")

	other, err := s.endsTurn(fixtures, hero, bardID, fixedRoller{face: failingFace})
	s.Require().NoError(err)
	s.Len(s.said(other).FollowUps, 0, "the bard's turn end rolls nothing for the hero")
}

// COMPOSED: a holder who also holds disadvantage on saving throws rolls two d20
// and keeps the lower.
func (s *GiveStatusTestSuite) TestADisadvantagedHolderRollsTwoAndKeepsTheLower() {
	rolled := s.saveWithAnEdge("disadvantage", &scriptedRoller{single: 11, pair: []int{17, failingFace}})

	trace := dieOf(s.T(), rolled.Save.Result.Calculation)
	s.Equal([]int{17, failingFace}, trace.FinalRolls, "two d20 were rolled")
	s.Equal([]int{1}, trace.KeptIndices, "the second, the lower, was kept")
	s.Equal(failingFace, rolled.Save.Result.Roll)
	s.Equal(failingFace+2, rolled.Save.Result.Total)
	s.False(rolled.Save.Result.Success)
	keep := keepOf(s.T(), rolled.Save.Result.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("disadvantage", keep.Imposed[0].Name, "the status says its own name as the source")
}

// COMPOSED: and with advantage, the higher.
func (s *GiveStatusTestSuite) TestAnAdvantagedHolderRollsTwoAndKeepsTheHigher() {
	rolled := s.saveWithAnEdge("advantage", &scriptedRoller{single: 11, pair: []int{failingFace, 17}})

	trace := dieOf(s.T(), rolled.Save.Result.Calculation)
	s.Equal([]int{failingFace, 17}, trace.FinalRolls, "two d20 were rolled")
	s.Equal([]int{1}, trace.KeptIndices, "the second, the higher, was kept")
	s.Equal(17, rolled.Save.Result.Roll)
	s.Equal(17+2, rolled.Save.Result.Total)
	s.True(rolled.Save.Result.Success)
	keep := keepOf(s.T(), rolled.Save.Result.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepAdvantage, keep.Rule)
	s.Require().Len(keep.Granted, 1)
	s.Equal("advantage", keep.Granted[0].Name)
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

// THE HOLDER'S OWN MODIFIER is in the total: a hero proficient in constitution
// saves adds 2 and 2, so a 9 is exactly 13 and passes a DC of 13.
func (s *GiveStatusTestSuite) TestTheHoldersOwnSavingThrowModifierIsInTheTotal() {
	fixtures := s.fixtures()
	proficient := fixtures.saver(14)
	proficient.SavingThrows[abilities.CON] = shared.Proficient
	hero := s.held(fixtures, proficient,
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	out, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: 9})
	s.Require().NoError(err)
	rolls := s.said(out).FollowUps
	s.Require().Len(rolls, 1)
	s.Equal(9+2+2, rolls[0].Save.Result.Total, "the die, constitution 14 and the proficiency bonus")
	s.True(rolls[0].Save.Result.Success)
}

// THE COUNT RUNS OUT FIRST: at the last turn of a count the status ends as the
// count and nothing is asked.
func (s *GiveStatusTestSuite) TestACountRunningOutAtTheTurnEndAsksNothing() {
	fixtures := s.fixtures()
	turns := 2
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Turns: &turns, Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	first, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: failingFace})
	s.Require().NoError(err)
	s.Require().Len(s.said(first).FollowUps, 1, "the first turn end of the count asks and rolls")
	heroAfterFirst := s.after(fixtures, first, hero)

	last, err := s.endsTurn(fixtures, heroAfterFirst, heroID, fixedRoller{face: passingFace})
	s.Require().NoError(err)
	ended := s.said(last).Ended
	s.Require().Len(ended, 1)
	s.Equal("duration", ended[0].Reason, "the count ended it, not a save")
	s.Len(s.said(last).FollowUps, 0, "nothing was asked at the turn the count ran out")
}

// NO ROLLER, A SAVE ASKED: refused, naming the saver.
func (s *GiveStatusTestSuite) TestASaveAskedWithNoRollerIsRefusedNamingTheSaver() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	_, err := s.endsTurn(fixtures, hero, heroID, nil)
	s.Require().ErrorIs(err, ErrNoRoller)
	s.EqualError(err, `resolution: no roller: a turn end asks "hero" for a Constitution saving throw and the boundary was given no roller`)
}

// THE FAILURE'S OWN CONSEQUENCE is delivered on a failure, by the same path:
// a follow-up a subscriber appends that ends the held status when the save fails.
func (s *GiveStatusTestSuite) TestAFailedSaveDeliversTheFailuresConsequence() {
	fixtures := s.fixtures()
	hero := s.held(fixtures, fixtures.saver(14),
		map[string]json.RawMessage{heldFastID: s.saveStatus(&status.Until{Save: &status.UntilSave{Ability: "constitution", DC: conSaveDC}})},
		heldFastID)

	// The held status's exact address is told by its own ending.
	probe, err := s.endsTurn(fixtures, hero, heroID, fixedRoller{face: passingFace})
	s.Require().NoError(err)
	told := s.said(probe).Ended
	s.Require().Len(told, 1)
	owner := dnd5eEvents.ConditionAddress{
		MemberID: string(told[0].Address.MemberID), ConditionRef: told[0].Address.ConditionRef, SourceID: told[0].Address.SourceID,
	}

	// A holder who has a status that asks nothing but whose failure ends it:
	// the real status's own question is answered by a success it never gets
	// here (the die fails), so only the subscriber's follow-up can end it.
	out := s.endsTurnListening(fixtures, hero, fixedRoller{face: failingFace},
		func(event *dnd5eEvents.TurnEndChecksEvent) {
			event.FollowUps = append(event.FollowUps, dnd5eEvents.FollowUp{
				SaverID: heroID, Ability: abilities.CON, DC: conSaveDC,
				Cause:     dnd5eEvents.SaveCause{Trigger: dnd5eEvents.SaveTriggerFeature, EffectRef: refs.Spells.ViciousMockery()},
				OnFailure: dnd5eEvents.Consequence{Owner: owner, Reason: "worn down"},
			})
		})
	rolls := s.said(out).FollowUps
	s.Require().Len(rolls, 2, "the status's own question and the subscriber's, in the order asked")
	for _, roll := range rolls {
		s.Equal(heroID, roll.SaverID)
		s.Equal(abilities.CON, roll.Ability)
		s.Equal(failingFace+2, roll.Save.Result.Total)
		s.Equal(conSaveDC, roll.Save.Result.DC)
		s.False(roll.Save.Result.Success)
	}
	ended := s.said(out).Ended
	s.Require().Len(ended, 1)
	s.Equal("worn down", ended[0].Reason, "the failure's consequence ended it")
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
