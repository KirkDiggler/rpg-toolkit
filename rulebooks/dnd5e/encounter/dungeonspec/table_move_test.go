// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// table_move_test.go is `keep`, `turn` and `watch` on a row of a list a `dealt`
// or `rolled` step picks (rpg-project#1562, ruling 21): the dialect's half of
// the table move. Which dice a keep means is the table's, never this
// dialect's. Played on the smallest site.

const moveRows = "      moves:\n" +
	"        - { when: { number: { name: showing.3, at_least: 2 } }, keep: { faces: [3] } }\n" +
	"        - { when: { not: { number: { name: showing.3, at_least: 2 } } }, turn: worst, keep: { best: 2 } }\n" +
	"      peek: [ { watch: true } ]\n"

// moveRoutine is a routine whose creature is asked when a hand is dealt (the
// list `peek`) and when he sees his roll (the list `moves`).
func moveRoutine(lists string) string {
	return "behaviorDefinitions:\n  plays:\n    recipe:\n      ref: site:behaviors:plays\n      initial: sober\n" +
		"      states:\n        sober:\n          transitions:\n" +
		"            - on: dealt\n              do:\n                - pick: peek\n" +
		"            - on: rolled\n              to: wary\n              do:\n                - pick: moves\n" +
		"        wary:\n          transitions:\n            - on: rolled\n              do:\n                - pick: moves\n" +
		"    table:\n      time: [ { hold: {} } ]\n" + lists
}

func moveSite(root, routine string) string {
	return v4With(calmWorld+root+routine,
		"    propBindings:\n      table: { holdable: true }\n    monsterBindings:\n      goblin-1:\n        faction: watch\n"+usesPlays)
}

