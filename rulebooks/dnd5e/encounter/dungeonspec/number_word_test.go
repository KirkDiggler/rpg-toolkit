// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// number_word_test.go is the dialect's half of `number: { name, at_least,
// at_most }` in a row's `when` (rpg-project#1569), mirroring status_word_test.go.
// Which NAMES an asker hands is not known to the dialect yet (the table decides
// in a later slice): any non-blank name is carried. Played on the smallest site.

const numberBundle = "bundles:\n  calm:\n    rows:\n      - { hold: {} }\n"

const potRows = `{ table: [ { when: [{ number: { name: pot, at_least: 200 } }], play: reckless }, ` +
	`{ when: [{ not: { number: { name: pot, at_least: 200 } } }], play: careful } ] }`

func numberRows(t *testing.T, keys string, key encounter.AnswerKey) []encounter.Answer {
	t.Helper()

	return goblinTable(t, statusSite("", keys), key)
}

func TestANumberConditionCompilesInEveryKeyThatTakesAWhen(t *testing.T) {
	t.Run("the table key", func(t *testing.T) {
		rows := numberRows(t, potRows, encounter.AnswerTable)
		require.NotNil(t, rows[0].When[0].Number)
		require.Equal(t, "pot", rows[0].When[0].Number.Name)
		require.Equal(t, 200, *rows[0].When[0].Number.AtLeast)
		require.Nil(t, rows[0].When[0].Number.AtMost, "an absent bound stays absent")
		require.Equal(t, "pot", rows[1].When[0].Not.Number.Name, "and inside a not")
	})
	t.Run("the time key, between", func(t *testing.T) {
		rows := numberRows(t, `{ time: [ { when: { number: { name: pot, at_least: 10, at_most: 50 } }, hold: {} } ] }`, encounter.AnswerTime)
		require.Equal(t, 10, *rows[0].When[0].Number.AtLeast)
		require.Equal(t, 50, *rows[0].When[0].Number.AtMost)
	})
	t.Run("a zero bound is a bound", func(t *testing.T) {
		rows := numberRows(t, `{ time: [ { when: { number: { name: pot, at_most: 0 } }, hold: {} } ] }`, encounter.AnswerTime)
		require.NotNil(t, rows[0].When[0].Number.AtMost)
		require.Equal(t, 0, *rows[0].When[0].Number.AtMost)
	})
}

func TestAGroupRowsNumberCompiles(t *testing.T) {
	source := statusSite(numberBundle, `{ time: [ { use: calm, when: [{ number: { name: pot, at_most: 9 } }] } ] }`)
	require.Empty(t, refusals(t, source))
}

// The whole way: compiled, launched, asked through the table door with a
// number handed.
func TestAGuardWhoseRowsReadThePotAnswersByIt(t *testing.T) {
	enc, _, _ := statusPlay(t, statusSite("", potRows))
	ask := func(numbers map[string]int) string {
		out, err := enc.AnswerNow(&encounter.AnswerNowInput{
			Creature: "goblin-1", Key: encounter.AnswerTable, Die: rollsOne{}, Numbers: numbers,
		})
		require.NoError(t, err)

		return out.Value
	}
	require.Equal(t, "reckless", ask(map[string]int{"pot": 200}), "at the bound")
	require.Equal(t, "reckless", ask(map[string]int{"pot": 500}))
	require.Equal(t, "careful", ask(map[string]int{"pot": 199}))
	require.Equal(t, "careful", ask(map[string]int{"stake": 900}), "another number handed, not the pot")
	require.Equal(t, "careful", ask(nil), "none handed")
}

func TestEachNumberRefusalSaysItsReason(t *testing.T) {
	good := `{ table: [ { when: [{ number: { name: pot, at_least: 1 } }], play: careful } ] }`
	require.Empty(t, refusals(t, statusSite("", good)), "positive first: the well formed word is accepted")
	for name, tc := range map[string]struct{ body, says string }{
		"blank name":       {`{ name: "", at_least: 1 }`, "`number` needs a `name`, the handed number it compares, and this names none"},
		"no name":          {`{ at_least: 1 }`, "`number` needs a `name`"},
		"no bound":         {`{ name: pot }`, "`number: pot` has no bound: write `at_least`, `at_most` or both"},
		"crossed":          {`{ name: pot, at_least: 9, at_most: 3 }`, "`number: pot` at_least 9 is more than at_most 3, so nothing can hold"},
		"a decimal":        {`{ name: pot, at_least: 2.5 }`, "`number: { at_least: 2.5 }`: write a whole number, in digits"},
		"a negative":       {`{ name: pot, at_least: -1 }`, "write a whole number, in digits"},
		"a word":           {`{ name: pot, at_most: lots }`, "`number: { at_most: lots }`: write a whole number"},
		"an unknown key":   {`{ name: pot, at_lest: 3 }`, "this writes `at_lest`"},
		"not a mapping":    {`pot`, "`number` takes { name: <the handed number>, at_least: N, at_most: N }"},
		"an empty mapping": {`{}`, "`number` takes { name"},
	} {
		t.Run(name, func(t *testing.T) {
			defects := roomDefects(t, statusSite("", `{ table: [ { when: [{ number: `+tc.body+` }], play: careful } ] }`))
			var found bool
			for _, d := range defects {
				found = found || strings.Contains(d, tc.says)
			}
			require.True(t, found, "%q in %v", tc.says, defects)
		})
	}
}

func TestANumberBesideAnotherWordInOneEntryIsRefused(t *testing.T) {
	defects := roomDefects(t, statusSite("", `{ table: [ { when: { number: { name: pot, at_least: 1 }, enemy: reach }, play: careful } ] }`))
	var found bool
	for _, d := range defects {
		found = found || strings.Contains(d, "a `when` entry is one condition, and this names 2")
	}
	require.True(t, found, "%v", defects)
}

func TestTheWhenSentencesListNumber(t *testing.T) {
	t.Run("not a mapping", func(t *testing.T) {
		defects := roomDefects(t, statusSite("", `{ table: [ { when: 5, play: careful } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "{ number: { name, at_least, at_most } } or { not: { … } }")
		}
		require.True(t, found, "%v", defects)
	})
	t.Run("an unknown key", func(t *testing.T) {
		defects := roomDefects(t, statusSite("", `{ table: [ { when: { numbr: { name: pot, at_least: 1 } }, play: careful } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "`hit_points`, `status`, `number`, `noted`, `not`)")
		}
		require.True(t, found, "%v", defects)
	})
}
