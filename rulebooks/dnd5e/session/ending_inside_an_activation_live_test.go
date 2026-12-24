// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ending_inside_an_activation_live_test.go is an ending an activation causes,
// with statuses live: the rules report it among the output's endings rather
// than the ability's results, and it is told with the activation's beat, to
// that beat's audience, after the giving that caused it. Carol, behind the
// wall, is handed the Dodging the ability gave Alice, so she is handed the
// "Wary ended" it caused as well.

func TestALiveEndingInsideAnActivationIsToldToTheActivationsAudience(t *testing.T) {
	s := launchLandingEndedScene(t, true, fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.hideBehindTheCornerWall("carol")
	s.say("alice", "guard-1", "wary-me")
	require.Equal(t, 1, s.holds("alice", "Wary"), "alice holds Wary")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")
	marks := map[string]uint64{}
	for _, who := range []string{"alice", "bob", "carol"} {
		marks[who] = s.storyMark(who)
	}

	s.activate("alice", s.rowsNamed("alice", "Dodge")[0].ID)

	dodged := []statusTell{
		{Holder: "alice", Name: "Dodging"},
		{Holder: "alice", Name: "Wary", Ended: true, Reason: givenEnding("dodging").reason(t, s.mgr, s.run, "alice")},
	}
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Equal(t, dodged, s.storyTellsAfter(who, marks[who]), "%s is handed the giving and the ending it caused, once each", who)
	}
	require.Zero(t, s.holds("alice", "Wary"), "the sheet no longer holds Wary")
}
