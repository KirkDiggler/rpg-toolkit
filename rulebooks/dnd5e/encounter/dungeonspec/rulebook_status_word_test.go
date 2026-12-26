// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// rulebook_status_word_test.go is A RULEBOOK STATUS NAMED AS ANY OTHER
// (ruling 37 on rpg-project#851, rpg-project#1654, rpg-project#1932): the
// `status:` word in a guard, a row's `status:`, a step's `status_given:` and a
// row's `apply_status` name a rulebook status by its id exactly as they name
// one of the world's. The compiler takes no names: which ids exist, the
// rulebook's and the world's, is the host's to check. `drunk` is OUR
// placeholder, not the operator's content.

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const conditionGuardAt = "behaviorDefinitions.moody.recipe.states.ready.transitions[0].when"

func TestARulebookStatusIsNamedAsAnyOther(t *testing.T) {
	t.Run("a guard, beside a world status", func(t *testing.T) {
		c := loadSource(t, guardSite("", `{ any: [`+statusGuard("drunk")+`, `+statusGuard("blessed")+`] }`))
		require.Equal(t, []string{conditionGuardAt}, namedAt(c, "blessed"))
		require.Equal(t, []string{conditionGuardAt}, namedAt(c, "drunk"))
	})
	t.Run("a row", func(t *testing.T) {
		c := loadSource(t, statusSite("", `{ time: [ { when: { not: { status: prone } }, hold: {} } ] }`))
		require.Equal(t, []string{"behaviorDefinitions.mood.table.time[0].when"}, namedAt(c, "prone"))
	})
	t.Run("a row that gives one", func(t *testing.T) {
		c := loadSource(t, vaultWithAStatus(t, vaultApply, "                apply_status: { status: blessed, to: speaker }\n"))
		require.Equal(t, []string{vaultAsked + ".apply_status.status"}, namedAt(c, "blessed"))
	})
}

// A SITE THAT NAMES NO STATUS COMPILES TO THE BYTES IT ALWAYS DID: the small
// vault has no status anywhere, so its compile carries none and its pinned
// hash does not move.
func TestASiteThatNamesNoStatusCarriesNone(t *testing.T) {
	src := fileOf(t, "testdata/world-builder-v4-tomb-vault.yaml")
	c := loadSource(t, src)
	require.Nil(t, c.Statuses)
	h, err := c.ContentHash()
	require.NoError(t, err)
	require.Equal(t, contentHashOf(t, src), h)
}

// A MISSPELT RULEBOOK ID COMPILES, NAMED (rpg-project#1932): the compiler
// knows no rulebook names, so `status: pronee` is named at its path like any
// id, and the host's check against the world and the rulebook refuses it.
// The accepted cost of a compiler that takes no world input.
func TestAMisspeltRulebookStatusCompilesAndIsNamed(t *testing.T) {
	c := loadSource(t, statusSite("", `{ time: [ { when: { status: pronee }, hold: {} } ] }`))
	require.Equal(t, []string{"behaviorDefinitions.mood.table.time[0].when"}, namedAt(c, "pronee"))
}
