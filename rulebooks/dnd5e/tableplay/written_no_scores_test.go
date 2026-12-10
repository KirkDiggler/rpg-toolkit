// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// A TABLE OF PIECES SHOWS NO SCORES (rpg-project#1681). The cup table keeps its
// watch totals, its rolls, and what each seat has made, and the dice settings
// showed none of them: a guard who turned a die must look, to the others, like one
// who did not (ruling 18). A written game of pieces is played by the same table,
// so its views and hand results carry no scores; a game with no pieces (the
// contest) keeps showing the ones it writes.
func TestAWrittenGameOfPiecesShowsNoScoresToAnyone(t *testing.T) {
	written := harnessSettings()
	written.Game, written.Cheats = writtenLadysFavorAsHarness(t), nil
	log := runSeedOn(t, 1, 2, written)
	require.NotEmpty(t, log.Hands, "positive first: hands were played")
	require.NotEmpty(t, log.Views)
	for _, line := range append(append([]string{}, log.Views...), log.Hands...) {
		var seen map[string]json.RawMessage
		start := 0
		for start < len(line) && line[start] != '{' {
			start++
		}
		require.NoError(t, json.Unmarshal([]byte(line[start:]), &seen))
		require.NotContains(t, seen, "scores", "no view and no result of a hand of pieces lists a score")
	}
}
