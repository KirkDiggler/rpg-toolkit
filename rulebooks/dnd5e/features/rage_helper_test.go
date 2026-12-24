// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// useRageFromItsDescription stands in for the resolver's effect machine
// (rulebooks/dnd5e/resolution/effect.go), which this module cannot import. It
// does what the door does, in the door's order, and reads everything from the
// DESCRIPTION: it asks the feature for its description (a refusal is returned,
// nothing built or paid), gives the status first from definition.Effect.Status
// under the rulebook, then pays definition.Cost at the gate (a fresh turn's one
// bonus action, then the owner's pool). It returns the first refusal, and the
// status it gave when it went through. It holds nothing on the owner: holding
// is the courier's.
func useRageFromItsDescription(
	_ context.Context, t *testing.T, rage *Rage, owner *StubEntity, _ events.EventBus,
) (status.Data, error) {
	t.Helper()
	definition, err := rage.Definition(owner)
	if err != nil {
		return status.Data{}, err
	}
	require.NotNil(t, definition.Effect, "the description says what Rage puts on its user")
	require.Nil(t, definition.Effect.Condition, "Rage gives no condition")
	require.NotNil(t, definition.Effect.Status)
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: definition.Effect.Status.ID, With: definition.Effect.Status.With})
	require.NoError(t, err)
	given, err := status.ToData(out.Status)
	require.NoError(t, err)
	if err := dnd5eCombat.Pay(&descriptionLedger{owner: owner, bonus: 1}, definition.Cost); err != nil {
		return status.Data{}, err
	}
	return given, nil
}
