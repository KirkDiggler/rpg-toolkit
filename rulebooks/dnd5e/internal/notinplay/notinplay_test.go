// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package notinplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"
)

// A feature unlisted for a test is unlisted until its restore runs, and
// unlisting twice needs both restores; a restore run twice changes nothing
// more.
func TestUnlistLastsUntilItsRestore(t *testing.T) {
	require.False(t, notinplay.Unlisted("flurry_of_blows"))

	first := notinplay.Unlist("flurry_of_blows")
	second := notinplay.Unlist("flurry_of_blows")
	require.True(t, notinplay.Unlisted("flurry_of_blows"))
	require.False(t, notinplay.Unlisted("deflect_missiles"))

	first()
	first()
	require.True(t, notinplay.Unlisted("flurry_of_blows"), "one unlisting is still standing")
	second()
	require.False(t, notinplay.Unlisted("flurry_of_blows"))
}
