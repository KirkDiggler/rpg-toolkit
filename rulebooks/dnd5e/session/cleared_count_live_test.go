// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// cleared_count_live_test.go is a cleared round count with statuses live:
// when a status ends, the courier clears every other count it named
// (resolution.StatusRoundCountChange.Cleared), and the session stops that
// count and arms nothing in its place, so no stale lapse is left to fire.
//
// WAITS ON THE SPINE HEAD (the Cleared field) and on the encounter
// stopping one count (ClearStatusLapseInput.Member and Count).

func TestALiveDrunkEndedOnItsRoundsLeavesNoAfterGivenCountArmed(t *testing.T) {
	// Six rounds halved by the cup to three: Drunk ends on its own rounds,
	// a round before the cup's four-round after-given count would.
	s := launchCoffeeRounds(t, true, afterCoffee+halfCoffee, 6)
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("alice", "drink-ale", "drink-coffee")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	drunkCounts := func() int {
		n := 0
		for _, lapse := range s.encs.byID[s.run].Lapses {
			if lapse.Status == "drunk" {
				n++
			}
		}
		return n
	}
	require.Positive(t, drunkCounts(), "positive control: Drunk's counts are running after the cup")
	for range 3 {
		s.wait("alice")
	}
	require.Zero(t, s.holds("alice", drunkName), "Drunk ended on its own rounds")
	require.Zero(t, drunkCounts(), "and the after-given count it named is stopped, not left to lapse")
}
