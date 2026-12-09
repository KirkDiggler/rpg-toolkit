// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_cancel_test.go is rpg-toolkit#2897 part 2: once the session's lock is
// held a table move is not cancelled by its client. A verb's length depends on
// what it rolled, so a client who could cancel at a chosen moment could turn a
// failed save into a no-op and retry it for a fresh die.

// honorContext makes every store of the scene fail once a context has ended, as
// a real store does.
func (s *tableScene) honorContext() {
	s.chars.honorCtx, s.sess.honorCtx, s.encs.honorCtx = true, true, true
}

// drinkOn is a drink made on the context given, the dice handing the faces.
func (s *tableScene) drinkOn(ctx context.Context, member string, faces ...int) (*session.TableMoveOutput, error) {
	s.script(faces...)

	return s.mgr.PlayForTest(ctx, &session.TableMoveInput{Session: "sess", Member: member, Table: messHall, At: s.now}, contestMove)
}

func TestAClientWhoCancelsAfterTheRollDoesNotLeaveTheMoveUnsavedAndRetryable(t *testing.T) {
	s := newContestScene(t)
	s.honorContext()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.dice.onRoll = cancel // the client's context ends as the save is rolled
	s.dice.mark()

	_, err := s.drinkOn(ctx, "alice", 3)
	require.NoError(t, err, "the move was past the lock: it commits")
	require.Equal(t, []int{3}, s.dice.log, "one d20 was rolled")
	view, err := tableplay.ViewFor(s.sitting(), "alice", session.ReadHostForTest())
	require.NoError(t, err)
	require.NotContains(t, seatsIn(view), "alice", "alice's failed save is in the saved sitting")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "and so is her status")

	// THE CLIENT TRIES AGAIN with a better die ready: it is refused, and rolls nothing.
	_, err = s.drinkOn(context.Background(), "alice", 15)
	require.Error(t, err)
	require.Equal(t, []int{3}, s.dice.log, "no second roll across the retry")
}

func TestAContextCancelledBeforeTheLockStillFailsFastAndChangesNothing(t *testing.T) {
	s := newContestScene(t)
	s.honorContext()
	before := s.frozen()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.dice.mark()

	_, err := s.drinkOn(ctx, "alice", 3)
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, s.dice.log, "nothing was rolled")
	s.requireHeld(before, "a move cancelled before its lock")

	_, err = s.mgr.TableMove(ctx, &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: messHall, Kind: session.TableMoveRoll, At: s.now,
	})
	require.ErrorIs(t, err, context.Canceled, "TableMove too")
	s.requireHeld(before, "a TableMove cancelled before its lock")

	_, err = s.drinkOn(context.Background(), "alice", 3)
	require.NoError(t, err, "positive: the same move on a live context is made")
}

func TestTheGiverWithAnEndedContextFailsTheVerbAndIsNotARefusal(t *testing.T) {
	s := newContestScene(t)
	giver, err := s.mgr.NewTableStatusesForTest(context.Background(), "sess", messHall)
	require.NoError(t, err)
	require.NoError(t, giver.Give(context.Background(), &session.GiveAskT{Member: "alice", Status: contestStatus}),
		"positive first: a live context is given the status")
	require.NoError(t, giver.Failure())

	ended, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, giver.Give(ended, &session.GiveAskT{Member: "alice", Status: contestStatus}), context.Canceled)
	require.ErrorIs(t, giver.Failure(), context.Canceled, "the giver keeps it for the host to fail the verb on")
}

func TestAMoveThatOutlastsTheServersTimeoutFailsAndRecordsNoRefusal(t *testing.T) {
	s := newContestScene(t)
	s.honorContext()
	defer session.SetTableMoveTimeoutForTest(50 * time.Millisecond)()
	before := s.frozen()
	s.dice.onRoll = func() { time.Sleep(150 * time.Millisecond) }

	_, err := s.drink("alice", 3)
	require.ErrorIs(t, err, context.DeadlineExceeded, "the verb fails on the server's own deadline")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "and it is no refusal of the status")
	s.requireHeld(before, "a move that timed out")
}

// The two tests below run on stores that do NOT honour the context, so nothing
// but the giver's own fault can fail the verb.

func TestAMoveThatOutlastsTheTimeoutFailsOnTheGiversFaultAlone(t *testing.T) {
	s := newContestScene(t)
	defer session.SetTableMoveTimeoutForTest(50 * time.Millisecond)()
	before := s.frozen()
	s.dice.onRoll = func() { time.Sleep(150 * time.Millisecond) }

	_, err := s.drink("alice", 3)
	require.ErrorIs(t, err, context.DeadlineExceeded, "the host fails the verb on the giver's fault")
	s.requireHeld(before, "a move that timed out")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused))
}

func TestAnExitWhoseGuardsGiveOnACancelledContextFailsOnTheGiversFaultAlone(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{guards: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	before := s.frozen()
	s.script(3, 3, 20)
	s.dice.onRoll = cancel // the context ends as the first guard's save is rolled

	_, err := s.mgr.Exit(ctx, &session.ExitInput{Session: "sess", Member: "alice", At: s.now})
	require.Error(t, err, "positive first: the guard played on and asked for his status")
	require.Contains(t, err.Error(), context.Canceled.Error(), "and the verb failed on the cancelled context, not on a store")
	s.requireHeld(before, "an exit that failed on the giver's fault")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "it is no refusal of the status")
}

func seatsIn(view tableplay.View) []string {
	var out []string
	if view.Hand != nil {
		for _, seat := range view.Hand.Seats {
			out = append(out, seat.Member)
		}
	}

	return out
}
