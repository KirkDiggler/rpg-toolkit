// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FromSuite holds what a held status came from (rpg-project#1932): any
// giving may record it under status.FromHole, it is saved with the status,
// and the view and the rows carry it.
type FromSuite struct {
	suite.Suite
}

func TestFromSuite(t *testing.T) { suite.Run(t, new(FromSuite)) }

var blessSpell = &core.Ref{Module: "dnd5e", Type: "spells", ID: "bless"}

// given is blessed given from blessSpell, as it is saved.
func (s *FromSuite) given() status.Data {
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: "blessed", With: map[string]any{
		status.GiverHole: "kathy", status.FromHole: blessSpell.String(),
	}})
	s.Require().NoError(err)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	return data
}

func (s *FromSuite) TestItIsSavedAndReadBack() {
	from, recorded, err := status.FromOf(s.given())
	s.Require().NoError(err)
	s.True(recorded)
	s.Equal(blessSpell, from)
}

func (s *FromSuite) TestItSurvivesALoad() {
	held, err := status.RulebookGame().LoadHeld([]status.Data{s.given()})
	s.Require().NoError(err)
	rows := status.View(held)
	s.Require().Len(rows, 1)
	s.Equal(blessSpell, rows[0].From)
	s.Equal("kathy", rows[0].Giver)
}

func (s *FromSuite) TestTheRowsCarryIt() {
	held, err := status.RulebookGame().LoadHeld([]status.Data{s.given()})
	s.Require().NoError(err)
	rows := status.Rows("alice", held, []status.Answer{{Status: "blessed", State: effects.Applies}})
	s.Require().Len(rows, 1)
	s.Equal(blessSpell, rows[0].From)
}

func (s *FromSuite) TestNoneRecordedIsNil() {
	from, recorded, err := status.FromOf(status.Data{ID: "dodging"})
	s.Require().NoError(err)
	s.False(recorded)
	s.Nil(from)
}

func (s *FromSuite) TestAGivingFromSomethingThatIsNotARefIsRefused() {
	for _, bad := range []any{"bless", 7} {
		_, err := status.RulebookGame().Give(&status.GiveInput{ID: "dodging", With: map[string]any{status.FromHole: bad}})
		s.Error(err, "%v", bad)
	}
}
