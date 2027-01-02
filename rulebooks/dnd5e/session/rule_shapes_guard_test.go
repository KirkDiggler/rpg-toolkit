// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// TestRuleShapesRefuseAParallelTest: the rule-shapes seam swaps a package
// variable, so a test that uses it and gains t.Parallel fails at once rather
// than racing the other tests' games.
func TestRuleShapesRefuseAParallelTest(t *testing.T) {
	t.Run("parallel", func(t *testing.T) {
		session.WithRuleShapesForTest(t, map[string]json.RawMessage{})
		require.Panics(t, func() { t.Parallel() }, "a test that swaps the rulebook's game cannot be parallel")
	})
}
