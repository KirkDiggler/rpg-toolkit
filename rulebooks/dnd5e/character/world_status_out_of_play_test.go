// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// feastedBlock is the castle's Feasted (the cook's line): two more maximum
// hit points for the run.
const feastedBlock = `{"name":"Feasted","changes":[{"max_hit_points":2}],"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// WorldStatusOutOfPlaySuite is a sheet holding a world status read outside
// a session call (the host's character list, sheet page, equip, in-run
// panel): its held-status view, its limits and its status view read by the
// sheet's one rule, over the game the host set on the sheet.
type WorldStatusOutOfPlaySuite struct {
	suite.Suite
	castle *status.Game
}

func TestWorldStatusOutOfPlaySuite(t *testing.T) { suite.Run(t, new(WorldStatusOutOfPlaySuite)) }

func (s *WorldStatusOutOfPlaySuite) SetupTest() {
	g, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{"feasted": json.RawMessage(feastedBlock)})
	s.Require().NoError(err)
	s.castle = g
}

// feasted is a character holding Feasted, given in the castle's game, read
// over game (none when nil), and its maximum hit points before any status.
func (s *WorldStatusOutOfPlaySuite) feasted(game *status.Game) (*Character, int) {
	c := packOwner(s.T(), events.NewEventBus())
	base := c.maxHitPoints
	given, err := s.castle.Give(&status.GiveInput{ID: "feasted", With: map[string]any{status.GiverHole: "cook-1"}})
	s.Require().NoError(err)
	held, err := status.ToData(given.Status)
	s.Require().NoError(err)
	c.SetStatuses(append(c.Statuses(), held))
	c.ReadStatusesIn(game)
	return c, base
}

// row is the view's row for feasted.
func (s *WorldStatusOutOfPlaySuite) row(rows []status.StatusRow) status.StatusRow {
	for _, r := range rows {
		if *r.Ref == *status.RefOf("feasted") {
			return r
		}
	}
	s.FailNow("no feasted row")
	return status.StatusRow{}
}

// Read with the world's game, the view, the limits and the status view all
// answer for it: its row plays, and its two hit points count.
func (s *WorldStatusOutOfPlaySuite) TestReadWithTheWorldsGameItAnswers() {
	c, base := s.feasted(s.castle)

	view, err := c.HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)
	row := s.row(view.Statuses)
	s.Equal("Feasted", row.Title)
	s.Empty(row.Inert)
	s.Equal("cook-1", row.Giver)
	s.Require().Len(view.Sheet.MaxHitPoints, 1)
	s.Equal(2, view.Sheet.MaxHitPoints[0].Amount)

	limits, err := c.StatusLimits()
	s.Require().NoError(err)
	s.Require().Len(limits.MaxHitPoints, 1)
	s.Equal(2, limits.MaxHitPoints[0].Amount)

	sv, err := c.StatusView(&StatusViewInput{})
	s.Require().NoError(err)
	s.Equal(base+2, sv.View.HitPoints.Maximum)
}

// Read with a game whose list lacks it (the rulebook's alone, or another
// world's), it loads inert as gone from the world's list: its row says so
// and adds nothing, and nothing fails.
func (s *WorldStatusOutOfPlaySuite) TestReadWithAGameLackingItItIsInert() {
	other, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"bulls-strength": json.RawMessage(bullsStrengthBlock)})
	s.Require().NoError(err)
	for name, game := range map[string]*status.Game{"the rulebook's": status.RulebookGame(), "another world's": other} {
		c, base := s.feasted(game)

		view, err := c.HeldStatusView(&HeldStatusViewInput{})
		s.Require().NoError(err, name)
		row := s.row(view.Statuses)
		s.Equal(status.InertGone, row.Inert, name)
		s.Equal("Feasted", row.Title, "%s: an inert row is titled by the name it was last saved under (rpg-project#2073)", name)
		s.Empty(row.Does, name)
		s.Empty(view.Sheet.MaxHitPoints, name)

		limits, err := c.StatusLimits()
		s.Require().NoError(err, name)
		s.Empty(limits.MaxHitPoints, name)

		sv, err := c.StatusView(&StatusViewInput{})
		s.Require().NoError(err, name)
		s.Equal(base, sv.View.HitPoints.Maximum, name)
	}
}

// A character given a world status, saved and loaded again after the
// status left the world's list, still shows it under the name the player
// saw: the title rides the sheet's own save (rpg-project#2073), through
// every copy the sheet makes on the way.
func (s *WorldStatusOutOfPlaySuite) TestASavedSheetKeepsTheNameOfAStatusTheWorldDeleted() {
	c, _ := s.feasted(s.castle)
	saved, err := c.ToData()
	s.Require().NoError(err)
	blob, err := json.Marshal(saved)
	s.Require().NoError(err)

	var data Data
	s.Require().NoError(json.Unmarshal(blob, &data))
	loaded, err := LoadFromData(context.Background(), &data, events.NewEventBus())
	s.Require().NoError(err)
	loaded.ReadStatusesIn(status.RulebookGame())

	view, err := loaded.HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)
	row := s.row(view.Statuses)
	s.Equal(status.InertGone, row.Inert, "control: the world's list no longer has it")
	s.Equal("Feasted", row.Title)
}

// Read with no game set, every read fails closed, naming the status, with
// ErrNotInGame: with no game there is no world's list to say whether
// feasted is a world status or a stale id, so the sheet will not show it
// as nothing. A host that means "this world's list is unknown here, show
// it inert" sets the rulebook's game ([status.RulebookGame]).
func (s *WorldStatusOutOfPlaySuite) TestReadWithNoGameItFailsClosed() {
	c, _ := s.feasted(nil)

	_, err := c.HeldStatusView(&HeldStatusViewInput{})
	s.Require().Error(err)
	s.True(errors.Is(err, status.ErrNotInGame), err.Error())
	s.ErrorContains(err, `"feasted"`)

	_, err = c.StatusLimits()
	s.True(errors.Is(err, status.ErrNotInGame), "limits: %v", err)

	_, err = c.StatusView(&StatusViewInput{})
	s.True(errors.Is(err, status.ErrNotInGame), "status view: %v", err)
}
