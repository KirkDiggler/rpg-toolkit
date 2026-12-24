// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// kept_thing_live_test.go is a used thing whose status is kept by its giver,
// with statuses live: the use gives the status and the keeper's record of
// it, both on alice, who drinks and keeps. She is told the status once: the
// keeper's record is bookkeeping and is never told as a status given. Its
// count ends it two waits later.

func TestALiveThingsKeptStatusIsToldOnceAndEndsOnItsCount(t *testing.T) {
	s := launchStatusScene(t, true, session.Pass{},
		[]string{"    name: Bull's strength\n", "    name: Bull's strength\n    kept_by: giver\n"}, fighter("alice", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("alice", "give-quick-tonic")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")

	s.activate("alice", s.rowsNamed("alice", quickTonicRow)[0].ID)

	require.Equal(t, 1, s.holds("alice", bullsName))
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"), "told once, never as the keeper's record")
	s.wait("alice")
	require.Equal(t, 1, s.holds("alice", bullsName))
	s.wait("alice")
	require.Zero(t, s.holds("alice", bullsName), "its count ends it")
}
