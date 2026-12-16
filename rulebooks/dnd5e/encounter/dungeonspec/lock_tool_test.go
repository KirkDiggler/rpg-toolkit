// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// lock_tool_test.go is TOOL IS THE WORD (rpg-project#1821, story #1531), the
// compiler's half: a rolled way's `tool:` is judged where the lock is
// compiled. It names an item this site declares under `customItems`, or a tool
// of the rulebook by full ref. [dungeonspec.ToolNames] checks that the ref is
// known when the host hands in names. The
// word `needs:` (rpg-project#1812) was withdrawn: it is an unknown key. Played
// on lock_keys_test.go's small site.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

var rulebookTools = dungeonspec.ToolNames{"dnd5e:tools:thieves-tools": "Thieves' Tools", "dnd5e:tools:masterwork-picks": "Rulebook picks"}

// withMasterworkPicks declares one custom item beside the site's own.
func withMasterworkPicks(source string) string {
	return strings.Replace(source, "customItems:\n", "customItems:\n  masterwork-picks:\n    name: Masterwork picks\n", 1)
}

// toolLoad is a site loaded with the rulebook's tool names handed in.
func toolLoad(source string, tools dungeonspec.ToolNames) (dungeonspec.Compiled, error) {
	return dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), Tools: tools})
}

func toolLockOf(t *testing.T, source string, tools dungeonspec.ToolNames) encounter.Lock {
	t.Helper()
	compiled, err := toolLoad(source, tools)
	require.NoError(t, err)
	for _, d := range compiled.Field.Doors {
		if strings.HasSuffix(d.ID, "gate-wall-door") {
			lock, locked := d.State.Lock()
			require.True(t, locked, "the gate is locked")

			return lock
		}
	}
	require.FailNow(t, "the site has its gate door")

	return encounter.Lock{}
}

// The full ref lowers unchanged; the same tool's bare id is not an alias.
func TestToolIsTheWord_ARulebookToolRequiresItsFullRef(t *testing.T) {
	const ref = "dnd5e:tools:thieves-tools"
	names := dungeonspec.ToolNames{ref: "Thieves' Tools"}
	lock := toolLockOf(t, gateLocked(t, "[{ ability: dex, tool: "+ref+", dc: 13 }]"), names)
	require.Equal(t, []encounter.CheckApproach{{Ability: "dex", Tool: ref, DC: 13}}, lock.Approaches)

	_, err := toolLoad(gateLocked(t, "[{ ability: dex, tool: thieves-tools, dc: 13 }]"), names)
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr)
	requireExactDefect(t, verr.Errors, lockAt+"[0].tool",
		`"thieves-tools": a tool is a rulebook tool written dnd5e:tools:<id>, or an item this site declares under customItems`)
}

func TestToolIsTheWord_WrongOrUnknownRefsAreRefusedAtTheTool(t *testing.T) {
	for _, tc := range []struct{ ref, message string }{
		{"dnd5e:weapons:longsword", `"dnd5e:weapons:longsword" is not a dnd5e tools ref: write dnd5e:tools:<id>`},
		{"other:tools:thieves-tools", `"other:tools:thieves-tools" is not a dnd5e tools ref: write dnd5e:tools:<id>`},
		{"dnd5e:tools:lockpiks", `"dnd5e:tools:lockpiks" is not a known rulebook tool: write a dnd5e:tools:<id> from the rulebook`},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			_, err := toolLoad(gateLocked(t, "[{ ability: dex, tool: "+tc.ref+", dc: 13 }]"),
				dungeonspec.ToolNames{"dnd5e:tools:thieves-tools": "Thieves' Tools"})
			var verr *dungeonspec.ValidationError
			require.ErrorAs(t, err, &verr)
			requireExactDefect(t, verr.Errors, lockAt+"[0].tool", tc.message)
		})
	}
}

// Test 3: an item the site declares is a tool, with or without the rulebook's names.
func TestToolIsTheWord_ADeclaredItemIsATool(t *testing.T) {
	source := gateLocked(t, "[{ ability: dex, tool: masterwork-picks, dc: 13 }]")
	want := []encounter.CheckApproach{{Ability: "dex", Tool: "masterwork-picks", DC: 13}}

	require.Equal(t, want, toolLockOf(t, withMasterworkPicks(source), rulebookTools).Approaches, "names handed in")
	require.Equal(t, want, toolLockOf(t, withMasterworkPicks(source), nil).Approaches, "no names handed in")
}

// With no names handed in, a well-formed tool ref is accepted unchanged.
func TestToolIsTheWord_WithNoNamesTheRefIsNotLookedUp(t *testing.T) {
	lock := toolLockOf(t, gateLocked(t, "[{ ability: dex, tool: dnd5e:tools:anything, dc: 13 }]"), nil)

	require.Equal(t, []encounter.CheckApproach{{Ability: "dex", Tool: "dnd5e:tools:anything", DC: 13}}, lock.Approaches)
}

// Test 5: `needs:` was withdrawn, so it is an unknown key on a way like any other.
func TestToolIsTheWord_NeedsIsAnUnknownKey(t *testing.T) {
	positive := toolLockOf(t, gateLocked(t, "[{ ability: dex, dc: 13 }]"), nil)
	require.Len(t, positive.Checks(), 1, "positive first: the way without it compiles")

	requireExactDefect(t, refusals(t, gateLocked(t, "[{ ability: dex, dc: 13, needs: brass-key }]")),
		lockAt+"[0].needs", `"needs" is not a key this build reads: they are ability, dc, key, tool`)
}
