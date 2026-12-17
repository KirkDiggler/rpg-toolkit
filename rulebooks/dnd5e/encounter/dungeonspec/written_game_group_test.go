// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_group_test.go: a written game with a `group` step, a `below`
// test, an effect's `when` and the `steps_ended` moment, at a table whose game
// names no pot. The kitchen (testdata/written-games/help-the-cook.yaml) is the
// game; each refusal starts from it and changes ONE thing.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const kitchen = "help-the-cook"

const (
	groupShape   = "write `group: { of: <score>, method: best, beats: <score>, into: <score> }`"
	scoreTests   = "write `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }`"
	firstGroup   = "      - group: { of: roll, method: best, beats: target, into: dishes }\n"
	firstGroupAt = "games.help-the-cook.steps[1].group"
	reachesEntry = "when: [{ score: dishes, reaches: 2 }]"
	belowEntry   = "when: [{ score: dishes, below: 2 }]"
	noPotWords   = "names no pot (it has no `open` step and no `settle` step)"
)

func kitchenWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := writtenGameSource(t, kitchen)
	require.Equal(t, 1, strings.Count(source, old), "the kitchen says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

// kitchenRefused is the one-change kitchen refused: positive first, the kitchen
// as written compiles.
func kitchenRefused(t *testing.T, old, replacement, path, message string) {
	t.Helper()
	_, err := dungeonspec.Load([]byte(writtenGameSource(t, kitchen)))
	require.NoError(t, err, "positive first: the kitchen as written compiles")
	requireExactDefect(t, refusals(t, kitchenWith(t, old, replacement)), path, message)
}

func TestWrittenGame_TheKitchenCompilesToTheExpectedGameAndATableWithNoStakeAndNoGuard(t *testing.T) {
	table := compiledTableJSON(t, writtenGameSource(t, kitchen))
	require.Equal(t, "kitchen-stove", table["id"])
	require.Equal(t, "", table["stake"])
	require.Equal(t, "", table["payout"])
	require.Empty(t, table["seats"])

	expected := `{
	  "scores": {
	    "target": {"shared": true, "start": 11},
	    "dishes": {"shared": true},
	    "roll": {"perPlayer": true, "perHand": true}},
	  "steps": [
	    {"round": {"moves": ["lift"]}},
	    {"group": {"of": "roll", "method": "best", "beats": "target", "into": "dishes"}},
	    {"round": {"moves": ["dodge"]}},
	    {"group": {"of": "roll", "method": "best", "beats": "target", "into": "dishes"}},
	    {"round": {"moves": ["spot"]}},
	    {"group": {"of": "roll", "method": "best", "beats": "target", "into": "dishes"}}],
	  "moves": {
	    "lift": {"onYourTurn": true, "asks": {"skill": "athletics"}, "sets": "roll"},
	    "dodge": {"onYourTurn": true, "asks": {"skill": "acrobatics"}, "sets": "roll"},
	    "spot": {"onYourTurn": true, "asks": {"skill": "perception"}, "sets": "roll"}},
	  "on": [
	    {"moment": "steps_ended", "to": "everyone_in", "when": [{"score": "dishes", "reaches": 2}],
	      "give": {"status": "quick-hands", "block": {"name": "Quick hands (placeholder)", "maintenance": [{"ends_on": "rest"}]}}},
	    {"moment": "steps_ended", "to": "everyone_in", "when": [{"score": "dishes", "below": 2}],
	      "give": {"status": "kitchen-disaster", "block": {"name": "Kitchen disaster (placeholder)", "maintenance": [{"ends_on": "rest"}]}}}]
	}`
	got, err := json.Marshal(writtenOf(t, table))
	require.NoError(t, err)
	require.JSONEq(t, expected, string(got))
}

func TestWrittenGame_AGroupStepMaySitInsideARepeat(t *testing.T) {
	// Positive first is the kitchen itself; here the same group inside a repeat.
	source := kitchenWith(t, "      - round: { moves: [dodge] }\n"+firstGroup+"      - round: { moves: [spot] }\n"+firstGroup[:len(firstGroup)-1]+"\n    moves:",
		"      - repeat:\n          until: [{ score: dishes, reaches: 3 }]\n          steps:\n            - round: { moves: [dodge] }\n"+
			"            - group: { of: roll, method: total, beats: target, into: dishes }\n    moves:")
	_, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
}

func TestWrittenGame_AGroupStepIsRefusedByItsFields(t *testing.T) {
	const wasRoll = "of: roll, method: best, beats: target, into: dishes"
	cases := []struct{ name, group, path, message string }{
		{"no of", "method: best, beats: target, into: dishes", firstGroupAt + ".of",
			"a group step needs `of:`, the per-player score whose answers it combines: " + groupShape},
		{"no method", "of: roll, beats: target, into: dishes", firstGroupAt + ".method",
			"a group step needs `method:`, how it combines them, `best` or `total`: " + groupShape},
		{"no beats", "of: roll, method: best, into: dishes", firstGroupAt + ".beats",
			"a group step needs `beats:`, the shared score its result is read against: " + groupShape},
		{"no into", "of: roll, method: best, beats: target", firstGroupAt + ".into",
			"a group step needs `into:`, the shared score it raises by one when the result is met: " + groupShape},
		{"a method outside the two", "of: roll, method: worst, beats: target, into: dishes", firstGroupAt + ".method",
			"\"worst\" is not how a group combines answers: write `best` or `total`"},
		{"of names no score", "of: rolls, method: best, beats: target, into: dishes", firstGroupAt + ".of",
			"\"rolls\" is not a score of this game: the scores are dishes, roll, target"},
		{"of is not per player", "of: target, method: best, beats: target, into: dishes", firstGroupAt + ".of",
			"`of` names \"target\", which is not a perPlayer score: a group step combines each player's answer, so write a score declared with `perPlayer: true` (the perPlayer scores are roll)"},
		{"beats is not shared", "of: roll, method: best, beats: roll, into: dishes", firstGroupAt + ".beats",
			"`beats` names \"roll\", which is not a shared score: a group step reads its result against one count for the table, so write a score declared with `shared: true` (the shared scores are dishes, target)"},
		{"into is not shared", "of: roll, method: best, beats: target, into: roll", firstGroupAt + ".into",
			"`into` names \"roll\", which is not a shared score: a group step raises one count for the table, so write a score declared with `shared: true` (the shared scores are dishes, target)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kitchenRefused(t, wasRoll+" }\n      - round: { moves: [dodge] }", c.group+" }\n      - round: { moves: [dodge] }", c.path, c.message)
		})
	}
}

