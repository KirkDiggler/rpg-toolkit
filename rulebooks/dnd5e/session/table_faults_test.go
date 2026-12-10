// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_faults_test.go is what the session decides about a FAULT the table hands
// back on an output (rpg-project#1652): a change the host failed to make with an
// error that was no refusal. The failed save STANDS, always, for failing the verb
// would hand the seat a second roll; except a context that ended, which fails the
// verb as rpg-toolkit#2898 built it (the server's own timeout; the client's
// cancel no longer reaches a move). The record carries only fixed sentences.

// faultingHost is the session's own host, except that a give_status Do answers
// the error given.
type faultingHost struct {
	tableplay.Host
	err error
}

func (h faultingHost) Do(ctx context.Context, in *tableplay.Request) (*tableplay.Done, error) {
	if in.Kind == tableplay.KindGiveStatus {
		return nil, h.err
	}

	return h.Host.Do(ctx, in)
}

func (s *tableScene) drinkWith(err error, faces ...int) (*session.TableMoveOutput, error) {
	s.script(faces...)

	return s.mgr.PlayWithHostForTest(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: messHall, At: s.now,
	}, contestMove, func(h tableplay.Host) tableplay.Host { return faultingHost{Host: h, err: err} })
}

func TestAFaultThatIsNoContextLeavesTheFailedSaveStandingWithAFixedSentence(t *testing.T) {
	s := newContestScene(t)
	secret := errors.New("the vault of the store is on fire (placeholder secret)")

	_, err := s.drinkWith(secret, 3)
	require.NoError(t, err, "a fault in a give does not fail the verb")
	require.Len(t, stepsOfKind(tableActs(t, s.mgr, "alice"), tableplay.StepFolded), 1, "the failed save stands: alice is out")
	refused := recordStepsOf(t, s, tableplay.StepStatusRefused)
	require.Len(t, refused, 1, "positive first: the record says the change was not made")
	raw, err := json.Marshal(recordSteps(t, s))
	require.NoError(t, err)
	require.NotContains(t, string(raw), "vault", "and never the error's own words")
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"))
}

func TestAContextFaultFailsTheVerbWhateverGaveIt(t *testing.T) {
	for _, ended := range []error{context.Canceled, context.DeadlineExceeded} {
		s := newContestScene(t)
		before := s.frozen()
		_, err := s.drinkWith(ended, 3)
		require.ErrorIs(t, err, ended, "a fault that is a context ending fails the verb")
		s.requireHeld(before, "a verb failed on a context fault")
		require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "and no step stands")
	}
}
