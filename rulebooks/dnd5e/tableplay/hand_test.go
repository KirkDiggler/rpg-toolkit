// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type HandSuite struct{ suite.Suite }

func TestHandSuite(t *testing.T) { suite.Run(t, new(HandSuite)) }

func (s *HandSuite) TestLadysFavorHand() {
	data, _, door := dealtAnaDoor(s.T())

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	assertSteps(s.Require(), rolled.Steps, []want{
		{kind: tableplay.StepRolled, seat: "ana", faces: []int{3, 3, 3, 1, 1}},
		{kind: tableplay.StepCupped, seat: "ana"},
	})
	s.Nil(rolled.Wallets)

	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T())})
	s.Require().NoError(err)
	assertSteps(s.Require(), kept.Steps, []want{
		{kind: tableplay.StepKept, seat: "ana", faces: []int{3, 3, 3, 1, 1}, kept: []int{3, 3, 3, 1, 1}, done: true, total: 2},
		{kind: tableplay.StepPaid, seat: "ana", amount: 60},
		{kind: tableplay.StepSettled},
		{kind: tableplay.StepButton, seat: "guard-b"},
	})
	s.Equal([]tableplay.WalletChange{{Member: "ana", Delta: 60}}, kept.Wallets)

	d := kept.Data
	s.Equal(1, d.Hands)
	s.Nil(mustView(d).Hand)
	s.Equal(0, mustView(d).Carry)
	s.Equal(core.EntityID("guard-b"), d.Button)
	s.Equal(map[string]int{"guard-a": 280, "guard-b": 280}, door.purses)

	s.NotNil(kept.Steps[0].View.Hand, "kept is still inside the hand")
	for _, st := range kept.Steps[1:] {
		s.Nil(st.View.Hand, st.Kind)
		s.Equal(1, st.View.Hands, st.Kind)
		s.Equal("guard-b", st.View.Button, st.Kind)
	}
}

func (s *HandSuite) TestGuardWinsAndIsPaidAWalletChange() {
	data, _, door := dealtAnaDoor(s.T())
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{6, 6, 6, 6, 6}, nil})})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T())})
	s.Require().NoError(err)
	s.Equal([]tableplay.WalletChange{{Member: "guard-a", Delta: 60}}, kept.Wallets)
	door.apply(kept.Wallets)
	s.Equal(340, door.purses["guard-a"])
	s.Equal(280, door.purses["guard-b"])
}

func (s *HandSuite) TestRollAndKeepRefuse() {
	between := newTable(s.T(), messHall(), "ana")
	_, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: between, Member: "ana", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNoHand)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: between, Member: "ana", Picks: []int{0}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNoHand)

	data, _ := dealtAna(s.T())
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	s.Require().NoError(err)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: late.Data, Member: "bo", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotYourTurn)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: late.Data, Member: "bo", Picks: []int{0}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotYourTurn)

	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Picks: []int{0}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tablegame.ErrMustRoll)

	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "guard-a", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "guard-a", Picks: []int{0}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "zed", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "zed", Picks: []int{0}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	// a refused second roll rolls nothing: the empty roller fails on any call.
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tablegame.ErrMustKeep)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: []int{5}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tablegame.ErrBadPick)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: []int{}, Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tablegame.ErrKeepTooFew)
}

func (s *HandSuite) TestPlayerKeepsSomeAndRollsAgain() {
	data, _ := dealtAna(s.T())
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 5, 6, 1, 4}, nil})})
	s.Require().NoError(err)
	rolled.Data = showIt(s.T(), rolled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", Picks: []int{0, 3}, Roller: newRoller(s.T())})
	s.Require().NoError(err)
	// a partial keep leaves the turn with ana: no turn step.
	assertSteps(s.Require(), kept.Steps, []want{
		{kind: tableplay.StepKept, seat: "ana", faces: []int{3, 1}, kept: []int{3, 1}, total: 1},
	})
	again := newRoller(s.T(), rollCall{3, 6, []int{2, 2, 2}, nil})
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: kept.Data, Member: "ana", Roller: again})
	s.Require().NoError(err)
	again.assertDone()
}

func (s *HandSuite) TestPlayerLeavesMidHand() {
	data, _, door := dealtAnaDoor(s.T())
	out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T())})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{
		{kind: tableplay.StepFolded, seat: "ana"},
		{kind: tableplay.StepLeft, seat: "ana"},
		{kind: tableplay.StepPaid, seat: "guard-a", amount: 60},
		{kind: tableplay.StepSettled},
		{kind: tableplay.StepButton, seat: "guard-b"},
	})
	s.Equal([]tableplay.WalletChange{{Member: "guard-a", Delta: 60}}, out.Wallets)
	door.apply(out.Wallets)
	s.Equal(map[string]int{"guard-a": 340, "guard-b": 280}, door.purses)
	s.Equal(1, out.Data.Hands)
	s.Equal([]core.EntityID{"guard-a", "guard-b"}, out.Data.Seats)
}

func (s *HandSuite) TestLeaverOffTheTurnLeavesTheHandOn() {
	data, _ := dealtAna(s.T())
	late, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	s.Require().NoError(err)
	out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: late.Data, Member: "bo", Roller: newRoller(s.T())})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepLeft, seat: "bo"}})
	s.NotNil(mustView(out.Data).Hand)
	s.Equal(0, out.Data.Hands)
}

func (s *HandSuite) TestGuardsPlayOnWhenTheTurnPasses() {
	// ana and bo are both in; when ana is done the turn passes to bo and no
	// guard rolls; guards roll only when a guard is active.
	data := newTable(s.T(), messHall(), "ana", "bo")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	dealt, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: roller,
	})
	s.Require().NoError(err)
	last := dealt.Steps[len(dealt.Steps)-1]
	s.Equal(tableplay.StepTurn, last.Kind)
	s.Equal("ana", last.Seat)
}
