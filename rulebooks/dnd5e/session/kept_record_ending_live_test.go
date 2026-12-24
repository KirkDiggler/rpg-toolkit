// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// kept_record_ending_live_test.go is a keeper's record ending with statuses
// live: the cook concentrates on the Held he keeps up on alice and bob, and a
// hit breaks it. Alice and bob, who were under Held, are told it ended; the
// cook was never under Held, so his record's ending is told to nobody as
// "Held ended" on him.

func TestALiveKeepersRecordEndingIsNotToldAsTheStatusEndingOnTheKeeper(t *testing.T) {
	s := launchKeptRunWith(t, true, session.Pass{}, keptConcentration, "party_in_sight", 0)
	holdNoConditions(s.characters, s.sessions, "sess")
	require.NoError(t, s.speak())
	require.True(t, heldOf(t, s.mgr, "sess", "cook").Statuses, "precondition: the cook is read from his statuses")
	require.Equal(t, 1, s.held(t, "alice"))
	require.Equal(t, 1, s.held(t, "bob"))

	out, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "alice", Target: "cook",
		DeclarationID: currentAttackID(t, s.mgr, "sess", "alice")})
	require.NoError(t, err)
	require.Positive(t, out.Damage, "the cook took damage")
	require.Zero(t, s.held(t, "alice"), "the break ended alice's Held")
	require.Zero(t, s.held(t, "bob"), "and bob's")

	for _, reader := range []string{"alice", "bob", "carol"} {
		require.ElementsMatch(t, []string{"alice", "bob"}, s.ended(t, reader), "%s is told Held ended on who was under it, not on its keeper", reader)
	}
}