func TestWrittenGame_AStepOfAGroupAndAnotherWordIsRefusedAsTwoWords(t *testing.T) {
	kitchenRefused(t, "      - round: { moves: [dodge] }\n"+firstGroup,
		"      - round: { moves: [dodge] }\n      - group: { of: roll, method: best, beats: target, into: dishes }\n        round: { moves: [lift] }\n",
		"games.help-the-cook.steps[3]",
		"a step is written in one word, and this one has two (round, group): write each as its own step")
}

func TestWrittenGame_ABelowTestIsAcceptedWhereReachesIs(t *testing.T) {
	// In a repeat's `until`, positive first: reaches compiles; below does too.
	base := kitchenWith(t, "      - round: { moves: [dodge] }\n"+firstGroup, "      - repeat:\n          until: [{ score: dishes, reaches: 3 }]\n          steps:\n            - round: { moves: [dodge] }\n")
	_, err := dungeonspec.Load([]byte(base))
	require.NoError(t, err)
	_, err = dungeonspec.Load([]byte(strings.Replace(base, "reaches: 3", "below: 3", 1)))
	require.NoError(t, err)

	// A move's `when`.
	source := kitchenWith(t, "lift:  { onYourTurn: true,", "lift:  { onYourTurn: true, when: [{ score: dishes, below: 3 }],")
	_, err = dungeonspec.Load([]byte(source))
	require.NoError(t, err)
}

