// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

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

func TestAWayThatWatchesByThePotCarriesTheCoinsAsWritten(t *testing.T) {
	way := compileWatch(t, `{ potAtLeast: "4 sp" }`)
	require.NotNil(t, way.Watch)
	require.Equal(t, "4 sp", way.Watch.PotAtLeast, "carried as a stake is: the host turns it into copper at launch")
	require.False(t, way.Watch.Always)
	require.Equal(t, "1 pp", compileWatch(t, `{ potAtLeast: "1 pp" }`).Watch.PotAtLeast)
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
	require.JSONEq(t, `{"keep":"careful","watch":{"potAtLeast":"4 sp"}}`, string(watching))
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

// The pot is judged as a table's stake and a seat's purse are: the same string
// is accepted by all three or refused by all three, in the same words. It
// A unit that is not a coin ("4 zz") has the shape and is accepted by all three:
// the host refuses it at launch. It fails the day the pot skips the shape check the other two share.
func TestThePotIsJudgedAsAStakeAndAPurseAre(t *testing.T) {
	const refused = " is not an amount of coins: write an amount of coins, as "
	for _, coins := range []string{"4 sp", "1 pp", "3 gp", "7 cp", "2 ep", "12 sp", "4 zz", "0 sp", "-3 sp", "4", "lots sp", "4 sp 2 cp", "4.5 sp", ""} {
		t.Run(coins, func(t *testing.T) {
			source := waysSite(t, watchWays(`{ potAtLeast: "`+coins+`" }`), "", "", plays("careful"), false, false, false)
			source = strings.Replace(source, `stake: "2 sp"`, `stake: "`+coins+`"`, 1)
			source = strings.Replace(source, `purse: "5 sp"`, `purse: "`+coins+`"`, 1)
			said := map[string]string{}
			for _, e := range refusals(t, source) {
				for _, key := range []string{"stake", "purse", "potAtLeast"} {
					if strings.HasSuffix(e.Path, "."+key) && strings.Contains(e.Message, refused) {
						said[key] = e.Message[strings.Index(e.Message, refused) : strings.Index(e.Message, refused)+len(refused)]
					}
				}
			}
			if coins == "" {
				// An empty pot is no pot: the watch says nothing, which is its own refusal.
				require.NotContains(t, said, "potAtLeast")
				return
			}
			if len(said) == 0 {
				_, err := dungeonspec.Load([]byte(source))
				require.NoError(t, err, "accepted by all three")
				return
			}
			require.Len(t, said, 3, "refused by all three: %v", said)
			require.Equal(t, said["stake"], said["potAtLeast"], "in the stake's words")
			require.Equal(t, said["purse"], said["potAtLeast"], "in the purse's words")
		})
	}
}
