// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type NilInputSuite struct{ suite.Suite }

func TestNilInputSuite(t *testing.T) { suite.Run(t, new(NilInputSuite)) }

func (s *NilInputSuite) TestNilInputs() {
	t := s.T()
	data := newTable(t, messHall(), "ana")
	w := map[string]int{"ana": 100}
	r := func() tableplay.Roller { return newRoller(t) }

	_, err := tableplay.NewSitting(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Sit(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedLeave(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.SitOut(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedDeal(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Show(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedKeep(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)

	_, err = playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana"})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, w), nil)})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana"})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Picks: []int{0}})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)

	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedLeave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedDeal(ctx(), &tableplay.DealInput{Data: data, Host: tableplay.HostOf(nil, doorFor(data, w), nil), Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Picks: []int{0}, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
}
