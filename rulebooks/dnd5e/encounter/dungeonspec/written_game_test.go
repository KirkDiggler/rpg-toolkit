// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_test.go is BASE GAME S24c (rpg-project#1680, ruling 39): a
// `games:` entry is a game written in the author's keys, and it compiles to
// what it says. The two games are the two the spelling page writes whole
// (testdata/written-games), copied as the page has them.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func writtenGameSource(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/written-games/" + name + ".yaml")
	require.NoError(t, err)

	return string(raw)
}

// compiledTableJSON is the first compiled table as the JSON a host reads,
// decoded to maps so a test names the keys it reads and nothing else.
func compiledTableJSON(t *testing.T, source string) map[string]any {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Len(t, compiled.GameTables, 1)
	raw, err := json.Marshal(compiled.GameTables[0])
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))

	return out
}

// writtenOf is the written game inside a compiled table's JSON.
func writtenOf(t *testing.T, table map[string]any) any {
	t.Helper()
	game, ok := table["game"].(map[string]any)
	require.True(t, ok, "the table carries its game")
	written, ok := game["written"]
	require.True(t, ok, "the game carries what was written: %v", game)

	return written
}

func TestWrittenGame_LadysFavorWrittenCompilesToTheExpectedGame(t *testing.T) {
	table := compiledTableJSON(t, writtenGameSource(t, "ladys-favor"))
	require.Equal(t, "pot", table["payout"], "the table says `payout:`")
	require.Equal(t, "mess-hall-table", table["id"])

	expected := `{
	  "pieces": {"d6": {"kind": "die", "faces": [
	    {"face": 1, "value": 1}, {"face": 2, "value": 2}, {"face": 3, "value": 0},
	    {"face": 4, "value": 4}, {"face": 5, "value": 5}, {"face": 6, "value": 6}]}},
	  "places": {
	    "unrolled": {"seenBy": "everyone", "show": "count"},
	    "cup": {"seenBy": "owner"},
	    "showing": {"seenBy": "everyone"},
	    "kept": {"seenBy": "everyone", "slots": ["Wish", "Wager", "Leap", "Favor", "Fortune"]}},
	  "eachPlayerStarts": [{"pieces": 5, "of": "d6", "in": "unrolled"}],
	  "scores": {
	    "pot": {"shared": true},
	    "watch": {"perPlayer": true, "perHand": true},
	    "palm-uses": {"perPlayer": true, "perHand": true, "start": 3}},
	  "steps": [
	    {"open": {"cost": "stake", "into": "pot"}},
	    {"turns": {"moves": ["roll", "show", "keep", "watch", "palm"],
	      "doneWhen": [{"place": "kept", "holds": 5}], "endsWhen": [{"playersLeft": 1}]}},
	    {"settle": {"from": "pot"}}],
	  "moves": {
	    "roll": {"onYourTurn": true,
	      "when": [{"place": "cup", "empty": true}, {"place": "showing", "empty": true}, {"place": "unrolled", "empty": false}],
	      "does": {"roll": "unrolled", "into": "cup"}},
	    "show": {"onYourTurn": true, "when": [{"place": "cup", "empty": false}],
	      "does": {"reveal": "cup", "into": "showing"}},
	    "keep": {"onYourTurn": true, "when": [{"place": "showing", "empty": false}],
	      "does": {"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": 1}},
	    "watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "watch"},
	    "palm": {"when": [{"place": "cup", "empty": false}, {"score": "palm-uses", "reaches": 1}],
	      "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "sleight-of-hand"}, "pays": {"palm-uses": 1}}},
	  "winner": {"lowest": "total", "of": "kept"},
	  "tie": "split",
	  "showBeatSeconds": 3
	}`
	got, err := json.Marshal(writtenOf(t, table))
	require.NoError(t, err)
	require.JSONEq(t, expected, string(got))
}

func TestWrittenGame_TheContestWrittenCompilesToTheExpectedGame(t *testing.T) {
	table := compiledTableJSON(t, writtenGameSource(t, "drinking-contest"))
	require.Equal(t, "pot", table["payout"])

	expected := `{
	  "scores": {
	    "kitty": {"shared": true},
	    "dc": {"perHand": true, "start": 12},
	    "drinks": {"perPlayer": true, "perHand": true}},
	  "steps": [
	    {"open": {"cost": "stake", "into": "kitty"}},
	    {"repeat": {"until": [{"playersLeft": 1}], "raise": {"dc": 1},
	      "steps": [{"round": {"moves": ["drink"]}}]}},
	    {"settle": {"from": "kitty"}}],
	  "moves": {"drink": {"onYourTurn": true, "asks": {"save": "constitution"}, "sets": "drinks", "outBelow": "dc"}},
	  "on": [{"moment": "ask_failed", "move": "drink", "to": "the_player",
	    "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)", "maintenance": [{"ends_on": "rest"}]}}}],
	  "winner": {"highest": "total"},
	  "tie": "split"
	}`
	got, err := json.Marshal(writtenOf(t, table))
	require.NoError(t, err)
	require.JSONEq(t, expected, string(got))
}

func TestWrittenGame_APositiveFirstTheContestOmitsWhatItDoesNotWrite(t *testing.T) {
	game := compiledTableJSON(t, writtenGameSource(t, "drinking-contest"))["game"].(map[string]any)["written"].(map[string]any)
	require.Contains(t, game, "on", "positive first: the contest writes an effect, and it is there")
	for _, absent := range []string{"pieces", "places", "eachPlayerStarts", "showBeatSeconds"} {
		require.NotContains(t, game, absent, "the contest writes no %s, and the compile adds none", absent)
	}
}

func TestWrittenGame_ASiteWithNoGameCompilesToTheSameBytes(t *testing.T) {
	// The castle has no game: its pinned hash is the one it had before a game
	// could be written, and its picture carries no table.
	require.Equal(t, castleContentHash, string(contentHashOf(t, fileOf(t, "testdata/world-builder-v4-castle.yaml"))))
	castle, err := dungeonspec.Load([]byte(fileOf(t, "testdata/world-builder-v4-castle.yaml")))
	require.NoError(t, err)
	require.Nil(t, castle.GameTables)
}

func TestWrittenGame_TheCompiledHashSeesWhatIsWrittenAndIsTheSameEachTime(t *testing.T) {
	for _, game := range []string{"ladys-favor", "drinking-contest"} {
		source := writtenGameSource(t, game)
		first := contentHashOf(t, source)
		require.Equal(t, first, contentHashOf(t, source), "%s: the same site, the same hash (maps are written in sorted order)", game)
	}
	source := writtenGameSource(t, "ladys-favor")
	changed := strings.Replace(source, "{ face: 3, value: 0 }", "{ face: 3, value: 9 }", 1)
	require.NotEqual(t, contentHashOf(t, source), contentHashOf(t, changed), "a face's value is part of what the hash says")
}
