// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// The written games the tests play, as dungeonspec compiles them (the spelling page,
// sections 4 and 5), and the helpers that read a run's records.

// writtenLadysFavorJSON is Lady's Favor as dungeonspec compiles it (spelling page,
// section 4), copied from the internal tests: an external test cannot reach them.
const writtenLadysFavorJSON = `{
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

// writtenLadysFavorAsHarness is the page's Lady's Favor with the harness's palm.
func writtenLadysFavorAsHarness() tableplay.Game {
	raw := strings.ReplaceAll(writtenLadysFavorJSON, "palm", "Palm")
	raw = strings.Replace(raw, `"start": 3`, `"start": 2`, 1)
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: json.RawMessage(raw)})
	if err != nil {
		panic(err)
	}

	return g
}

// withoutGame is each recorded JSON value without the one key a written game
// differs by on purpose: the view's `game` (a table's game is saved as its
// written form). Its scores are not shown, as the dice settings showed none.
func withoutGame(t *testing.T, lines []string) []string {
	t.Helper()
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		prefix, body := "", line
		if i := strings.IndexByte(line, '{'); i > 0 {
			prefix, body = line[:i], line[i:]
		}
		var parts map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(body), &parts))
		delete(parts, "game") // the table is saved as its written form: the one intended difference of its bytes
		raw, err := json.Marshal(parts)
		require.NoError(t, err)
		out = append(out, prefix+string(raw))
	}

	return out
}

// writtenContestJSON is the drinking contest as dungeonspec compiles it (spelling
// page, section 5): every name and number a placeholder of ours.
const writtenContestJSON = `{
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
    "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)"}}}],
  "winner": {"highest": "total"},
  "tie": "split"
}`
