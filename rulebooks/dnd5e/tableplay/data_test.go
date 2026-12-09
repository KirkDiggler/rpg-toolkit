// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type DataSuite struct{ suite.Suite }

func TestDataSuite(t *testing.T) { suite.Run(t, new(DataSuite)) }

func (s *DataSuite) TestSittingRoundTrip() {
	data, _ := dealtAna(s.T())
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Require().Equal(data, back)

	roll := func(d tableplay.SittingData) *tableplay.RollOutput {
		out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: d, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil})})
		s.Require().NoError(err)
		return out
	}
	s.Equal(roll(data), roll(back))

	// a settled hand carries its result through the same round trip.
	settled := roll(data)
	settled.Data = showIt(s.T(), settled.Data, "ana")
	kept, err := playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: settled.Data, Member: "ana", Picks: []int{0, 1, 2, 3, 4}, Roller: newRoller(s.T())})
	s.Require().NoError(err)
	s.Require().Len(kept.Data.Results, 1)
	rawSettled, err := json.Marshal(kept.Data)
	s.Require().NoError(err)
	var backSettled tableplay.SittingData
	s.Require().NoError(json.Unmarshal(rawSettled, &backSettled))
	s.Equal(kept.Data, backSettled)

	fresh, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: messHall(), Host: anyHost})
	s.Require().NoError(err)
	freshJSON := marshal(s.T(), fresh.Data)
	s.NotContains(freshJSON, "sitting_out")
	s.NotContains(freshJSON, `"hands"`)
}

func (s *DataSuite) TestSettingsRulesKeepTheLeafsKeys() {
	fresh, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: messHall(), Host: anyHost})
	s.Require().NoError(err)
	s.Contains(marshal(s.T(), fresh.Data.Settings.Game.Rules), `"KeepAtLeast":1`)
	s.Contains(marshal(s.T(), fresh.Data.Settings.Stake), `{"copper":20}`)
}

func (s *DataSuite) TestViewOf() {
	data, out, door := dealtAnaDoor(s.T())
	view, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	for i := range view.Seats { // the host fills a guard's Purse on ViewOf
		if view.Seats[i].Guard {
			view.Seats[i].Purse = door.purses[view.Seats[i].Member]
		}
	}
	s.Equal(out.Steps[len(out.Steps)-1].View, view)

	bad := data
	bad.Seats = []core.EntityID{"guard-a", "guard-a"}
	_, err = tableplay.ViewOf(bad, allKinds)
	s.Require().ErrorIs(err, tablegame.ErrInvalidData)
}

func (s *DataSuite) TestViewOfBetweenHands() {
	data := newTable(s.T(), messHall(), "ana")
	view, err := tableplay.ViewOf(data, allKinds)
	s.Require().NoError(err)
	s.Nil(view.Hand)
	s.Equal("mess-hall-table", view.ID)
	s.Equal("The mess hall table", view.Name)
	s.Equal(20, view.Stake)
	s.Equal("guard-a", view.Button)
	s.Equal(messHall().Game, view.Game)
	s.Len(view.Seats, 3)
}
