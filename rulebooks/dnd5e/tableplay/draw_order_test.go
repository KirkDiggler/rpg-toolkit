// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

const goldenDefaultDraws = "testdata/default-hand.draws.json"

// movedRoller is the seeded roller of the golden hand, writing down every draw
// and the move it fell in.
type movedRoller struct {
	inner *seeded
	move  int
	draws []string
	moves []int
}

func (r *movedRoller) RollN(c context.Context, count, size int) ([]int, error) {
	out, err := r.inner.RollN(c, count, size)
	r.draws = append(r.draws, fmt.Sprintf("%d d%d %v", count, size, out))
	r.moves = append(r.moves, r.move)
	return out, err
}

// TestTheDrawsKeepTheirOrderAcrossTheNudges: the golden hand (three guards, one
// player who keeps a die at a time) played with a nudge at each guard's wait and
// no seat acting during one draws the very dice, in the very order, the hand drew
// when a guard's whole go was played inside one move. The expected list is
// testdata/default-hand.draws.json, CAPTURED FROM origin/main (tag
// rulebooks/dnd5e/v0.283.9) by running its playTheFixedHand with a recording
// roller, never from this code. The draws moved into later moves; their order
// did not.
func TestTheDrawsKeepTheirOrderAcrossTheNudges(t *testing.T) {
	raw, err := os.ReadFile(goldenDefaultDraws)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(raw, &want))

	data := newTable(t, threeGuards(), "ana")
	roller := &movedRoller{inner: &seeded{state: 20261205}}
	door := doorFor(data, map[string]int{"ana": 100})
	at := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	nudges := 0
	nudgeAll := func() {
		for {
			member, when, ok := nextNudge(data)
			if !ok {
				return
			}
			roller.move++
			nudges++
			out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: data, Member: member, At: when, Roller: roller, Host: tableplay.HostOf(nil, door, nil)})
			require.NoError(t, err)
			door.apply(out.Wallets)
			data = out.Data
		}
	}

	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", At: at, Host: tableplay.HostOf(nil, door, nil), Roller: roller})
	require.NoError(t, err)
	require.Len(t, roller.draws, 1, "positive first: the deal draws only the first guard's first roll")
	data = dealt.Data
	door.apply(dealt.Wallets)
	nudgeAll()
	for i := 0; i < 5; i++ {
		roller.move++
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller})
		require.NoError(t, err)
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "ana", Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		roller.move++
		kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{Data: shown.Data, Member: "ana", Picks: []int{0}, Host: tableplay.HostOf(nil, door, nil), Roller: roller, At: at})
		require.NoError(t, err)
		data = kept.Data
		door.apply(kept.Wallets)
		nudgeAll()
	}
	require.Equal(t, 1, data.Hands, "the hand settled")

	require.Equal(t, want, roller.draws, "the same draws in the same order as the hand on main")
	spread := map[int]bool{}
	for _, m := range roller.moves {
		spread[m] = true
	}
	require.Greater(t, len(spread), 4, "and they now fall across several moves")
	require.Positive(t, nudges)
}
