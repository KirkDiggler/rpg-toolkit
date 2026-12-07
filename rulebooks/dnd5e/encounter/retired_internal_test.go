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

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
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

// A `play` row inside a group is the retired word too, and a stated list says
// the encounter's sentence, never its sender's.
func TestAPlayRowInsideAGroupAndInAStatedListIsRefusedByTheEncountersSentence(t *testing.T) {
	group := Answer{Weight: 1, Rows: []Answer{{Weight: 1, Hold: true}}}
	require.NoError(t, validateEntry(AnswerTime, 0, group), "positive first: a group of a world word")

	group.Rows = []Answer{{Weight: 1, Hold: true}, {Weight: 1, Play: "careful"}}
	err := validateEntry(AnswerTime, 0, group)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "inside its group")
	require.ErrorContains(t, err, "`play` is retired")

	set := withCards(t)
	r := dealtRecipe(t, "dealt", nil)
	_, err = newBehaviorRuntime(handRoutine(r, cardRow), nil, set)
	require.NoError(t, err, "positive first: a card binds")
	played := hostRow(`{"card":3}`)
	played.Play = "careful"
	_, err = newBehaviorRuntime(handRoutine(r, played), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "`play` is retired")
	require.ErrorContains(t, err, "`<list>: { from: <sender>, rows: [ … ] }`")
}

// A condition is refused in a list where nothing could ever make it true: a
// `number` is one its list's sender hands.
func TestANumberRowIsJudgedAgainstItsListsSender(t *testing.T) {
	set := withCards(t)
	r := dealtRecipe(t, "dealt", nil)
	one := 1
	asking := func(name string) []behavior.When {
		return []behavior.When{{Number: &behavior.NumberWhen{Name: name, AtLeast: &one}}}
	}
	card := func(when []behavior.When) Answer {
		row := cardRow
		row.When = when

		return row
	}
	_, err := newBehaviorRuntime(handRoutine(r, card(asking("pot"))), nil, set)
	require.NoError(t, err, "positive first: the sender hands `pot`")

	for name, row := range map[string]Answer{
		"a row":       card(asking("pott")),
		"under a not": card([]behavior.When{{Not: &asking("pott")[0]}}),
		"in a group":  {Weight: 1, Rows: []Answer{card(asking("pot")), card(asking("pott"))}},
		"a group's own when": {Weight: 1, When: asking("pott"),
			Rows: []Answer{cardRow}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := newBehaviorRuntime(handRoutine(r, row), nil, set)
			require.ErrorIs(t, err, ErrBadAnswer)
			require.ErrorContains(t, err, "`number: pott`")
			require.ErrorContains(t, err, `the sender "cards" does not hand (it hands pot)`)
		})
	}

	_, err = newBehaviorRuntime(handRoutine(r, card(asking("Pot"))), nil, set)
	require.ErrorContains(t, err, "`number: Pot`", "a name is matched exactly: a capital is another name")

	world := Answer{Weight: 1, Hold: true, When: asking("pot")}
	plain := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
	_, err = newBehaviorRuntime(fixtureBehavior(*plain, Table{AnswerTime: {world}}), nil, nil)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "the world hands no numbers")
	require.ErrorContains(t, err, "a number is handed by a sender, in a list that states one")
}
