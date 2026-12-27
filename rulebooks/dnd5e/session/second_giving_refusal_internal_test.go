// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// Catches the rules' words read off an error's text instead of its typed
// carrier, or lost under a wrap: a second giving refused deep in a call reads
// as the refusing status's sentence alone, and still matches the rules'
// sentinels.
func TestASecondGivingRefusalReadsTheRulesWords(t *testing.T) {
	err := secondGivingRefusal(fmt.Errorf("cast: give: %w", &resolution.SecondGivingRefusedError{Words: "already guided"}))
	var refused *CannotActivateError
	require.True(t, errors.As(err, &refused))
	require.Equal(t, "already guided", refused.Reason, "the words, and nothing wrapped around them")
	require.ErrorIs(t, err, resolution.ErrSecondGivingRefused)
	require.ErrorIs(t, err, resolution.ErrActivationRefused)

	bare := secondGivingRefusal(fmt.Errorf("cast: %w", resolution.ErrSecondGivingRefused))
	require.True(t, errors.As(bare, &refused))
	require.Equal(t, "cast: "+resolution.ErrSecondGivingRefused.Error(), refused.Reason, "no carrier: the whole text, never empty")
}
