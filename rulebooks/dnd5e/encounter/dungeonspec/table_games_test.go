// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// table_games_test.go is TABLE GAMES S3 (rpg-project#1468, story #1458), the
// compiler's half: a site declares `games:` and `gameTables:`, the compile
// folds each table's game in and reads each seat's member id off the placed
// creature, and what a game or table may not be is refused with a sentence at
// its own path. Played on the small site (testdata/table-games/site.yaml),
// never on the castle, whose route is asserted unchanged.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func tableGamesSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/table-games/site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// tableGamesWith is the small site with the one place it says old written new.
func tableGamesWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := tableGamesSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

// second is a second table block, to insert before the room.
func second(id, npc string) string {
	return "  - id: " + id + "\n    name: The corner table\n    game: ladys-favor\n    pay: pot\n    stake: \"1 sp\"\n    seats:\n      - npc: " +
		npc + "\n        purse: \"1 gp\"\n"
}

const roomHead = "room:\n  version: 3\n"

func TestTableGames_TheSiteCompilesItsTable(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)

	require.Equal(t, []dungeonspec.CompiledGameTable{{
		ID: "mess-hall-table", Name: "The mess hall table",
		Game: dungeonspec.CompiledGame{
			ID: "ladys-favor", Name: "Lady's Favor", Dice: 5, Sides: 6, KeepAtLeast: 1,
			FaceScores: []int{1, 2, 0, 4, 5, 6}, Wins: "low",
			Slots: []string{"Wish", "Wager", "Leap", "Favor", "Fortune"},
		},
		Pay: "pot", Stake: "2 sp",
		Seats: []dungeonspec.CompiledTableSeat{{Member: "guard-1", Purse: "3 gp"}, {Member: "guard-2", Purse: "5 sp"}},
	}}, compiled.GameTables)

	raw, err := json.Marshal(compiled.GameTables[0])
	require.NoError(t, err)
	require.Equal(t, `{"id":"mess-hall-table","name":"The mess hall table","game":{"id":"ladys-favor","name":"Lady's Favor","dice":5,"sides":6,"keepAtLeast":1,"faceScores":[1,2,0,4,5,6],"wins":"low","slots":["Wish","Wager","Leap","Favor","Fortune"]},"pay":"pot","stake":"2 sp","seats":[{"member":"guard-1","purse":"3 gp"},{"member":"guard-2","purse":"5 sp"}]}`,
		string(raw))
}

func TestTableGames_ASeatIsTheMemberTheCreatureJoinsAs(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	for _, seat := range compiled.GameTables[0].Seats {
		found := false
		for _, m := range compiled.Monsters {
			found = found || m.MemberID == seat.Member
		}
		require.True(t, found, "no placement joins as %q", seat.Member)
	}

	// A caller cannot reach back into the spec through what it is handed.
	compiled.GameTables[0].Game.FaceScores[0] = 99
	compiled.GameTables[0].Game.Slots[0] = "changed"
	again, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Equal(t, 1, again.GameTables[0].Game.FaceScores[0])
	require.Equal(t, "Wish", again.GameTables[0].Game.Slots[0])
}

func TestTableGames_AGameNoTableUsesIsAllowed(t *testing.T) {
	source := tableGamesWith(t, "games:\n",
		"games:\n  dice-poker:\n    name: Dice poker\n    dice: 5\n    sides: 6\n    keepAtLeast: 1\n    faceScores: [1, 2, 3, 4, 5, 6]\n    wins: high\n")
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Len(t, compiled.GameTables, 1)
}

func TestTableGames_ASiteWithoutGamesCompilesAsBefore(t *testing.T) {
	raw, err := os.ReadFile("testdata/world-builder-v4-castle.yaml")
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	require.Nil(t, compiled.GameTables)
	out, err := json.Marshal(compiled)
	require.NoError(t, err)
	require.NotContains(t, string(out), "GameTables")
}

