// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// waiting_offers_test.go is rpg-project#989's rule that a waiting check asks
// about each offered die in turn: one question, then the next, each its own
// window with its own roll-window record. The member holds the two real
// offering conditions, Guided and Inspired, on the small speak hall of
// waiting_check_test.go, never the castle.

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// holdOffers puts the named real dice on a member's stored sheet, in the
// order given: "guided" and "inspired". The sheet's list order is the order
// the questions are asked in. They are given in the one system the session
// reads the member through: as statuses, with their giver and die, when it
// reads her statuses ([heldOf]), else as conditions.
func (s *waitingCheckBase) holdOffers(id string, which ...string) {
	ctx := context.Background()
	statuses := heldOf(s.T(), s.mgr, s.session(), id).Statuses
	stored, err := s.characters.GetCharacter(ctx, id)
	s.Require().NoError(err)
	for _, w := range which {
		if statuses {
			stored.Statuses = append(stored.Statuses, offeredDie(w)...)
			continue
		}
		var raw json.RawMessage
		switch w {
		case "guided":
			c, cerr := conditions.NewGuidedCondition(conditions.NewGuidedConditionInput{
				MemberID: id, SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
			})
			s.Require().NoError(cerr)
			raw, err = c.ToJSON()
		case "inspired":
			raw, err = conditions.NewInspiredCondition(id, "bard-1", conditions.InspiredDie).ToJSON()
		}
		s.Require().NoError(err)
		stored.Conditions = append(stored.Conditions, raw)
	}
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// session is the run the scene plays: "sess" unless a test relaunched it.
func (s *waitingCheckBase) session() string {
	if s.run == "" {
		return "sess"
	}
	return s.run
}

// holds reads whether a member's stored sheet still carries one condition.
func (s *waitingCheckBase) holds(id string, ref *core.Ref) bool {
	if held := heldOf(s.T(), s.mgr, s.session(), id); held.Statuses {
		return rowOf(held.Rows, ref.ID)
	}
	stored, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	for _, raw := range stored.Conditions {
		var peek struct {
			Ref *core.Ref `json:"ref"`
		}
		if json.Unmarshal(raw, &peek) == nil && peek.Ref != nil && peek.Ref.ID == ref.ID {
			return true
		}
	}
	return false
}

// asked is the offer the member's open question is about, by name; empty when
// no question stands.
func (s *waitingCheckBase) asked(member string) string {
	row := s.rowsOf(member)[session.VerbReact]
	if row.Reaction == nil {
		return ""
	}
	return row.Reaction.Name
}

// answerAs answers the member's open question.
func (s *waitingCheckBase) answerAs(member string, choice session.Answer) {
	row := s.rowsOf(member)[session.VerbReact]
	s.Require().NotEmpty(row.ID, "no question stands for %s", member)
	_, err := s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: member, DeclarationID: row.ID, Answer: choice,
	})
	s.Require().NoError(err)
}

// opened and closed are the roll-window beats a member witnessed.
func (s *waitingCheckBase) openedBeats(member string) []witnessed {
	return beatsNamed(storyBeats(s.T(), s.mgr, "sess", member), encounter.BeatRollWindowOpened)
}

// alice's roll is 6 and her persuasion adds 1 against the appeal's DC 9, so
// Guidance (a d4) and Bardic Inspiration (a d6) are the dice that could
// carry it over: a face of 1 leaves it short, a face of 3 or more clears it.

// 1. The second question is posed as a window of its own.
func (s *WaitingOffersSuite) TestADeclinedFirstDieAsksTheSecondInAWindowOfItsOwn() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().True(out.Paused)
	s.Equal("Guidance", s.asked("alice"), "the condition granted first is asked first")
	firstRow := s.rowsOf("alice")[session.VerbReact].ID

	s.answerAs("alice", session.Decline())

	s.Equal("Bardic Inspiration", s.asked("alice"), "the second die is asked next")
	s.NotEqual(firstRow, s.rowsOf("alice")[session.VerbReact].ID, "a window of its own")
	s.Empty(s.spokeBeats("alice"), "nothing has landed: the check is not over")
}

// 1b. A taken first die that leaves the check failing asks the second, and the
// sheet is stored between the two questions: the spent die is gone from it.
func (s *WaitingOffersSuite) TestATakenFirstDieThatStillFailsAsksTheSecondOnASheetWithoutIt() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Take(""))

	s.Equal("Bardic Inspiration", s.asked("alice"), "6 + 1 + 1 is 8, short of 9")
	s.False(s.holds("alice", refs.Conditions.Guided()), "the taken die is spent on the stored sheet")
	s.True(s.holds("alice", refs.Conditions.Inspired()), "the die not yet taken is kept")
}

// 2. Each question has its own record and its own close.
func (s *WaitingOffersSuite) TestEachQuestionOpensAndClosesARollWindowOfItsOwn() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.answerAs("alice", session.Decline())
	s.Require().Len(s.closedBeats("alice"), 1, "the first window closed with the first answer")

	s.answerAs("alice", session.Decline())

	opened, closed := s.openedBeats("alice"), s.closedBeats("alice")
	s.Require().Len(opened, 2)
	s.Require().Len(closed, 2)
	s.NotEqual(opened[0].Seq, opened[1].Seq)
	s.EqualValues(opened[0].Seq, closed[0].Fields["window"], "the first answer closed the first window")
	s.EqualValues(opened[1].Seq, closed[1].Fields["window"], "the last answer closed the second, once the verdict landed")
	s.Len(s.spokeBeats("alice"), 1, "the verdict landed once")
}

