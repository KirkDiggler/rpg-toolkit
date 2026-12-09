// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type SittingSuite struct{ suite.Suite }

func TestSittingSuite(t *testing.T) { suite.Run(t, new(SittingSuite)) }

func (s *SittingSuite) TestSit() {
	data := newTable(s.T(), messHall())
	out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, doorFor(data, nil), nil), Data: data, Member: "ana"})
	s.Require().NoError(err)
	s.Equal([]core.EntityID{"guard-a", "guard-b", "ana"}, out.Data.Seats)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepSat, seat: "ana"}})
	s.Nil(out.Wallets)
	seats := out.Steps[0].View.Seats
	s.Require().Len(seats, 3)
	s.Equal(tableplay.SeatView{Member: "ana"}, seats[2])
	s.False(seats[2].Guard)
	s.Equal(0, seats[2].Purse)
	s.Equal(tableplay.SeatView{Member: "guard-a", Guard: true, Purse: 300}, seats[0])

	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana"})
	s.Require().ErrorIs(err, tableplay.ErrAlreadySeated)
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "guard-a"})
	s.Require().ErrorIs(err, tableplay.ErrAlreadySeated)
}

func (s *SittingSuite) TestSitFillsEightSeats() {
	players := []string{"p1", "p2", "p3", "p4", "p5", "p6"}
	data := newTable(s.T(), messHall(), players...)
	s.Len(data.Seats, 8)
	out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "p7"})
	s.Require().ErrorIs(err, tableplay.ErrTableFull)
	s.Nil(out)
}

func (s *SittingSuite) TestSitDuringAnOpenHand() {
	data, _ := dealtAna(s.T())
	out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo"})
	s.Require().NoError(err)
	step := out.Steps[0]
	s.Require().Len(step.View.Seats, 4)
	s.Equal("bo", step.View.Seats[3].Member)
	s.Require().NotNil(step.View.Hand)
	members := []string{}
	for _, hs := range step.View.Hand.Seats {
		members = append(members, hs.Member)
	}
	s.Equal([]string{"guard-a", "guard-b", "ana"}, members)
}

func (s *SittingSuite) TestLeave() {
	data := newTable(s.T(), messHall(), "ana")
	out, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Roller: newRoller(s.T())})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepLeft, seat: "ana"}})
	s.Nil(out.Wallets)
	s.Equal([]core.EntityID{"guard-a", "guard-b"}, out.Data.Seats)

	_, err = playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "guard-a", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "zed", Roller: newRoller(s.T())})
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)
}

func (s *SittingSuite) TestLeaveWhileSittingOut() {
	data := newTable(s.T(), messHall(), "ana")
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: true})
	s.Require().NoError(err)
	s.Equal([]string{"ana"}, out.Data.SittingOut)

	left, err := playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "ana", Roller: newRoller(s.T())})
	s.Require().NoError(err)
	s.Nil(left.Data.SittingOut)
	s.False(containsOut(left.Steps[0].View, "ana"))
}

func containsOut(v tableplay.View, member string) bool {
	for _, sv := range v.Seats {
		if sv.Member == member {
			return true
		}
	}
	return false
}

func (s *SittingSuite) TestSitOut() {
	data := newTable(s.T(), messHall(), "ana", "bo")

	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: true})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepSatOut, seat: "bo"}})
	data = out.Data
	out, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: true})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepSatOut, seat: "ana"}})
	data = out.Data
	s.Equal([]string{"ana", "bo"}, data.SittingOut)
	for _, sv := range out.Steps[0].View.Seats {
		s.Equal(sv.Member == "ana" || sv.Member == "bo", sv.SittingOut, sv.Member)
	}

	out, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: false})
	s.Require().NoError(err)
	assertSteps(s.Require(), out.Steps, []want{{kind: tableplay.StepSatIn, seat: "ana"}})
	s.Equal([]string{"bo"}, out.Data.SittingOut)
	data = out.Data

	same, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: false})
	s.Require().NoError(err)
	s.Nil(same.Steps)
	s.Nil(same.Wallets)
	s.Equal(data, same.Data)

	out, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: false})
	s.Require().NoError(err)
	s.Nil(out.Data.SittingOut)

	_, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "guard-a", Out: true})
	s.Require().ErrorIs(err, tableplay.ErrGuardSeat)
	_, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "zed", Out: true})
	s.Require().ErrorIs(err, tableplay.ErrNotSeated)
}

func (s *SittingSuite) TestSitOutIsKeptSorted() {
	data := newTable(s.T(), messHall(), "ana", "bo", "cy")
	for _, m := range []string{"cy", "ana", "bo"} {
		out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: m, Out: true})
		s.Require().NoError(err)
		data = out.Data
	}
	s.Equal([]string{"ana", "bo", "cy"}, data.SittingOut, fmt.Sprint(data.SittingOut))
}
