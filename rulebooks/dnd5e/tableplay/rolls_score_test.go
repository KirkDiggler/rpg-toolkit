// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TestTheRollNoticeIsTheGamesCount: the roll a telling names is the game's own
// count of the seat's rolls this hand (the per-player, per-hand score `rolls`),
// not a counter one verb holds and nothing saves. After a deal that plays both
// guards through, the game counts exactly the rolls the story told: positive
// first (a guard who rolled four times counts four), and a seat that never
// rolled counts none.
func TestTheRollNoticeIsTheGamesCount(t *testing.T) {
	data, deal := dealtAna(t)

	told := map[string]int{}
	for _, st := range deal.Steps {
		if st.Kind == tableplay.StepRolled {
			told[st.Seat]++
		}
	}
	require.Positive(t, told["guard-a"], "positive first: the guards did roll in this deal")
	for _, seat := range []string{"guard-a", "guard-b", "ana"} {
		require.Equal(t, told[seat], scoreOf(t, data, "rolls", seat), "%s: the game's count is the rolls told", seat)
	}
}