// 2b. The second record carries the first scene: somebody who walked up
// between the two questions is not a witness of the saying, though a member
// who stood there at the first question is.
func (s *WaitingOffersSuite) TestTheSecondRecordKeepsTheFirstScenesWitnesses() {
	s.hall([]int{6, 1, 1})
	s.characters.byID["carol"] = talkingFighter("carol")
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	_, err = s.mgr.Join(context.Background(), &session.JoinInput{Session: "sess", Member: "carol", Position: hexCell(3, 2)})
	s.Require().NoError(err, "carol walks up while the first question stands")

	s.answerAs("alice", session.Decline())
	s.answerAs("alice", session.Decline())

	speech := func(member string) []witnessed {
		return beatsNamed(storyBeats(s.T(), s.mgr, "sess", member), encounter.BeatSpeech)
	}
	s.NotEmpty(speech("bob"), "bob stood there at the first question and heard it")
	s.Empty(speech("carol"), "carol walked up after the saying: the second question reads no scene again")
}

// 3. Only the asked member is held between the two questions.
func (s *WaitingOffersSuite) TestOnlyTheAskedMemberIsHeldBetweenTheTwoQuestions() {
	s.hall([]int{6, 1, 15})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.answerAs("alice", session.Decline())
	s.Require().Equal("Bardic Inspiration", s.asked("alice"))

	s.Require().NoError(s.step("bob", 3, 2), "bob walks")
	out, err := s.threaten("bob")
	s.Require().NoError(err, "bob speaks")
	s.False(out.Paused)
	_, err = s.appeal("alice")
	s.Equal([]string{"alice"}, s.windowsOf(err), "alice is held by her own question")
}

// 4. A kept roll declines every remaining offer at once.
func (s *WaitingOffersSuite) TestAKeptRollDeclinesTheRemainingOfferAndSpendsNoDie() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)
	s.answerAs("alice", session.Decline())
	s.Require().Equal("Bardic Inspiration", s.asked("alice"))

	s.Require().NoError(s.step("alice", 1, 1), "four cells from the goblin, past reach three")

	s.Empty(s.asked("alice"), "no question stands")
	spoke := s.spokeBeats("alice")
	s.Require().Len(spoke, 1)
	s.Equal(false, spoke[0].Fields["beaten"], "the plain roll: 6 + 1")
	s.True(s.holds("alice", refs.Conditions.Guided()))
	s.True(s.holds("alice", refs.Conditions.Inspired()), "no die was spent")
	closed := s.closedBeats("alice")
	s.Require().Len(closed, 2, "both windows are closed")
	s.NotEqual(closed[0].Fields["window"], closed[1].Fields["window"])
	s.Equal("declined", closed[1].Fields["answer"])
}

// 5. A first die that makes the check pass asks nothing more.
func (s *WaitingOffersSuite) TestAFirstDieThatPassesTheCheckAsksNothingMore() {
	s.hall([]int{6, 3})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Take(""))

	s.Empty(s.asked("alice"), "6 + 1 + 3 is 10, past 9")
	spoke := s.spokeBeats("alice")
	s.Require().Len(spoke, 1)
	s.Equal(true, spoke[0].Fields["beaten"])
	s.False(s.holds("alice", refs.Conditions.Guided()), "the taken die is spent")
	s.True(s.holds("alice", refs.Conditions.Inspired()), "the second die was never asked and never spent")
}

// 5b. Both dice taken, each its own question, land one verdict.
func (s *WaitingOffersSuite) TestTakingBothDiceLandsOneVerdictWithBothAdded() {
	s.hall([]int{6, 1, 1})
	s.holdOffers("alice", "guided", "inspired")
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Take(""))
	s.answerAs("alice", session.Take(""))

	spoke := s.spokeBeats("alice")
	s.Require().Len(spoke, 1)
	s.Equal(true, spoke[0].Fields["beaten"], "6 + 1 + 1 + 1 is 9, meeting the DC")
	s.False(s.holds("alice", refs.Conditions.Guided()))
	s.False(s.holds("alice", refs.Conditions.Inspired()))
}

// 6. A single offer is unchanged.
func (s *WaitingOffersSuite) TestASingleOfferIsAskedOnceAndLands() {
	s.hall([]int{6, 1})
	s.holdOffers("alice", "guided")
	_, err := s.appeal("alice")
	s.Require().NoError(err)

	s.answerAs("alice", session.Decline())

	s.Empty(s.asked("alice"))
	s.Len(s.spokeBeats("alice"), 1)
	s.Len(s.closedBeats("alice"), 1)
	s.True(s.holds("alice", refs.Conditions.Guided()))
}

// 7. The order of two offers is the order of the conditions on the sheet.
func (s *WaitingOffersSuite) TestTheConditionGrantedFirstIsAskedFirst() {
	for _, c := range []struct {
		held  []string
		first string
	}{
		{[]string{"guided", "inspired"}, "Guidance"},
		{[]string{"inspired", "guided"}, "Bardic Inspiration"},
	} {
		s.SetupTest()
		s.hall([]int{6, 1, 1})
		s.holdOffers("alice", c.held...)
		_, err := s.appeal("alice")
		s.Require().NoError(err)
		s.Equal(c.first, s.asked("alice"), "held %v", c.held)
	}
}

// offeredDie is the status a die named "guided" or "inspired" is, as the
// rulebook gives it: Guidance's from a cleric, Bardic Inspiration's d6 from a
// bard.
func offeredDie(which string) []status.Data {
	switch which {
	case "guided":
		return session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Guided().ID, With: map[string]any{status.GiverHole: "cleric-1"}})
	case "inspired":
		return session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Inspired().ID, With: map[string]any{status.GiverHole: "bard-1", "die": conditions.InspiredDie}})
	}
	panic("no offered die " + which)
}
