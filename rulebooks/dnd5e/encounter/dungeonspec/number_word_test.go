// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// number_word_test.go is the dialect's half of `number: { name, at_least,
// at_most }` in a row's `when` (rpg-project#1569), mirroring status_word_test.go.
// A `number` row holds only in a list whose sender hands that number (its
// `Notices`); a list where nothing could make a condition true refuses it.

// statedHand is the machine site whose `hand` list states `cards` (which hands
// `pot` and `stake`) with the rows given: the one place a `number` row can hold.
func statedHand(t *testing.T, rows string) string {
	t.Helper()

	return statedSite(t, func(s string) string {
		return strings.Replace(s, "          - { card: 3, weight: 2 }\n          - { card: 7 }\n", rows, 1)
	})
}

func loadHand(t *testing.T, rows string) error {
	t.Helper()
	var calls int
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedHand(t, rows)), SendersFor: cardsFor(&calls, nil)})

	return err
}

func TestANumberConditionCompilesWhereTheSenderHandsIt(t *testing.T) {
	var calls int
	compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedHand(t,
		"          - { card: 3, when: [{ number: { name: pot, at_least: 200 } }] }\n"+
			"          - { card: 4, when: [{ not: { number: { name: pot, at_least: 200 } } }] }\n"+
			"          - { card: 5, when: { number: { name: stake, at_least: 10, at_most: 50 } } }\n"+
			"          - { card: 6, when: { number: { name: pot, at_most: 0 } } }\n")), SendersFor: cardsFor(&calls, nil)})
	require.NoError(t, err, "positive first: a stated list binds the numbers its sender hands")
	var rows []encounter.Answer
	for i := range compiled.Monsters {
		if compiled.Monsters[i].ID == "g" {
			rows = compiled.Monsters[i].Behaviors.Instances[0].Instance.Table["hand"]
		}
	}
	require.Len(t, rows, 4)
	require.Equal(t, "pot", rows[0].When[0].Number.Name)
	require.Equal(t, 200, *rows[0].When[0].Number.AtLeast)
	require.Nil(t, rows[0].When[0].Number.AtMost, "an absent bound stays absent")
	require.Equal(t, "pot", rows[1].When[0].Not.Number.Name, "and inside a not")
	require.Equal(t, 50, *rows[2].When[0].Number.AtMost)
	require.Equal(t, 0, *rows[3].When[0].Number.AtMost, "a zero bound is a bound")
}

func TestANumberTheSenderDoesNotHandIsRefusedByName(t *testing.T) {
	require.NoError(t, loadHand(t, "          - { card: 3, when: { number: { name: pot, at_least: 1 } } }\n"), "positive first")
	for name, row := range map[string]string{
		"a misspelt name":  "          - { card: 3, when: { number: { name: pott, at_least: 1 } } }\n",
		"under a not":      "          - { card: 3, when: { not: { number: { name: pott, at_least: 1 } } } }\n",
		"a second entry":   "          - { card: 3, when: [{ number: { name: pot, at_least: 1 } }, { number: { name: pott, at_least: 1 } }] }\n",
		"a not inside not": "          - { card: 3, when: { not: { not: { number: { name: pott, at_least: 1 } } } } }\n",
	} {
		t.Run(name, func(t *testing.T) {
			err := loadHand(t, row)
			require.Error(t, err)
			require.Contains(t, err.Error(), "`number: pott`")
			require.Contains(t, err.Error(), `the sender "cards" does not hand (it hands pot and stake)`)
		})
	}
}

func TestANumberRowInAWorldListIsRefusedBecauseTheWorldHandsNone(t *testing.T) {
	for name, keys := range map[string]string{
		"a row":       `{ time: [ { when: [{ number: { name: pot, at_least: 200 } }], hold: {} } ] }`,
		"under a not": `{ time: [ { when: { not: { number: { name: pot, at_least: 200 } } }, hold: {} } ] }`,
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, refusals(t, statusSite("", `{ time: [ { hold: {} } ] }`)), "positive first: the same site without the row")
			defects := refusals(t, statusSite("", keys))
			var found bool
			for _, d := range defects {
				found = found || (strings.Contains(d.Error(), "the world hands no numbers") &&
					strings.Contains(d.Error(), "a number is handed by a sender, in a list that states one"))
			}
			require.True(t, found, "%v", defects)
		})
	}
}

