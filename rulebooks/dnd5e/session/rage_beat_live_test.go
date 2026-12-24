// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// rage_beat_live_test.go is the other half of who is told a status, with
// statuses live: a status an ABILITY gives its user (Rage's raging) is the
// ability's own result and rides its beat to that beat's audience, as Dodge's
// Dodging does. Only a used thing's giving is told by sight of its holder
// (given_to_who_sees_live_test.go). Bob, in the vault, is handed alice's
// Rage and the Raging it gave, adjacent, as on the legacy path.

func TestALiveAbilitysOwnStatusRidesItsBeat(t *testing.T) {
	scene := launchActivationEventScene(t, true, ragingBarbarian("alice", 2), armedFighter("bob"))
	holdNoConditions(scene.characters, scene.sessions, "sess")
	require.True(t, heldOf(t, scene.mgr, "sess", "alice").Statuses, "precondition: alice is read from her statuses")

	rageID := activationSelector(t, scene.mgr, "alice", refs.Features.Rage().String())
	_, err := scene.mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice", DeclarationID: rageID,
	})
	require.NoError(t, err)

	rageEvents := activationEvents(t, scene.since(t, "bob"))
	rageResult := resultOf(t, rageEvents[1])
	require.Equal(t, "alice", rageResult.Actor)
	require.Equal(t, encounter.ResultConditionApplied, rageResult.Kind, "the beat's result is the Raging the ability gave")
	require.Equal(t, "alice", rageResult.Target)
}
