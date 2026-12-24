// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// kept_record_facts_live_test.go is a keeper's record with statuses live: the
// cook keeps alice's Held up, so the cook saves the giving's record
// (status.KeptStatusOf names it), yet the sheet's facts list it as nothing
// the cook is under; alice, who is under Held, has it listed.
//
// WAITS ON THE ROOT AT 62fee94d: status.KeptStatusOf.

func TestALiveKeepersRecordIsNotListedAsHeld(t *testing.T) {
	s := launchKeptRunWith(t, true, session.Pass{}, keptDamaged, "speaker", 0)
	holdNoConditions(s.characters, s.sessions, "sess")
	require.Empty(t, keptStatusFacts(t, s, "cook"), "positive control: the cook holds nothing yet")

	require.NoError(t, s.speak())

	cook := heldOf(t, s.mgr, "sess", "cook")
	require.True(t, cook.Statuses, "precondition: the cook is read from his statuses")
	require.True(t, slices.ContainsFunc(cook.Saved, func(d status.Data) bool {
		kept, record := status.KeptStatusOf(d.ID)
		return record && kept == "held"
	}), "precondition: the cook saves the record of the Held he keeps")
	require.Equal(t, []string{"held"}, keptStatusFacts(t, s, "alice"), "the benefit landed on alice")
	require.Empty(t, keptStatusFacts(t, s, "cook"), "keeping is not holding")
}
