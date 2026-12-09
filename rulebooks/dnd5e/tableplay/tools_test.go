// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// dealt is a hand of the guards and the given players, dealt by ana, with no
// roll under any cup. The pot is four stakes of 20.
func (s *WatchSuite) dealt(players ...string) tableplay.SittingData {
	data := newTable(s.T(), messHall(), players...)
	wallets := map[string]int{}
	for _, p := range players {
		wallets[p] = 100
	}
	s.door = doorFor(data, wallets)
	out, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, s.door, nil), Roller: threes{}})
	s.Require().NoError(err)
	s.door.charges = nil // the deal's stakes are the baseline: they are in the pot

	return out.Data
}

func (s *WatchSuite) fold(data tableplay.SittingData, member string) (*tableplay.FoldSeatOutput, error) {
	return playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: member, Roller: newRoller(s.T())})
}

func (s *WatchSuite) unseat(data tableplay.SittingData, member string) (*tableplay.UnseatOutput, error) {
	return playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: member, Roller: newRoller(s.T())})
}

func handMembersOf(s *WatchSuite, data tableplay.SittingData) []string {
	view, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	var out []string
	for _, seat := range view.Hand.Seats {
		out = append(out, seat.Member)
	}

	return out
}

func (s *WatchSuite) TestFoldSeatFoldsAGuardFromOutside() {
	data := s.dealt("ana", "bo")
	s.Require().Contains(handMembersOf(s, data), "guard-a", "guard-a is dealt in")

	out, err := s.fold(data, "guard-a")
	s.Require().NoError(err)

	s.Equal([]tableplay.StepKind{tableplay.StepFolded}, kindsOf(out.Steps))
	s.Equal("guard-a", out.Steps[0].Seat)
	s.NotContains(handMembersOf(s, out.Data), "guard-a")
	s.Contains(out.Data.Seats, core.EntityID("guard-a"), "it stays seated")
	view, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(80, view.Hand.Pot, "its stake stays in the pot")
	s.Equal(280, s.door.purses["guard-a"])
}

func (s *WatchSuite) TestUnseatTakesAPlayerOffMidHand() {
	data := s.dealt("ana", "bo")
	out, err := s.unseat(data, "bo")
	s.Require().NoError(err)

	s.Equal([]tableplay.StepKind{tableplay.StepFolded, tableplay.StepLeft}, kindsOf(out.Steps))
	for _, seat := range out.Data.Seats {
		s.NotEqual("bo", string(seat))
	}
	view, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(80, view.Hand.Pot, "his stake stays in the pot")
	s.Empty(out.Wallets)
}

func (s *WatchSuite) TestUnseatAGuardPaysNothingBack() {
	data := s.dealt("ana")
	s.Require().Equal(280, s.door.purses["guard-a"])

	out, err := s.unseat(data, "guard-a")
	s.Require().NoError(err)
	s.Equal([]tableplay.StepKind{tableplay.StepFolded, tableplay.StepLeft, tableplay.StepButton}, kindsOf(out.Steps))
	s.Empty(out.Wallets, "nothing is paid back: the purse is the host's, and stays where it is")
	s.Equal(280, s.door.purses["guard-a"])
	for _, seat := range out.Data.Seats {
		s.NotEqual("guard-a", string(seat))
	}
}

func (s *WatchSuite) TestABarredMemberCannotSit() {
	data := newTable(s.T(), messHall(), "ana")
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err, "an unbarred member sits")
	s.NotNil(sat)

	barred, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err)
	s.Equal([]tableplay.StepKind{tableplay.StepBarred}, kindsOf(barred.Steps))
	s.Equal([]string{"cy"}, barred.Data.Barred)

	out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: barred.Data, Member: "cy"})
	s.Require().ErrorIs(err, tableplay.ErrBarred)
	s.Nil(out)

	again, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: barred.Data, Member: "cy"})
	s.Require().NoError(err)
	s.Empty(again.Steps, "barring a barred member changes nothing")
	s.Equal(barred.Data, again.Data)
}

func (s *WatchSuite) TestBarKeepsTheListSorted() {
	data := newTable(s.T(), messHall(), "ana")
	for _, m := range []string{"zed", "cy", "bo"} {
		out, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: m})
		s.Require().NoError(err)
		data = out.Data
	}
	s.Equal([]string{"bo", "cy", "zed"}, data.Barred)
}

