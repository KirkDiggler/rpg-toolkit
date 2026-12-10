// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// retired_internal_test.go holds S6b-2 of the one-door story (rpg-project#1583):
// the table's side door is gone, and the words it used are refused by name with
// what to write instead, never dropped.

import (
	json "encoding/json/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// A retired word is a word the build no longer reads, so the Go types no
// longer carry it: a persisted blob (or an edited one) that still does is
// refused by name when it is read, never dropped. The authoring dialect
// refuses the same words by their raw keys (dungeonspec).

// retiredBlob is a clean persisted behavior: a state whose step picks the
// world's `time` list, one `Hold` row.
func retiredBlob(t *testing.T) string {
	t.Helper()
	plain := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
	in := fixtureBehavior(*plain, Table{AnswerTime: {{Weight: 1, Hold: true}}})
	raw, err := json.Marshal(BehaviorData{Definition: "d", Instances: in.Instances})
	require.NoError(t, err)

	return string(raw)
}

func TestAPersistedStateNamingAListIsRefusedByName(t *testing.T) {
	clean := retiredBlob(t)
	var data BehaviorData
	require.NoError(t, json.Unmarshal([]byte(clean), &data), "positive first: a clean blob loads")
	require.Len(t, data.Instances, 1)

	edited := strings.Replace(clean, `"calm":{`, `"calm":{"answers":{"table":"style"},`, 1)
	require.NotEqual(t, clean, edited, "the edit landed")
	err := json.Unmarshal([]byte(edited), &BehaviorData{})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "names a list for a sender, which is retired")
	require.ErrorContains(t, err, "a step picks the list on the table's moment")
	require.ErrorContains(t, err, "`from: <sender>`")
}

func TestAPersistedBehaviorRowNamingAPlayIsRefusedByName(t *testing.T) {
	clean := retiredBlob(t)
	edited := strings.Replace(clean, `"Hold":true`, `"Hold":true,"Play":"careful"`, 1)
	require.NotEqual(t, clean, edited, "the edit landed")
	err := json.Unmarshal([]byte(edited), &BehaviorData{})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "names a `play`, which is retired")
	require.ErrorContains(t, err, "`<list>: { from: <sender>, rows: [ … ] }`")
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

// A `play` row in a persisted table is the retired word wherever it sits: at
// the top of a list, inside a group, and in an option's success or failure
// rows. The reason is the encounter's sentence, never a sender's.
func TestAPersistedRowNamingAPlayIsRefusedByNameWhereverItSits(t *testing.T) {
	var table map[string][]AnswerData
	require.NoError(t, json.Unmarshal([]byte(`{"time":[{"weight":1,"hold":true}]}`), &table), "positive first: a world word")
	var option OptionData
	require.NoError(t, json.Unmarshal([]byte(`{"id":"o","success":[{"weight":1,"hold":true}]}`), &option), "positive first: an option's rows")

	for name, load := range map[string]func() error{
		"a list's row": func() error {
			return json.Unmarshal([]byte(`{"time":[{"weight":1,"play":"careful"}]}`), &map[string][]AnswerData{})
		},
		"a group's row": func() error {
			return json.Unmarshal([]byte(`{"time":[{"weight":1,"rows":[{"weight":1,"hold":true},{"weight":1,"play":"careful"}]}]}`),
				&map[string][]AnswerData{})
		},
		"an option's success row": func() error {
			return json.Unmarshal([]byte(`{"id":"o","success":[{"weight":1,"play":"careful"}]}`), &OptionData{})
		},
		"an option's failure row": func() error {
			return json.Unmarshal([]byte(`{"id":"o","failure":[{"weight":1,"play":"careful"}]}`), &OptionData{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := load()
			require.ErrorIs(t, err, ErrBadAnswer)
			require.ErrorContains(t, err, "`play` is retired")
			require.ErrorContains(t, err, "`<list>: { from: <sender>, rows: [ … ] }`")
		})
	}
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

// A retired word is found wherever it sits among other members: an unknown
// member before it hides nothing, and a junk `answers` outside a state is not
// a state's.
func TestARetiredWordBehindAnUnknownMemberIsStillRefusedByReason(t *testing.T) {
	clean := retiredBlob(t)

	junk := strings.Replace(clean, `{"definition"`, `{"answers":1,"definition"`, 1)
	require.NotEqual(t, clean, junk, "the edit landed")
	require.NoError(t, json.Unmarshal([]byte(junk), &BehaviorData{}), "positive first: a junk top-level `answers` is no state's")

	before := strings.Replace(clean, `"calm":{`, `"calm":{"aaa":1,"answers":{"table":"style"},`, 1)
	require.NotEqual(t, clean, before, "the edit landed")
	err := json.Unmarshal([]byte(before), &BehaviorData{})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, `state "calm" names a list for a sender, which is retired`)
	require.ErrorContains(t, err, "`from: <sender>`")

	row := strings.Replace(clean, `"Hold":true`, `"Zzz":1,"Hold":true,"Play":"careful"`, 1)
	require.NotEqual(t, clean, row, "the edit landed")
	err = json.Unmarshal([]byte(row), &BehaviorData{})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "names a `play`, which is retired")
	require.ErrorContains(t, err, "`<list>: { from: <sender>, rows: [ … ] }`")

	group := strings.Replace(clean, `"Hold":true`, `"Rows":[{"Weight":1,"Hold":true},{"Weight":1,"Play":"careful"}]`, 1)
	require.NotEqual(t, clean, group, "the edit landed")
	err = json.Unmarshal([]byte(group), &BehaviorData{})
	require.ErrorContains(t, err, "row 0.1 names a `play`", "a group's row is found too")
}

// retiringSender is a cards sender that also says what a retired number became:
// the optional hook ([RetiredNumbers]) a sender implements so a row that asks a
// number it no longer hands is told what to write.
type retiringSender struct{ cardsSender }

func (retiringSender) RetiredNumber(name string) string {
	if name == "turns_left" {
		return "write `<move>-uses`, the score that counts the uses of the move"
	}

	return ""
}

// A ROW THAT ASKS A RETIRED NUMBER IS TOLD WHAT TO WRITE: the sender is asked
// for a retired name before the generic "does not hand" refusal, and a number it
// never handed gets the generic one.
func TestARowThatAsksARetiredNumberIsToldWhatToWrite(t *testing.T) {
	sender := retiringSender{cards()}
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{sender}})
	require.NoError(t, err)
	r := dealtRecipe(t, "dealt", nil)
	one := 1
	asking := func(name string) Answer {
		row := cardRow
		row.When = []behavior.When{{Number: &behavior.NumberWhen{Name: name, AtLeast: &one}}}

		return row
	}
	_, err = newBehaviorRuntime(handRoutine(r, asking("pot")), nil, set)
	require.NoError(t, err, "positive first: a number the sender hands is read")

	_, err = newBehaviorRuntime(handRoutine(r, asking("turns_left")), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "`number: turns_left`, which is retired: write `<move>-uses`, the score that counts the uses of the move")

	_, err = newBehaviorRuntime(handRoutine(r, asking("pott")), nil, set)
	require.ErrorContains(t, err, `the sender "cards" does not hand (it hands pot)`, "a name never handed is refused as before")
}
