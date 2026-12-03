// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type ConservationSuite struct{ suite.Suite }

func TestConservationSuite(t *testing.T) { suite.Run(t, new(ConservationSuite)) }

// coins is every coin the table holds: purses, carry and the open pot.
func coins(d tableplay.SittingData) int {
	n := d.Table.Carry
	for _, p := range d.Purses {
		n += p
	}
	if d.Table.Hand != nil {
		n += d.Table.Hand.Pot
	}
	return n
}

// ledger checks, after every verb, that wallet deltas and the table's coins
// net to zero.
type ledger struct {
	r    *require.Assertions
	last tableplay.SittingData
}

func (l *ledger) check(d tableplay.SittingData, wallets []tableplay.WalletChange, what string) {
	l.r.Equal(0, sum(wallets)+coins(d)-coins(l.last), what)
	l.last = d
}

func (s *ConservationSuite) run(settings tableplay.Settings, ana func(*ledger, tableplay.SittingData) tableplay.SittingData, guards []rollCall) tableplay.SittingData {
	r := s.Require()
	l := &ledger{r: r}
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	r.NoError(err)
	// the guards' purses arrive with the table: coins appear once, here, so the
	// ledger starts from what NewSitting returned.
	l.last = out.Data
	data := out.Data
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Data: data, Member: "ana"})
	r.NoError(err)
	l.check(sat.Data, sat.Wallets, "sit")
	data = sat.Data

	roller := newRoller(s.T(), guards...)
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: roller,
	})
	r.NoError(err)
	l.check(dealt.Data, dealt.Wallets, "deal")
	roller.assertDone()
	return ana(l, dealt.Data)
}

func rollAndKeepAll(s *ConservationSuite, faces ...int) func(*ledger, tableplay.SittingData) tableplay.SittingData {
	return func(l *ledger, data tableplay.SittingData) tableplay.SittingData {
		r := s.Require()
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
			Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, faces, nil}),
		})
		r.NoError(err)
		l.check(rolled.Data, rolled.Wallets, "roll")
		rolled.Data = showIt(s.T(), rolled.Data, "ana")
		kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
			Data: rolled.Data, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T()),
		})
		r.NoError(err)
		l.check(kept.Data, kept.Wallets, "keep")
		r.Nil(kept.Data.Table.Hand)
		return kept.Data
	}
}

func (s *ConservationSuite) TestCoinsAreConserved() {
	s.Run("ana wins", func() {
		s.run(messHall(), rollAndKeepAll(s, 3, 3, 3, 1, 1), join(guardAFour(), guardBFour()))
	})
	s.Run("ana leaves mid hand", func() {
		s.run(messHall(), func(l *ledger, data tableplay.SittingData) tableplay.SittingData {
			out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", Roller: newRoller(s.T())})
			s.Require().NoError(err)
			l.check(out.Data, out.Wallets, "leave")
			return out.Data
		}, join(guardAFour(), guardBFour()))
	})
	s.Run("a guard cannot cover", func() {
		settings := messHall()
		settings.Seats[1].Purse = currency.FromSilver(1)
		s.run(settings, rollAndKeepAll(s, 3, 3, 3, 1, 1), guardAFour())
	})
	s.Run("a tie leaves a carry", func() {
		settings := messHall()
		settings.Stake = currency.FromCopper(1)
		sixes := func(n int) rollCall { return rollCall{n, 6, []int{6, 6, 6, 6, 6}[:n], nil} }
		out := s.run(settings, rollAndKeepAll(s, 3, 3, 3, 3, 3), join(
			[]rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}},
			[]rollCall{sixes(5), sixes(4), sixes(3), sixes(2), sixes(1)},
		))
		s.Equal(1, out.Table.Carry)
	})
}
