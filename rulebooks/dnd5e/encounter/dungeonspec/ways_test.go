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

// ways_test.go is part 1 of rpg-project#1562, the compiler's half: a game
// defines `ways:` (a keep rule each), a guard's `play:` names a built-in way or
// a way of the game the guard sits at, and what a way may not be is refused at
// its own path. Played on the small table-games site.

const (
	ladyWays = "    ways:\n      threes: { keepFaces: [3] }\n      sloppy: { keep: reckless }\n"
	// pokerGame and its table: a second game with no ways, for the wrong-game case.
	pokerGame  = "  dice-poker:\n    name: Dice Poker\n    dice: 5\n    sides: 6\n    keepAtLeast: 1\n    faceScores: [1, 2, 3, 4, 5, 6]\n    wins: high\n"
	pokerTable = "  - id: poker-table\n    name: The poker table\n    game: dice-poker\n    pay: pot\n    stake: \"1 sp\"\n    seats:\n      - npc: guard-3\n        purse: \"1 gp\"\n"
)

// plays is a routine whose `table` rows play the ways given, written beside the
// `time` row its machine picks.
func plays(words ...string) string {
	rows := make([]string, len(words))
	for i, w := range words {
		rows[i] = "{ play: " + w + " }"
	}

	return "behaviorDefinitions:\n  plays:\n    recipe:\n      ref: site:behaviors:plays\n      initial: ready\n" +
		"      states:\n        ready:\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
		"    table:\n      time: [ { hold: {} } ]\n      table: [ " + strings.Join(rows, ", ") + " ]\n"
}

const usesPlays = "        behaviors: [ { id: plays, use: plays } ]\n"

// waysSite is the small site with the games' extra lines after the first
// game's slots, a second game and table if asked, the routine, and who uses it.
func waysSite(t *testing.T, ways, extraGames, extraTables, routine string, g1, g2, g3 bool) string {
	t.Helper()
	source := tableGamesWith(t, "    slots: [Wish, Wager, Leap, Favor, Fortune]\n",
		"    slots: [Wish, Wager, Leap, Favor, Fortune]\n"+ways+extraGames)
	source = strings.Replace(source, "room:\n  version: 3\n", extraTables+"room:\n  version: 3\n", 1)
	source = strings.Replace(source, "room:\n  version: 3\n", routine+"room:\n  version: 3\n", 1)
	source = strings.Replace(source, "          location: { q: 4, r: 0 }\n",
		"          location: { q: 4, r: 0 }\n      - id: guard-3\n        ref: dnd5e:monsters:guard\n        startingCell:\n          location: { q: 3, r: 0 }\n", 1)
	bind := func(id string, uses bool) string {
		out := "      " + id + ":\n        faction: watch\n"
		if uses {
			out += usesPlays
		}

		return out
	}
	source = strings.Replace(source, "      guard-1:\n        faction: watch\n      guard-2:\n        faction: watch\n",
		bind("guard-1", g1)+bind("guard-2", g2)+bind("guard-3", g3), 1)

	return source
}

// tablePlay is the first `table` row a creature's routine carries, compiled.
func tablePlay(t *testing.T, c dungeonspec.Compiled, member string) string {
	t.Helper()
	for _, m := range c.Monsters {
		if m.ID == member {
			rows := m.Behaviors.Instances[0].Instance.Table[encounter.AnswerTable]
			require.NotEmpty(t, rows)

			return rows[0].Play
		}
	}
	require.Fail(t, "no such creature", member)

	return ""
}

func TestAnAuthoredWayCompilesAndItsPlayIsAccepted(t *testing.T) {
	source := waysSite(t, ladyWays, "", "", plays("threes", "sloppy", "careful"), true, false, false)
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	require.Equal(t, map[string]dungeonspec.CompiledWay{
		"threes": {KeepFaces: []int{3}},
		"sloppy": {Keep: "reckless"},
	}, compiled.GameTables[0].Game.Ways, "the game's ways are carried to the table that sits at it")
	require.Equal(t, "threes", tablePlay(t, compiled, "guard-1"), "the guard's row carries the authored name")
}