func moveHall(t *testing.T, source string) *encounter.Encounter {
	t.Helper()
	compiled := loadSource(t, source)
	members := []encounter.MemberInput{{ID: "hero", Kind: encounter.KindPlayer, Position: compiled.PartyStart[0].At}}
	for _, m := range compiled.Monsters {
		members = append(members, encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At,
			Faction: encounter.FactionID(m.Faction), Behaviors: m.Behaviors,
		})
	}
	caps := facingCapabilities()
	caps.Sheets = statusSheets{held: map[encounter.MemberID][]string{}}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: compiled.Field, Members: members, Retention: encounter.RetentionUnbounded,
		Endings:      []encounter.EndingInput{{Key: "stop", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	require.NoError(t, err)

	return enc
}

func moveAsk(t *testing.T, enc *encounter.Encounter, beat string, numbers map[string]int) *encounter.TableTurnOutput {
	t.Helper()
	out, err := enc.TableTurn(&encounter.TableTurnInput{
		Creature: "goblin-1", Beat: machine.Beat(beat), Die: slDie(1), Numbers: numbers,
	})
	require.NoError(t, err)

	return out
}

func TestAMoveRowCompilesAndIsAnsweredThroughTheTableDoor(t *testing.T) {
	source := moveSite("", moveRoutine(moveRows))
	require.Empty(t, refusals(t, source), "positive first: the routine compiles")

	rows := monsterNamed(t, loadSource(t, source), "goblin-1").Behaviors.Instances[0].Instance.Table
	require.Equal(t, &behavior.Move{Keep: &behavior.Keep{Faces: []int{3}}}, rows["moves"][0].Move)
	require.Equal(t, &behavior.Move{Turn: "worst", Keep: &behavior.Keep{Best: 2}}, rows["moves"][1].Move, "turn then keep, one row")
	yes := true
	require.Equal(t, &behavior.Move{Watch: &yes}, rows["peek"][0].Move)

	enc := moveHall(t, source)
	require.Equal(t, &behavior.Move{Watch: &yes}, moveAsk(t, enc, "dealt", nil).Move, "asked when a hand is dealt")
	require.Equal(t, []int{3}, moveAsk(t, enc, "rolled", map[string]int{"showing.3": 2}).Move.Keep.Faces, "asked on his roll")
	require.Equal(t, 2, moveAsk(t, enc, "rolled", map[string]int{"showing.3": 0}).Move.Keep.Best, "by what the table hands")
}

func TestKeepShapesAreEachOneRule(t *testing.T) {
	for _, keep := range []string{"{ best: 2 }", "{ best_scores: 2 }", "{ faces: [3, 1] }"} {
		require.Empty(t, refusals(t, moveSite("", moveRoutine("      moves: [ { keep: "+keep+" } ]\n      peek: [ { watch: false } ]\n"))), keep)
	}
}

func TestATableMoveIsRefusedByItsReason(t *testing.T) {
	site := func(rows string) string {
		return moveSite("", moveRoutine("      moves: [ "+rows+" ]\n      peek: [ { watch: true } ]\n"))
	}
	require.Empty(t, refusals(t, site("{ keep: { best: 1 } }")), "positive first: the same site with a good row compiles")

	const row = "behaviorDefinitions.plays.table.moves[0]"
	for name, c := range map[string]struct{ rows, path, want string }{
		"another word":  {"{ hold: {} }", row + ".hold", "a list a `dealt` or `rolled` step picks asks what a seat does and takes only a move (`keep`, `turn`, `watch`), not `hold`"},
		"a line":        {"{ say: hi, keep: { best: 1 } }", row + ".say", "a table move says no line"},
		"two words":     {"{ hold: {}, keep: { best: 1 } }", row, "an entry does one thing"},
		"unknown turn":  {"{ turn: sideways }", row + ".turn", `"sideways" is not a way to turn a die: they are worst`},
		"best zero":     {"{ keep: { best: 0 } }", row + ".keep.best", "`best` keeps at least one die"},
		"faces zero":    {"{ keep: { faces: [0] } }", row + ".keep.faces", "a face is a number from 1"},
		"unknown name":  {"{ when: { number: { name: potty, at_least: 1 } }, keep: { best: 1 } }", row + ".when", "`number: potty` is not a number a table hands a move"},
		"showing zero":  {"{ when: { number: { name: showing.0, at_least: 1 } }, keep: { best: 1 } }", row + ".when", "`number: showing.0` is not a number a table hands a move"},
		"play in moves": {"{ play: careful }", row + ".play", "a list a `dealt` or `rolled` step picks asks what a seat does and takes only a move (`keep`, `turn`, `watch`), not `play`"},
	} {
		requireExactDefectPrefix(t, refusals(t, site(c.rows)), c.path, c.want)
		_ = name
	}
}

func TestATableMoveShapeIsRefusedAtDecode(t *testing.T) {
	for name, c := range map[string]struct{ rows, want string }{
		"two rules":   {"{ keep: { best: 1, faces: [3] } }", "`keep` is one rule"},
		"a number":    {"{ keep: 2 }", "`keep` is one rule"},
		"a word":      {"{ keep: { best: two } }", "`keep` is one rule"},
		"a face word": {"{ keep: { faces: [three] } }", "`keep` is one rule"},
		"turn a list": {"{ turn: [worst] }", "`turn` is one word"},
		"watch maybe": {"{ watch: maybe }", "`watch` is yes or no"},
	} {
		_, err := dungeonspec.Load([]byte(moveSite("", moveRoutine("      moves: [ "+c.rows+" ]\n      peek: [ { watch: true } ]\n"))))
		require.Error(t, err, name)
		require.Contains(t, err.Error(), c.want, name)
	}
}

func TestAMoveStandsOnlyInAListATableBeatPicks(t *testing.T) {
	const here = "behaviorDefinitions.plays.table.time[0]"
	source := moveSite("", moveRoutine(moveRows+"      other: [ { keep: { best: 1 } } ]\n"))
	errs := refusals(t, source)
	requireExactDefectPrefix(t, errs, "behaviorDefinitions.plays.table.other[0]", "`keep`, `turn` and `watch` are a table move, and only a list a `dealt` or `rolled` step picks holds one")
	require.Empty(t, refusals(t, moveSite("", moveRoutine(moveRows))), "the same routine without the stray list compiles")
	require.NotContains(t, refusalsText(refusals(t, moveSite("", moveRoutine(moveRows)))), here)
}

// A style is a bundle of rows, placed on the list: the bundle's rows are moves,
// judged as the list's own are.
func TestABundleOfMovesIsAStyleOnTheList(t *testing.T) {
	bundles := "bundles:\n  threes:\n    rows:\n      - { when: { number: { name: showing.3, at_least: 2 } }, keep: { faces: [3] } }\n      - { turn: worst }\n"
	source := moveSite(bundles, moveRoutine("      moves: [ { use: threes } ]\n      peek: [ { watch: true } ]\n"))
	require.Empty(t, refusals(t, source), "positive first: a bundle of moves is used in a list of moves")

	enc := moveHall(t, source)
	require.Equal(t, []int{3}, moveAsk(t, enc, "rolled", map[string]int{"showing.3": 2}).Move.Keep.Faces)

	bad := moveSite("bundles:\n  threes:\n    rows:\n      - { hold: {} }\n", moveRoutine("      moves: [ { use: threes } ]\n      peek: [ { watch: true } ]\n"))
	requireExactDefectPrefix(t, refusals(t, bad), "behaviorDefinitions.plays.table.moves[0].rows[0].hold", "a list a `dealt` or `rolled` step picks asks what a seat does and takes only a move")
}
