// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_watch_next_test.go is S18h (rpg-project#1640, the session's half): Watch
// pressed between hands marks the seat to watch the next hand, once.

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// aHandPlayedOut seats alice and bob (and carol, not seated, is a bystander on
// the run), plays one whole hand, and leaves the table between hands.
func aHandPlayedOut(t *testing.T) *tableScene {
	t.Helper()
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: the hand is over, nothing is open")

	return s
}

func offersWatch(moves []tableplay.OfferedMove) bool {
	return slices.Contains(movesOfOffered(moves), "watch")
}

func TestWatchBetweenHandsIsAcceptedAndMarksTheSeat(t *testing.T) {
	s := aHandPlayedOut(t)
	require.True(t, offersWatch(s.viewFor("bob").Offered), "positive first: between hands, watch is offered to a seated player")
	require.True(t, offersWatch(s.viewFor("alice").Offered))

	marked := s.rawMoveOK("bob", session.TableMoveWatch)
	require.True(t, marked.Table.WatchingNext, "bob's own answer says he is marked")
	require.False(t, offersWatch(marked.Offers.Moves), "and no longer offers him watch")

	// the other seat is as she was: widening test, the marker's answer differs first.
	require.NotEqual(t, s.viewFor("alice"), marked.Table, "the marker's own answer differs from another seat's")
	alice := s.viewFor("alice")
	require.False(t, alice.WatchingNext, "alice is not marked")
	require.True(t, offersWatch(alice.Offered), "and is still offered watch")
	read := s.tables("alice")
	require.False(t, read.Tables[0].WatchingNext)
	require.True(t, offersWatch(read.Offers[messHall].Moves))

	before := s.frozen()
	_, err := s.rawMove("bob", session.TableMoveWatch)
	require.ErrorIs(t, err, session.ErrAlreadyWatching, "once marked, the mark is once")
	s.requireHeld(before, "a second mark")
}

func TestWatchBeforeAnyHandIsRefusedInWords(t *testing.T) {
	s := newTableScene(t)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	require.False(t, offersWatch(s.viewFor("bob").Offered), "positive first: it is not offered before a hand")
	before := s.frozen()
	_, err := s.rawMove("bob", session.TableMoveWatch)
	require.ErrorIs(t, err, session.ErrNoHand)
	s.requireHeld(before, "a watch before any hand")
}

func TestTheWatchNextStepReachesOnlyTheMarker(t *testing.T) {
	s := aHandPlayedOut(t)
	acts, record := &actCapture{}, &recordCapture{}
	s.captureStreams(acts, record)
	before := len(recordAll(t, s))
	s.rawMoveOK("bob", session.TableMoveWatch)

	own, ok := actOf(t, s, "bob", tableplay.StepWatchNext)
	require.True(t, ok, "positive first: the marker is told")
	require.Equal(t, "bob", own.Step.Seat)
	for _, who := range []string{"alice", "carol"} {
		require.NotContains(t, kindsOf(t, s, who), tableplay.StepWatchNext, "%s is not told by read", who)
		for _, act := range acts.of(who) {
			raw := asJSON(t, act)
			require.NotContains(t, raw, "watch_next", "%s is not told live", who)
		}
	}
	var found bool
	for _, act := range acts.of("bob") {
		if body, isStep := act.Body.(session.TableStepAct); isStep && body.Step.Kind == tableplay.StepWatchNext {
			found = true
		}
	}
	require.True(t, found, "and told live")

	// the record row names the marker alone, and carries no mark to anyone else.
	var rows int
	for _, ev := range recordAll(t, s)[before:] {
		require.Equal(t, []string{"bob"}, ev.Audience)
		rows++
	}
	require.Equal(t, 1, rows, "the mark wrote one row")
	require.Equal(t, 1, len(record.events))

	// no other seat's view or read shows a sign of it.
	for _, who := range []string{"alice", "carol"} {
		require.NotContains(t, asJSON(t, s.tables(who)), "watching_next", "%s's table read", who)
	}
}

// recordAll is every record event, whoever it was told to.
func recordAll(t *testing.T, s *tableScene) []session.RecordEvent {
	t.Helper()
	out, err := s.mgr.Record(context.Background(), &session.RecordReadInput{Session: "sess"})
	require.NoError(t, err)

	return out.Events
}
