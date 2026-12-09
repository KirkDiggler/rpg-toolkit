// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type DealSuite struct{ suite.Suite }

func TestDealSuite(t *testing.T) { suite.Run(t, new(DealSuite)) }

func handMembers(v tableplay.View) []string {
	var out []string
	for _, hs := range v.Hand.Seats {
		out = append(out, hs.Member)
	}
	return out
}

func (s *DealSuite) TestDealGuardsPlayOn() {
	_, out, door := dealtAnaDoor(s.T())
	assertSteps(s.Require(), out.Steps, fullDealWants())

	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
	s.Equal(map[string]int{"guard-a": 280, "guard-b": 280}, door.purses)

	dealt := out.Steps[0].View
	s.Require().NotNil(dealt.Hand)
	s.Equal(60, dealt.Hand.Pot)
	s.Equal("guard-a", dealt.Hand.Active)
	s.Equal(280, dealt.Seats[0].Purse)
	s.Equal(280, dealt.Seats[1].Purse)
	s.Equal("guard-a", out.Steps[1].View.Hand.Active)

	last := out.Steps[len(out.Steps)-1].View
	s.Equal("ana", last.Hand.Active)
	s.Equal(20, last.Stake)

	// a step's view is the table after the leaf call that produced it.
	s.Equal([]int{3, 3, 5, 2, 6}, out.Steps[2].View.Hand.Seats[0].Rolled)
	s.Nil(out.Steps[3].View.Hand.Seats[0].Rolled, "the cupped step hides the faces from the table")
	s.Equal([]int{3, 3, 5, 2, 6}, out.Steps[4].View.Hand.Seats[0].Rolled, "the shown step lifts the cup")
	s.Nil(out.Steps[5].View.Hand.Seats[0].Rolled)
	s.Equal([]int{3, 3}, out.Steps[5].View.Hand.Seats[0].Kept)
	s.Equal(out.Steps[len(out.Steps)-2].View, out.Steps[len(out.Steps)-1].View, "kept and turn share a view")
}

func (s *DealSuite) TestStepViewsShareNoSlice() {
	_, out := dealtAna(s.T())
	a := out.Steps[len(out.Steps)-2].View // kept (done)
	b := out.Steps[len(out.Steps)-1].View // turn
	s.Require().Equal(a, b)
	a.Hand.Seats[0].Kept[0] = 99
	a.Seats[0].Member = "mutated"
	s.NotEqual(a, b)
	s.Equal("guard-a", b.Seats[0].Member)
}

func (s *DealSuite) TestDealSkipsAGuardWhoCannotCover() {
	settings := messHall()
	settings.Seats[1].Purse = currency.FromSilver(1)
	data := newTable(s.T(), settings, "ana")
	roller := newRoller(s.T(), guardAFour()...)
	door := doorFor(data, map[string]int{"ana": 100})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	roller.assertDone()

	w := []want{
		{kind: tableplay.StepDealt, seat: "ana", amount: 40},
		{kind: tableplay.StepTurn, seat: "guard-a"},
	}
	w = append(w, guardAWants()...)
	w = append(w, want{kind: tableplay.StepTurn, seat: "ana"})
	assertSteps(s.Require(), out.Steps, w)
	s.Equal([]string{"guard-a", "ana"}, handMembers(out.Steps[len(out.Steps)-1].View))
	s.Equal(map[string]int{"guard-a": 280, "guard-b": 10}, door.purses)
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
}

func (s *DealSuite) TestDealSkipsAPlayerWhoCannotCover() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	door := doorFor(data, map[string]int{"ana": 100, "bo": 5})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(out.Steps[0].View))
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
}

func (s *DealSuite) TestDealSkipsAPlayerSittingOut() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	sat, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: true})
	s.Require().NoError(err)
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	door := doorFor(sat.Data, map[string]int{"ana": 100, "bo": 100})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: sat.Data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(out.Steps[0].View))
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
}

