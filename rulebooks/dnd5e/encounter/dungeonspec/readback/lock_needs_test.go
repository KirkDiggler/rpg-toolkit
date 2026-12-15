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

// The castle's cell door, picked with thieves' tools, now also needs the purse
// carried: the one way through its join, and the words name the prop's own label.
func TestARolledWayThatNeedsAThing_TheReadBackSaysTheThingInHand(t *testing.T) {
	raw, err := os.ReadFile(castlePath)
	require.NoError(t, err)
	site := strings.ReplaceAll(string(raw), "\r\n", "\n")
	const old = "      cells-wall-door:\n        closed: true\n        locked:\n          - ability: dex\n            tool: dnd5e:item:thieves-tools\n            dc: 13\n"
	require.Equal(t, 1, strings.Count(site, old), "precondition: the castle writes the cell door's lock once")
	rb, err := readback.Of([]byte(strings.Replace(site, old, old+"            needs: purse\n", 1)))
	require.NoError(t, err)

	var way *readback.Statement
	for _, st := range waysThrough(rb, "door:region-barracks:region-cells:cells-wall-door") {
		st := st
		require.Equal(t, readback.KindWayLock, st.Kind, "positive first: the lock's way is read back")
		way = &st
	}
	require.NotNil(t, way)
	require.Contains(t, way.Sentence, "against DC 13, with the Purse in hand")
	var props []string
	for _, c := range way.Connects {
		if c.Kind == "prop" {
			props = append(props, c.ID)
		}
	}
	require.Equal(t, []string{"purse"}, props, "the prop is a connection, as a key way's is")
}
