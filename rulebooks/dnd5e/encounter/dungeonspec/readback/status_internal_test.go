// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// A `status` condition is said as what it is: the creature holds that status
// (rpg-project#1561). The id is a test fixture.
func TestAStatusConditionIsSaidAsHoldingIt(t *testing.T) {
	b := &builder{names: map[string]string{}}
	w := behavior.When{Status: "drunk"}

	long, conns := b.whenWords(w, "X (x)")
	require.Equal(t, "X (x) holds the status `drunk`", long)
	require.Empty(t, conns)

	require.Equal(t, "it holds the status `drunk`", b.shortWhen(w))

	not := behavior.When{Not: &w}
	require.Equal(t, "NOT (it holds the status `drunk`)", b.shortWhen(not))
	long, _ = b.whenWords(not, "X (x)")
	require.Equal(t, "NOT (X (x) holds the status `drunk`)", long)

	other := behavior.When{Enemy: behavior.EnemySeen}
	require.NotContains(t, b.shortWhen(other), "status", "a condition that is not a status says nothing of one")
}