func TestWrittenGame_ABelowTestIsCheckedLikeReaches(t *testing.T) {
	kitchenRefused(t, belowEntry, "when: [{ score: dessert, below: 2 }]",
		"games.help-the-cook.on[1].when[0].score", "\"dessert\" is not a score of this game: the scores are dishes, roll, target")
}

func TestWrittenGame_ATestNamingReachesAndBelowIsRefusedByName(t *testing.T) {
	kitchenRefused(t, belowEntry, "when: [{ score: dishes, reaches: 2, below: 3 }]",
		"games.help-the-cook.on[1].when[0]",
		"a test names both `reaches` and `below`: write one of them, `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }`")
}

func TestWrittenGame_TheTestSentenceListsBelow(t *testing.T) {
	kitchenRefused(t, "lift:  { onYourTurn: true,", "lift:  { onYourTurn: true, when: [{ holds: 1 }],",
		"games.help-the-cook.moves.lift.when[0]", testShape)
}

func TestWrittenGame_AnEffectsWhenTakesScoreTestsOnly(t *testing.T) {
	const message = "an effect's `when` takes score tests only: " + scoreTests
	kitchenRefused(t, reachesEntry, "when: [{ playersLeft: 1 }]", "games.help-the-cook.on[0].when[0]", message)
	kitchenRefused(t, reachesEntry, "when: [{ score: dishes, reaches: 2 }, { place: cup, empty: true }]", "games.help-the-cook.on[0].when[1]", message)
}

func TestWrittenGame_AStepsEndedEffectIsForEveryoneInAndNamesNoMove(t *testing.T) {
	kitchenRefused(t, "{ moment: steps_ended, to: everyone_in, when: [{ score: dishes, reaches: 2 }]",
		"{ moment: steps_ended, to: the_player, when: [{ score: dishes, reaches: 2 }]",
		"games.help-the-cook.on[0].to", "`steps_ended` names no player: write `to: everyone_in`, not \"the_player\"")
	kitchenRefused(t, "{ moment: steps_ended, to: everyone_in, when: [{ score: dishes, reaches: 2 }]",
		"{ moment: steps_ended, move: lift, to: everyone_in, when: [{ score: dishes, reaches: 2 }]",
		"games.help-the-cook.on[0].move", "`steps_ended` is not a moment of a move: leave `move:` out")
}

func TestWrittenGame_ATableWhoseGameNamesNoPotMayWriteSeats(t *testing.T) {
	source := kitchenWith(t, "    game: help-the-cook\n", "    game: help-the-cook\n    seats:\n      - npc: guard-1\n        purse: \"3 gp\"\n")
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Len(t, compiled.GameTables[0].Seats, 1)

	// the per-seat checks still run
	requireExactDefect(t, refusals(t, strings.Replace(source, "npc: guard-1", "npc: guard-9", 1)),
		"gameTables[0].seats[0].npc", "table \"kitchen-stove\" seats \"guard-9\", and no placement in this dungeon has that id")
	requireExactDefect(t, refusals(t, strings.Replace(source, "\"3 gp\"", "\"0 gp\"", 1)),
		"gameTables[0].seats[0].purse", "the purse is not an amount of coins: write an amount of coins, as \"2 sp\"")
}

func TestWrittenGame_AStakeOrAPayoutOnATableWithNoPotIsRefused(t *testing.T) {
	kitchenRefused(t, "    game: help-the-cook\n", "    game: help-the-cook\n    stake: \"2 sp\"\n",
		"gameTables[0].stake", "game \"help-the-cook\" "+noPotWords+", so no stake is charged: leave `stake:` out")
	kitchenRefused(t, "    game: help-the-cook\n", "    game: help-the-cook\n    payout: pot\n",
		"gameTables[0].payout", "game \"help-the-cook\" "+noPotWords+", so nothing is paid out: leave `payout:` out")
}

