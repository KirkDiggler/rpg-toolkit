// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// ways_turn_test.go is the site-file half of part 3 of rpg-project#1562: an
// author writes that a way TURNS a die, `turn: worst`, on a game that defines a
// cheat of kind turn.

const palm = "    cheats:\n      - { name: Palm, kind: turn }\n"

func turnWays(ways string) string { return palm + "    ways:\n" + ways }

func compileTurn(t *testing.T, ways string) dungeonspec.CompiledWay {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(waysSite(t, turnWays(ways), "", "", plays("careful"), false, false, false)))
	require.NoError(t, err)

	return compiled.GameTables[0].Game.Ways["sly"]
}

func TestAWayThatTurnsCompilesAndCarriesTheWord(t *testing.T) {
	way := compileTurn(t, "      sly: { keep: reckless, turn: worst }\n")
	require.Equal(t, dungeonspec.CompiledWay{Keep: "reckless", Turn: "worst"}, way)
}

func TestAWayMayBothWatchAndTurn(t *testing.T) {
	way := compileTurn(t, "      sly: { keep: careful, watch: always, turn: worst }\n")
	require.Equal(t, dungeonspec.CompiledWay{Keep: "careful", Turn: "worst", Watch: &dungeonspec.CompiledWatch{Always: true}}, way)
}

func TestAWayWithNoTurnCarriesNoTurnKey(t *testing.T) {
	way := compileTurn(t, "      sly: { keep: reckless }\n")
	require.Empty(t, way.Turn)
	out, err := json.Marshal(way)
	require.NoError(t, err)
	require.JSONEq(t, `{"keep":"reckless"}`, string(out))
	turning, err := json.Marshal(compileTurn(t, "      sly: { keep: reckless, turn: worst }\n"))
	require.NoError(t, err)
	require.JSONEq(t, `{"keep":"reckless","turn":"worst"}`, string(turning))
}

func TestEachTurnRefusalSaysItsReasonAtItsPath(t *testing.T) {
	require.Empty(t, refusals(t, waysSite(t, turnWays("      sly: { keep: reckless, turn: worst }\n"), "", "", plays("careful"), false, false, false)),
		"the control: a turn on a game with a turn cheat is accepted")
	const p = "games.ladys-favor.ways.sly.turn"
	t.Run("another word", func(t *testing.T) {
		requireExactDefectPrefix(t, refusals(t, waysSite(t, turnWays("      sly: { keep: reckless, turn: best }\n"), "", "", plays("careful"), false, false, false)),
			p, `way "sly" turns "best", which is not a way to turn: they are worst`)
	})
	t.Run("a game with no turn cheat", func(t *testing.T) {
		requireExactDefectPrefix(t, refusals(t, waysSite(t, "    ways:\n      sly: { keep: reckless, turn: worst }\n", "", "", plays("careful"), false, false, false)),
			p, `way "sly" turns a die, and game "ladys-favor" defines no cheat of kind "turn" to turn with`)
	})
	t.Run("a cheat of another kind", func(t *testing.T) {
		other := "    cheats:\n      - { name: Palm, kind: swap }\n"
		requireExactDefectPrefix(t, refusals(t, waysSite(t, other+"    ways:\n      sly: { keep: reckless, turn: worst }\n", "", "", plays("careful"), false, false, false)),
			p, `way "sly" turns a die, and game "ladys-favor" defines no cheat of kind "turn"`)
	})
}

func TestATurnThatIsNotAWordIsRefused(t *testing.T) {
	errs := refusals(t, waysSite(t, turnWays("      sly: { keep: reckless, turn: { which: worst } }\n"), "", "", plays("careful"), false, false, false))
	require.NotEmpty(t, errs, "a mapping where a word belongs is refused, not read as no turn")
}

// A table that does not allow the cheat is not refused: that guard simply
// never turns, the table's choice as it is for a player.
func TestAWayThatTurnsAtATableThatDoesNotAllowTheCheatCompiles(t *testing.T) {
	source := waysSite(t, turnWays("      sly: { keep: reckless, turn: worst }\n"), "", "", plays("careful"), false, false, false)
	require.NotContains(t, source, "cheats: [Palm]", "the control: the table lists no cheat")
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Empty(t, compiled.GameTables[0].Cheats)
}
