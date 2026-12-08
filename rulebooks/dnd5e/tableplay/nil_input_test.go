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
	_, err = tableplay.Leave(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.SitOut(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Deal(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Show(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Keep(ctx(), nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)

	_, err = tableplay.Leave(ctx(), &tableplay.LeaveInput{Door: openDoor(), Data: data, Member: "ana"})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Door: doorFor(data, w)})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Door: openDoor(), Data: data, Member: "ana"})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Keep(ctx(), &tableplay.KeepInput{Door: openDoor(), Data: data, Member: "ana", Picks: []int{0}})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)

	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Door: openDoor(), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Leave(ctx(), &tableplay.LeaveInput{Door: openDoor(), Data: data, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Show(ctx(), &tableplay.ShowInput{Door: openDoor(), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Door: openDoor(), Data: data})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Door: doorFor(data, w), Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Roll(ctx(), &tableplay.RollInput{Door: openDoor(), Data: data, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.Keep(ctx(), &tableplay.KeepInput{Door: openDoor(), Data: data, Picks: []int{0}, Roller: r()})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
}
