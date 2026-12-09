// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// TestACheatMadeIsTheGamesCount: the game counts each seat's cheats this hand
// as its own `<name>-made` score (start 0), for a cheat with a limit and for
// one with none, and the one w.cheat raises it, a guard's and a player's alike.
func TestACheatMadeIsTheGamesCount(t *testing.T) {
	for _, uses := range []int{0, 3} {
		for _, member := range []string{"ana", "guard-a"} {
			t.Run(member, func(t *testing.T) {
				w, _ := cheatInside(t, member, uses)
				made := func(who string) int {
					n, err := w.table.Score("Palm-made", core.EntityID(who))
					require.NoError(t, err, "the game has a score `Palm-made` for %s", who)
					return n
				}
				require.Zero(t, made(member), "none made at the start of the hand")

				require.NoError(t, w.with(&insideChecker{}).cheat(context.Background(), member, 2, 3))
				require.Equal(t, 1, made(member))
				require.NoError(t, w.with(&insideChecker{}).cheat(context.Background(), member, 4, 3))
				require.Equal(t, 2, made(member), "each cheat raises it by one")

				other := "guard-b"
				require.Zero(t, made(other), "a seat that did not cheat has made none")
			})
		}
	}
}
