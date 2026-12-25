// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_retired_builtin_test.go: S24e (rpg-project#1682). The built-in
// games are written games like any other, so `builtin:` and `gives:` are refused
// by name, saying how to write the game, and the table's own count of a
// face-turning move is a name an author may not take.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func TestWrittenGame_BuiltinAndGivesAreRefusedByNameSayingToWriteTheGame(t *testing.T) {
	_, err := dungeonspec.Load([]byte(writtenGameSource(t, "drinking-contest")))
	require.NoError(t, err, "positive first: the contest as written compiles")
	const anchor = "    name: The drinking contest\n"
	require.Equal(t, 1, strings.Count(writtenGameSource(t, "drinking-contest"), anchor))
	with := func(lines string) string {
		return strings.Replace(writtenGameSource(t, "drinking-contest"), anchor, anchor+lines, 1)
	}

	requireExactDefect(t, refusals(t, with("    builtin: drinking-contest\n")), "games.drinking-contest.builtin",
		"`builtin` is retired: write the game. A game is written under `pieces:`, `scores:`, `steps:`, `moves:` and the keys beside them (the drinking contest is written whole on the spelling page, section 5)")
	requireExactDefect(t, refusals(t, with("    gives: tipsy\n")), "games.drinking-contest.gives",
		"`gives` is retired: write the effect in the game, as `on: [{ moment: ask_failed, move: <move>, to: the_player, give: { status: <id> } }]`")
}

func TestWrittenGame_TheTablesOwnCountOfAFaceTurningMoveIsRefusedByName(t *testing.T) {
	_, err := dungeonspec.Load([]byte(writtenGameSource(t, "ladys-favor")))
	require.NoError(t, err, "positive first: the page's Lady's Favor compiles")
	site := strings.Replace(writtenGameSource(t, "ladys-favor"), "      pot:       { shared: true }\n",
		"      pot:       { shared: true }\n      palm-made: { perPlayer: true }\n", 1)
	requireExactDefect(t, refusals(t, site), "games.ladys-favor.scores.palm-made",
		"`palm-made` is the table's own count of the face-turning move `palm`: name this score something else")
	// A score of that shape beside a move that does not turn a face is an author's.
	ok := strings.Replace(writtenGameSource(t, "ladys-favor"), "      pot:       { shared: true }\n",
		"      pot:       { shared: true }\n      roll-made: { perPlayer: true }\n", 1)
	_, err = dungeonspec.Load([]byte(ok))
	require.NoError(t, err, "a move that turns no face has no count of the table's")
}

// A STATUS THE WRITTEN GAME GIVES IS LISTED WHOLE, in the author's words and
// nothing added (what the built-in's `gives:` was proven to do); the game names
// it by id.
func TestWrittenGame_AGivenStatusWithAnEffectIsCarriedWhole(t *testing.T) {
	source := strings.Replace(writtenGameSource(t, "drinking-contest"),
		"    maintenance:\n      - ends_on: rest\n",
		"    changes:\n      - disadvantage: attacks\n    maintenance:\n      - ends_on: rest\n    again: starts over\n", 1)
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	give := compiled.GameTables[0].Game.Written.On[0].Give
	require.NotNil(t, give)
	require.Equal(t, "tipsy", give.Status)
	require.JSONEq(t, `{"name":"Tipsy (placeholder)","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
		string(compiled.Statuses[give.Status]), "every word the author wrote, and nothing added")
}
