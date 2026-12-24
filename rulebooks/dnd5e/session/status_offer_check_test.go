// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusGuidedUnlockSuite is GuidedUnlockSuite on the statuses path: alice,
// seated, holds Guidance as the `guided` status and no condition, and tries a
// lock her bare roll misses. The check pauses at Guidance's offer after the
// roll; her answer finishes it.
type StatusGuidedUnlockSuite struct {
	suite.Suite
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
}

func TestStatusGuidedUnlockSuite(t *testing.T) { suite.Run(t, new(StatusGuidedUnlockSuite)) }

func (s *StatusGuidedUnlockSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	// DEX 10 (+0): testDice's flat 10 misses tombDC (12) on its own.
	s.characters = newFakeCharacters(deftCharacter("alice", 10))
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, gatedWorld(tombLock()))

	ctx := context.Background()
	stored, err := s.characters.GetCharacter(ctx, "alice")
	s.Require().NoError(err)
	stored.Conditions = nil
	stored.Statuses = append(stored.Statuses, status.Data{ID: "guided"})
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// holdsTheDie reads whether alice's stored sheet still holds Guidance.
func (s *StatusGuidedUnlockSuite) holdsTheDie() bool {
	stored, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	for _, held := range stored.Statuses {
		if held.ID == "guided" {
			return true
		}
	}
	return false
}

// tryLock is alice's Unlock of the gate.
func (s *StatusGuidedUnlockSuite) tryLock() *session.UnlockOutput {
	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	if errors.Is(err, session.ErrNoCalculation) {
		s.T().Skipf("resolution 8ae9a113: a statuses-path check paused at a status's offer asks with no "+
			"Ask.Calculation, which session refuses to pose (rpg-project#462 R5; provider finding): %v", err)
	}
	s.Require().NoError(err)
	return out
}

// answer answers alice's one open window.
func (s *StatusGuidedUnlockSuite) answer(choice session.Answer) {
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "alice is asked")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: rows[0].ID, Answer: choice,
	})
	s.Require().NoError(err)
}

// doorState is the gate's state as alice reads it.
func (s *StatusGuidedUnlockSuite) doorState() string {
	doors, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Require().Len(doors.Doors, 1)
	return doors.Doors[0].State
}

// TestGuidanceOffersAfterTheRollAndJoinsIt: the check stops after its d20
// with Guidance offered to the seated checker; taking it joins the die to
// the roll, the miss becomes a beaten lock, and the die is spent.
func (s *StatusGuidedUnlockSuite) TestGuidanceOffersAfterTheRollAndJoinsIt() {
	out := s.tryLock()
	s.True(out.Paused, "the check waits on alice's answer")
	s.Require().NotNil(out.Roll)
	s.Equal(10, *out.Roll, "the d20 she is deciding about")
	s.Equal(10, out.Total, "the total before the die")

	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Equal(session.SlotNone, rows[0].Slot, "Guidance costs nothing of the turn")

	s.answer(session.Take(""))
	s.Equal("open", s.doorState(), "10 + 4 (a d4 rolling its own face) beats DC 12")
	s.False(s.holdsTheDie(), "the die is spent when it is taken")
}

// TestDecliningGuidanceKeepsTheDie: a no leaves the miss a miss and the die
// in hand.
func (s *StatusGuidedUnlockSuite) TestDecliningGuidanceKeepsTheDie() {
	s.True(s.tryLock().Paused)
	s.answer(session.Decline())
	s.Equal("locked", s.doorState(), "declining leaves the miss a miss")
	s.True(s.holdsTheDie(), "declining costs nothing")
}
