// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// A seat's go is over, once the hand waits on its settle, when each of the step's
// Done tests holds: a below test reads the seat's own score, as reaches does.
func TestADoneTestBelowReadsTheSeatsScoreAtTheSettle(t *testing.T) {
	for name, tc := range map[string]struct {
		test game.Test
		done bool
	}{
		"below a bar the watch score is under": {game.Test{Kind: game.TestBelow, Count: "watch", N: 99}, true},
		"reaches a bar the score is at":        {game.Test{Kind: game.TestReaches, Count: "watch", N: 0}, true},
	} {
		t.Run(name, func(t *testing.T) {
			rules := ladysFavor()
			rules.Play.Steps[1].Done = append(rules.Play.Steps[1].Done, tc.test)
			tb, err := handplay.New(&handplay.NewInput{Rules: rules})
			require.NoError(t, err)
			opened(t, tb, 5, alice, bram)
			s := sit(t, tb)
			s.all(alice, 1, 1, 1, 1, 1)
			s.all(bram, 1, 1, 1, 1, 1)
			w, err := tb.Next()
			require.NoError(t, err)
			require.Equal(t, game.WaitSettle, w.Kind)
			hand, err := tb.Hand()
			require.NoError(t, err)
			for _, seat := range hand.Seats {
				require.Equal(t, tc.done, seat.Done, string(seat.Seat))
			}
		})
	}
}
