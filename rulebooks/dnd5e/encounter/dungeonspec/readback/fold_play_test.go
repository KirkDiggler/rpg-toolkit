// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// The folded read-back says a `play:` row: the way, its weight and its
// conditions, and the state that names the list a game's ask is answered from.
func TestTheFoldedReadBackSaysAPlayRow(t *testing.T) {
	raw, err := os.ReadFile("testdata/fold-play-site.yaml")
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)
	folded := rb.FoldedText()

	require.NotContains(t, folded, "does nothing", "no row of this site does nothing: every row plays a way or holds")
	for _, want := range []string{
		"`steady`: plays `careful`.",
		"Plays `reckless` (weight 3).",
		"Plays `only-threes` (weight 2).",
		"Plays `best-two`.",
		"If the asker's `pot` is at least 40 → plays `watcher`.",
		"In `sober`, when a game asks how it plays, it rolls the list `steady`.",
		"In `drunk`, when a game asks how it plays, it rolls the list `wild`.",
	} {
		require.Contains(t, folded, want)
	}
}
