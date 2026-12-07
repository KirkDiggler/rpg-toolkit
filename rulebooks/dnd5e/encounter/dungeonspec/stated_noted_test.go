// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// stated_noted_test.go checks S5b (a row's `noted`) and S6b-1 (a list that
// states its sender) together: a `noted` row inside a stated list is read on
// the sender's naming moment and refused on its non-naming one, by the sender
// moment's own `Names`, and one mistake is told once.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func TestANotedRowInAStatedListIsReadOnTheSendersNamingMomentOnly(t *testing.T) {
	var calls int
	noted := func(s string) string {
		return strings.Replace(s, "          - { card: 7 }\n", "          - { card: 7, when: [{ noted: cheat }] }\n", 1)
	}
	load := func(edits ...func(string) string) error {
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(statedSite(t, edits...)), SendersFor: cardsFor(&calls, nil)})
		return err
	}
	require.NoError(t, load(noted), "positive first: picked on cards' naming `dealt`, the row holds for the one named")

	err := load(noted, func(s string) string {
		return strings.Replace(s, "            - on: dealt\n", "            - on: tallied\n", 1)
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "`tallied` picks it and is about nobody")
	require.Equal(t, 1, strings.Count(err.Error(), "`tallied` picks it"), "one mistake, one refusal")
}

// An unused definition with the same mistake is refused once too.
func TestAnUnusedStatedDefinitionWithAMisplacedNotedRowIsRefusedOnce(t *testing.T) {
	var calls int
	row := "{ card: 4, when: [{ noted: cheat }] }"
	for name, on := range map[string]string{"dealt": "dealt", "tallied": "tallied"} {
		source := statedSite(t, func(s string) string {
			return strings.Replace(s, "behaviorDefinitions:\n", "behaviorDefinitions:\n"+strings.Replace(unusedDefinitionWith(row), "on: dealt", "on: "+on, 1), 1)
		})
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), SendersFor: cardsFor(&calls, nil)})
		if name == "dealt" {
			require.NoError(t, err, "positive first: the naming moment")
			continue
		}
		require.Error(t, err)
		require.Equal(t, 1, strings.Count(err.Error(), "`tallied` picks it"), "told once: %v", err)
	}
}

func unusedDefinitionWith(row string) string {
	return "  idle-style:\n    recipe:\n      ref: site:behaviors:idle-style\n      initial: calm\n      states:\n        calm:\n          transitions:\n" +
		"            - on: dealt\n              do:\n                - pick: hand\n    table:\n      hand:\n        from: cards\n        rows:\n          - " + row + "\n"
}
