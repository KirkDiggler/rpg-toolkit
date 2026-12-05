// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// table_numbers_test.go: a `number:` row under the `table` key names a number
// the table hands (rpg-project#1569). Case-exact; rows under another key are
// not judged.

const playBundle = "bundles:\n  calm:\n    rows:\n      - { play: careful }\n"

const numbersListed = "is not a number a table hands: they are pot, stake"

func numberDefects(t *testing.T, rows string) []string {
	t.Helper()

	return roomDefects(t, statusSite("", `{ table: [ `+rows+` ] }`))
}

func TestTheTableHandsPotAndStake(t *testing.T) {
	require.Equal(t, []string{"pot", "stake"}, dungeonspec.TableNumbers)
	for _, name := range dungeonspec.TableNumbers {
		require.Empty(t, numberDefects(t, `{ when: [{ number: { name: `+name+`, at_least: 1 } }], play: careful }`), name)
	}
}

func TestAMisspeltNumberIsRefusedWithTheList(t *testing.T) {
	// Positive first: the right name compiles in every place the wrong one is tried.
	places := map[string]string{
		"a row":        `{ when: [{ number: { name: %s, at_least: 1 } }], play: careful }`,
		"under not":    `{ when: [{ not: { number: { name: %s, at_least: 1 } } }], play: careful }`,
		"a group row":  `{ use: calm, when: [{ number: { name: %s, at_most: 9 } }] }`,
		"group in not": `{ use: calm, when: [{ not: { number: { name: %s, at_most: 9 } } }] }`,
	}
	for place, row := range places {
		t.Run(place, func(t *testing.T) {
			good := roomDefects(t, statusSite(playBundle, `{ table: [ `+strings.Replace(row, "%s", "pot", 1)+` ] }`))
			require.Empty(t, good, "positive first: pot is accepted here")
			for _, wrong := range []string{"pott", "Pot", "STAKE"} {
				defects := roomDefects(t, statusSite(playBundle, `{ table: [ `+strings.Replace(row, "%s", wrong, 1)+` ] }`))
				requireDefect(t, defects, ".when", "`number: "+wrong+"` "+numbersListed)
			}
		})
	}
}

func TestANumberInsideABundlesRowsIsJudgedToo(t *testing.T) {
	bundle := "bundles:\n  chancy:\n    rows:\n      - { when: [{ number: { name: %s, at_least: 1 } }], play: careful }\n"
	good := roomDefects(t, statusSite(strings.Replace(bundle, "%s", "pot", 1), `{ table: [ { use: chancy } ] }`))
	require.Empty(t, good, "positive first")
	bad := roomDefects(t, statusSite(strings.Replace(bundle, "%s", "pott", 1), `{ table: [ { use: chancy } ] }`))
	requireDefect(t, bad, "`number: pott` "+numbersListed)
}

// Nothing hands numbers under another key, and a row there is never true; it is
// not refused, so a later asker can hand some.
func TestANumberRowUnderAnotherKeyIsNotJudgedByName(t *testing.T) {
	require.Empty(t, roomDefects(t, statusSite("", `{ time: [ { when: { number: { name: pot, at_least: 1 } }, hold: {} } ] }`)))
	require.Empty(t, roomDefects(t, statusSite("", `{ time: [ { when: { number: { name: pott, at_least: 1 } }, hold: {} } ] }`)),
		"another key: any name compiles, as before")
}
