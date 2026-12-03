// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// running_encounter_requires_test.go is A RUNNING ENCOUNTER SAYS WHAT ITS LINES
// REQUIRE A MEMBER TO HAVE (rpg-project#1448, #1465): the host holds the
// compiled site only at launch, so a launched encounter, and one loaded from
// its saved form, lists the `has` requirements itself, as the compiled site
// does. Played on the small site (testdata/row-gives-a-thing-site.yaml)
// rewritten so a creature's line asks an item and a prop's deed asks a sum.
// Never the castle.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// openRequiringSite compiles the small site with the requirements the given
// replacements write, launches it, and returns both.
func openRequiringSite(t *testing.T, rewrite func(string) string) (*kingScene, dungeonspec.Compiled) {
	t.Helper()
	raw, err := os.ReadFile(rowThingFixture)
	require.NoError(t, err)
	source := rewrite(string(raw))
	path := filepath.Join(t.TempDir(), "running-encounter-requires-site.yaml")
	require.NoError(t, os.WriteFile(path, []byte(source), 0o600))
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	return openTheCastleAs(t, castleHost{
		at: besideTheRowGuards, fixture: path,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 11}}},
	}), compiled
}

// asksAnItemAndASum writes an item on a creature's line (twice, on two lines)
// and a sum on the prop's deed.
func asksAnItemAndASum(source string) string {
	source = strings.Replace(source, "      - id: hand-key\n        say: Is there a key for the servants' door?\n",
		"      - id: hand-key\n        say: Is there a key for the servants' door?\n        requires:\n          - has: { item: brass-key }\n", 1)
	source = strings.Replace(source, "      - id: ask-pay\n        say: Is there coin in this for us?\n",
		"      - id: ask-pay\n        say: Is there coin in this for us?\n        requires:\n          - not: { has: { item: brass-key } }\n", 1)

	return strings.Replace(source, "          - id: search\n            do: You search the shelf.\n",
		"          - id: search\n            do: You search the shelf.\n            requires:\n              - has: { coins: 5 gp }\n", 1)
}

var theItemAndTheSum = []encounter.HasRequirement{
	{Key: "5 gp", Coins: "5 gp"},
	{Key: "brass-key", Item: "brass-key"},
}

// TEST 1: a launched encounter lists an item on a creature's line and a sum on
// a prop's, once each (the item is asked by two lines).
func TestARunningEncounterListsWhatItsLinesRequire(t *testing.T) {
	t.Parallel()
	s, _ := openRequiringSite(t, asksAnItemAndASum)

	require.Equal(t, theItemAndTheSum, s.enc.HasRequirements())
}

// TEST 2: the same after a save and a load.
func TestALoadedEncounterListsWhatItsLinesRequire(t *testing.T) {
	t.Parallel()
	s, _ := openRequiringSite(t, asksAnItemAndASum)
	require.Equal(t, theItemAndTheSum, s.enc.HasRequirements(), "precondition: listed before the save")

	s.reloadAlways()

	require.Equal(t, theItemAndTheSum, s.enc.HasRequirements())
}

// TEST 3: it equals the compiled site's, before and after a save and a load.
func TestARunningEncounterListsWhatTheCompiledSiteLists(t *testing.T) {
	t.Parallel()
	s, compiled := openRequiringSite(t, asksAnItemAndASum)
	require.NotEmpty(t, compiled.HasRequirements(), "precondition: the site asks")

	require.Equal(t, compiled.HasRequirements(), s.enc.HasRequirements())
	s.reloadAlways()
	require.Equal(t, compiled.HasRequirements(), s.enc.HasRequirements())
}

// TEST 4: a site with no `has` lists none.
func TestAnEncounterWhoseLinesAskNothingListsNothing(t *testing.T) {
	t.Parallel()
	s, compiled := openRequiringSite(t, func(source string) string { return source })

	require.Empty(t, compiled.HasRequirements(), "precondition: the site asks nothing")
	require.Empty(t, s.enc.HasRequirements())
}

// TEST 5: calling it changes nothing: the saved form is byte-identical.
func TestListingWhatLinesRequireDoesNotChangeTheEncounter(t *testing.T) {
	t.Parallel()
	s, _ := openRequiringSite(t, asksAnItemAndASum)
	before, err := json.Marshal(s.enc.ToData())
	require.NoError(t, err)

	require.Equal(t, theItemAndTheSum, s.enc.HasRequirements())
	require.Equal(t, theItemAndTheSum, s.enc.HasRequirements(), "and again")

	after, err := json.Marshal(s.enc.ToData())
	require.NoError(t, err)
	require.Equal(t, string(before), string(after))
}