func TestTableGames_Refusals(t *testing.T) {
	const seatLines = "    seats:\n      - npc: guard-1\n        purse: \"3 gp\"\n      - npc: guard-2\n        purse: \"5 sp\"\n"
	cases := []struct {
		name, old, new, path, message string
	}{
		{"no game name", "    name: Lady's Favor\n", "", "games.ladys-favor.name", "a game needs a name: the words a player sees"},
		{"no dice", "    dice: 5\n", "    dice: 0\n", "games.ladys-favor.dice", "a game rolls at least one die: write `dice: 5`"},
		{"one side", "    sides: 6\n", "    sides: 1\n", "games.ladys-favor.sides", "a die has at least two sides: write `sides: 6`"},
		{"keep none", "    keepAtLeast: 1\n", "    keepAtLeast: 0\n", "games.ladys-favor.keepAtLeast", "keepAtLeast is how many dice a seat keeps from each roll, from 1 to the game's 5 dice"},
		{"keep more than the dice", "    keepAtLeast: 1\n", "    keepAtLeast: 6\n", "games.ladys-favor.keepAtLeast", "keepAtLeast is how many dice a seat keeps from each roll, from 1 to the game's 5 dice"},
		{"short scores", "    faceScores: [1, 2, 0, 4, 5, 6]\n", "    faceScores: [1, 2, 0, 4, 5]\n", "games.ladys-favor.faceScores", "faceScores gives one score to each side, face 1 first: 6 sides, 5 scores"},
		{"wins middle", "    wins: low\n", "    wins: middle\n", "games.ladys-favor.wins", "\"middle\" is not how a game is won: write `wins: low` or `wins: high`"},
		{"two slots", "    slots: [Wish, Wager, Leap, Favor, Fortune]\n", "    slots: [Wish, Wager]\n", "games.ladys-favor.slots", "slots names one word for each die: 5 dice, 2 slots"},
		{"no table id", "  - id: mess-hall-table\n", "  - id: \"\"\n", "gameTables[0].id", "the table has no id"},
		{"duplicate table id", roomHead, second("mess-hall-table", "guard-2") + roomHead, "gameTables[1].id", "table \"mess-hall-table\" is already declared at gameTables[0]"},
		{"no table name", "    name: The mess hall table\n", "", "gameTables[0].name", "a table needs a name: the words a player sees"},
		{"unknown game", "    game: ladys-favor\n", "    game: dice-poker\n", "gameTables[0].game", "\"dice-poker\" is not a game this site declares — add it under `games:`"},
		{"pay", "    pay: pot\n", "    pay: winner\n", "gameTables[0].pay", "\"winner\" is not how a table pays: write `pay: pot`, the winners share the pot"},
		{"stake without unit", "    stake: \"2 sp\"\n", "    stake: \"2\"\n", "gameTables[0].stake", "the stake is not an amount of coins: write an amount of coins, as \"2 sp\""},
		{"purse of nothing", "        purse: \"5 sp\"\n", "        purse: \"0 gp\"\n", "gameTables[0].seats[1].purse", "the purse is not an amount of coins: write an amount of coins, as \"2 sp\""},
		{"no seats", seatLines, "    seats: []\n", "gameTables[0].seats", "a table seats at least one creature: write `seats:` with an `npc:` each"},
		{"seat names nobody", "      - npc: guard-2\n", "      - npc: guard-9\n", "gameTables[0].seats[1].npc", "table \"mess-hall-table\" seats \"guard-9\", and no placement in this dungeon has that id"},
		{"seated twice at one table", "      - npc: guard-2\n", "      - npc: guard-1\n", "gameTables[0].seats[1].npc", "\"guard-1\" already sits at gameTables[0].seats[0]: a creature sits in one seat"},
		{"seated at two tables", roomHead, second("corner-table", "guard-2") + roomHead, "gameTables[1].seats[0].npc", "\"guard-2\" already sits at gameTables[0].seats[1]: a creature sits in one seat"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, tableGamesWith(t, c.old, c.new)), c.path, c.message)
		})
	}
}

func TestTableGames_AnUnknownKeyInsideIsNamed(t *testing.T) {
	requireExactDefect(t, refusals(t, tableGamesWith(t, "    dice: 5\n", "    dicee: 5\n")),
		"games.ladys-favor.dicee", `"dicee" is not a key this build reads: they are dice, faceScores, keepAtLeast, name, rollBeatSeconds, sides, slots, wins`)
	requireExactDefect(t, refusals(t, tableGamesWith(t, "        purse: \"3 gp\"\n", "        prse: \"3 gp\"\n")),
		"gameTables[0].seats[0].prse", `"prse" is not a key this build reads: they are npc, purse`)
}

// aBeat is the lead's placeholder for a game's beat, on a test fixture only.
// No authored site names a beat; the number is the author's to write.
const aBeat = "    rollBeatSeconds: 3\n"

func TestTableGames_TheBeatCompilesAsWritten(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesWith(t, "    wins: low\n", "    wins: low\n"+aBeat)))
	require.NoError(t, err)
	require.Len(t, compiled.GameTables, 1)
	require.Equal(t, 3, compiled.GameTables[0].Game.RollBeatSeconds)
}

func TestTableGames_AGameWithNoBeatCompilesAsBeforeAndOmitsIt(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Zero(t, compiled.GameTables[0].Game.RollBeatSeconds)
	out, err := json.Marshal(compiled.GameTables)
	require.NoError(t, err)
	require.NotContains(t, string(out), "rollBeatSeconds")
}

func TestTableGames_ANegativeBeatIsRefusedAtItsPath(t *testing.T) {
	requireExactDefect(t, refusals(t, tableGamesWith(t, "    wins: low\n", "    wins: low\n    rollBeatSeconds: -1\n")),
		"games.ladys-favor.rollBeatSeconds",
		"rollBeatSeconds is how many seconds a roll stays under the cup, zero or more: write `rollBeatSeconds: 3`")
}

// TestTableGames_TheBeatReadsBackFromTheCompiledPicture writes a beat, compiles,
// and reads the compiled JSON back: the beat survives the round trip.
func TestTableGames_TheBeatReadsBackFromTheCompiledPicture(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesWith(t, "    wins: low\n", "    wins: low\n"+aBeat)))
	require.NoError(t, err)
	raw, err := json.Marshal(compiled.GameTables)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"rollBeatSeconds":3`)
	var back []dungeonspec.CompiledGameTable
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, compiled.GameTables, back)
}
