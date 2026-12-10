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

// THE DIFFERENTIAL (rpg-project#1681, ruling 39): Lady's Favor written in keys
// plays the way the dice settings played it. The same seeded hands of two
// players and two guards (every die, check and telling drawn from seeded
// streams, the sitting saved and loaded after every verb) are played on the
// settings and on the written game; what is drawn, what is told, what each hand
// ends with and what every wallet and every Door payment says must be equal.
// The placeholder palm is named "Palm" with two uses, as the harness's is.

// writtenLadysFavorAsHarness is the page's Lady's Favor with the harness's palm.
func writtenLadysFavorAsHarness(t *testing.T) tableplay.Game {
	t.Helper()
	raw := strings.ReplaceAll(tableplay.WrittenLadysFavorJSON, "palm", "Palm")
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
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		prefix, body := "", line
		if i := strings.IndexByte(line, '{'); i > 0 {
			prefix, body = line[:i], line[i:]
		}
		var v map[string]any
		require.NoError(t, json.Unmarshal([]byte(body), &v))
		var strip func(x any)
		strip = func(x any) {
			switch x := x.(type) {
			case map[string]any:
				delete(x, "scores")
				delete(x, "game") // the table is saved as its written form: the one intended difference of its bytes
				for _, child := range x {
					strip(child)
				}
			case []any:
				for _, child := range x {
					strip(child)
				}
			}
		}
		strip(v)
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		out = append(out, prefix+string(raw))
	}

	return out
}

func TestTheWrittenLadysFavorPlaysAsTheDiceSettingsDid(t *testing.T) {
	written := harnessSettings()
	written.Game, written.Cheats = writtenLadysFavorAsHarness(t), nil
	require.True(t, written.Game.Cup)
	// The dice settings leave the palm's skill to the default; the page writes it.
	before := harnessSettings()
	before.Game.Cheats[0].Skill = "sleight-of-hand"

	for seed := 1; seed <= 3; seed++ {
		was := runSeedOn(t, seed, 4, before)
		now := runSeedOn(t, seed, 4, written)
		require.NotEmpty(t, was.Hands, "positive first: seed %d settles a hand", seed)
		require.Equal(t, was.Draws, now.Draws, "seed %d: every die, check and telling", seed)
		require.Equal(t, withoutScores(t, was.Hands), withoutScores(t, now.Hands), "seed %d: what each hand ends with, its scores aside", seed)
		a, b := withoutScores(t, was.Views), withoutScores(t, now.Views)
		for i := range a {
			if a[i] != b[i] {
				t.Logf("view %d\nwas %s\nnow %s", i, a[i], b[i])
				break
			}
		}
		require.Equal(t, a, b, "seed %d: what every viewer sees, the scores aside", seed)
		require.Equal(t, was.Steps, now.Steps, "seed %d: every step told, and to whom", seed)
		require.Equal(t, was.Wallets, now.Wallets, "seed %d", seed)
		require.Equal(t, was.Doors, now.Doors, "seed %d: every payment the Door was asked", seed)
		require.Equal(t, was.Wallet, now.Wallet, "seed %d", seed)
	}
}
