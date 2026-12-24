// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// second_dodge_live_test.go is D9's live twin: with statuses live, a member
// who takes Dodge again while still Dodging outside a fight renews it (the
// rules start the holding over and end nothing). The first Dodge's count is
// stopped before the second Dodge's step moves the world on, so it cannot
// end the renewed Dodging on that step; the renewed holding's own count is
// armed in its place and ends it at the next wait.

func TestALiveSecondDodgeWhileHeldRenewsItAndItsCount(t *testing.T) {
	s := launchNextTurnScene(t, true)
	holdNoConditions(s.chars, s.sess, s.run)
	s.dodge("alice")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	require.True(t, s.dodging("alice"))
	require.Len(t, s.encs.byID[s.run].Lapses, 1, "the first Dodge armed one count")

	s.dodge("alice")

	require.True(t, s.dodging("alice"), "the renewed Dodging is held after its own step")
	lapses := s.encs.byID[s.run].Lapses
	require.Len(t, lapses, 1, "one count, the renewed holding's")
	start := s.highWater()
	require.EqualValues(t, start+1, lapses[0].At, "armed from the second Dodge's step")
	s.wait("alice")
	require.False(t, s.dodging("alice"), "and it ends at the next wait")
	require.Empty(t, s.encs.byID[s.run].Lapses)
}
