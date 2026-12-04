// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// ways_watch_test.go is the site-file half of part 2 of rpg-project#1562: an
// author writes when a way WATCHES, `watch: always` or `watch: { potAtLeast:
// "4 sp" }`, carried in copper and refused at its path when the rulebook's
// own check would refuse it at launch.

func watchWays(watch string) string {
	return "    ways:\n      eyes: { keep: careful, watch: " + watch + " }\n"
}

func compileWatch(t *testing.T, watch string) dungeonspec.CompiledWay {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(waysSite(t, watchWays(watch), "", "", plays("careful"), false, false, false)))
	require.NoError(t, err)

	return compiled.GameTables[0].Game.Ways["eyes"]
}

func TestAWayThatWatchesAlwaysCompilesAndCarriesIt(t *testing.T) {
	way := compileWatch(t, "always")
	require.Equal(t, dungeonspec.CompiledWay{Keep: "careful", Watch: &dungeonspec.CompiledWatch{Always: true}}, way)
}

func TestAWayThatWatchesByThePotCarriesItInCopper(t *testing.T) {
	way := compileWatch(t, `{ potAtLeast: "4 sp" }`)
	require.NotNil(t, way.Watch)
	require.Equal(t, 40, way.Watch.PotAtLeast, "4 sp is 40 copper")
	require.False(t, way.Watch.Always)
	require.Equal(t, 1000, compileWatch(t, `{ potAtLeast: "1 pp" }`).Watch.PotAtLeast, "a platinum piece is 1000 copper")
	require.Equal(t, 300, compileWatch(t, `{ potAtLeast: "3 gp" }`).Watch.PotAtLeast)
	require.Equal(t, 7, compileWatch(t, `{ potAtLeast: "7 cp" }`).Watch.PotAtLeast)
}

func TestAWayWithNoWatchCarriesNoWatchKey(t *testing.T) {
	compiled, err := dungeonspec.Load([]byte(waysSite(t, ladyWays, "", "", plays("careful"), false, false, false)))
	require.NoError(t, err)
	require.Nil(t, compiled.GameTables[0].Game.Ways["threes"].Watch)
	out, err := json.Marshal(compiled.GameTables[0].Game)
	require.NoError(t, err)
	require.NotContains(t, string(out), "watch", "a game with no watch compiles as before")

	watching, err := json.Marshal(compileWatch(t, `{ potAtLeast: "4 sp" }`))
	require.NoError(t, err)
	require.JSONEq(t, `{"keep":"careful","watch":{"potAtLeast":40}}`, string(watching))
	always, err := json.Marshal(compileWatch(t, "always"))
	require.NoError(t, err)
	require.JSONEq(t, `{"keep":"careful","watch":{"always":true}}`, string(always))
}

func TestEachWatchRefusalSaysItsReasonAtItsPath(t *testing.T) {
	require.Empty(t, refusals(t, waysSite(t, watchWays(`{ potAtLeast: "4 sp" }`), "", "", plays("careful"), false, false, false)), "the control: a well formed watch is accepted")
	const p = "games.ladys-favor.ways.eyes.watch"
	for name, tc := range map[string]struct{ watch, path, says string }{
		"two words":    {`{ potAtLeast: "4 sp 2 cp" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
		"nothing":      {`{}`, p, `way "eyes" has a watch that says nothing`},
		"another word": {"sometimes", p, `"sometimes" is not a way of watching: write ` + "`watch: always`"},
		"zero":         {`{ potAtLeast: "0 sp" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
		"negative":     {`{ potAtLeast: "-3 sp" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
		"no unit":      {`{ potAtLeast: "4" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
		"not a number": {`{ potAtLeast: "lots sp" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
		"not a coin":   {`{ potAtLeast: "4 zz" }`, p + ".potAtLeast", "the pot is not an amount of coins"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefectPrefix(t, refusals(t, waysSite(t, watchWays(tc.watch), "", "", plays("careful"), false, false, false)), tc.path, tc.says)
		})
	}
}

func TestAnUnknownKeyUnderWatchIsNamed(t *testing.T) {
	requireExactDefectPrefix(t, refusals(t, waysSite(t, watchWays(`{ potAtleast: "4 sp" }`), "", "", plays("careful"), false, false, false)),
		"games.ladys-favor.ways.eyes.watch.potAtleast", `"potAtleast" is not a key this build reads`)
}

func TestAlwaysIsWrittenAsTheWordNotAsAKeyUnderWatch(t *testing.T) {
	requireExactDefectPrefix(t, refusals(t, waysSite(t, watchWays(`{ always: true }`), "", "", plays("careful"), false, false, false)),
		"games.ladys-favor.ways.eyes.watch.always", "`always` is written `watch: always`, not as a key under `watch`")
}

// The pot is read as a table's stake and a seat's purse are: the same string
// is the same copper in all three, so a unit or format accepted in one place is
// accepted in the others. It fails the day the readers diverge.
func TestThePotIsReadAsAStakeAndAPurseAre(t *testing.T) {
	for _, coins := range []string{"4 sp", "1 pp", "3 gp", "7 cp", "2 ep", "12 sp"} {
		t.Run(coins, func(t *testing.T) {
			source := waysSite(t, watchWays(`{ potAtLeast: "`+coins+`" }`), "", "", plays("careful"), false, false, false)
			source = strings.Replace(source, `stake: "2 sp"`, `stake: "`+coins+`"`, 1)
			source = strings.Replace(source, `purse: "5 sp"`, `purse: "`+coins+`"`, 1)
			compiled, err := dungeonspec.Load([]byte(source))
			require.NoError(t, err)
			table := compiled.GameTables[0]
			stake, err := currency.ParseCost(table.Stake)
			require.NoError(t, err)
			purse, err := currency.ParseCost(table.Seats[1].Purse)
			require.NoError(t, err)
			require.Equal(t, stake.Copper, table.Game.Ways["eyes"].Watch.PotAtLeast, "the stake and the pot read the same")
			require.Equal(t, purse.Copper, table.Game.Ways["eyes"].Watch.PotAtLeast, "the purse and the pot read the same")
		})
	}
}
