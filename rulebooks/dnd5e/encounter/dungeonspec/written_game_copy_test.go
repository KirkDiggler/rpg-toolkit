// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_copy_test.go: a caller holding a compile cannot reach back into
// the spec through it (rpg-project#1680; [templatesOf]'s reason). The spec is
// decoded ONCE and compiled TWICE: everything reachable from the first
// compile is scribbled over, and the second compile must still say what the
// author wrote. Every field of a written game is reached by reflection, so a
// field added later is covered the day it exists; a copy removed from the
// compile fails here (the mutants are in the PR's run record).

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// scribble changes every value reachable from v: strings, numbers and booleans
// in place, slices and maps through their elements, pointers through their
// targets. It reports how many values it changed, so a test can show it
// reached something.
func scribble(v reflect.Value) int {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return 0
		}

		return scribble(v.Elem())
	case reflect.Struct:
		n := 0
		for i := 0; i < v.NumField(); i++ {
			n += scribble(v.Field(i))
		}

		return n
	case reflect.Slice:
		if raw, ok := v.Interface().(json.RawMessage); ok {
			// A carried block stays JSON: every byte becomes the digit 1.
			for i := range raw {
				raw[i] = '1'
			}

			return len(raw)
		}
		n := 0
		for i := 0; i < v.Len(); i++ {
			n += scribble(v.Index(i))
		}

		return n
	case reflect.Map:
		n := 0
		for _, k := range v.MapKeys() {
			elem := reflect.New(v.Type().Elem()).Elem()
			elem.Set(v.MapIndex(k))
			n += scribble(elem)
			v.SetMapIndex(k, elem)
		}

		return n
	case reflect.String:
		v.SetString(v.String() + "!")

		return 1
	case reflect.Int, reflect.Int64:
		v.SetInt(v.Int() + 7)

		return 1
	case reflect.Bool:
		v.SetBool(!v.Bool())

		return 1
	default:
		return 0
	}
}

func TestWrittenGame_ACompileSharesNothingWithTheSpec(t *testing.T) {
	for _, game := range []string{"ladys-favor", "drinking-contest"} {
		t.Run(game, func(t *testing.T) {
			decoded, err := dungeonspec.DecodeSingleRoom(dungeonspec.SingleRoomDecodeInput{Source: []byte(writtenGameSource(t, game))})
			require.NoError(t, err)
			first, err := dungeonspec.CompileSingleRoom(dungeonspec.CompileSingleRoomInput{Spec: decoded.Spec})
			require.NoError(t, err)
			before, err := json.Marshal(first.GameTables[0].Game.Written)
			require.NoError(t, err)

			require.Positive(t, scribble(reflect.ValueOf(first.GameTables[0].Game.Written)), "positive first: the scribble reached the game")
			scribbled, err := json.Marshal(first.GameTables[0].Game.Written)
			require.NoError(t, err)
			require.NotEqual(t, string(before), string(scribbled), "positive first: the first compile is changed")

			second, err := dungeonspec.CompileSingleRoom(dungeonspec.CompileSingleRoomInput{Spec: decoded.Spec})
			require.NoError(t, err)
			after, err := json.Marshal(second.GameTables[0].Game.Written)
			require.NoError(t, err)
			require.JSONEq(t, string(before), string(after), "the spec is as the author wrote it")
		})
	}
}

// TestWrittenGame_TheSpecItselfIsTheOneThingTheScribbleHasToReach shows the
// scribble can fail this test: it is pointed at the spec itself, the way a
// compile that shared a slice would.
func TestWrittenGame_TheSpecItselfIsTheOneThingTheScribbleHasToReach(t *testing.T) {
	decoded, err := dungeonspec.DecodeSingleRoom(dungeonspec.SingleRoomDecodeInput{Source: []byte(writtenGameSource(t, "ladys-favor"))})
	require.NoError(t, err)
	compile := func() string {
		c, err := dungeonspec.CompileSingleRoom(dungeonspec.CompileSingleRoomInput{Spec: decoded.Spec})
		require.NoError(t, err)
		raw, err := json.Marshal(c.GameTables[0].Game.Written)
		require.NoError(t, err)

		return string(raw)
	}
	before := compile()
	decoded.Spec.Games["ladys-favor"].Places["kept"].Slots[0] = "changed"
	require.NotEqual(t, before, compile(), "a change to the spec is seen by the compile: so the test above can fail")
}

// TestWrittenGame_TwoTablesOfOneGameNameTheOneStatusItGives: each table that
// plays the game names the status by id and carries nothing of it, and the
// site names it once, at the game's give ([dungeonspec.Compiled].Statuses).
func TestWrittenGame_TwoTablesOfOneGameNameTheOneStatusItGives(t *testing.T) {
	source := writtenGameSource(t, "drinking-contest")
	const seats = "    seats:\n      - npc: guard-1\n        purse: \"3 gp\"\n      - npc: guard-2\n        purse: \"5 sp\"\n"
	require.Contains(t, source, seats)
	two := replaceOnce(t, source, seats, "    seats:\n      - npc: guard-1\n        purse: \"3 gp\"\n"+
		"  - id: corner-table\n    name: The corner table\n    game: drinking-contest\n    stake: \"1 sp\"\n    payout: pot\n"+
		"    seats:\n      - npc: guard-2\n        purse: \"5 sp\"\n")
	compiled, err := dungeonspec.Load([]byte(two))
	require.NoError(t, err)
	require.Len(t, compiled.GameTables, 2)

	for _, table := range compiled.GameTables {
		require.Equal(t, &dungeonspec.CompiledGive{Status: "tipsy"}, table.Game.Written.On[0].Give, "the id, and nothing of the status")
	}
	require.Equal(t, []dungeonspec.NamedStatus{{ID: "tipsy", At: []string{"games.drinking-contest.on[0].give.status"},
		Givings: []dungeonspec.StatusGiving{{At: "games.drinking-contest.on[0].give.status"}}}}, compiled.Statuses,
		"one named status, at the game that gives it")
}

func replaceOnce(t *testing.T, source, old, replacement string) string {
	t.Helper()
	require.Equal(t, 1, strings.Count(source, old))

	return strings.Replace(source, old, replacement, 1)
}