func (s *DealSuite) TestDealIgnoresWalletsOfStrangersAndGuards() {
	data := newTable(s.T(), messHall(), "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	door := doorFor(data, map[string]int{"ana": 100, "zed": -5, "guard-a": 1})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
	s.Equal(280, door.purses["guard-a"])
}

func (s *DealSuite) TestDealRefuses() {
	data := newTable(s.T(), messHall(), "ana")
	open, _ := dealtAna(s.T())

	sitOut, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: true})
	s.Require().NoError(err)

	broke := messHall()
	broke.Seats = []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.FromCopper(0)}}
	alone := newTable(s.T(), broke, "ana")

	boom := errors.New("boom")
	cases := []struct {
		name string
		in   tableplay.DealInput
		is   error
	}{
		{"hand open", tableplay.DealInput{Data: open, Member: "ana", Host: tableplay.HostOf(nil, doorFor(open, map[string]int{"ana": 100}), nil)}, tableplay.ErrHandOpen},
		{"not seated", tableplay.DealInput{Data: data, Member: "zed", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"zed": 100}), nil)}, tableplay.ErrNotSeated},
		{"guard deals", tableplay.DealInput{Data: data, Member: "guard-a", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil)}, tableplay.ErrGuardSeat},
		{"dealer short", tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 19}), nil)}, tableplay.ErrCannotCover},
		{"dealer sitting out", tableplay.DealInput{Data: sitOut.Data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(sitOut.Data, map[string]int{"ana": 100}), nil)}, tableplay.ErrCannotCover},
		{"no wallet entry", tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{}), nil)}, tableplay.ErrCannotCover},
		{"negative wallet", tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": -1}), nil)}, tableplay.ErrCannotCover},
		{"not enough seats", tableplay.DealInput{Data: alone, Member: "ana", Host: tableplay.HostOf(nil, doorFor(alone, map[string]int{"ana": 100}), nil)}, tableplay.ErrNotEnoughSeats},
		{"roller fails", tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: newRoller(s.T(), rollCall{err: boom, count: 5, size: 6})}, boom},
	}
	for _, c := range cases {
		s.Run(c.name, func() {
			in := c.in
			if in.Roller == nil {
				in.Roller = newRoller(s.T())
			}
			out, err := playedDeal(ctx(), &in)
			s.Require().ErrorIs(err, c.is)
			s.Nil(out)
		})
	}
}

// A seat the Door cannot charge (no coins to read, or too few) is left out, as a
// short wallet is: the hand is dealt to the rest, and the Door is asked to pay
// for none of the seats left out.
func (s *DealSuite) TestDealLeavesOutAPlayerTheDoorCannotCharge() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	door := doorFor(data, map[string]int{"ana": 100})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: threes{},
	})
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(mustView(out.Data)))
	s.Contains(door.asks(), "can bo stake coin=20", "bo was asked about")
	s.NotContains(door.asks(), "pay bo stake coin=20", "and not asked to pay")
}

func (s *DealSuite) TestDealerShortIsRefusedBeforeTheCount() {
	broke := messHall()
	broke.Seats = []tableplay.GuardSeat{{Member: "guard-a", Purse: currency.FromCopper(0)}}
	data := newTable(s.T(), broke, "ana")
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 1}), nil), Roller: newRoller(s.T()),
	})
	s.Require().ErrorIs(err, tableplay.ErrCannotCover)
	s.NotErrorIs(err, tableplay.ErrNotEnoughSeats)
}

func (s *DealSuite) TestDealTakesAPlayerWhoseCoinsExactlyEqualTheStake() {
	data := newTable(s.T(), messHall(), "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	door := doorFor(data, map[string]int{"ana": 20})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -20}}, door.with(out.Wallets))
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(out.Steps[0].View))
}

func (s *DealSuite) TestDealTakesAGuardWhosePurseExactlyEqualsTheStake() {
	settings := messHall()
	settings.Seats[1].Purse = currency.FromCopper(20)
	data := newTable(s.T(), settings, "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	door := doorFor(data, map[string]int{"ana": 100})
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: roller,
	})
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(out.Steps[0].View))
	s.Equal(0, door.purses["guard-b"])
}

// A wallet the Door cannot read is a seat it cannot charge: left out, never an
// error, even for a seat that is not the dealer.
func (s *DealSuite) TestDealLeavesOutAPlayerWhoseWalletTheDoorCannotRead() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": -1}), nil), Roller: threes{},
	})
	s.Require().NoError(err)
	s.Equal([]string{"guard-a", "guard-b", "ana"}, handMembers(mustView(out.Data)))
}
