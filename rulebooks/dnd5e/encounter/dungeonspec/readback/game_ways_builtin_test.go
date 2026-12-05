// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// The built-in ways are said in words, as the authored ones are, so an author
// who writes `play: reckless` can read what it means.

func wayStatements(t *testing.T, source string) map[string]readback.Statement {
	t.Helper()
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)
	out := map[string]readback.Statement{}
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindGameWay {
			out[st.Connects[0].ID+"@"+st.About.ID] = st
		}
	}

	return out
}

func tableGamesSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../testdata/table-games/site.yaml") //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)

	return string(raw)
}

func TestEachBuiltInWayIsSaidForEachGame(t *testing.T) {
	said := wayStatements(t, tableGamesSource(t))
	for _, name := range dungeonspec.BuiltInWays {
		st, ok := said[name+"@ladys-favor"]
		require.True(t, ok, "the built-in way %q is said", name)
		require.Equal(t, readback.Connection{Kind: readback.ConnWay, ID: name, Role: readback.RoleIsBuiltInWay}, st.Connects[0])
		require.Contains(t, st.Sentence, "Lady's Favor has a way of playing named `"+name+"`, built into the table rules: ")
	}
}

const ladysPrefix = "Lady's Favor has a way of playing named "

func TestEachBuiltInWaySaysItsOwnRule(t *testing.T) {
	said := wayStatements(t, tableGamesSource(t))
	require.Equal(t, ladysPrefix+"`best-two`, built into the table rules: it keeps every die showing 3 or 1, the two best faces in this game, "+
		"or its one best die if none does. It is how a guard plays when no `play:` row says otherwise", said["best-two@ladys-favor"].Sentence)
	require.Equal(t, ladysPrefix+"`careful`, built into the table rules: it keeps every die showing 3, 1 or 2, the three best faces in this game, "+
		"or its one best die if none does", said["careful@ladys-favor"].Sentence)
	require.Equal(t, ladysPrefix+"`reckless`, built into the table rules: it keeps only its best die and rolls the rest again", said["reckless@ladys-favor"].Sentence)
}

// siteWith is the table-games site with one line of the first game rewritten.
func siteWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := tableGamesSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the control: the fixture says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

func TestAGameThatWinsHighListsTheOtherEndFirst(t *testing.T) {
	said := wayStatements(t, siteWith(t, "wins: low", "wins: high"))
	require.Contains(t, said["best-two@ladys-favor"].Sentence, "it keeps every die showing 6 or 5, the two best faces in this game")
	require.Contains(t, said["careful@ladys-favor"].Sentence, "it keeps every die showing 6, 5 or 4, the three best faces in this game")
}

func TestFacesThatTieOnAScoreAreAllListedAndTheGlossSaysScores(t *testing.T) {
	said := wayStatements(t, siteWith(t, "faceScores: [1, 2, 0, 4, 5, 6]", "faceScores: [1, 1, 0, 4, 5, 6]"))
	require.Contains(t, said["best-two@ladys-favor"].Sentence, "it keeps every die showing 3, 1 or 2, the faces with the two best scores in this game")
	require.NotContains(t, said["best-two@ladys-favor"].Sentence, "the two best faces")
	require.Contains(t, said["careful@ladys-favor"].Sentence, "it keeps every die showing 3, 1, 2 or 4, the faces with the three best scores in this game")
}

func TestAGameKeepingMoreThanOneDieSaysTheTopUpAndWhatIfFewerShow(t *testing.T) {
	said := wayStatements(t, siteWith(t, "keepAtLeast: 1", "keepAtLeast: 2"))
	require.Equal(t, ladysPrefix+"`best-two`, built into the table rules: it keeps every die showing 3 or 1, the two best faces in this game, "+
		"or its one best die if none does, and then tops up with its best remaining dice until 2 are kept, or all it has showing if fewer. "+
		"It is how a guard plays when no `play:` row says otherwise", said["best-two@ladys-favor"].Sentence)
	require.Equal(t, ladysPrefix+"`careful`, built into the table rules: it keeps every die showing 3, 1 or 2, the three best faces in this game, "+
		"or its one best die if none does, and then tops up with its best remaining dice until 2 are kept, or all it has showing if fewer", said["careful@ladys-favor"].Sentence)
	require.Equal(t, ladysPrefix+"`reckless`, built into the table rules: it keeps only its best 2 dice, or all it has showing if fewer, and rolls the rest again",
		said["reckless@ladys-favor"].Sentence)
	plain := wayStatements(t, tableGamesSource(t))
	for _, name := range dungeonspec.BuiltInWays {
		require.NotContains(t, plain[name+"@ladys-favor"].Sentence, "tops up", "at one die, the one-best-die clause already covers it: "+name)
		require.NotContains(t, plain[name+"@ladys-favor"].Sentence, "if fewer", name)
	}
}