func TestASiteWithNoWaysCarriesNone(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Nil(t, compiled.GameTables[0].Game.Ways)
	out, err := json.Marshal(compiled)
	require.NoError(t, err)
	require.NotContains(t, string(out), "ways", "left out when empty")

	withWays, err := dungeonspec.Load([]byte(waysSite(t, ladyWays, "", "", plays("careful"), false, false, false)))
	require.NoError(t, err, "the control: a site that does define ways compiles")
	out, err = json.Marshal(withWays)
	require.NoError(t, err)
	require.Contains(t, string(out), `"ways":{"sloppy":{"keep":"reckless"},"threes":{"keepFaces":[3]}}`)
}

func TestPlayNamingAWayTheGameLacksIsRefused(t *testing.T) {
	const at = "behaviorDefinitions.plays.table.table[0].play"
	t.Run("a name no game defines", func(t *testing.T) {
		requireExactDefectPrefix(t, refusals(t, waysSite(t, ladyWays, "", "", plays("wild"), true, false, false)), at,
			`"wild" is not a way of playing: they are best-two, careful, reckless, sloppy, threes`)
	})
	t.Run("a way another game defines", func(t *testing.T) {
		// guard-1 sits at lady's favor, guard-3 at dice poker, and both run the one routine.
		source := waysSite(t, ladyWays, pokerGame, pokerTable, plays("threes"), true, false, true)
		errs := refusals(t, source)
		requireExactDefectPrefix(t, errs, at,
			`"threes" is not a way for creature "guard-3", which sits at a table of game "dice-poker": they are best-two, careful, reckless`)
		for _, e := range errs {
			require.NotContains(t, e.Message, `"guard-1"`, "guard-1 sits at the game that defines it: not refused")
		}
	})
	t.Run("a creature seated at no table", func(t *testing.T) {
		errs := refusals(t, waysSite(t, ladyWays, "", "", plays("threes"), false, false, true))
		requireExactDefectPrefix(t, errs, at,
			`"threes" is not a way for creature "guard-3", which sits at no table, so it may name only the built-in ways: they are best-two, careful, reckless`)
	})
	t.Run("a built-in is fine for the unseated", func(t *testing.T) {
		require.Empty(t, refusals(t, waysSite(t, ladyWays, "", "", plays("careful"), false, false, true)))
	})
}

func requireExactDefectPrefix(t *testing.T, errs []dungeonspec.FieldError, path, prefix string) {
	t.Helper()
	for _, e := range errs {
		if e.Path == path && strings.HasPrefix(e.Message, prefix) {
			return
		}
	}
	require.Failf(t, "no such refusal", "%s: %s in %v", path, prefix, errs)
}

func TestAWayWhoseKeepIsUnknownIsRefused(t *testing.T) {
	requireExactDefectPrefix(t, refusals(t, waysSite(t, "    ways:\n      odd: { keep: wild }\n", "", "", plays("careful"), false, false, false)),
		"games.ladys-favor.ways.odd.keep", `"wild" is not a keep rule: they are best-two, careful, reckless`)
}

func TestEachWayRefusalSaysItsReasonAtItsPath(t *testing.T) {
	require.Empty(t, refusals(t, waysSite(t, ladyWays, "", "", plays("careful"), false, false, false)), "the control: the defined ways are accepted")
	const p = "games.ladys-favor.ways."
	for name, tc := range map[string]struct{ ways, path, says string }{
		"a built-in's name": {"    ways:\n      careful: { keepFaces: [3] }\n", p + "careful", `"careful" is a built-in way and exists without a definition`},
		"both":              {"    ways:\n      x: { keep: careful, keepFaces: [3] }\n", p + "x", `way "x" names both ` + "`keep` and `keepFaces`"},
		"neither":           {"    ways:\n      x: {}\n", p + "x", `way "x" keeps nothing`},
		"empty faces":       {"    ways:\n      x: { keepFaces: [] }\n", p + "x.keepFaces", `way "x" lists no faces`},
		"face off the die":  {"    ways:\n      x: { keepFaces: [3, 7] }\n", p + "x.keepFaces[1]", `7 is not a face of the die: they are 1 to 6`},
		"face zero":         {"    ways:\n      x: { keepFaces: [0] }\n", p + "x.keepFaces[0]", `0 is not a face of the die`},
		"duplicate":         {"    ways:\n      x: { keepFaces: [3, 1, 3] }\n", p + "x.keepFaces[2]", `face 3 is listed twice`},
		"blank name":        {"    ways:\n      \"\": { keepFaces: [3] }\n", "games.ladys-favor.ways", `a way needs a name`},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefectPrefix(t, refusals(t, waysSite(t, tc.ways, "", "", plays("careful"), false, false, false)), tc.path, tc.says)
		})
	}
}

