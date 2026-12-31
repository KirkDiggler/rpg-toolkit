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

// Outside a test binary, Unlist panics: Go's internal rule is by path, so
// any package under rulebooks/dnd5e (resolution, session) could import this
// one, and an unlisting outside a test would put a feature in play that is
// not.
func TestUnlistOutsideATestPanics(t *testing.T) {
	restore := notinplay.PretendNotTesting()
	defer restore()

	require.PanicsWithValue(t,
		"notinplay.Unlist(\"flurry_of_blows\") called outside a test: only a test may unlist a feature",
		func() { notinplay.Unlist("flurry_of_blows") })
	restore()
	require.False(t, notinplay.Unlisted("flurry_of_blows"), "a refused unlisting leaves the list as it was")
}
