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
	return "  - id: " + id + "\n    name: The corner table\n    game: ladys-favor\n    stake: \"1 sp\"\n    payout: pot\n    seats:\n      - npc: " +
		npc + "\n        purse: \"1 gp\"\n"
}

const roomHead = "room:\n  version: 3\n"

func TestTableGames_TheSiteCompilesItsTable(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)

	require.Len(t, compiled.GameTables, 1)
	table := compiled.GameTables[0]
	require.Equal(t, "mess-hall-table", table.ID)
	require.Equal(t, "The mess hall table", table.Name)
	require.Equal(t, "pot", table.Payout)
	require.Equal(t, "2 sp", table.Stake)
	require.Equal(t, []dungeonspec.CompiledTableSeat{{Member: "guard-1", Purse: "3 gp"}, {Member: "guard-2", Purse: "5 sp"}}, table.Seats)
	require.Equal(t, "ladys-favor", table.Game.ID)
	require.Equal(t, "Lady's Favor", table.Game.Name)
	require.NotNil(t, table.Game.Written, "the game as it was written")
	require.Equal(t, []string{"Wish", "Wager", "Leap", "Favor", "Fortune"}, table.Game.Written.Places["kept"].Slots)

	raw, err := json.Marshal(table)
	require.NoError(t, err)
	var shape map[string]any
	require.NoError(t, json.Unmarshal(raw, &shape))
	require.ElementsMatch(t, []string{"id", "name", "game", "payout", "stake", "seats"}, keysOf(shape), "no key an old table wrote, and none a table did not write")
}

func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}

	return out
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
	written := compiled.GameTables[0].Game.Written
	written.Pieces["d6"].Faces[0].Value = 99
	written.Places["kept"].Slots[0] = "changed"
	again, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Equal(t, 1, again.GameTables[0].Game.Written.Pieces["d6"].Faces[0].Value)
	require.Equal(t, "Wish", again.GameTables[0].Game.Written.Places["kept"].Slots[0])
}

func TestTableGames_AGameNoTableUsesIsAllowed(t *testing.T) {
	source := tableGamesWith(t, "games:\n",
		"games:\n  dice-poker:\n    name: Dice poker\n    scores:\n      pot: { shared: true }\n    steps:\n      - settle: { from: pot }\n"+
			"    moves:\n      roll: { onYourTurn: true }\n    winner: { highest: total }\n    tie: split\n")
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
		{"no table id", "  - id: mess-hall-table\n", "  - id: \"\"\n", "gameTables[0].id", "the table has no id"},
		{"duplicate table id", roomHead, second("mess-hall-table", "guard-2") + roomHead, "gameTables[1].id", "table \"mess-hall-table\" is already declared at gameTables[0]"},
		{"no table name", "    name: The mess hall table\n", "", "gameTables[0].name", "a table needs a name: the words a player sees"},
		{"unknown game", "    game: ladys-favor\n", "    game: dice-poker\n", "gameTables[0].game", "\"dice-poker\" is not a game this site declares — add it under `games:`"},
		{"payout", "    payout: pot\n", "    payout: winner\n", "gameTables[0].payout", "\"winner\" is not how a table pays: write `payout: pot`, the winners share the pot"},
		{"no payout", "    payout: pot\n", "", "gameTables[0].payout", "\"\" is not how a table pays: write `payout: pot`, the winners share the pot"},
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
	requireExactDefect(t, refusals(t, tableGamesWith(t, "    tie: split\n", "    tye: split\n")),
		"games.ladys-favor.tye", `"tye" is not a key this build reads: they are builtin, eachPlayerStarts, gives, moves, name, on, pieces, places, scores, showBeatSeconds, steps, tie, winner`)
	requireExactDefect(t, refusals(t, tableGamesWith(t, "        purse: \"3 gp\"\n", "        prse: \"3 gp\"\n")),
		"gameTables[0].seats[0].prse", `"prse" is not a key this build reads: they are npc, purse`)
}

func TestTableGames_TheBeatCompilesAsWritten(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Equal(t, 3, compiled.GameTables[0].Game.Written.ShowBeatSeconds)
}

const noBeat = "    showBeatSeconds: 3\n"

func TestTableGames_AGameWithNoBeatCompilesAndOmitsIt(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesWith(t, noBeat, "")))
	require.NoError(t, err)
	require.Zero(t, compiled.GameTables[0].Game.Written.ShowBeatSeconds)
	out, err := json.Marshal(compiled.GameTables)
	require.NoError(t, err)
	require.NotContains(t, string(out), "showBeatSeconds")
}

// TestTableGames_TheBeatReadsBackFromTheCompiledPicture compiles, writes the
// compiled JSON and reads it back: the whole game survives the round trip.
func TestTableGames_TheBeatReadsBackFromTheCompiledPicture(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	raw, err := json.Marshal(compiled.GameTables)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"showBeatSeconds":3`)
	var back []dungeonspec.CompiledGameTable
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, compiled.GameTables, back)
}

const justTheStake = "    stake: \"2 sp\"\n"

func TestTableGames_TableSharingCompilesAndOmitsWhenEmpty(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(tableGamesWith(t, justTheStake, justTheStake+"    sharing: own\n")))
	require.NoError(t, err)
	require.Equal(t, "own", compiled.GameTables[0].Sharing)
	raw, err := json.Marshal(compiled.GameTables[0])
	require.NoError(t, err)
	require.Contains(t, string(raw), `"sharing":"own"`)
	var back dungeonspec.CompiledGameTable
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, compiled.GameTables[0], back)

	plain, err := dungeonspec.Load([]byte(tableGamesSource(t)))
	require.NoError(t, err)
	require.Empty(t, plain.GameTables[0].Sharing)
	out, err := json.Marshal(plain.GameTables)
	require.NoError(t, err)
	require.NotContains(t, string(out), "sharing")
}

func TestTableGames_TableSharingRefusesAnyWordButOwn(t *testing.T) {
	for _, word := range []string{"all", "shared", "Own", "none"} {
		requireExactDefect(t, refusals(t, tableGamesWith(t, justTheStake, justTheStake+"    sharing: "+word+"\n")),
			"gameTables[0].sharing", `"`+word+`" is not how a table shares what a seat learns: write `+"`sharing: own`"+` to keep it with its seat, or leave it out`)
	}
}
