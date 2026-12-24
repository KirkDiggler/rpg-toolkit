// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// group_record_live_test.go is a group's record, with statuses live: the
// record a status kept one at a time in its group (Tune and Hymn, both of
// the group music) leaves on its holder is bookkeeping
// ([status.IsBookkeeping]). It is stored, but it is no status alice is
// under: no row lists it, and when Hymn replaces Tune its ending is told to
// no one. Only Song's own ending is.

func TestALiveGroupsRecordIsNeitherListedAsHeldNorToldAsEnded(t *testing.T) {
	s := launchTurnsEndScene(t, true, session.Driver(), "", fighter("alice", 40), fighter("bob", 40), fighter("carol", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.hideBehindTheCornerWall("carol")
	s.swing("alice", "sparrer")
	s.say("alice", "guard-1", "tune-me")

	held := heldOf(t, s.mgr, s.run, "alice")
	require.True(t, held.Statuses, "precondition: alice is read from her statuses")
	group := ""
	for _, d := range held.Saved {
		if _, ok := status.GroupOf(d.ID); ok {
			group = d.ID
		}
	}
	require.NotEmpty(t, group, "precondition: Tune left its group's record on alice")
	for _, row := range held.Rows {
		require.False(t, strings.Contains(strings.ToLower(row.Title), "music"), "no row lists the group's record: %+v", row)
	}

	marks := s.marks()
	s.say("alice", "guard-1", "hymn-me")

	for _, who := range []string{"alice", "bob"} {
		for _, told := range s.toldAbout(who, marks[who]) {
			require.NotContains(t, told, "music", "%s is told no ending of the group's record", who)
		}
		require.NotEmpty(t, s.toldAbout(who, marks[who]), "%s is told Song's own ending", who)
	}
}
