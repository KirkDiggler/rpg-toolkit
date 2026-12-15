// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// lock_needs_test.go is THE READ-BACK SAYS WHAT A ROLLED WAY NEEDS CARRIED
// (rpg-project#1812, story #1531): the way says the thing in words, and
// carries the prop as a connection, as a key way does.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

func TestARolledWayThatNeedsAThing_TheReadBackSaysTheThingInHand(t *testing.T) {
	raw, err := os.ReadFile("../../castletest/testdata/a-locks-key-is-held-site.yaml")
	require.NoError(t, err)
	const closed = "      gate-wall-door:\n        closed: true\n"
	site := strings.ReplaceAll(string(raw), "\r\n", "\n")
	rb, err := readback.Of([]byte(strings.Replace(site, closed,
		"      gate-wall-door:\n        locked: [{ ability: dex, dc: 13, needs: brass-key }]\n", 1)))
	require.NoError(t, err)

	var found bool
	for _, st := range rb.Statements() {
		if st.Path != "room.room.doorBindings.gate-wall-door" {
			continue
		}
		found = true
		require.Contains(t, st.Sentence, "opening it takes Dexterity against DC 13, with the Brass key in hand")
	}
	require.True(t, found, "the door is read back")
}
