// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_old_words_test.go: the written game is the only way to write a
// game (rpg-project#1680, ruling 39), so every word of the old way is refused
// BY NAME, at its own path, saying what to write instead. Each case starts from
// Lady's Favor as the spelling page writes it, which compiles, and adds the one
// old word: a fresh input, so the refusal is the word's and nothing else's.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// withOldWord is Lady's Favor with extra lines written under its name.
func withOldWord(t *testing.T, lines string) string {
	t.Helper()
	source := writtenGameSource(t, "ladys-favor")
	const anchor = "    name: Lady's Favor\n"
	require.Equal(t, 1, strings.Count(source, anchor))

	return strings.Replace(source, anchor, anchor+lines, 1)
}

func TestWrittenGame_EveryOldWordOfAGameIsRefusedByNameSayingWhatToWrite(t *testing.T) {
	_, err := dungeonspec.Load([]byte(writtenGameSource(t, "ladys-favor")))
	require.NoError(t, err, "positive first: the game as written compiles")

	cases := []struct{ word, lines, message string }{
		{"dice", "    dice: 5\n",
			"`dice` is retired: the pieces are written under `pieces:`, and how many each player starts with under `eachPlayerStarts:`, as `{ pieces: 5, of: d6, in: unrolled }`"},
		{"sides", "    sides: 6\n",
			"`sides` is retired: a piece's faces are written under `pieces:`, one `{ face: 1, value: 1 }` for each side"},
		{"keepAtLeast", "    keepAtLeast: 1\n",
			"`keepAtLeast` is retired: the move that keeps says it, as `does: { move: showing, into: kept, rest: unrolled, atLeast: 1 }`"},
		{"faceScores", "    faceScores: [1, 2, 0, 4, 5, 6]\n",
			"`faceScores` is retired: what a face is worth is its `value:` under `pieces:`, as `{ face: 3, value: 0 }`"},
		{"wins", "    wins: low\n",
			"`wins` is retired: write `winner: { lowest: total, of: kept }` or `winner: { highest: total }`"},
		{"rollBeatSeconds", "    rollBeatSeconds: 3\n",
			"`rollBeatSeconds` is retired: write `showBeatSeconds: 3`, the seconds the beat lasts on a show"},
		{"slots", "    slots: [Wish, Wager]\n",
			"`slots` is retired: a place names its own slots, as `places: { kept: { seenBy: everyone, slots: [Wish, Wager] } }`"},
		{"cheats", "    cheats: []\n",
			"`cheats` is retired: a cheat is a move like any other, written under `moves:` (a palm is `does: { turn: cup, pick: any }` with `asks: { skill: sleight-of-hand }`), and a table plays its game as written"},
	}
	for _, c := range cases {
		t.Run(c.word, func(t *testing.T) {
			requireExactDefect(t, refusals(t, withOldWord(t, c.lines)), "games.ladys-favor."+c.word, c.message)
		})
	}
}

func TestWrittenGame_ACheatsKindAndUsesPerHandAreRefusedByNameToo(t *testing.T) {
	errs := refusals(t, withOldWord(t, "    cheats:\n      - name: Palm a die\n        kind: turn\n        usesPerHand: 2\n"))
	requireExactDefect(t, errs, "games.ladys-favor.cheats[0].kind",
		"`kind` is retired: a cheat that turns a die is a move under `moves:`, as `does: { turn: cup, pick: any }`")
	requireExactDefect(t, errs, "games.ladys-favor.cheats[0].usesPerHand",
		"`usesPerHand` is retired: write a score under `scores:` (`palm-uses: { perPlayer: true, perHand: true, start: 3 }`), "+
			"and let the move say `when: [{ score: palm-uses, reaches: 1 }]` and `pays: { palm-uses: 1 }`")
}

func TestWrittenGame_EveryOldWordOfATableIsRefusedByName(t *testing.T) {
	source := writtenGameSource(t, "ladys-favor")
	const payout = "    payout: pot\n"
	require.Equal(t, 1, strings.Count(source, payout))

	t.Run("pay", func(t *testing.T) {
		errs := refusals(t, strings.Replace(source, payout, "    pay: pot\n", 1))
		requireExactDefect(t, errs, "gameTables[0].pay", "`pay` is retired: write `payout: pot`, the winners share the pot")
		for _, e := range errs {
			require.NotEqual(t, "gameTables[0].payout", e.Path, "the retired word says what to write, once")
		}
	})
	t.Run("cheats", func(t *testing.T) {
		errs := refusals(t, strings.Replace(source, payout, payout+"    cheats: [Palm a die]\n", 1))
		requireExactDefect(t, errs, "gameTables[0].cheats",
			"`cheats` is retired: a table plays its game as written, so it lists no cheats; a game that has a palm writes it as a move under `moves:`")
	})
}

func TestWrittenGame_TheCompiledTableCarriesNoOldWord(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(writtenGameSource(t, "ladys-favor")))
	require.NoError(t, err)
	raw, err := json.Marshal(compiled.GameTables[0])
	require.NoError(t, err)
	require.Contains(t, string(raw), `"payout":"pot"`, "positive first: the table says how it pays")
	for _, old := range []string{`"pay"`, `"dice"`, `"sides"`, `"keepAtLeast"`, `"faceScores"`, `"wins"`, `"cheats"`, `"usesPerHand"`, `"rollBeatSeconds"`} {
		require.NotContains(t, string(raw), old)
	}
}
