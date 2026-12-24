// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// giving_until_live_test.go is a line's own until with statuses live: the
// status compiles once, and each giving counts its own rounds. Two lines give
// one status for two durations, and each holder's ends on its own count; a
// giving that starts over starts its count over.

// withALongerLine adds a second line, "hold-long", giving the cook's status
// for rounds instead of the first line's.
func withALongerLine(rounds int) func(*scene) {
	return func(sc *scene) {
		line := sc.Monsters[0].Options[0]
		grant := *line.Grants[0].Consequence.ApplyStatus
		grant.Until = &encounter.StatusUntil{Rounds: rounds}
		line.ID = "hold-long"
		line.Grants = []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{ApplyStatus: &grant}}}
		sc.Monsters[0].Options = append(sc.Monsters[0].Options, line)
	}
}

func TestALiveStatusGivenByTwoLinesEndsOnEachGivingsOwnCount(t *testing.T) {
	s := launchKeptRunWith(t, true, session.Pass{}, heldStatus, "speaker", 2, withALongerLine(4))
	holdNoConditions(s.characters, s.sessions, "sess")
	require.NoError(t, s.speak(), "alice is given Held for two rounds")
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "bob", Target: "cook", OptionID: "hold-long"})
	require.NoError(t, err, "bob is given Held for four")
	require.True(t, heldOf(t, s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, 1, s.held(t, "bob"))

	for range 2 {
		require.NoError(t, s.wait())
	}
	require.Zero(t, s.held(t, "alice"), "alice's two rounds are up")
	require.Equal(t, 1, s.held(t, "bob"), "bob's four are not")
	for range 2 {
		require.NoError(t, s.wait())
	}
	require.Zero(t, s.held(t, "bob"), "bob's four are up")
}

func TestALiveGivingThatStartsOverStartsItsCountOver(t *testing.T) {
	for _, tc := range []struct{ name, definition, receiver string }{
		{"ordinary", strings.Replace(heldStatus, `"again":"ignored"`, `"again":"starts over"`, 1), "speaker"},
		{"kept by its giver", strings.Replace(keptDamaged, `"again":"ignored"`, `"again":"starts over"`, 1), "party_in_sight"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := launchKeptRunWith(t, true, session.Pass{}, tc.definition, tc.receiver, 2)
			holdNoConditions(s.characters, s.sessions, "sess")
			require.NoError(t, s.speak())
			require.True(t, heldOf(t, s.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")
			require.NoError(t, s.wait())
			require.Equal(t, 1, s.held(t, "alice"), "one round of two")

			require.NoError(t, s.speak(), "given again, it starts over")
			require.NoError(t, s.wait())
			require.Equal(t, 1, s.held(t, "alice"), "one round of the two started over: the first count would have ended it")
			require.NoError(t, s.wait())
			require.Zero(t, s.held(t, "alice"), "the count started over is up")
		})
	}
}
