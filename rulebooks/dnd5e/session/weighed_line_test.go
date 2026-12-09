// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// weighed_line_test.go is rpg-project#989's rule that the words are heard when
// they are said: while a roll waits on a checked line, another member is not
// offered that line at those who caught it, and saying it is refused. The die
// the first member is asked about comes from a REAL Guidance cast through the
// Cast door, on the speak hall with a cleric beside the fighter.

import (
	"context"
	"errors"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// twoLineHall is the cleric's hall whose goblin offers two checked lines.
func twoLineHall() scene {
	hall := clericHallScene()
	hall.Monsters[0].Options = append(hall.Monsters[0].Options, threatLine())

	return hall
}

// offeredAtTheGoblin is the ids of the lines a member is offered at the goblin
// on the panel, available or not.
func (s *waitingCheckBase) offeredAtTheGoblin(member string) []string {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	var ids []string
	for _, d := range out.Declarations {
		for _, row := range d.SpeakOptions {
			if row.Target == "goblin" {
				ids = append(ids, row.OptionID)
			}
		}
	}

	return ids
}

// 1. A line being weighed is not offered to another member; the others are.
func (s *WeighedLineSuite) TestALineBeingWeighedIsNotOfferedToAnotherMember() {
	s.askedAndUnanswered(twoLineHall())
	s.theClericActs()

	offered := s.offeredAtTheGoblin("cleric")

	s.Require().NotEmpty(offered, "the cleric is offered lines at the goblin")
	s.NotContains(offered, "appeal", "alice has just said it")
	s.Contains(offered, "threaten", "the goblin's other line is still offered")
}

// say is a member saying one line to the goblin.
func (s *waitingCheckBase) say(member, line string) (*session.SpeakOutput, error) {
	return s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: member, Target: "goblin", OptionID: line,
	})
}

// 2. Saying it anyway is a refusal that names who said it, and writes nothing.
func (s *WeighedLineSuite) TestSayingALineBeingWeighedIsRefusedWithTheSentenceAndWritesNothing() {
	s.askedAndUnanswered(twoLineHall())
	s.theClericActs()
	before := lastSeq(storyBeats(s.T(), s.mgr, "sess", "cleric"))

	_, err := s.say("cleric", "appeal")

	s.Require().ErrorIs(err, session.ErrLineWeighed)
	s.NotErrorIs(err, session.ErrNoOption, "it is not a line she was never offered")
	s.False(errors.Is(err, session.ErrLockWorked), "and not the other refusal")
	s.Contains(err.Error(), "has just said it")
	s.Contains(err.Error(), s.characters.byID["alice"].Name, "the sentence names the first member")
	s.Equal(before, lastSeq(storyBeats(s.T(), s.mgr, "sess", "cleric")), "nothing was written")
	s.Equal("Guidance", s.asked("alice"), "alice's question still stands")
}

// 5. The first member answers: the line is offered again by its ordinary rules.
func (s *WeighedLineSuite) TestTheLineIsOfferedAgainOnceTheFirstMemberAnswers() {
	s.askedAndUnanswered(twoLineHall())
	s.theClericActs()
	s.Require().NotContains(s.offeredAtTheGoblin("cleric"), "appeal", "precondition: it is weighed")

	s.answerAs("alice", session.Decline())

	s.Contains(s.offeredAtTheGoblin("cleric"), "appeal")
}

// 5. The first member walks away, so the roll is kept: the line is offered again.
func (s *WeighedLineSuite) TestTheLineIsOfferedAgainOnceTheFirstMembersRollIsKept() {
	s.askedAndUnanswered(twoLineHall())
	s.theClericActs()
	s.Require().NotContains(s.offeredAtTheGoblin("cleric"), "appeal", "precondition: it is weighed")

	s.Require().NoError(s.step("alice", 1, 1), "out of reach: the roll is kept")

	s.Contains(s.offeredAtTheGoblin("cleric"), "appeal")
}

// 5. The first member leaves while asked: the line is offered again.
func (s *WeighedLineSuite) TestTheLineIsOfferedAgainOnceTheFirstMemberLeaves() {
	s.askedAndUnanswered(twoLineHall())
	s.theClericActs()
	s.Require().NotContains(s.offeredAtTheGoblin("cleric"), "appeal", "precondition: it is weighed")

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err)

	s.Contains(s.offeredAtTheGoblin("cleric"), "appeal")
}

// 6. Two members asked at once about two different lines: both stand, each
// line is held from the other, both verdicts land once.
func (s *WeighedLineSuite) TestTwoMembersAskedAboutTwoDifferentLinesBothLandOnce() {
	s.clericHallOn([]int{6, 6, 1, 1, 1}, twoLineHall())
	s.holdOffers("cleric", "inspired")
	s.theClericActs()
	_, err := s.say("alice", "appeal")
	s.Require().NoError(err)
	_, err = s.say("cleric", "threaten")
	s.Require().NoError(err, "a different line is not held from the cleric")
	s.Require().Equal("Guidance", s.asked("alice"))
	s.Require().Equal("Bardic Inspiration", s.asked("cleric"), "both questions stand")
	s.NotContains(s.offeredAtTheGoblin("cleric"), "appeal")
	s.NotContains(s.offeredAtTheGoblin("alice"), "threaten")

	s.answerAs("alice", session.Decline())
	s.answerAs("cleric", session.Decline())

	s.Len(s.spokeBeats("alice"), 1, "alice's verdict landed once")
	s.Len(s.spokeBeats("cleric"), 1, "the cleric's verdict landed once")
}