func TestANumberInAGroupOrABundleIsJudgedAgainstItsOwnSender(t *testing.T) {
	var calls int
	load := func(edit func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edit)), SendersFor: cardsFor(&calls, nil)})

		return err
	}
	withBundle := func(row string) func(string) string {
		return func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  spare:\n    from: cards\n    rows:\n      - "+row+"\nbehaviorDefinitions:\n", 1)
		}
	}
	require.NoError(t, load(withBundle("{ card: 4, when: { number: { name: pot, at_least: 3 } } }")), "positive first: an unused bundle that asks a number its sender hands")
	err := load(withBundle("{ card: 4, when: { number: { name: pott, at_least: 3 } } }"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "bundles.spare")
	require.Contains(t, err.Error(), "`number: pott`")

	withDefinition := func(row string) func(string) string {
		return func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "behaviorDefinitions:\n"+fmt.Sprintf(unusedDefinition, row), 1)
		}
	}
	require.NoError(t, load(withDefinition("{ card: 4, when: { number: { name: pot, at_least: 3 } } }")), "positive first: an unused definition")
	err = load(withDefinition("{ card: 4, when: { number: { name: pott, at_least: 3 } } }"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "`number: pott`")
}

func TestEachNumberRefusalSaysItsReason(t *testing.T) {
	require.NoError(t, loadHand(t, "          - { card: 3, when: [{ number: { name: pot, at_least: 1 } }] }\n"), "positive first: the well formed word is accepted")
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
			defects := roomDefects(t, statusSite("", `{ time: [ { when: [{ number: `+tc.body+` }], hold: {} } ] }`))
			var found bool
			for _, d := range defects {
				found = found || strings.Contains(d, tc.says)
			}
			require.True(t, found, "%q in %v", tc.says, defects)
		})
	}
}

func TestANumberBesideAnotherWordInOneEntryIsRefused(t *testing.T) {
	defects := roomDefects(t, statusSite("", `{ time: [ { when: { number: { name: pot, at_least: 1 }, enemy: reach }, hold: {} } ] }`))
	var found bool
	for _, d := range defects {
		found = found || strings.Contains(d, "a `when` entry is one condition, and this names 2")
	}
	require.True(t, found, "%v", defects)
}

func TestTheWhenSentencesListNumber(t *testing.T) {
	t.Run("not a mapping", func(t *testing.T) {
		defects := roomDefects(t, statusSite("", `{ time: [ { when: 5, hold: {} } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "{ number: { name, at_least, at_most } } or { not: { … } }")
		}
		require.True(t, found, "%v", defects)
	})
	t.Run("an unknown key", func(t *testing.T) {
		defects := roomDefects(t, statusSite("", `{ time: [ { when: { numbr: { name: pot, at_least: 1 } }, hold: {} } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "`hit_points`, `status`, `number`, `noted`, `not`)")
		}
		require.True(t, found, "%v", defects)
	})
}

// An unused WORLD bundle is judged by the world's rules, as an unused stated
// bundle is by its sender's: a `number` row in it could never hold wherever it
// is placed in a world list, so it is refused where it is written. A `noted`
// row is NOT judged there: whether it may be read depends on the moment that
// picks the list, and an unplaced bundle has none; it is judged where used.
func TestAnUnusedWorldBundleIsJudgedByTheWorldsRules(t *testing.T) {
	var calls int
	load := func(row string) error {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "bundles:\n  calm:\n    rows:\n      - "+row+"\nbehaviorDefinitions:\n", 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})

		return err
	}
	require.NoError(t, load("{ hold: {} }"), "positive first: an unused world bundle with a world row")
	require.NoError(t, load("{ hold: {}, when: [{ noted: cheat }] }"), "a `noted` row is judged where the bundle is used")

	err := load("{ hold: {}, when: [{ number: { name: pot, at_least: 1 } }] }")
	require.Error(t, err)
	require.Contains(t, err.Error(), "bundles.calm")
	require.Contains(t, err.Error(), "the world hands no numbers")
}

func TestANumberNameIsMatchedExactlyToWhatTheSenderHands(t *testing.T) {
	require.NoError(t, loadHand(t, "          - { card: 3, when: { number: { name: pot, at_least: 1 } } }\n"), "positive first")
	err := loadHand(t, "          - { card: 3, when: { number: { name: Pot, at_least: 1 } } }\n")
	require.Error(t, err, "a capital is another name")
	require.Contains(t, err.Error(), "`number: Pot`")
}