func TestWrittenGame_AGameThatOnlySettlesOrOnlyOpensStillNamesAPot(t *testing.T) {
	const stakeRefusal = `the stake is not an amount of coins: write an amount of coins, as "2 sp"`
	// Only settles: the contest without its open step.
	onlySettles := changed(t, contest, "      - open: { cost: stake, into: kitty }\n", "", false)
	_, err := dungeonspec.Load([]byte(onlySettles))
	require.NoError(t, err)
	requireExactDefect(t, refusals(t, strings.Replace(onlySettles, "    stake: \"2 sp\"\n", "", 1)), "gameTables[0].stake", stakeRefusal)

	// Only opens: the contest without its settle step, winner and tie.
	onlyOpens := changed(t, contest, "      - settle: { from: kitty }\n", "", false)
	onlyOpens = changed2(t, onlyOpens, "    winner: { highest: total }\n    tie: split\n", "")
	_, err = dungeonspec.Load([]byte(onlyOpens))
	require.NoError(t, err)
	requireExactDefect(t, refusals(t, strings.Replace(onlyOpens, "    stake: \"2 sp\"\n", "", 1)), "gameTables[0].stake", stakeRefusal)
}

func TestWrittenGame_AnEmptyStakeOrPayoutKeyOnATableWithNoPotIsRefusedToo(t *testing.T) {
	for _, value := range []string{"", " null", ` ""`} {
		kitchenRefused(t, "    game: help-the-cook\n", "    game: help-the-cook\n    stake:"+value+"\n",
			"gameTables[0].stake", "game \"help-the-cook\" "+noPotWords+", so no stake is charged: leave `stake:` out")
		kitchenRefused(t, "    game: help-the-cook\n", "    game: help-the-cook\n    payout:"+value+"\n",
			"gameTables[0].payout", "game \"help-the-cook\" "+noPotWords+", so nothing is paid out: leave `payout:` out")
	}
}

func TestWrittenGame_AStepsEndedEffectWithNoToIsToldOnceWhatToWrite(t *testing.T) {
	const old = "{ moment: steps_ended, to: everyone_in, when: [{ score: dishes, reaches: 2 }]"
	kitchenRefused(t, old, "{ moment: steps_ended, when: [{ score: dishes, reaches: 2 }]",
		"games.help-the-cook.on[0].to", "`steps_ended` names no player: write `to: everyone_in`")
	var atTo []string
	for _, e := range refusals(t, kitchenWith(t, old, "{ moment: steps_ended, when: [{ score: dishes, reaches: 2 }]")) {
		if e.Path == "games.help-the-cook.on[0].to" {
			atTo = append(atTo, e.Message)
		}
	}
	require.Len(t, atTo, 1, "one sentence at `to`")
}

func TestWrittenGame_ATableWithAPotStillNeedsAStakeAPayoutAndSeats(t *testing.T) {
	// Pinned in full by TestTableGames_Refusals ("no payout", "stake without unit", "no seats");
	// here the contest, which names a pot through its steps, is refused the same three ways.
	_, err := dungeonspec.Load([]byte(writtenGameSource(t, contest)))
	require.NoError(t, err)
	errs := refusals(t, strings.NewReplacer("    stake: \"2 sp\"\n", "", "    payout: pot\n", "", "    seats:\n      - npc: guard-1\n        purse: \"3 gp\"\n      - npc: guard-2\n        purse: \"5 sp\"\n", "").Replace(writtenGameSource(t, contest)))
	requireExactDefect(t, errs, "gameTables[0].stake", `the stake is not an amount of coins: write an amount of coins, as "2 sp"`)
	requireExactDefect(t, errs, "gameTables[0].payout", "\"\" is not how a table pays: write `payout: pot`, the winners share the pot")
	requireExactDefect(t, errs, "gameTables[0].seats", "a table seats at least one creature: write `seats:` with an `npc:` each")
}
