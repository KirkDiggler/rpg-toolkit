// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE DIFFERENTIAL (rpg-project#1681, ruling 39): Lady's Favor written in keys
// plays the way the dice settings played it. The same seeded hands of two
// players and two guards (every die, check and telling drawn from seeded
// streams, the sitting saved and loaded after every verb) are played on the
// settings and on the written game; what is drawn, what is told, what each hand
// ends with and what every wallet and every Door payment says must be equal.
// The placeholder palm is named "Palm" with two uses, as the harness's is.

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
func writtenLadysFavorAsHarness(t *testing.T) tableplay.Game {
	t.Helper()
	raw := strings.ReplaceAll(writtenLadysFavorJSON, "palm", "Palm")
	raw = strings.Replace(raw, `"start": 3`, `"start": 2`, 1)
	g, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: json.RawMessage(raw)})
	require.NoError(t, err)

	return g
}

// withoutScores is each recorded JSON value without the two keys a written game
// differs by on purpose: `scores` (it carries its scores in its views and its hand
// results, S22a, as an authored game does and the dice settings did not) and the
// view's `game` (a table's game is saved as its written form).
func withoutScores(t *testing.T, lines []string) []string {
	t.Helper()
	// A score list is flat objects, so no `]` is inside one.
	scores := regexp.MustCompile(`,?"scores":\[[^\]]*\]`)
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		prefix, body := "", line
		if i := strings.IndexByte(line, '{'); i > 0 {
			prefix, body = line[:i], line[i:]
		}
		var parts map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(scores.ReplaceAllString(body, "")), &parts))
		delete(parts, "game") // the table is saved as its written form: the one intended difference of its bytes
		raw, err := json.Marshal(parts)
		require.NoError(t, err)
		out = append(out, prefix+string(raw))
	}

	return out
}

// differentialSeed plays one seed on both and compares them. Each seed is its own
// top-level test, so none costs more than the time budget on a slow runner.
func differentialSeed(t *testing.T, seed int) {
	t.Helper()
	written := harnessSettings()
	written.Game, written.Cheats = writtenLadysFavorAsHarness(t), nil
	require.True(t, written.Game.Cup)
	// The dice settings leave the palm's skill to the default; the page writes it.
	before := harnessSettings()
	before.Game.Cheats[0].Skill = "sleight-of-hand"

	was := runSeedOn(t, seed, 3, before)
	now := runSeedOn(t, seed, 3, written)
	require.NotEmpty(t, was.Hands, "positive first: seed %d settles a hand", seed)
	require.Equal(t, was.Draws, now.Draws, "seed %d: every die, check and telling", seed)
	require.Equal(t, withoutScores(t, was.Hands), withoutScores(t, now.Hands), "seed %d: what each hand ends with, its scores aside", seed)
	require.Equal(t, withoutScores(t, was.Views), withoutScores(t, now.Views), "seed %d: what every viewer sees, the scores aside", seed)
	require.Equal(t, was.Steps, now.Steps, "seed %d: every step told, and to whom", seed)
	require.Equal(t, was.Wallets, now.Wallets, "seed %d", seed)
	require.Equal(t, was.Doors, now.Doors, "seed %d: every payment the Door was asked", seed)
	require.Equal(t, was.Wallet, now.Wallet, "seed %d", seed)
}

func TestTheWrittenLadysFavorPlaysAsTheDiceSettingsDidSeed1(t *testing.T) { differentialSeed(t, 1) }
func TestTheWrittenLadysFavorPlaysAsTheDiceSettingsDidSeed2(t *testing.T) { differentialSeed(t, 2) }
func TestTheWrittenLadysFavorPlaysAsTheDiceSettingsDidSeed3(t *testing.T) { differentialSeed(t, 3) }