func (s *WatchSuite) TestUnbarLiftsTheBar() {
	data := newTable(s.T(), messHall(), "ana")
	barred, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err)
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: barred.Data, Member: "cy"})
	s.Require().ErrorIs(err, tableplay.ErrBarred, "barred first")

	lifted, err := tableplay.Unbar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: barred.Data, Member: "cy"})
	s.Require().NoError(err)
	s.Equal([]tableplay.StepKind{tableplay.StepUnbarred}, kindsOf(lifted.Steps))
	s.Nil(lifted.Data.Barred)
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: lifted.Data, Member: "cy"})
	s.Require().NoError(err)

	none, err := tableplay.Unbar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: lifted.Data, Member: "cy"})
	s.Require().NoError(err)
	s.Empty(none.Steps, "lifting a bar that is not there changes nothing")
}

func (s *WatchSuite) TestBarDoesNotUnseat() {
	data := newTable(s.T(), messHall(), "ana", "bo")
	out, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	s.Require().NoError(err)
	s.Contains(out.Data.Seats, core.EntityID("bo"), "bo is still seated")
	s.Equal(data.Seats, out.Data.Seats, "the table is untouched")
	s.Equal(data.Button, out.Data.Button, "the table is untouched")
	s.Equal(data.Play, out.Data.Play, "the table is untouched")
}

func (s *WatchSuite) TestAwardPaysFromThePot() {
	data := s.dealt("ana", "bo")

	out, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Amount: 30})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: 30}}, out.Wallets)
	paid := stepOf(out.Steps, tableplay.StepPaid)
	s.Require().NotNil(paid)
	s.Equal(30, paid.Amount)
	s.Equal("ana", paid.Seat)
	view, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(50, view.Hand.Pot)

	guard, err := tableplay.Award(ctx(), &tableplay.AwardInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "guard-b", Amount: 50})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-b", Delta: 50}}, guard.Wallets, "a guard is paid a wallet change, as a player is")
	s.door.apply(guard.Wallets)
	s.Equal(330, s.door.purses["guard-b"])
}

func (s *WatchSuite) TestFineMovesCoinsFromAWalletToAGuardAsAWalletChange() {
	data := s.dealt("ana", "bo")

	out, err := tableplay.Fine(ctx(), &tableplay.FineInput{
		Data: data, Member: "ana", Amount: 10, To: "guard-a", Host: tableplay.HostOf(nil, s.door, nil),
	})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-a", Delta: 10}}, out.Wallets, "the guard is paid a wallet change")
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -10}, {Member: "guard-a", Delta: 10}}, s.door.with(out.Wallets),
		"ana paid through the Door, and the guard was paid by the table")
	s.Equal(290, s.door.purses["guard-a"])
	fined := stepOf(out.Steps, tableplay.StepFined)
	s.Require().NotNil(fined)
	s.Equal("ana", fined.Seat)
	s.Equal(10, fined.Amount)
	s.Equal("guard-a", fined.Payee)

	back, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: out.Data, Member: "guard-a", Amount: 15, To: "bo", Host: tableplay.HostOf(nil, s.door, nil)})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "bo", Delta: 15}}, back.Wallets)
	s.Equal(275, s.door.purses["guard-a"], "a guard pays through the Door, from its purse")
}

func (s *WatchSuite) TestFineIntoThePotGrowsThePot() {
	data := s.dealt("ana", "bo")
	out, err := tableplay.Fine(ctx(), &tableplay.FineInput{
		Data: data, Member: "ana", Amount: 25, To: tableplay.ToPot, Host: tableplay.HostOf(nil, s.door, nil),
	})
	s.Require().NoError(err)
	view, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(105, view.Hand.Pot)
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: -25}}, s.door.with(out.Wallets))
	s.Equal(tableplay.ToPot, stepOf(out.Steps, tableplay.StepFined).Payee)
}

func (s *WatchSuite) TestAFineThatCannotBeCoveredIsRefusedAndChangesNothing() {
	data := s.dealt("ana", "bo")
	before := marshal(s.T(), data)
	out, err := tableplay.Fine(ctx(), &tableplay.FineInput{
		Data: data, Member: "ana", Amount: 101, To: "bo", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil),
	})
	s.Require().ErrorIs(err, tableplay.ErrCannotCover)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))

	exact, err := tableplay.Fine(ctx(), &tableplay.FineInput{
		Data: data, Member: "ana", Amount: 100, To: "bo", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil),
	})
	s.Require().NoError(err, "a fine of exactly what the wallet holds is covered")
	s.NotNil(exact)
}

