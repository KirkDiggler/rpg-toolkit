// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRosterViewMatchesWorld(t *testing.T) {
	e := alliesEnc(t, StanceAllied)
	check := func() {
		t.Helper()
		world := e.WorldView()
		var want []RosterMember
		for _, m := range world.Members {
			want = append(want, RosterMember{ID: m.ID, Kind: m.Kind})
		}
		got := e.RosterView()
		require.Equal(t, want, got.Members)
		require.Equal(t, world.EverMembers, got.EverMembers)
		got.Members[0].ID = "changed"
		got.EverMembers[0] = "changed"
		fresh := e.RosterView()
		require.Equal(t, want, fresh.Members)
		require.Equal(t, world.EverMembers, fresh.EverMembers)
	}
	check()
	// A former member still receives its own departure. An unplaced member
	// must not be counted as present just because it remains in the map.
	e.everMembers["departed"] = true
	require.NoError(t, e.canvas.RemoveEntity("kin"))
	check()
	// A full WorldView would try to copy the log. The roster must remain
	// readable without access to the story, even for former members.
	e.story = nil
	view := e.RosterView()
	require.Equal(t, []MemberID{"departed", "hero", "kin", "stranger", "veteran"}, view.EverMembers)
	require.Equal(t, []RosterMember{
		{ID: "hero", Kind: KindPlayer},
		{ID: "stranger", Kind: KindMonster},
		{ID: "veteran", Kind: KindMonster},
	}, view.Members)
}