func TestAnUnknownKeyInAWayIsNamed(t *testing.T) {
	requireExactDefectPrefix(t, refusals(t, waysSite(t, "    ways:\n      x: { keep: careful, kepFaces: [3] }\n", "", "", plays("careful"), false, false, false)),
		"games.ladys-favor.ways.x.kepFaces", `"kepFaces" is not a key this build reads: they are keep, keepFaces`)
}

// A creature with no behaviors of its own is given its FACTION's, and the
// seated pass judges exactly those (rpg-project#1562, review of #2798).

// factionRoutine is the faction `watch` carrying the routine `plays`, so a guard
// whose binding names none runs it.
func factionRoutine(source string) string {
	return strings.Replace(source, "  - id: watch\ndispositions:", "  - id: watch\n    behaviors: [ { id: plays, use: plays } ]\ndispositions:", 1)
}

// twoRoutines is the routine `plays` (words) and a second, `mine` (own words).
func twoRoutines(words, own []string) string {
	rows := func(ws []string) string {
		out := make([]string, len(ws))
		for i, w := range ws {
			out[i] = "{ play: " + w + " }"
		}

		return strings.Join(out, ", ")
	}
	routine := func(id string, ws []string) string {
		return "  " + id + ":\n    recipe:\n      ref: site:behaviors:" + id + "\n      initial: ready\n" +
			"      states:\n        ready:\n          transitions:\n            - on: time\n              do:\n                - pick: time\n" +
			"    table:\n      time: [ { hold: {} } ]\n      table: [ " + rows(ws) + " ]\n"
	}

	return "behaviorDefinitions:\n" + routine("plays", words) + routine("mine", own)
}

const guard3 = "      guard-3:\n        faction: watch\n"

func TestAFactionCreatureIsJudgedByTheFactionsPlayWords(t *testing.T) {
	const at = "behaviorDefinitions.plays.table.table[0].play"
	// guard-1 sits at the game that defines threes; guard-3 at the one that does not.
	source := factionRoutine(waysSite(t, ladyWays, pokerGame, pokerTable, plays("threes"), false, false, false))

	errs := refusals(t, source)
	requireExactDefectPrefix(t, errs, at,
		`"threes" is not a way for creature "guard-3", which sits at a table of game "dice-poker": they are best-two, careful, reckless`)
	for _, e := range errs {
		require.NotContains(t, e.Message, `"guard-1"`, "guard-1 sits at the game that defines it: not refused")
	}

	// The positive: with the game that defines it, the same faction guard compiles and carries it.
	ok := factionRoutine(waysSite(t, ladyWays, "", "", plays("threes"), false, false, false))
	ok = strings.Replace(ok, "      - npc: guard-2\n        purse: \"5 sp\"\n",
		"      - npc: guard-2\n        purse: \"5 sp\"\n      - npc: guard-3\n        purse: \"1 sp\"\n", 1)
	compiled, err := dungeonspec.Load([]byte(ok))
	require.NoError(t, err)
	require.Equal(t, "threes", tablePlay(t, compiled, "guard-1"), "a guard with no behaviors of its own carries the faction's row")
}

