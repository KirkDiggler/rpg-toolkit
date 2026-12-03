// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestCoinsAreConserved: whatever a settle pays plus what it carries is the
// pot, and nothing else moves coins (R6).
func TestCoinsAreConserved(t *testing.T) {
	cases := []struct {
		name  string
		carry int
		stake int
		faces map[core.EntityID]int // a seat absent from the map folds
		low   bool
	}{
		{"low wins", 0, 1, map[core.EntityID]int{ana: 5, bo: 2}, true},
		{"high wins", 0, 1, map[core.EntityID]int{ana: 5, bo: 2}, false},
		{"one seat left", 1, 2, map[core.EntityID]int{ana: 5}, true},
		{"three-way tie on 7", 1, 2, map[core.EntityID]int{ana: 3, bo: 3, cy: 3}, true},
		{"two-way tie on 5", 2, 1, map[core.EntityID]int{ana: 6, bo: 6, cy: 4}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl, err := tablegame.LoadTable(tablegame.TableData{
				Seats: []core.EntityID{ana, bo, cy}, Button: ana, Carry: tc.carry,
			}, oneDie(tc.low))
			require.NoError(t, err)
			opened := open(t, tbl, tc.stake, ana, bo, cy)
			require.Equal(t, tc.stake*3+tc.carry, opened.Pot)
			for _, s := range []core.EntityID{ana, bo, cy} {
				if f, ok := tc.faces[s]; ok {
					playOneDie(t, tbl, s, f)
				} else {
					_, err := tbl.Fold(&tablegame.FoldInput{Seat: s})
					require.NoError(t, err)
				}
			}
			out := settle(t, tbl)
			paid := 0
			for _, p := range out.Payouts {
				paid += p.Amount
			}
			require.Equal(t, opened.Pot, paid+out.Carry)
			c, err := tbl.Carry()
			require.NoError(t, err)
			require.Equal(t, out.Carry, c)
		})
	}
}
