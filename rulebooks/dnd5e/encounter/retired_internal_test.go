// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// retired_internal_test.go holds S6b-2 of the one-door story (rpg-project#1583):
// the table's side door is gone, and the words it used are refused by name with
// what to write instead, never dropped.

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

func TestAStateNamingAListForTheTablesAskIsRefusedByName(t *testing.T) {
	plain := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
	table := Table{AnswerTime: {{Weight: 1, Hold: true}}, "style": {{Weight: 1, Hold: true}}}
	_, err := newBehaviorRuntime(fixtureBehavior(*plain, table), nil, nil)
	require.NoError(t, err, "positive first: a state naming no list binds")

	named := recipe(t, "calm", map[string]machine.State{"calm": {
		Answers: map[string]string{"table": "style"}, Transitions: []machine.Transition{pickTime}}})
	_, err = newBehaviorRuntime(fixtureBehavior(*named, table), nil, nil)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, `state "calm" answers "table" from the list "style", which is retired`)
	require.ErrorContains(t, err, "a step picks the list on the table's moment")
	require.ErrorContains(t, err, "`from: <sender>`")
}

func TestAPlayRowIsRefusedByName(t *testing.T) {
	require.NoError(t, validateEntry(AnswerTime, 0, Answer{Weight: 1, Hold: true}), "positive first: a world word")

	for _, key := range []AnswerKey{AnswerTime, "style"} {
		err := validateEntry(key, 0, Answer{Weight: 1, Play: "careful"})
		require.ErrorIs(t, err, ErrBadAnswer)
		require.ErrorContains(t, err, "`play` is retired")
		require.ErrorContains(t, err, "`<list>: { from: <sender>, rows: [ … ] }`")
	}
}

// The table's side door is gone: nothing answers a table's ask without a step.
func TestTheSideDoorIsGone(t *testing.T) {
	typ := reflect.TypeOf(&Encounter{})
	_, hasLand := typ.MethodByName("Land")
	require.True(t, hasLand, "positive first: the door is Land")
	_, hasAnswerNow := typ.MethodByName("AnswerNow")
	require.False(t, hasAnswerNow, "AnswerNow is gone")
	require.NotContains(t, TableKeys, AnswerKey("table"), "and so is the key it asked")
}
