// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// play_test.go is the dialect's half of `play` and the `table` key
// (rpg-project#1560): a guard's answer table can say how he plays a game.

// playingCaptain is the heirloom tomb's captain with a `table` table, beside a
// `time` row so the placement still has the table it always had.
func playingCaptain(t *testing.T, rows string) string {
	t.Helper()

	return withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { hold: {} } ], table: [ `+rows+` ] } }`)
}

// captainTable compiles a source and returns the captain's `table` rows.
func captainTable(t *testing.T, source string) []encounter.Answer {
	t.Helper()
	require.Empty(t, defectsIn(t, source))
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	for _, m := range compiled.Monsters {
		if m.ID == "captain" {
			return m.Table[encounter.AnswerTable]
		}
	}
	require.Fail(t, "the fixture still places the captain")

	return nil
}

func TestAPlayRowCompilesWithItsWeight(t *testing.T) {
	rows := captainTable(t, playingCaptain(t, `{ weight: 3, play: best-two }, { play: careful }, { play: "  reckless " }`))
	require.Len(t, rows, 3)
	require.Equal(t, "best-two", rows[0].Play)
	require.Equal(t, 3, rows[0].Weight)
	require.Equal(t, "careful", rows[1].Play)
	require.Equal(t, 1, rows[1].Weight, "an omitted weight is 1")
	require.Equal(t, "reckless", rows[2].Play, "trimmed")
	require.False(t, rows[0].Hold)
	require.Nil(t, rows[0].Attack)
}

func TestBuiltInWaysAreTheThree(t *testing.T) {
	require.Equal(t, []string{"best-two", "careful", "reckless"}, dungeonspec.BuiltInWays)
	for _, way := range dungeonspec.BuiltInWays {
		require.Empty(t, defectsIn(t, playingCaptain(t, `{ play: `+way+` }`)), way)
	}
}

func TestAnUnknownWayIsRefusedAtItsPath(t *testing.T) {
	requireDefect(t, defectsIn(t, playingCaptain(t, `{ play: careful }, { play: wild }`)),
		"on.table[1].play", `"wild" is not a way of playing`, "best-two, careful, reckless")
	requireDefect(t, defectsIn(t, playingCaptain(t, `{ play: "   " }`)), ".play", errPlay)
}

func TestPlayUnderTimeIsRefused(t *testing.T) {
	source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { play: careful } ] } }`)
	requireDefect(t, defectsIn(t, source), "on.time[0].play",
		"`play` names a way of playing a game, and only the `table` key asks for one")
}

func TestPlayUnderAnOutcomeIsRefused(t *testing.T) {
	const at = "room.room.monsterBindings.goblin-1.options[0]"
	requireRefusedAt(t, refusals(t, optionsOnGoblin(
		"          - { id: hi, say: \"Hi.\", check: [{ ability: persuasion, dc: 10 }], "+
			"success: [{ play: careful }] }\n")),
		at+".success[0].play", "`play` names a way of playing a game")
}

func TestTheTableKeyTakesOnlyPlay(t *testing.T) {
	for _, bad := range []string{`{ hold: {} }`, `{ attack: enemy }`, `{ activate: second wind }`, `{ fact: f }`} {
		defects := defectsIn(t, playingCaptain(t, bad))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "the `table` key asks how a seat plays and takes only `play`")
		}
		require.True(t, found, "%s: %v", bad, defects)
	}
	requireDefect(t, defectsIn(t, playingCaptain(t, `{ say: hello }`)), ".say", "takes only `play`, not a line")
	requireDefect(t, defectsIn(t, playingCaptain(t, `{ play: careful, hold: {} }`)), "an entry does one thing")
	require.Empty(t, defectsIn(t, playingCaptain(t, `{ play: careful }`)))
}

func TestAPlayShapeThatIsNotOneWordIsRefused(t *testing.T) {
	requireDefect(t, decodeDefects(t, playingCaptain(t, `{ play: { use: careful } }`)), errPlay, "line")
	requireDefect(t, decodeDefects(t, playingCaptain(t, `{ play: [careful] }`)), errPlay, "line")
}

const errPlay = "`play` names one way of playing by its word: `play: careful`"

// A group row carries no word of its own, `play` included, and a bundle's row
// that plays is judged under the key the bundle is used under: a patrol's
// `time` table is not where a way is asked for.
func TestAGroupCarriesNoPlayAndABundleRowIsJudgedUnderItsKey(t *testing.T) {
	const bundle = `  ways:
    rows:
      - { play: careful }
`
	t.Run("on a use row", func(t *testing.T) {
		defects := roomDefects(t, bundledPatrol(t, bundle, "use: ways\nplay: careful"))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "`play`")
		}
		require.True(t, found, "%v", defects)
	})
	t.Run("a bundle row under time", func(t *testing.T) {
		defects := roomDefects(t, bundledPatrol(t, bundle, "use: ways"))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "only the `table` key asks for one")
		}
		require.True(t, found, "%v", defects)
	})
}

// The compiled picture of a site that never says the word carries no key.
func TestACompiledSiteThatNeverPlaysHasNoPlayKey(t *testing.T) {
	picture := pictureOf(t, "testdata/world-builder-v4-castle.yaml")
	require.Zero(t, strings.Count(picture, `"Play"`), "a row that plays nothing leaves no key")

	compiled := captainTable(t, playingCaptain(t, `{ play: careful }`))
	raw, err := json.Marshal(compiled)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"Play":"careful"`)
}
