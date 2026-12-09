// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// run_ends_with_question_test.go is rpg-project#989's rule that a run that
// ends, or a member who leaves, with a die question open, leaves nothing
// behind: the question is closed, the run is saved and loads, and both stored
// sheets hold no cast and no Guided. The Guidance in every test is a REAL cast
// through the Cast door, on the speak hall with an ending the cleric reaches.

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// clericEndingHall is the cleric's hall with an ending the CLERIC reaches: the
// cell beside her.
func clericEndingHall() scene {
	hall := clericHallScene()
	hall.Endings = []encounter.EndingInput{{
		Key: "out", Trigger: encounter.TriggerReachedPosition{Position: spatial.Position{X: 3, Y: 2}, Member: "cleric"},
	}}
	return hall
}

// askedAndUnanswered casts Guidance on alice and leaves her asked about it.
func (s *waitingCheckBase) askedAndUnanswered(hall scene) {
	s.clericHallOn([]int{6, 1}, hall)
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().Equal("Guidance", s.asked("alice"), "precondition: alice is asked and has not answered")
}

// noSeat reports whether a character holds no seat.
func (s *waitingCheckBase) noSeat(character string) bool {
	_, err := s.mgr.Seat(context.Background(), &session.SeatInput{Character: character})
	return err != nil
}

// 1. An ending while a question is open.
func (s *ClosedRunSuite) TestAnEndingWhileAQuestionIsOpenClosesTheRunAndTheQuestion() {
	s.askedAndUnanswered(clericEndingHall())

	s.Require().NoError(s.step("cleric", 3, 2), "the cleric steps onto the ending")

	status, err := s.mgr.Status(context.Background(), &session.StatusInput{Session: "sess"})
	s.Require().NoError(err)
	s.False(status.Open, "the run is closed")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: "any", Answer: session.Take(""),
	})
	s.Require().ErrorIs(err, session.ErrNoWindow, "alice is asked nothing")
	s.True(s.noSeat("alice"), "alice holds no seat")
	s.True(s.noSeat("cleric"), "the cleric holds no seat")
	s.False(s.holds("alice", refs.Conditions.Guided()), "the fighter carries no Guided")
	s.False(s.keepsTheCast(), "the cleric holds no cast")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 1, "the question is recorded closed")
	s.Equal("withdrawn", closed[0].Fields["answer"])
	s.Equal("the run ended", closed[0].Fields["reason"])
}

// 2. The asked member leaves while asked.
func (s *ClosedRunSuite) TestTheAskedMemberLeavingWhileAskedLeavesTheRunSound() {
	s.askedAndUnanswered(clericHallScene())

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err, "alice leaves while asked")

	s.theClericActs()
	s.True(s.noSeat("alice"))
	s.False(s.holds("alice", refs.Conditions.Guided()), "her sheet holds no Guided")
	s.False(s.keepsTheCast(), "the cleric's holds no cast")
	s.Empty(s.spokeBeats("cleric"), "nothing was recorded as a verdict")
}
