// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// select_list_test.go holds the site's half of "a list of rows says how it
// selects" (rpg-project#1717): `select: first` or `select: roll` on a list that
// states its sender, compiled to the method the machine wants, and every
// mistake refused by name with its line.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// listWith replaces the fixture's `hand` list: head is what goes between
// `from: cards` and `rows:`, rows the row lines (each indented as the fixture's).
func listWith(head string, rows ...string) func(string) string {
	list := "      hand:\n        from: cards\n" + head + "        rows:\n"
	for _, row := range rows {
		list += "          - " + row + "\n"
	}

	return func(source string) string { return strings.Replace(source, handList, list, 1) }
}

func loadSelecting(t *testing.T, edits ...func(string) string) (dungeonspec.Compiled, error) {
	t.Helper()
	var calls int

	return dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edits...)), SendersFor: cardsFor(&calls, nil)})
}

func guardBound(t *testing.T, compiled dungeonspec.Compiled) encounter.BoundBehavior {
	t.Helper()
	for i := range compiled.Monsters {
		if compiled.Monsters[i].ID == "g" {
			return compiled.Monsters[i].Behaviors.Instances[0]
		}
	}
	require.Fail(t, "no guard")

	return encounter.BoundBehavior{}
}

func TestASelectFirstListCompilesToTheMethodTheMachineWants(t *testing.T) {
	compiled, err := loadSelecting(t, listWith("        select: first\n", "{ card: 3 }", "{ card: 4 }"))
	require.NoError(t, err)
	require.Equal(t, map[behavior.AnswerKey]behavior.Method{"hand": behavior.MethodFirst}, guardBound(t, compiled).Selects)
}

func TestSelectRollWrittenOutCompilesToTheBytesOfLeavingItOut(t *testing.T) {
	rows := []string{"{ card: 3 }", "{ card: 4 }"}
	left, err := loadSelecting(t, listWith("", rows...))
	require.NoError(t, err)
	written, err := loadSelecting(t, listWith("        select: roll\n", rows...))
	require.NoError(t, err)
	require.Empty(t, guardBound(t, written).Selects, "roll names nothing: the compiled form gains no field")
	leftHash, err := left.ContentHash()
	require.NoError(t, err)
	writtenHash, err := written.ContentHash()
	require.NoError(t, err)
	require.Equal(t, leftHash, writtenHash, "the same list, so the same site")
}

func TestAWeightStillDrawsOnAListThatRolls(t *testing.T) {
	// Positive first for the weight refusal below.
	_, err := loadSelecting(t, listWith("        select: roll\n", "{ card: 3, weight: 2 }", "{ card: 4 }"))
	require.NoError(t, err)
}

func TestSelectIsRefusedByNameAndLine(t *testing.T) {
	rows := []string{"{ card: 3 }", "{ card: 4 }"}
	cases := map[string]struct {
		head, want string
	}{
		"unknown method": {"        select: newest\n", "`select`: " + encounter.SelectMethodRefusal("newest")},
		"written twice":  {"        select: first\n        select: roll\n", `mapping key "select" already defined at line`},
		"not a scalar":   {"        select: [first]\n", "`select` is one word, `roll` or `first`"},
	}
	for name, c := range cases {
		_, err := loadSelecting(t, listWith(c.head, rows...))
		require.Error(t, err, name)
		require.Contains(t, err.Error(), c.want, name)
		require.Regexp(t, `(table\.line 1: |line 14\d: mapping key)`, err.Error(), name)
	}
}

func TestAWeightOnAFirstListIsRefusedOnItsOwnLine(t *testing.T) {
	_, err := loadSelecting(t, listWith("        select: first\n", "{ card: 3 }", "{ card: 4 }"))
	require.NoError(t, err, "positive first: the same list with no weight loads")

	_, err = loadSelecting(t, listWith("        select: first\n", "{ card: 3 }", "{ card: 4, weight: 2 }"))
	require.ErrorContains(t, err, "a `select: first` list takes the first row that holds: a weight is never read there")
	// Today every refusal inside a definition's `table:` says `line 1`: the table is
	// re-read as one line of JSON (BehaviorValue), so this is not the row's own line.
	require.Contains(t, err.Error(), "behaviorDefinitions.watch.table.line 1: ")
}

func TestTheWeightRefusalFollowsTheListWhereverSelectIsWritten(t *testing.T) {
	// `select` after `rows`: the row is still refused.
	after := func(source string) string {
		list := "      hand:\n        from: cards\n        rows:\n          - { card: 3, weight: 2 }\n        select: first\n"
		return strings.Replace(source, handList, list, 1)
	}
	_, err := loadSelecting(t, after)
	require.ErrorContains(t, err, "a weight is never read there")
}

func TestAnUnknownMethodSaysTheSameThingAtTheSiteAndAtTheEngine(t *testing.T) {
	_, err := loadSelecting(t, listWith("        select: newest\n", "{ card: 3 }"))
	require.ErrorContains(t, err, encounter.SelectMethodRefusal("newest"))
	// The engine's door is tested beside it (select_internal_test.go) with the same call.
}

func TestABundleInAFirstListKeepsItsInnerWeightsAndItsUseRowTakesNone(t *testing.T) {
	bundle := func(s string) string {
		return strings.Replace(s, "behaviorDefinitions:\n",
			"bundles:\n  fancy:\n    from: cards\n    rows:\n      - { card: 5, weight: 3 }\n      - { card: 6 }\nbehaviorDefinitions:\n", 1)
	}
	compiled, err := loadSelecting(t, bundle, listWith("        select: first\n", "{ use: fancy }", "{ card: 4 }"))
	require.NoError(t, err, "positive first: a group taken first is drawn inside by its own rows' weights")
	require.Equal(t, behavior.MethodFirst, guardBound(t, compiled).Selects["hand"])
	inner := guardBound(t, compiled).Instance.Table["hand"][0].Rows
	require.Len(t, inner, 2)
	require.Equal(t, 3, inner[0].Weight, "the bundle's own weight is kept: the group's inner pick is a roll")

	_, err = loadSelecting(t, bundle, listWith("        select: first\n", "{ use: fancy, weight: 2 }", "{ card: 4 }"))
	require.ErrorContains(t, err, "a weight is never read there", "the group's own share in a first list is never read")
}

func TestAZeroWeightOnAFirstListIsRefusedAsAWeightToo(t *testing.T) {
	_, err := loadSelecting(t, listWith("        select: first\n", "{ card: 3 }", "{ card: 4, weight: 0 }"))
	require.ErrorContains(t, err, "a weight is never read there")
}

func TestSelectOnABareListIsNotAWordOfIt(t *testing.T) {
	// A bare list is an array: there is nowhere to write `select`.
	_, err := loadSelecting(t, func(s string) string {
		return strings.Replace(s, handList, "      hand:\n        select: first\n        rows:\n          - { card: 3 }\n", 1)
	})
	require.Error(t, err, "a mapping with no `from` is not a list that states a sender")
}

func TestASiteWithSelectFirstRunsFirstEndToEnd(t *testing.T) {
	compiled, err := loadSelecting(t, listWith("        select: first\n", "{ card: 3 }", "{ card: 4 }"))
	require.NoError(t, err)
	bound := guardBound(t, compiled)
	require.Equal(t, behavior.MethodFirst, bound.Selects["hand"])
	_, err = encounter.CheckBehaviors(&encounter.CheckBehaviorsInput{
		Behaviors: encounter.BehaviorInput{Instances: []encounter.BoundBehavior{bound}},
		Senders:   []encounter.Sender{cards{}},
	})
	require.NoError(t, err, "the engine accepts what the compiler bound")
}
