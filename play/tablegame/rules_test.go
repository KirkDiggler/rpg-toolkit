// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

func ladysFavor() tablegame.Rules {
	return tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true}
}

// TestRulesValidate: rules are checked by New (design: Rules).
func TestRulesValidate(t *testing.T) {
	bad := func(mut func(*tablegame.Rules)) tablegame.Rules {
		r := ladysFavor()
		mut(&r)
		return r
	}
	cases := []struct {
		name  string
		rules tablegame.Rules
		bad   bool
	}{
		{"lady's favor", ladysFavor(), false},
		{"Dice 0", bad(func(r *tablegame.Rules) { r.Dice = 0 }), true},
		{"Sides 1", bad(func(r *tablegame.Rules) { r.Sides = 1; r.FaceScores = []int{1} }), true},
		{"KeepAtLeast 0", bad(func(r *tablegame.Rules) { r.KeepAtLeast = 0 }), true},
		{"KeepAtLeast > Dice", bad(func(r *tablegame.Rules) { r.KeepAtLeast = 6 }), true},
		{"KeepAtLeast == Dice", bad(func(r *tablegame.Rules) { r.KeepAtLeast = 5 }), false},
		{"too few scores", bad(func(r *tablegame.Rules) { r.FaceScores = []int{1, 2} }), true},
		{"too many scores", bad(func(r *tablegame.Rules) { r.FaceScores = []int{1, 2, 3, 4, 5, 6, 7} }), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl, err := tablegame.New(&tablegame.NewInput{Rules: tc.rules})
			if tc.bad {
				require.ErrorIs(t, err, tablegame.ErrBadRules)
				require.Nil(t, tbl)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, tbl)
		})
	}
}

// TestRulesAreCopied: the table copies FaceScores (design: Rules).
func TestRulesAreCopied(t *testing.T) {
	r := ladysFavor()
	tbl, err := tablegame.New(&tablegame.NewInput{Rules: r})
	require.NoError(t, err)
	r.FaceScores[0] = 99
	got, err := tbl.Rules()
	require.NoError(t, err)
	require.Equal(t, 1, got.FaceScores[0])
	got.FaceScores[1] = 99
	again, err := tbl.Rules()
	require.NoError(t, err)
	require.Equal(t, 2, again.FaceScores[1])
}