func (s *WatchSuite) TestCallOffReturnsTheStakesAndKeepsAVoidedResult() {
	data := s.dealt("ana", "bo")
	folded, err := s.fold(data, "bo")
	s.Require().NoError(err, "bo folds first")
	s.NotContains(handMembersOf(s, folded.Data), "bo")

	out, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: folded.Data})
	s.Require().NoError(err)

	s.Equal([]tableplay.WalletChange{
		{Member: "guard-a", Delta: 20}, {Member: "guard-b", Delta: 20}, {Member: "ana", Delta: 20}, {Member: "bo", Delta: 20},
	}, out.Wallets, "every dealt-in seat, a folded seat and the guards included, is returned its stake as a wallet change")
	s.door.apply(out.Wallets)
	s.Equal(map[string]int{"guard-a": 300, "guard-b": 300}, s.door.purses)
	s.Nil(mustView(out.Data).Hand)
	s.Equal(0, mustView(out.Data).Carry)
	s.Equal(1, out.Data.Hands)
	s.Equal([]tableplay.HandResult{{Hand: 1, Pot: 80, Voided: true}}, out.Data.Results)
	s.Equal([]tableplay.StepKind{tableplay.StepCalledOff, tableplay.StepButton}, kindsOf(out.Steps))
	s.Equal(80, out.Steps[0].Amount)
	s.Require().NotNil(out.Steps[0].View.Last)
	s.True(out.Steps[0].View.Last.Voided)
}

func (s *WatchSuite) TestCallOffBetweenHandsIsRefused() {
	data := newTable(s.T(), messHall(), "ana")
	out, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNoHand)
	s.Nil(out)
}

func (s *WatchSuite) TestAClosedTableRefusesSitAndDeal() {
	data := newTable(s.T(), messHall(), "ana")
	_, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err, "an open table seats")
	_, err = playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100}), nil), Roller: threes{}})
	s.Require().NoError(err, "and deals")

	closed, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().NoError(err)
	s.Equal([]tableplay.StepKind{tableplay.StepClosed}, kindsOf(closed.Steps))
	s.True(closed.Data.Closed)
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: closed.Data, Member: "cy"})
	s.Require().ErrorIs(err, tableplay.ErrTableClosed)
	_, err = playedDeal(ctx(), &tableplay.DealInput{Data: closed.Data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(closed.Data, map[string]int{"ana": 100}), nil), Roller: threes{}})
	s.Require().ErrorIs(err, tableplay.ErrTableClosed)

	again, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: closed.Data})
	s.Require().NoError(err)
	s.Empty(again.Steps, "closing a closed table changes nothing")

	reopened, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: closed.Data})
	s.Require().NoError(err)
	s.Equal([]tableplay.StepKind{tableplay.StepReopened}, kindsOf(reopened.Steps))
	s.False(reopened.Data.Closed)
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: reopened.Data, Member: "cy"})
	s.Require().NoError(err)
	none, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: reopened.Data})
	s.Require().NoError(err)
	s.Empty(none.Steps)
}

func (s *WatchSuite) TestCloseIsRefusedWhileAHandIsOpen() {
	data := s.dealt("ana")
	before := marshal(s.T(), data)
	out, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrHandOpen)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))

	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().NoError(err)
	_, err = tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: called.Data})
	s.Require().NoError(err, "once the hand is called off it closes")
}

func (s *WatchSuite) TestToolStateSurvivesARoundTrip() {
	data := newTable(s.T(), messHall(), "ana")
	barred, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	s.Require().NoError(err)
	closed, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: barred.Data})
	s.Require().NoError(err)

	raw, err := json.Marshal(closed.Data)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(closed.Data, back)
	s.Contains(string(raw), `"barred":["cy"]`)
	s.Contains(string(raw), `"closed":true`)

	plain, err := json.Marshal(data)
	s.Require().NoError(err)
	s.NotContains(string(plain), "barred", "an untouched table writes neither key")
	s.NotContains(string(plain), "closed")
}
