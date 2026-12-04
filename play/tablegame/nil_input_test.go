// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// TestNilInputs: every function that takes an Input guards nil first (R3).
func TestNilInputs(t *testing.T) {
	tbl := newTable(t, ladysFavor(), ana, bo)
	before := tbl.ToData()
	cases := []struct {
		name string
		call func() error
	}{
		{"New", func() error { _, e := tablegame.New(nil); return e }},
		{"Sit", func() error { _, e := tbl.Sit(nil); return e }},
		{"Leave", func() error { _, e := tbl.Leave(nil); return e }},
		{"OpenHand", func() error { _, e := tbl.OpenHand(nil); return e }},
		{"Roll", func() error { _, e := tbl.Roll(nil); return e }},
		{"Keep", func() error { _, e := tbl.Keep(nil); return e }},
		{"SetFace", func() error { _, e := tbl.SetFace(nil); return e }},
		{"Fold", func() error { _, e := tbl.Fold(nil); return e }},
		{"Settle", func() error { _, e := tbl.Settle(nil); return e }},
		{"AddToPot", func() error { _, e := tbl.AddToPot(nil); return e }},
		{"TakeFromPot", func() error { _, e := tbl.TakeFromPot(nil); return e }},
		{"CallOff", func() error { _, e := tbl.CallOff(nil); return e }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call(), tablegame.ErrNilInput)
		})
	}
	require.Equal(t, before, tbl.ToData())
}
