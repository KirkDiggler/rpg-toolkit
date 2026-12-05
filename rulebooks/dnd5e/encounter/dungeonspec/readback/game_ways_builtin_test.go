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

func TestEachBuiltInWaySaysItsOwnRule(t *testing.T) {
	said := wayStatements(t, tableGamesSource(t))
	const prefix = "Lady's Favor has a way of playing named "
	require.Equal(t, prefix+"`best-two`, built into the table rules: it keeps every die showing one of the two best scores the die can show, "+
		"or its one best die if none does, and then tops up with its best remaining die until the game's least, 1 die, are kept. "+
		"It is how a guard plays when no `play:` row says otherwise", said["best-two@ladys-favor"].Sentence)
	require.Equal(t, prefix+"`careful`, built into the table rules: it keeps every die showing one of the three best scores the die can show, "+
		"or its one best die if none does, and then tops up with its best remaining die until the game's least, 1 die, are kept", said["careful@ladys-favor"].Sentence)
	require.Equal(t, prefix+"`reckless`, built into the table rules: it keeps only the fewest dice the game requires (1 die), "+
		"its best ones, and rolls the rest again", said["reckless@ladys-favor"].Sentence)
}

func TestABuiltInWayUsesTheGamesOwnLeast(t *testing.T) {
	source := strings.Replace(tableGamesSource(t), "keepAtLeast: 1", "keepAtLeast: 2", 1)
	require.NotEqual(t, tableGamesSource(t), source, "the control: the fixture says keepAtLeast: 1")
	said := wayStatements(t, source)
	require.Contains(t, said["reckless@ladys-favor"].Sentence, "the game requires (2 dice)")
	require.Contains(t, said["careful@ladys-favor"].Sentence, "the game's least, 2 dice, are kept")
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
