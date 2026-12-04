// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tablegame_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

func TestRoundTrip(t *testing.T) {
	empty := newTable(t, ladysFavor())
	raw, err := json.Marshal(empty.ToData())
	require.NoError(t, err)
	require.JSONEq(t, "{}", string(raw))
	require.Equal(t, "{}", string(raw))

	tbl := newTable(t, ladysFavor(), ana, bo, cy)
	open(t, tbl, 2, ana, bo, cy)
	roll(t, tbl, ana, 3, 3, 5, 2, 6)
	keep(t, tbl, ana, 0, 1)
	roll(t, tbl, ana, 1, 4, 6)

	raw, err = json.Marshal(tbl.ToData())
	require.NoError(t, err)
	var data tablegame.TableData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := tablegame.LoadTable(data, ladysFavor())
	require.NoError(t, err)
	require.Equal(t, tbl.ToData(), loaded.ToData())

	// and plays on, in step with the original
	for _, tb := range []*tablegame.Table{tbl, loaded} {
		keep(t, tb, ana, 0)
		roll(t, tb, ana, 3, 2)
		out := keep(t, tb, ana, 0, 1)
		require.True(t, out.Done)
		require.Equal(t, 3, out.Total)
	}
	require.Equal(t, tbl.ToData(), loaded.ToData())

	// between hands, with a carry
	tbl2 := newTable(t, ladysFavor(), ana, bo)
	open(t, tbl2, 1, ana, bo)
	_, err = tbl2.Fold(&tablegame.FoldInput{Seat: ana})
	require.NoError(t, err)
	_, err = tbl2.Fold(&tablegame.FoldInput{Seat: bo})
	require.NoError(t, err)
	d2 := tbl2.ToData()
	require.Equal(t, 2, d2.Carry)
	require.Nil(t, d2.Hand)
	again, err := tablegame.LoadTable(d2, ladysFavor())
	require.NoError(t, err)
	require.Equal(t, d2, again.ToData())
}

func TestLoadTableRejects(t *testing.T) {
	mid := func() tablegame.TableData {
		return tablegame.TableData{
			Seats: []core.EntityID{ana, bo, cy}, Button: ana, Carry: 0,
			Hand: &tablegame.HandData{Stake: 2, Pot: 6, Active: 0, Seats: []tablegame.HandSeatData{
				{Seat: ana, Kept: []int{3, 3}, Rolled: []int{1, 4, 6}},
				{Seat: bo},
				{Seat: cy},
			}},
		}
	}
	ready := func() tablegame.TableData {
		return tablegame.TableData{
			Seats: []core.EntityID{ana, bo}, Button: ana,
			Hand: &tablegame.HandData{Stake: 2, Pot: 4, Active: -1, Seats: []tablegame.HandSeatData{
				{Seat: ana, Kept: []int{1, 1, 1, 1, 1}},
				{Seat: bo, Kept: []int{2, 2, 2, 2, 2}},
			}},
		}
	}
	_, err := tablegame.LoadTable(mid(), ladysFavor())
	require.NoError(t, err)
	_, err = tablegame.LoadTable(ready(), ladysFavor())
	require.NoError(t, err)

	cases := []struct {
		name string
		mut  func() tablegame.TableData
	}{
		{"zero seat", func() tablegame.TableData { d := mid(); d.Seats[2] = ""; return d }},
		{"duplicate seat", func() tablegame.TableData { d := mid(); d.Seats[2] = ana; return d }},
		{"button not seated", func() tablegame.TableData { d := mid(); d.Button = di; return d }},
		{"zero button with seats", func() tablegame.TableData { d := mid(); d.Button = ""; return d }},
		{"button at an empty table", func() tablegame.TableData { return tablegame.TableData{Button: ana} }},
		{"negative carry", func() tablegame.TableData { d := mid(); d.Carry = -1; return d }},
		{"carry while a hand is open", func() tablegame.TableData { d := mid(); d.Carry = 1; return d }},
		{"stake 0", func() tablegame.TableData { d := mid(); d.Hand.Stake = 0; return d }},
		{"pot below zero, since a take may leave a pot below the stake but never below zero", func() tablegame.TableData { d := mid(); d.Hand.Pot = -1; return d }},
		{"dealt seat is the zero ID", func() tablegame.TableData { d := mid(); d.Hand.Dealt = []core.EntityID{ana, bo, ""}; return d }},
		{"dealt seat is repeated", func() tablegame.TableData { d := mid(); d.Hand.Dealt = []core.EntityID{ana, bo, bo}; return d }},
		{"a seat still in was not dealt in", func() tablegame.TableData { d := mid(); d.Hand.Dealt = []core.EntityID{ana, bo}; return d }},
		{"hand with no seats", func() tablegame.TableData { d := mid(); d.Hand.Seats = nil; d.Hand.Active = -1; return d }},
		{"hand seat not seated", func() tablegame.TableData { d := mid(); d.Hand.Seats[2].Seat = di; return d }},
		{"hand seat repeated", func() tablegame.TableData { d := mid(); d.Hand.Seats[2].Seat = bo; return d }},
		{"active below -1", func() tablegame.TableData { d := mid(); d.Hand.Active = -2; return d }},
		{"active past the seats", func() tablegame.TableData { d := mid(); d.Hand.Active = 3; return d }},
		{"kept face 0", func() tablegame.TableData { d := mid(); d.Hand.Seats[0].Kept[0] = 0; return d }},
		{"kept face 7", func() tablegame.TableData { d := mid(); d.Hand.Seats[0].Kept[0] = 7; return d }},
		{"rolled face 7", func() tablegame.TableData { d := mid(); d.Hand.Seats[0].Rolled[0] = 7; return d }},
		{"more kept than dice", func() tablegame.TableData {
			d := mid()
			d.Hand.Seats[1].Kept = []int{1, 1, 1, 1, 1, 1}
			return d
		}},
		{"faces showing do not fill the dice", func() tablegame.TableData {
			d := mid()
			d.Hand.Seats[0].Rolled = []int{1, 4}
			return d
		}},
		{"faces showing on a seat that is not active", func() tablegame.TableData {
			d := mid()
			d.Hand.Seats[1].Rolled = []int{1, 2, 3, 4, 5}
			return d
		}},
		{"no active seat while not ready", func() tablegame.TableData { d := mid(); d.Hand.Active = -1; return d }},
		{"active seat while ready", func() tablegame.TableData { d := ready(); d.Hand.Active = 0; return d }},
		{"active seat is done", func() tablegame.TableData {
			d := mid()
			d.Hand.Seats[0] = tablegame.HandSeatData{Seat: ana, Kept: []int{1, 1, 1, 1, 1}}
			return d
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl, err := tablegame.LoadTable(tc.mut(), ladysFavor())
			require.ErrorIs(t, err, tablegame.ErrInvalidData)
			require.Nil(t, tbl)
		})
	}

	t.Run("bad rules", func(t *testing.T) {
		r := ladysFavor()
		r.Dice = 0
		_, err := tablegame.LoadTable(mid(), r)
		require.ErrorIs(t, err, tablegame.ErrBadRules)
	})
}
