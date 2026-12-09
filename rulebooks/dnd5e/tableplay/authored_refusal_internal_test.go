// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Lady's Favor's own rules, handed in as an authored game, are refused when the
// table is built: they keep pieces, and no verb plays a piece move of an authored
// game until the piece verbs are generic (S14). What is offered must be what is
// accepted, so a game the table could only offer is not accepted at all.
func TestLadysFavorsOwnRulesAsAnAuthoredGameAreRefusedByTheMove(t *testing.T) {
	settings := insideSettings(0)
	settings.Game.Cheats, settings.Cheats = nil, nil
	_, err := NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err, "positive first: the same game as the dice settings is accepted")

	rules, err := rulesOf(settings)
	require.NoError(t, err)
	settings.Game.Authored = &rules
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.ErrorIs(t, err, ErrBadSettings)
	assert.Contains(t, err.Error(), `"roll"`, "the move that moves pieces is named")
	assert.Contains(t, err.Error(), "piece", "and why")
}
