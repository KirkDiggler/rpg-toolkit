// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_retry_test.go is rpg-project#1647's never-trust-the-client check: a verb
// that fails AFTER its roll (here, the run's save of the sitting) must not hand
// the client a second roll.

// flakySessions is a session store whose next save fails, once.
type flakySessions struct {
	*fakeSessions
	failNext bool
}

func (f *flakySessions) SaveSession(ctx context.Context, data *session.SessionData) error {
	if f.failNext {
		f.failNext = false
		return errors.New("the session store is down")
	}

	return f.fakeSessions.SaveSession(ctx, data)
}

// flaky puts the scene's host over a session store that can fail one save.
func (s *tableScene) flaky() *flakySessions {
	s.t.Helper()
	store := &flakySessions{fakeSessions: s.sess}
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: s.turnDriver(), Sessions: store, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)

	return store
}

func TestARetriedDrinkAfterAFailedSaveOfTheSittingRollsNothingBetter(t *testing.T) {
	// Positive first: a drink whose save of the sitting lands rolls one die, and
	// the same drink made again is refused (alice is out) and rolls none.
	landed := newContestScene(t)
	landed.dice.mark()
	_, err := landed.drink("alice", 3)
	require.NoError(t, err)
	require.Equal(t, []int{3}, landed.dice.log, "one d20 rolled")

	s := newContestScene(t)
	store := s.flaky()
	store.failNext = true
	s.dice.mark()
	_, err = s.drink("alice", 3, 15)
	require.Error(t, err, "the run's save of the sitting failed")
	require.Equal(t, []int{3}, s.dice.log, "and the save was rolled, a 3 (the bar is 12)")

	_, _ = s.drink("alice", 15) // THE CLIENT TRIES AGAIN
	for _, face := range s.dice.log {
		require.Equal(t, 3, face, "a retry hands the client no second roll: only the first die was ever rolled")
	}
}

func TestAStatusIsNotLeftGivenWhenTheSittingWasNotSaved(t *testing.T) {
	s := newContestScene(t)
	store := s.flaky()
	store.failNext = true
	_, err := s.drink("alice", 3)
	require.Error(t, err, "the run's save of the sitting failed")

	view, err := loadedStatusView(t, s.chars, "alice")
	require.NoError(t, err)
	require.NotContains(t, view, "Drunk", "the sitting was not saved, so alice's failed save did not happen, and the status is not hers")
}
