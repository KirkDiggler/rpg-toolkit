// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// builtin_game_test.go is S22b part 2 (rpg-project#1658): a site's `games:`
// entry may name a game the toolkit ships (`builtin:`) and the status its
// failed drink gives (`gives:`). BOTH KEYS, THE WORD `drinking-contest`, AND THE
// NAMES IN THIS FILE ARE PLACEHOLDERS OF OURS, not the author's spelling.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// contestGame is a `games:` entry naming the built-in contest (placeholder
// keys). The site declares the status and has no dialogue line giving it.
const contestGame = "  drinks:\n    name: The drinking contest (placeholder)\n    builtin: drinking-contest\n    gives: tipsy\n"

const contestStatus = "statuses:\n  tipsy:\n    name: Tipsy (placeholder)\n    maintenance:\n      - ends_on: rest\n"

// contestSite is the small table site with its one game replaced by the
// built-in contest, the status declared, and no dialogue line anywhere.
func contestSite(t *testing.T, gameBlock string) string {
	t.Helper()
	source := tableGamesSource(t)
	start := strings.Index(source, "games:\n")
	end := strings.Index(source, "gameTables:\n")
	require.True(t, start >= 0 && end > start, "the site has a games block before its tables")
	source = source[:start] + contestStatus + "games:\n" + gameBlock + source[end:]

	return strings.Replace(source, "    game: ladys-favor\n", "    game: drinks\n", 1)
}

func TestBuiltinGame_TheSiteNamesTheContestAndItsStatus(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(contestSite(t, contestGame)))
	require.NoError(t, err, "no dialogue line gives the status: `gives:` counts as its use")
	require.Len(t, compiled.GameTables, 1)
	game := compiled.GameTables[0].Game
	require.Equal(t, "drinks", game.ID)
	require.Equal(t, "drinking-contest", game.Builtin)
	require.NotNil(t, game.Gives, "the status the failed drink gives is carried")
	require.Equal(t, "tipsy", game.Gives.ID)
	require.JSONEq(t, `{"name":"Tipsy (placeholder)","maintenance":[{"ends_on":"rest"}]}`, string(game.Gives.Status),
		"in the author's words and nothing added")
}

func TestBuiltinGame_AContestWithNoStatusCompilesWithNone(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(contestSite(t, "  drinks:\n    name: The drinking contest (placeholder)\n    builtin: drinking-contest\n")))
	require.NoError(t, err)
	require.Equal(t, "drinking-contest", compiled.GameTables[0].Game.Builtin)
	require.Nil(t, compiled.GameTables[0].Game.Gives)
}

func TestBuiltinGame_AWrittenGameCompilesWithoutTheBuiltinKeys(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	raw, err := json.Marshal(compiled.GameTables[0].Game)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "builtin")
	require.NotContains(t, string(raw), "gives")
}

func TestBuiltinGame_Refusals(t *testing.T) {
	cases := []struct {
		name, game, path, message string
	}{
		{"an unknown builtin word names the valid ones",
			"  drinks:\n    name: x\n    builtin: no-such-game\n    gives: tipsy\n",
			"games.drinks.builtin", `"no-such-game" is not a built-in game: the built-in games are drinking-contest, liars-toast`},
		{"a written key beside builtin is refused by name",
			"  drinks:\n    name: x\n    builtin: drinking-contest\n    tie: split\n",
			"games.drinks.tie", "`tie` is a written game's key, and this game is `builtin: drinking-contest`: a built-in game brings its own rules"},
		{"an old word beside builtin is refused as the old word it is",
			"  drinks:\n    name: x\n    builtin: drinking-contest\n    wins: low\n",
			"games.drinks.wins", "`wins` is retired: write `winner: { lowest: total, of: kept }` or `winner: { highest: total }`"},
		{"gives names a status the site does not declare",
			"  drinks:\n    name: x\n    builtin: drinking-contest\n    gives: nope\n",
			"games.drinks.gives", `"nope" is not a status of this site: the statuses declared are tipsy`},
		{"gives without builtin",
			"  drinks:\n    name: x\n    tie: split\n    gives: tipsy\n",
			"games.drinks.gives", "`gives` is the status a built-in game gives: write it beside `builtin:`, or leave it out"},
	}
	// positive first: the site as written is accepted.
	_, err := dungeonspec.Load([]byte(contestSite(t, contestGame)))
	require.NoError(t, err)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, contestSite(t, c.game)), c.path, c.message)
		})
	}
}

// waysRetired is the sentence a retired `ways:` is refused with.
const waysRetired = "`ways` on a game is retired: a way of playing is a bundle of the table's rows placed on the creature " +
	"(`bundles:` with `from: <sender>`, used by `use:` in a stated list of the creature's behavior definition); " +
	"the game holds rules only and carries no ways of playing"

func TestBuiltinGame_ARetiredWaysBesideBuiltinIsRefusedByItsReason(t *testing.T) {
	_, err := dungeonspec.Load([]byte(contestSite(t, contestGame)))
	require.NoError(t, err, "positive first: the contest as written is accepted")
	requireExactDefect(t, refusals(t, contestSite(t, "  drinks:\n    name: x\n    builtin: drinking-contest\n    ways: []\n")),
		"games.drinks.ways", waysRetired)
}

func TestBuiltinGame_EveryWrittenKeyBesideBuiltinIsNamed(t *testing.T) {
	game := "  drinks:\n    name: x\n    builtin: drinking-contest\n    pieces: {}\n    places: { cup: { seenBy: owner } }\n" +
		"    eachPlayerStarts: [{ pieces: 5, of: d6, in: cup }]\n    scores: { pot: { shared: true } }\n" +
		"    steps: [{ settle: { from: pot } }]\n    moves: { drink: { onYourTurn: true } }\n" +
		"    on: [{ moment: ask_failed, to: the_player }]\n    winner: { highest: total }\n    tie: split\n    showBeatSeconds: 3\n"
	errs := refusals(t, contestSite(t, game))
	// `pieces: {}` is an empty map: it writes nothing, so it is not named.
	for _, key := range []string{"places", "eachPlayerStarts", "scores", "steps", "moves", "on", "winner", "tie", "showBeatSeconds"} {
		requireExactDefect(t, errs, "games.drinks."+key,
			"`"+key+"` is a written game's key, and this game is `builtin: drinking-contest`: a built-in game brings its own rules")
	}
}

func TestBuiltinGame_AGivenStatusWithAnEffectIsCarriedWhole(t *testing.T) {
	const effect = "statuses:\n  tipsy:\n    name: Tipsy (placeholder)\n    changes:\n      - disadvantage: attacks\n" +
		"    maintenance:\n      - ends_on: rest\n    again: starts over\n"
	source := strings.Replace(contestSite(t, contestGame), contestStatus, effect, 1)
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.NotNil(t, compiled.GameTables[0].Game.Gives)
	require.JSONEq(t, `{"name":"Tipsy (placeholder)","changes":[{"disadvantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`,
		string(compiled.GameTables[0].Game.Gives.Status), "every word the author wrote, and nothing added")
}

func TestTheSecondBuiltinWordIsTaken(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(contestSite(t, "  drinks:\n    name: Liar's toast (placeholder)\n    builtin: liars-toast\n    gives: tipsy\n")))
	require.NoError(t, err)
	require.Equal(t, "liars-toast", compiled.GameTables[0].Game.Builtin)
}
