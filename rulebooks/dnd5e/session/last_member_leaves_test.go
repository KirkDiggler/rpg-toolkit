// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// last_member_leaves_test.go is rpg-project#989's rule that the last member
// leaving a run while a die question is still open closes the run as
// abandoned, and that a member leaving while asked leaves one record of the
// question closed. The Guidance in every test is a REAL cast through the Cast
// door.

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// 3. The last member leaves while asked: on the gate, with no creature to keep
// the run open, the cleric leaves first, then alice while her Unlock waits.
func (s *ClosedRunSuite) TestTheLastMemberLeavingWhileAskedClosesTheRunWithoutAnError() {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), castingCleric())
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{6, 1}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("cleric", 4, 0))
	launchScene(s.T(), mgr, world)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")
	s.clericCastsGuidanceOn("alice")
	paused, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(paused.Paused)
	_, err = mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "cleric"})
	s.Require().NoError(err, "the cleric leaves; alice's question still stands")
	s.Require().Equal("Guidance", s.asked("alice"), "precondition: the question stands")

	out, err := mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err, "the last member leaves while asked")

	s.Require().NotNil(out.Closed, "the run closed because the last member left")
	s.True(s.noSeat("cleric"))
	_, err = mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err, "the closed run's stored form loads")
	s.True(s.noSeat("alice"))
	s.False(s.holds("alice", refs.Conditions.Guided()))
}

// A member leaving while asked leaves exactly one record of her question
// closed, withdrawn, with the reason the member left.
func (s *ClosedRunSuite) TestAMemberLeavingWhileAskedLeavesOneWithdrawnRecordOfTheMemberLeft() {
	s.askedAndUnanswered(clericHallScene())

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err, "alice leaves while asked")

	closed := s.closedBeats("cleric")
	s.Require().Len(closed, 1, "the story holds one record of the question closed")
	s.Equal("withdrawn", closed[0].Fields["answer"])
	s.Equal("the member left", closed[0].Fields["reason"])
}
