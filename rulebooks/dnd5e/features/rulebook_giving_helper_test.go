// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// giveRulebookStatus gives what a description's status giving names from a
// game over the rulebook's statuses alone, with the giving's own With, and
// returns it as a sheet saves it: the check that the rulebook takes the
// giving a feature describes.
func giveRulebookStatus(t *testing.T, giving *actions.StatusGiving) (status.Data, error) {
	t.Helper()
	require.NotNil(t, giving, "the description gives a status")
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	require.NoError(t, err)
	given, err := game.Give(&status.GiveInput{ID: giving.ID, With: giving.With})
	if err != nil {
		return status.Data{}, err
	}
	return status.ToData(given.Status)
}
