// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// lock_tool_test.go is TOOL IS THE WORD (rpg-project#1821, story #1531), the
// compiler's half: a rolled way's `tool:` is judged where the lock is
// compiled. It names an item this site declares under `customItems`, or a tool
// of the rulebook by its own id when the host hands the rulebook's tool names
// in ([dungeonspec.ToolNames]); with none handed in nothing is judged. The
// word `needs:` (rpg-project#1812) was withdrawn: it is an unknown key. Played
// on lock_keys_test.go's small site.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

var rulebookTools = dungeonspec.ToolNames{"thieves-tools": "Thieves' Tools", "smiths-tools": "Smith's Tools"}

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

// Test 1: a tool of the rulebook, by its own id, compiles and lowers.
func TestToolIsTheWord_ARulebookToolByItsIdCompiles(t *testing.T) {
	lock := toolLockOf(t, gateLocked(t, "[{ ability: dex, tool: thieves-tools, dc: 13 }]"), rulebookTools)

	require.Equal(t, []encounter.CheckApproach{{Ability: "dex", Tool: "thieves-tools", DC: 13}}, lock.Approaches)
}

// Test 2: a name that is no tool and no item is refused at its path, in words
// that say what to write. Positive first: test 1 shows the same lock compiling.
func TestToolIsTheWord_AnythingElseIsRefusedByName(t *testing.T) {
	_, err := toolLoad(gateLocked(t, "[{ ability: dex, tool: lockpiks, dc: 13 }]"), rulebookTools)
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr)

	requireExactDefect(t, verr.Errors, lockAt+"[0].tool",
		`"lockpiks" is neither a tool of the rulebook nor an item this site declares: write a tool of the rulebook by its id `+
			`(smiths-tools, thieves-tools), or an item this site declares under customItems (toy-soldier)`)
}

// Test 3: an item the site declares is a tool, with or without the rulebook's names.
func TestToolIsTheWord_ADeclaredItemIsATool(t *testing.T) {
	source := gateLocked(t, "[{ ability: dex, tool: masterwork-picks, dc: 13 }]")
	want := []encounter.CheckApproach{{Ability: "dex", Tool: "masterwork-picks", DC: 13}}

	require.Equal(t, want, toolLockOf(t, withMasterworkPicks(source), rulebookTools).Approaches, "names handed in")
	require.Equal(t, want, toolLockOf(t, withMasterworkPicks(source), nil).Approaches, "no names handed in")
}

// A name that is both a declared item and a tool of the rulebook is ambiguous.
func TestToolIsTheWord_ABothNameIsAmbiguous(t *testing.T) {
	source := gateLocked(t, "[{ ability: dex, tool: masterwork-picks, dc: 13 }]")
	_, err := toolLoad(withMasterworkPicks(source), dungeonspec.ToolNames{"masterwork-picks": "Masterwork Picks"})
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr)

	requireExactDefect(t, verr.Errors, lockAt+"[0].tool",
		`"masterwork-picks" is both a tool of the rulebook and an item this site declares under customItems: `+
			`rename the item, so a tool names one thing`)
}

// Test 4: with no names handed in nothing is judged: today's behaviour, pinned.
func TestToolIsTheWord_WithNoNamesNothingIsJudged(t *testing.T) {
	lock := toolLockOf(t, gateLocked(t, "[{ ability: dex, tool: anything, dc: 13 }]"), nil)

	require.Equal(t, []encounter.CheckApproach{{Ability: "dex", Tool: "anything", DC: 13}}, lock.Approaches)
}

// Test 5: `needs:` was withdrawn, so it is an unknown key on a way like any other.
func TestToolIsTheWord_NeedsIsAnUnknownKey(t *testing.T) {
	positive := toolLockOf(t, gateLocked(t, "[{ ability: dex, dc: 13 }]"), nil)
	require.Len(t, positive.Checks(), 1, "positive first: the way without it compiles")

	requireExactDefect(t, refusals(t, gateLocked(t, "[{ ability: dex, dc: 13, needs: brass-key }]")),
		lockAt+"[0].needs", `"needs" is not a key this build reads: they are ability, dc, key, tool`)
}