func TestAFactionCreatureSeatedNowhereMayNameOnlyBuiltIns(t *testing.T) {
	require.Empty(t, refusals(t, factionRoutine(waysSite(t, ladyWays, "", "", plays("careful"), false, false, false))),
		"the control: a built-in is fine")
	requireExactDefectPrefix(t,
		refusals(t, factionRoutine(waysSite(t, ladyWays, "", "", plays("threes"), false, false, false))),
		"behaviorDefinitions.plays.table.table[0].play",
		`"threes" is not a way for creature "guard-3", which sits at no table, so it may name only the built-in ways`)
}

func TestACreatureWithItsOwnBehaviorsIsJudgedByItsOwnNotTheFactions(t *testing.T) {
	own := guard3 + "        behaviors: [ { id: mine, use: mine } ]\n"
	build := func(factionWords, ownWords []string) string {
		source := factionRoutine(waysSite(t, ladyWays, pokerGame, pokerTable, plays("careful"), false, false, false))
		source = strings.Replace(source, "behaviorDefinitions:\n"+strings.SplitN(plays("careful"), "behaviorDefinitions:\n", 2)[1], twoRoutines(factionWords, ownWords), 1)

		return strings.Replace(source, guard3, own, 1)
	}

	// The faction's routine names threes, which guard-3 (at the poker table) may not;
	// guard-3's own routine names only careful, so it is not judged by the faction's.
	require.Empty(t, refusals(t, build([]string{"threes"}, []string{"careful"})), "judged by its own: compiles")

	// The other way: the faction's routine is fine for everyone, guard-3's own names threes.
	requireExactDefectPrefix(t, refusals(t, build([]string{"careful"}, []string{"threes"})),
		"behaviorDefinitions.mine.table.table[0].play",
		`"threes" is not a way for creature "guard-3", which sits at a table of game "dice-poker"`)
}

// A creature with NO binding entry is still given the `monsters` faction's
// behaviors by the compiler, so the seated pass judges it too (second review
// of #2798).

// unboundMonsters is the site where guard-3 has no monsterBindings entry and
// the `monsters` faction carries the routine `plays`.
func unboundMonsters(source string) string {
	source = strings.Replace(source, "  - id: watch\ndispositions:",
		"  - id: watch\n  - id: monsters\n    behaviors: [ { id: plays, use: plays } ]\ndispositions:", 1)

	return strings.Replace(source, guard3, "", 1)
}

// seatGuard3AtLadysFavor puts guard-3 at the first table too.
func seatGuard3AtLadysFavor(source string) string {
	return strings.Replace(source, "      - npc: guard-2\n        purse: \"5 sp\"\n",
		"      - npc: guard-2\n        purse: \"5 sp\"\n      - npc: guard-3\n        purse: \"1 sp\"\n", 1)
}

func TestAnUnboundCreatureSeatedAtAGameThatDefinesTheWayCompiles(t *testing.T) {
	source := seatGuard3AtLadysFavor(unboundMonsters(waysSite(t, ladyWays, "", "", plays("threes"), false, false, false)))
	require.NotContains(t, source, "guard-3:\n        faction", "the control: guard-3 has no binding entry")
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Equal(t, "threes", tablePlay(t, compiled, "guard-3"), "the unbound creature carries the monsters faction's row")
}

func TestAnUnboundCreatureSeatedAtAGameLackingTheWayIsRefused(t *testing.T) {
	const at = "behaviorDefinitions.plays.table.table[0].play"
	source := unboundMonsters(waysSite(t, ladyWays, pokerGame, pokerTable, plays("threes"), false, false, false))
	requireExactDefectPrefix(t, refusals(t, source), at,
		`"threes" is not a way for creature "guard-3", which sits at a table of game "dice-poker": they are best-two, careful, reckless`)
}

func TestAnUnboundCreatureSeatedNowhereMayNameOnlyBuiltIns(t *testing.T) {
	require.Empty(t, refusals(t, unboundMonsters(waysSite(t, ladyWays, "", "", plays("careful"), false, false, false))),
		"the control: a built-in is fine")
	requireExactDefectPrefix(t,
		refusals(t, unboundMonsters(waysSite(t, ladyWays, "", "", plays("threes"), false, false, false))),
		"behaviorDefinitions.plays.table.table[0].play",
		`"threes" is not a way for creature "guard-3", which sits at no table, so it may name only the built-in ways`)
}
