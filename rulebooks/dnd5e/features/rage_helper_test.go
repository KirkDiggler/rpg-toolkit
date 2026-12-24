// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"testing"

	"github.com/stretchr/testify/require"

	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rulebookGame is a game over the rulebook's statuses alone, the game a
// description's rulebook giving is given from.
func rulebookGame(t *testing.T) *status.Game {
	t.Helper()
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	require.NoError(t, err)
	return game
}

// giveFromDescription gives the status a description's effect names from the
// rulebook game, with the description's With and extra (what only the giving
// knows, such as the giver), and returns it as a sheet saves it.
func giveFromDescription(t *testing.T, definition *actions.Definition, extra map[string]any) (status.Data, error) {
	t.Helper()
	require.NotNil(t, definition.Effect, "the description says what it gives")
	require.NotNil(t, definition.Effect.Status, "the description gives a status")
	with := map[string]any{}
	for k, v := range definition.Effect.Status.With {
		with[k] = v
	}
	for k, v := range extra {
		with[k] = v
	}
	given, err := rulebookGame(t).Give(&status.GiveInput{ID: definition.Effect.Status.ID, With: with})
	if err != nil {
		return status.Data{}, err
	}
	return status.ToData(given.Status)
}

// useRageFromItsDescription stands in for the resolver's effect machine
// (rulebooks/dnd5e/resolution/effect.go), which this module cannot import. It
// does what the door does, in the door's order, and reads everything from the
// DESCRIPTION: it asks the feature for its description (a refusal is returned,
// nothing given or paid), gives the status the description names from the
// rulebook game (a giving the game refuses fails the test), pays
// definition.Cost at the gate (a fresh turn's one bonus action, then the
// owner's pool), and only then puts the status among the owner's statuses. It
// returns the first refusal, and the status as saved when it went through.
func useRageFromItsDescription(t *testing.T, rage *Rage, owner *StubEntity) (status.Data, error) {
	t.Helper()
	definition, err := rage.Definition(owner)
	if err != nil {
		return status.Data{}, err
	}
	given, err := giveFromDescription(t, definition, nil)
	require.NoError(t, err, "the rulebook gives what the description names")
	if err := dnd5eCombat.Pay(&descriptionLedger{owner: owner, bonus: 1}, definition.Cost); err != nil {
		return status.Data{}, err
	}
	owner.statuses = append(owner.statuses, given)
	return given, nil
}
