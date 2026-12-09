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

// ledger checks, after every verb, that the wallet changes the host sees (the
// Door's charges and the table's payouts) and the coins the table's world holds
// (the guards' purses at the Door, the carry and the open pot) net to zero.
type ledger struct {
	r    *require.Assertions
	door *testDoor
	last int
}

func newLedger(r *require.Assertions, door *testDoor, d tableplay.SittingData) *ledger {
	return &ledger{r: r, door: door, last: door.world(d)}
}

func (l *ledger) check(d tableplay.SittingData, wallets []tableplay.WalletChange, what string) {
	moved := l.door.with(wallets)
	now := l.door.world(d)
	l.r.Equal(0, l.door.net(moved)+now-l.last, what)
	l.last = now
}

func (s *ConservationSuite) run(settings tableplay.Settings, ana func(*ledger, tableplay.SittingData) tableplay.SittingData, guards []rollCall) tableplay.SittingData {
	r := s.Require()
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	r.NoError(err)
	// the guards' purses are the Door's, from the settings: coins appear once,
	// here, so the ledger starts from what the Door holds.
	door := doorFor(out.Data, map[string]int{"ana": 100})
	l := newLedger(r, door, out.Data)
	data := out.Data
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana"})
	r.NoError(err)
	l.check(sat.Data, sat.Wallets, "sit")
	data = sat.Data

	roller := newRoller(s.T(), guards...)
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	r.NoError(err)
	l.check(dealt.Data, dealt.Wallets, "deal")
	roller.assertDone()
	return ana(l, dealt.Data)
}

func rollAndKeepAll(s *ConservationSuite, faces ...int) func(*ledger, tableplay.SittingData) tableplay.SittingData {
	return func(l *ledger, data tableplay.SittingData) tableplay.SittingData {
		r := s.Require()
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, faces, nil})})
		r.NoError(err)
		l.check(rolled.Data, rolled.Wallets, "roll")
		rolled.Data = showIt(s.T(), rolled.Data, "ana")
		kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, l.door, nil), Data: rolled.Data, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T())})
		r.NoError(err)
		l.check(kept.Data, kept.Wallets, "keep")
		r.Nil(mustView(kept.Data).Hand)
		return kept.Data
	}
}

func (s *ConservationSuite) TestCoinsAreConserved() {
	s.Run("ana wins", func() {
		s.run(messHall(), rollAndKeepAll(s, 3, 3, 3, 1, 1), join(guardAFour(), guardBFour()))
	})
	s.Run("ana leaves mid hand", func() {
		s.run(messHall(), func(l *ledger, data tableplay.SittingData) tableplay.SittingData {
			out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, l.door, nil), Data: data, Member: "ana", Roller: newRoller(s.T())})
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
		s.Equal(1, mustView(out).Carry)
	})
}

// Every table tool conserves coins: after each one, the wallet changes it
// reports plus the change in purses, carry and the open pot is zero, and a
// guard who is unseated keeps its purse on the record.
func (s *ConservationSuite) TestCoinsAreConservedByEveryTool() {
	r := s.Require()
	data := newTable(s.T(), messHall(), "ana", "bo")
	door := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: threes{},
	})
	r.NoError(err)
	door.charges = nil // the deal's stakes are the baseline: they are in the pot
	l := newLedger(r, door, dealt.Data)
	d := dealt.Data

	fineToPot, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: d, Member: "ana", Amount: 7, To: tableplay.ToPot, Host: tableplay.HostOf(nil, door, nil)})
	r.NoError(err)
	l.check(fineToPot.Data, fineToPot.Wallets, "fine into the pot")
	d = fineToPot.Data

	fineToGuard, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: d, Member: "bo", Amount: 9, To: "guard-b", Host: tableplay.HostOf(nil, door, nil)})
	r.NoError(err)
	l.check(fineToGuard.Data, fineToGuard.Wallets, "fine to a guard")
	d = fineToGuard.Data

	fineFromGuard, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: d, Member: "guard-a", Amount: 11, To: "ana", Host: tableplay.HostOf(nil, door, nil)})
	r.NoError(err)
	l.check(fineFromGuard.Data, fineFromGuard.Wallets, "fine from a guard")
	d = fineFromGuard.Data

	award, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, door, nil), Data: d, Member: "bo", Amount: 13})
	r.NoError(err)
	l.check(award.Data, award.Wallets, "award")
	d = award.Data

	fold, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, door, nil), Data: d, Member: "bo", Roller: threes{}})
	r.NoError(err)
	l.check(fold.Data, fold.Wallets, "fold")
	d = fold.Data

	unseat, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, door, nil), Data: d, Member: "guard-a", Roller: threes{}})
	r.NoError(err)
	l.check(unseat.Data, unseat.Wallets, "unseat a guard")
	r.Empty(unseat.Wallets, "a guard who leaves pays nothing back: its purse is the host's")
	d = unseat.Data

	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, door, nil), Data: d})
	r.NoError(err)
	l.check(called.Data, called.Wallets, "call off")
	r.Nil(mustView(called.Data).Hand)
	d = called.Data

	for name, step := range map[string]func() (tableplay.SittingData, []tableplay.WalletChange){
		"bar": func() (tableplay.SittingData, []tableplay.WalletChange) {
			o, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "cy"})
			r.NoError(err)
			return o.Data, o.Wallets
		},
		"close": func() (tableplay.SittingData, []tableplay.WalletChange) {
			o, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d})
			r.NoError(err)
			return o.Data, o.Wallets
		},
	} {
		after, moved := step()
		l.check(after, moved, name)
	}
}

// A seat that sits a hand out, or folds at its turn, moves no coin it should
// not: wallets, purses, carry and pot net to zero through the deal and the
// settle that follows.
func (s *ConservationSuite) TestCoinsAreConservedWhenASeatCannotAct() {
	for name, at := range map[string]tableplay.Moment{
		"sits the hand out": tableplay.MomentDealing,
		"folds at the deal": tableplay.MomentDealt,
		"folds at his turn": tableplay.MomentTurn,
	} {
		s.Run(name, func() {
			r := s.Require()
			out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: messHall(), Host: anyHost})
			r.NoError(err)
			door := doorFor(out.Data, map[string]int{"ana": 1000})
			l := newLedger(r, door, out.Data)
			sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana"})
			r.NoError(err)
			l.check(sat.Data, sat.Wallets, "sit")
			dealt, err := playedDeal(ctx(), &tableplay.DealInput{
				Data: sat.Data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), door, nil), Roller: threes{},
				Teller: &cannotTeller{at: map[tableplay.Moment]bool{at: true}},
			})
			r.NoError(err)
			l.check(dealt.Data, dealt.Wallets, "deal")
			folded, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, door, nil), Data: dealt.Data, Member: "ana", Roller: threes{}})
			r.NoError(err)
			l.check(folded.Data, folded.Wallets, "ana folds and the hand settles")
			next, err := playedDeal(ctx(), &tableplay.DealInput{
				Data: folded.Data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), door, nil), Roller: threes{}, Teller: &cannotTeller{},
			})
			r.NoError(err)
			l.check(next.Data, next.Wallets, "the next deal, able again")
		})
	}
}
