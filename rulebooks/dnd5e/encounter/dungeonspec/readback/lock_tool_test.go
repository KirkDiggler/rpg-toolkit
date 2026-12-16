// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// lock_tool_test.go is TOOL IS THE WORD (rpg-project#1821, story #1531), the
// read-back's half: a way with a tool says the tool by its name, the custom
// item's `name` or the rulebook's own name for it, and the raw id when neither
// is known.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// theGatesWordsWith is theGatesWords with the rulebook's tool names handed in
// and one custom item beside the site's own.
func theGatesWordsWith(t *testing.T, ways string, tools dungeonspec.ToolNames) string {
	t.Helper()
	raw, err := os.ReadFile("../../castletest/testdata/a-locks-key-is-held-site.yaml")
	require.NoError(t, err)
	const closed = "      gate-wall-door:\n        closed: true\n"
	site := strings.ReplaceAll(string(raw), "\r\n", "\n")
	require.Equal(t, 1, strings.Count(site, closed))
	site = strings.Replace(site, closed, "      gate-wall-door:\n        locked: "+ways+"\n", 1)
	site = strings.Replace(site, "customItems:\n", "customItems:\n  masterwork-picks:\n    name: Masterwork picks\n", 1)
	rb, err := readback.OfWith(&readback.OfInput{Raw: []byte(site), Tools: tools})
	require.NoError(t, err)
	for _, st := range rb.Statements() {
		if st.Path == "room.room.doorBindings.gate-wall-door" {
			return st.Sentence
		}
	}
	require.FailNow(t, "the gate door is read back")

	return ""
}

// Test 6: the read-back says the tool by its name, for both kinds.
func TestToolIsTheWord_TheReadBackSaysTheToolByItsName(t *testing.T) {
	tools := dungeonspec.ToolNames{"dnd5e:tools:thieves-tools": "Thieves' Tools"}

	require.Contains(t, theGatesWordsWith(t, "[{ ability: dex, tool: dnd5e:tools:thieves-tools, dc: 13 }]", tools),
		"opening it takes Dexterity with `Thieves' Tools` against DC 13", "a tool of the rulebook, by its name")
	require.Contains(t, theGatesWordsWith(t, "[{ ability: dex, tool: masterwork-picks, dc: 13 }]", tools),
		"opening it takes Dexterity with `Masterwork picks` against DC 13", "a custom item, by its name")
	require.Contains(t, theGatesWordsWith(t, "[{ ability: dex, tool: dnd5e:tools:thieves-tools, dc: 13 }]", nil),
		"opening it takes Dexterity with `dnd5e:tools:thieves-tools` against DC 13", "no name known: the raw ref")
}
