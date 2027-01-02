// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ResumeLendsSuite: a check that waits on its roller's answer is finished by
// resolution.ResumeCheck, which hears the bystanders again; the session
// lends the resume its encounter too (CheckResumeInput.Live,
// rpg-toolkit#3329), by an answer and by a walk away alike.
type ResumeLendsSuite struct {
	waitingCheckBase
	stream *fakeStream
}

func TestResumeLendsSuite(t *testing.T) { suite.Run(t, new(ResumeLendsSuite)) }

// checkSpite is a bystander's status that wants a check by someone who is
// not its holder's ally, reading nothing else.
func checkSpite() map[string]json.RawMessage {
	return map[string]json.RawMessage{"check_spite": json.RawMessage(`{"title":"Spite","again":"replace","effects":[
		{"on":["other_rolled"],"when":[{"roll_kind":["check"],"roller_ally":["no"]}],"do":[{"kind":"offer","to":"holder","for":"spite"}]}]}`)}
}

// spitefulHall is the cleric hall told to a stream, the cleric holding Spite:
// alice appeals, Guidance waits on her answer, and the cleric is told
// nothing (the first roll is lent: alice is his ally).
func (s *ResumeLendsSuite) spitefulHall(rolls []int) {
	session.WithRuleShapesForTest(s.T(), checkSpite())
	s.characters = newFakeCharacters(talkingFighter("alice"), castingCleric())
	s.stream = &fakeStream{}
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: rolls}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, clericHallScene())
	s.onStatuses()
	s.characters.byID["cleric"].Statuses = append(s.characters.byID["cleric"].Statuses, status.Data{ID: "check_spite"})
	s.clericCastsGuidanceOn("alice")

	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().True(out.Paused, "precondition: Guidance waits on her answer")
	s.Require().Empty(wordsShownTo(s.stream, "cleric"), "precondition: the first roll tells him nothing")
}

// TestAnAnsweredCheckTellsTheBystanderNothing: alice declines Guidance; the
// resume hears the cleric's Spite with alice known as his ally: nothing.
func (s *ResumeLendsSuite) TestAnAnsweredCheckTellsTheBystanderNothing() {
	s.spitefulHall([]int{6, 6})

	s.answerAs("alice", session.Decline())

	s.Empty(wordsShownTo(s.stream, "cleric"), "an ally's resumed check is no offer to him")
}

// TestAWalkedAwayCheckTellsTheBystanderNothing: alice walks out of reach
// while asked; the check is declined for her and resumed, and the cleric is
// told nothing.
func (s *ResumeLendsSuite) TestAWalkedAwayCheckTellsTheBystanderNothing() {
	s.spitefulHall([]int{6})

	s.Require().NoError(s.step("alice", 1, 1))

	s.Empty(s.asked("alice"), "precondition: the question is gone")
	s.Empty(wordsShownTo(s.stream, "cleric"), "an ally's resumed check is no offer to him")
}
