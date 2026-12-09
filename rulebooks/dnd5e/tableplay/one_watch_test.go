// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// TestAGuardsWatchIsThePlayersWatch: a guard's watch and a player's go through
// the one w.watch. Each is offered by the game, rolled through the Checker as
// perception with nothing imposed, answered to the game, and made one watched
// step: told to the watcher alone for a player, and record only for a guard
// (who has no screen). A second watch is refused the same way for both, before
// the Checker is asked again.
func TestAGuardsWatchIsThePlayersWatch(t *testing.T) {
	for _, member := range []string{"ana", "guard-a"} {
		t.Run(member, func(t *testing.T) {
			w, _ := insideWork(t, insideSettings(2), "ana")
			chk := &insideChecker{}

			require.NoError(t, w.with(chk).watch(context.Background(), member))

			require.Equal(t, []string{"skill " + member + " perception"}, chk.log, "one perception roll, through the Checker")
			require.Equal(t, []int{0}, chk.imposed, "nothing is imposed on a first watch")
			score, err := w.table.Score(scoreWatch, core.EntityID(member))
			require.NoError(t, err)
			require.Equal(t, 10, score, "the game's watch score is the roll")
			require.Len(t, w.steps, 1)
			watched := w.steps[0]
			require.Equal(t, StepWatched, watched.Kind)
			require.Equal(t, member, watched.Seat)
			require.Equal(t, 10, watched.Total)
			require.JSONEq(t, `{"t":10}`, string(watched.Roll))
			if member == "guard-a" {
				require.True(t, watched.RecordOnly, "a guard's watch is told to no one")
				require.Empty(t, watched.Told)
			} else {
				require.False(t, watched.RecordOnly)
				require.Equal(t, []string{member}, watched.Told, "a player's watch is told to the watcher alone")
			}

			err = w.with(chk).watch(context.Background(), member)
			require.ErrorIs(t, err, ErrAlreadyWatching, "the game no longer offers it")
			require.Len(t, chk.log, 1, "the refusal comes before any roll")
		})
	}
}
