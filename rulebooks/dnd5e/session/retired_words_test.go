// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// S24b. The old row words are refused at the site's load BY NAME, saying what to
// write instead. Every name and number is a placeholder of ours.
func loadRows(t *testing.T, rows string) error {
	t.Helper()
	text := tableSiteText(t,
		"games:\n  ladys-favor:", "behaviorDefinitions:\n"+sendersGambler(rows)+"games:\n  ladys-favor:",
		guard1Own, guard1Own+"        behaviors: [ { id: gambler, use: gambler } ]\n")
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text), SendersFor: session.SendersFor})

	return err
}

// A row that tests `turns_left` is refused at the load, since the table no longer
// hands it; the by-name refusal (what to write instead) is the encounter's to ask
// of the sender, which needs a dnd5e change first. Pinned as it is today: refused,
// naming the number.
func TestARowThatTestsTurnsLeftIsRefusedNamingTheNumber(t *testing.T) {
	require.NoError(t, loadRows(t, "          - { when: [{ number: { name: pot, at_least: 1 } }], keep: { best: 1 } }\n"), "positive first: a number that stays loads")
	err := loadRows(t, "          - { when: [{ number: { name: turns_left, at_least: 1 } }], keep: { best: 1 } }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "`number: turns_left`")
	require.Contains(t, err.Error(), "does not hand")
}

func TestARowThatTurnsWorstIsRefusedByNameSayingWhatToWrite(t *testing.T) {
	require.NoError(t, loadRows(t, "          - { keep: { best: 1 } }\n"), "positive first: a keep loads")
	err := loadRows(t, "          - { turn: worst }\n")
	require.Error(t, err)
	require.Contains(t, err.Error(), "`turn: worst` is not a key any more")
	require.Contains(t, err.Error(), "make: { <move>: { pick: <highest when low wins>, to: [<best face>] } }")
}
