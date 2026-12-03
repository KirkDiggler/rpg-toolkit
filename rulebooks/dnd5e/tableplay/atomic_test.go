// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type AtomicSuite struct{ suite.Suite }

func TestAtomicSuite(t *testing.T) { suite.Run(t, new(AtomicSuite)) }

// call runs one verb on data and returns its error.
type call struct {
	name string
	data tableplay.SittingData
	run  func(tableplay.SittingData) error
}

func (s *AtomicSuite) calls() []call {
	t := s.T()
	between := newTable(t, messHall(), "ana", "bo")
	sitOut, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: between, Member: "bo", Out: true})
	s.Require().NoError(err)
	open, _ := dealtAna(t)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: open, Member: "ana", Roller: newRoller(t, rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil}),
	})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")

	show := func(m string, at time.Time) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: d, Member: m, At: at})
			return err
		}
	}
	cupped, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: open, Member: "ana", At: rolledAt, Roller: newRoller(t, rollCall{5, 6, []int{1, 2, 3, 4, 5}, nil}),
	})
	s.Require().NoError(err)
	beated := cupped
	beated.Data.Settings.Game.RollBeatSeconds = 3
	sit := func(m string) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Sit(ctx(), &tableplay.SitInput{Data: d, Member: m})
			return err
		}
	}
	leave := func(m string) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: d, Member: m, Roller: newRoller(t)})
			return err
		}
	}
	out := func(m string, v bool) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: d, Member: m, Out: v})
			return err
		}
	}
	deal := func(m string, w map[string]int, r tableplay.Roller) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: d, Member: m, Wallets: w, Roller: r})
			return err
		}
	}
	roll := func(m string, r tableplay.Roller) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: d, Member: m, Roller: r})
			return err
		}
	}
	keep := func(m string, picks []int) func(tableplay.SittingData) error {
		return func(d tableplay.SittingData) error {
			_, err := tableplay.Keep(ctx(), &tableplay.KeepInput{Data: d, Member: m, Picks: picks, Roller: newRoller(t)})
			return err
		}
	}
	two := join(guardAFour(), guardBFour())
	return []call{
		{"sit ok", between, sit("cy")},
		{"sit again", between, sit("ana")},
		{"leave ok", sitOut.Data, leave("bo")},
		{"leave guard", between, leave("guard-a")},
		{"leave mid hand", open, leave("ana")},
		{"sit out ok", between, out("ana", true)},
		{"sit out noop", between, out("ana", false)},
		{"sit out guard", between, out("guard-a", true)},
		{"deal ok", sitOut.Data, deal("ana", map[string]int{"ana": 100, "bo": 100}, newRoller(t, two...))},
		{"deal open", open, deal("ana", map[string]int{"ana": 100}, newRoller(t))},
		{"deal short", between, deal("ana", map[string]int{"ana": 1, "bo": 1}, newRoller(t))},
		{"deal roller fails", between, deal("ana", map[string]int{"ana": 100, "bo": 100},
			newRoller(t, rollCall{5, 6, []int{3, 3, 5, 2, 6}, nil}, rollCall{count: 3, size: 6, err: errors.New("boom")}))},
		{"roll ok", open, roll("ana", newRoller(t, rollCall{5, 6, []int{1, 2, 3, 4, 5}, nil}))},
		{"roll twice", rolled.Data, roll("ana", newRoller(t))},
		{"roll guard", open, roll("guard-a", newRoller(t))},
		{"roll under the cup", cupped.Data, roll("ana", newRoller(t))},
		{"keep under the cup", cupped.Data, keep("ana", []int{0, 1, 2, 3, 4})},
		{"show ok", cupped.Data, show("ana", rolledAt)},
		{"show with no cup", open, show("ana", rolledAt)},
		{"show too early", beated.Data, show("ana", rolledAt.Add(time.Second))},
		{"keep ok", rolled.Data, keep("ana", []int{0, 1, 2, 3, 4})},
		{"keep partial", rolled.Data, keep("ana", []int{0})},
		{"keep bad pick", rolled.Data, keep("ana", []int{9})},
		{"keep too few", rolled.Data, keep("ana", nil)},
	}
}

func (s *AtomicSuite) TestVerbsLeaveInputUnchanged() {
	for _, c := range s.calls() {
		s.Run(c.name, func() {
			before := marshal(s.T(), c.data)
			purses := map[string]int{}
			for k, v := range c.data.Purses {
				purses[k] = v
			}
			out := append([]string(nil), c.data.SittingOut...)
			seats := append([]string(nil), seatNames(c.data)...)

			_ = c.run(c.data)

			s.Equal(before, marshal(s.T(), c.data))
			s.Equal(purses, nilToEmpty(c.data.Purses))
			s.Equal(out, nilStrings(c.data.SittingOut))
			s.Equal(seats, seatNames(c.data))
		})
	}
}

func nilToEmpty(m map[string]int) map[string]int {
	if m == nil {
		return map[string]int{}
	}
	return m
}

func nilStrings(v []string) []string { return append([]string(nil), v...) }

func seatNames(d tableplay.SittingData) []string {
	var out []string
	for _, s := range d.Table.Seats {
		out = append(out, string(s))
	}
	return out
}
