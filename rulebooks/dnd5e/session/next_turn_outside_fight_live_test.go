// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// next_turn_outside_fight_live_test.go is a count the rules start only
// outside a fight (status.Count.OutsideFight, carried as
// resolution.StatusRoundCountChange.OutsideFight), with statuses live: the
// session, which knows which clock the holder is on, starts it for a holder
// on the world clock and starts nothing for one in a fight's turn order.
// Dodging's next-turn wait is that count.
//
// WAITS ON THE SPINE HEAD: the root at 1146568c and the resolution field.

func TestALiveDodgeOutsideAFightStartsItsCountAndOneWaitEndsIt(t *testing.T) {
	s := launchNextTurnScene(t, true)
	holdNoConditions(s.chars, s.sess, s.run)
	s.dodge("alice")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	require.True(t, s.dodging("alice"))
	require.Len(t, s.encs.byID[s.run].Lapses, 1, "outside a fight the count is started")
	s.wait("alice")
	require.False(t, s.dodging("alice"), "one Wait ends Dodging")
}

func TestALiveDodgeInAFightStartsNoCount(t *testing.T) {
	s := launchNextTurnScene(t, true)
	holdNoConditions(s.chars, s.sess, s.run)
	s.fight()
	s.endTurn("alice")
	require.Equal(t, "bob", s.turn().Active)
	s.dodge("bob")
	require.True(t, heldOf(t, s.mgr, s.run, "bob").Statuses, "precondition: bob is read from his statuses")
	require.True(t, s.dodging("bob"))
	require.Empty(t, s.encs.byID[s.run].Lapses, "in a fight's turn order the count starts nothing")
}
