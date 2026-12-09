// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_exit_at_test.go is S18g (rpg-project#1641): a player who exits the run
// on their go does not cut a guard's wait short. The exit carries the host's
// time, as a deal, a keep and a leave do.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// exitsAt has a member exit the run at the scene's time.
func (s *tableScene) exitsAt(member string) error {
	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: member, At: s.now})

	return err
}

// threePlayersAtTheLastGo is alice, bob and carol seated at a table with a
// three second beat, the second hand dealt, the guard who goes first played on,
// and alice and bob done: it is carol's go, and guard-1 is next.
func threePlayersAtTheLastGo(t *testing.T) *tableScene {
	t.Helper()
	s := aBeatHall(t)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob", "carol"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	s.now = s.now.Add(time.Minute)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	s.now = s.now.Add(time.Second)
	require.Equal(t, "carol", mustView(t, s.sitting()).Hand.Active, "positive first: it is carol's go")

	return s
}

func TestAnExitOnTheLastGoStampsTheGuardsCupWithTheHostsClock(t *testing.T) {
	s := threePlayersAtTheLastGo(t)
	stamp := s.now
	require.NoError(t, s.exitsAt("carol"))

	require.NotNil(t, s.sitting().Cup, "positive first: guard-1's roll is under his cup, two players still seated")
	require.Equal(t, "guard-1", s.sitting().Cup.Seat)
	require.True(t, stamp.Equal(s.sitting().Cup.RolledAt), "the cup is stamped with the host's time %v, not %v", stamp, s.sitting().Cup.RolledAt)
	nudge := offeredPlayOn(t, s, "alice")
	require.True(t, nudge.NotBefore.Equal(stamp.Add(3*time.Second)), "his wait is the beat after the exit, as after any move")
	s.requireNothingDue("bob", "inside the wait, a nudge cannot take away another seat's chance to watch")
	s.now = nudge.NotBefore
	s.rawMoveOK("bob", playOn)
	require.True(t, guardKept(t, s), "and at its end the nudge plays him on")
}

func TestAnExitWithNoTimeIsRefusedByItsReason(t *testing.T) {
	s := threePlayersAtTheLastGo(t)
	before := s.frozen()
	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: "carol"})
	require.ErrorIs(t, err, session.ErrBadTableMove)
	require.ErrorContains(t, err, "The table has no time for this move.")
	s.requireHeld(before, "an exit with no time")

	// positive first, after the fact: the same exit with a time goes through.
	require.NoError(t, s.exitsAt("carol"))

	// a member who sits at no table is refused as a leave is: the time is asked first.
	s = newTableScene(t)
	before = s.frozen()
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: "bob"})
	require.ErrorIs(t, err, session.ErrBadTableMove, "even seated at no table")
	s.requireHeld(before, "the refused exit")
	require.NoError(t, s.exitsAt("bob"))
}
