// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

const (
	hailRow  = "        - say: Halt there. What's your business?\n"
	notedRow = "        - when: [{ noted: cheat }]\n          say: Halt there. What's your business?\n"
)

func hailWith(t *testing.T, edit func(string) string) string {
	t.Helper()
	raw, err := os.ReadFile("../testdata/hail-site.yaml")
	require.NoError(t, err)
	source := string(raw)
	require.Contains(t, source, hailRow, "the fixture still has the row these scenes edit")

	return edit(source)
}

// TestTheDialectWritesNoted and TestNotedReadsBackFullAndFolded: a row on a list
// the hail step picks writes `noted`, compiles, and reads back in full and folded.
func TestNotedReadsBackFullAndFolded(t *testing.T) {
	plain := hailWith(t, func(s string) string { return s })
	rb, err := readback.Of([]byte(plain))
	require.NoError(t, err)
	require.NotContains(t, rb.Text(), "noted", "positive first: the plain site says nothing of a note")

	source := hailWith(t, func(s string) string { return strings.Replace(s, hailRow, notedRow, 1) })
	rb, err = readback.Of([]byte(source))
	require.NoError(t, err, "the dialect writes `when: [{ noted: <topic> }]` on a list a naming moment picks")
	require.Contains(t, rb.Text(), "has noted `cheat` about the one the moment is about")
	require.Contains(t, rb.FoldedText(), "noted `cheat` about them")
	require.NoError(t, func() error { _, err := dungeonspec.Load([]byte(source)); return err }())
}

// A `noted` row on a list a moment naming nobody picks is refused when the
// site is checked, by the sentence the guard side says.
func TestADialectNotedRowOnATimeListIsRefused(t *testing.T) {
	source := hailWith(t, func(s string) string {
		s = strings.Replace(s, hailRow, notedRow, 1)

		return strings.Replace(s, "- on: approached\n              do:\n                - pick: approached", "- on: time\n              do:\n                - pick: approached", 1)
	})
	_, err := dungeonspec.Load([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(), "`time` picks it and is about nobody")
}
