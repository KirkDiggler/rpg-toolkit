// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// weighedSentence is what the author reads about a checked line's waiting
// roll (rpg-project#989, #1438).
const weighedSentence = "While its roll waits, the line is not offered again to those who caught it, and saying it to them is refused."

// TestACheckedLinesCheckSaysItIsNotOfferedAgainWhileItsRollWaits: every
// checked line's check statement carries the rule, and a plain line's none.
func TestACheckedLinesCheckSaysItIsNotOfferedAgainWhileItsRollWaits(t *testing.T) {
	raw, err := os.ReadFile(conversationsPath)
	require.NoError(t, err)
	rb, err := readback.Of(raw)
	require.NoError(t, err)

	checks := 0
	for _, st := range rb.Statements() {
		if st.Kind == readback.KindLineCheck {
			checks++
			require.True(t, strings.HasSuffix(st.Sentence, weighedSentence), "%s: %s", st.Path, st.Sentence)
		}
	}
	require.Positive(t, checks, "precondition: the site has checked lines")
}