func TestAGameWithFewerDifferentScoresThanAWayCountsSaysWhatIsTrue(t *testing.T) {
	said := wayStatements(t, siteWith(t, "faceScores: [1, 2, 0, 4, 5, 6]", "faceScores: [1, 1, 1, 2, 2, 2]"))
	require.Contains(t, said["careful@ladys-favor"].Sentence, "it keeps every die, as this game's faces have only two different scores")
	require.NotContains(t, said["careful@ladys-favor"].Sentence, "three best")
	one := wayStatements(t, siteWith(t, "faceScores: [1, 2, 0, 4, 5, 6]", "faceScores: [1, 1, 1, 1, 1, 1]"))
	require.Contains(t, one["best-two@ladys-favor"].Sentence, "it keeps every die, as this game's faces have only one different score.")
	require.Contains(t, said["best-two@ladys-favor"].Sentence, "the faces with the two best scores", "two scores for a way that counts two: the ordinary words")
}

func TestABuiltInWayIsAtItsGameNotAtAnAuthoredPath(t *testing.T) {
	source := strings.Replace(tableGamesSource(t), "    slots: [Wish, Wager, Leap, Favor, Fortune]\n",
		"    slots: [Wish, Wager, Leap, Favor, Fortune]\n    ways:\n      threes: { keepFaces: [3] }\n", 1)
	said := wayStatements(t, source)
	require.Equal(t, "games.ladys-favor", said["reckless@ladys-favor"].Path, "a built-in is written nowhere: it is at its game")
	require.Equal(t, "games.ladys-favor.ways.threes", said["threes@ladys-favor"].Path, "an authored way is at its own path")
}

func TestAGamesWaysAreOfAKindOfTheirOwn(t *testing.T) {
	require.Equal(t, "game-way", readback.ConnWay, "`way` is a passage, which a studio follows as a link")
}

func TestAnAuthoredWayIsNamedByAConnectionToo(t *testing.T) {
	source := strings.Replace(tableGamesSource(t), "    slots: [Wish, Wager, Leap, Favor, Fortune]\n",
		"    slots: [Wish, Wager, Leap, Favor, Fortune]\n    ways:\n      threes: { keepFaces: [3] }\n", 1)
	said := wayStatements(t, source)
	require.Equal(t, readback.Connection{Kind: readback.ConnWay, ID: "threes", Role: readback.RoleIsWay}, said["threes@ladys-favor"].Connects[0])
	require.Contains(t, said, "reckless@ladys-favor", "the built-ins are still said beside it")
}

func TestARowThatPlaysAWayConnectsToIt(t *testing.T) {
	source := strings.Replace(tableGamesSource(t), "    slots: [Wish, Wager, Leap, Favor, Fortune]\n",
		"    slots: [Wish, Wager, Leap, Favor, Fortune]\n    ways:\n      threes: { keepFaces: [3] }\n", 1)
	source = strings.Replace(source, "room:\n  version: 3\n", "behaviorDefinitions:\n  plays:\n    recipe:\n      ref: site:behaviors:plays\n      initial: ready\n"+
		"      states:\n        ready:\n          transitions:\n            - on: time\n              do:\n                - pick: time\n"+
		"    table:\n      time: [ { hold: {} } ]\n      table: [ { play: threes }, { play: reckless } ]\nroom:\n  version: 3\n", 1)
	source = strings.Replace(source, "      guard-1:\n        faction: watch\n", "      guard-1:\n        faction: watch\n        behaviors: [ { id: plays, use: plays } ]\n", 1)
	rb, err := readback.Of([]byte(source))
	require.NoError(t, err)
	var plays []string
	for _, st := range rb.Statements() {
		for _, c := range st.Connects {
			if c.Kind == readback.ConnWay && c.Role == readback.RolePlays {
				plays = append(plays, c.ID)
			}
		}
	}
	require.ElementsMatch(t, []string{"threes", "reckless"}, plays, "a reader follows the row to the way by its name")
}
