// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_relaxed_test.go: the compiler is never stricter than the engine
// (the lead's call on rpg-toolkit#2939, "could is the goal"). A piece may have
// one face, a score's start may be negative, and a game says who wins and what
// a tie does only when it settles. An unknown value is still refused.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func compilesWith(t *testing.T, game, old, replacement string) {
	t.Helper()
	_, err := dungeonspec.Load([]byte(changed(t, game, old, replacement, false)))
	require.NoError(t, err)
}

func TestWrittenGame_APieceMayHaveOneFace(t *testing.T) {
	compilesWith(t, lady,
		"faces:\n          - { face: 1, value: 1 }\n          - { face: 2, value: 2 }\n          - { face: 3, value: 0 }\n"+
			"          - { face: 4, value: 4 }\n          - { face: 5, value: 5 }\n          - { face: 6, value: 6 }\n",
		"faces: [{ face: 1, value: 1 }]\n")
}

func TestWrittenGame_AScoreMayStartBelowZero(t *testing.T) {
	compilesWith(t, lady, "start: 3", "start: -1")
}

func TestWrittenGame_AGameThatNeverSettlesNeedsNoWinnerOrTie(t *testing.T) {
	// The contest without its settle step, winner and tie.
	source := changed(t, contest, "      - settle: { from: kitty }\n", "", false)
	source = changed2(t, source, "    winner: { highest: total }\n    tie: split\n", "")
	_, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	// Positive first: the same game with its settle step back is refused for the missing winner.
	withSettle := changed2(t, writtenGameSource(t, contest), "    winner: { highest: total }\n    tie: split\n", "")
	requireExactDefect(t, refusals(t, withSettle), "games.drinking-contest.winner",
		"a game says who wins: write `winner: { lowest: total }` or `winner: { highest: total }`")
	requireExactDefect(t, refusals(t, withSettle), "games.drinking-contest.tie", "a game says what a tie does: write `tie: split`")

	// An unknown value is still refused when it is written.
	requireExactDefect(t, refusals(t, changed2(t, source, "    scores:", "    tie: toss\n    scores:")),
		"games.drinking-contest.tie", "\"toss\" is not how a tie is settled: write `tie: split`")
}

func changed2(t *testing.T, source, old, replacement string) string {
	t.Helper()
	require.Equal(t, 1, countIn(source, old))

	return replaceIn(source, old, replacement)
}

func countIn(s, sub string) int { return strings.Count(s, sub) }

func replaceIn(s, old, replacement string) string { return strings.Replace(s, old, replacement, 1) }

func TestWrittenGame_APieceWithNoFacesIsRefusedByName(t *testing.T) {
	const faces = "faces:\n          - { face: 1, value: 1 }\n          - { face: 2, value: 2 }\n          - { face: 3, value: 0 }\n" +
		"          - { face: 4, value: 4 }\n          - { face: 5, value: 5 }\n          - { face: 6, value: 6 }\n"
	const message = "a piece has at least one face: write one `{ face: 1, value: 1 }` for each"
	compilesWith(t, lady, faces, "faces: [{ face: 1, value: 1 }]\n") // positive first: one face is fine
	requireExactDefect(t, refusals(t, changed(t, lady, faces, "faces: []\n", false)), "games.ladys-favor.pieces.d6.faces", message)
	requireExactDefect(t, refusals(t, changed(t, lady, faces, "\n", false)), "games.ladys-favor.pieces.d6.faces", message)
}
