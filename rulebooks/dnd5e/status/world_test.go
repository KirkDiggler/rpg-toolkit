// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WorldSuite holds a world's list of statuses (rpg-project#1932): handed
// in on every verb, never saved, each entry compiled the first time it is
// asked for, its ids kept apart from a site's and the rulebook's by
// status.WorldPrefix.
type WorldSuite struct {
	suite.Suite
}

func TestWorldSuite(t *testing.T) { suite.Run(t, new(WorldSuite)) }

const (
	worldFeasted = `{"name":"Feasted","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"stacks"}`
	worldSong    = `{"name":"Song","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"one_at_a_time":"music"}],"again":"refused"}`
	worldKept    = `{"name":"Prayer","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	worldBroken  = `{"name":"Broken","changes":[{"fly":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

// list is a world's list with the entries above.
func list() map[string]json.RawMessage {
	return map[string]json.RawMessage{
		"world:feasted": json.RawMessage(worldFeasted),
		"world:song":    json.RawMessage(worldSong),
		"world:prayer":  json.RawMessage(worldKept),
		"world:broken":  json.RawMessage(worldBroken),
	}
}

func (s *WorldSuite) game() *status.Game {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: list()})
	s.Require().NoError(err)
	return g
}

func (s *WorldSuite) TestAWorldStatusIsGivenSavedAndLoaded() {
	g := s.game()
	out, err := g.Give(&status.GiveInput{ID: "world:feasted"})
	s.Require().NoError(err)
	s.Equal("Feasted", out.Status.Title)
	s.Equal(effects.Stack, out.Status.Again, "a world entry says any of the four")
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	held, err := s.game().LoadHeld([]status.Data{data})
	s.Require().NoError(err)
	s.Len(held, 1)
}

func (s *WorldSuite) TestAnEntryThatDoesNotCompileFailsOnlyItsOwnGiving() {
	g := s.game()
	s.True(g.Has("world:broken"), "it is on the list")
	_, err := g.Give(&status.GiveInput{ID: "world:broken"})
	s.Require().Error(err)
	s.Contains(err.Error(), `world status "world:broken"`)
	_, err = g.Give(&status.GiveInput{ID: "world:feasted"})
	s.NoError(err, "the rest of the list plays")
}

func (s *WorldSuite) TestAKeptEntryCarriesItsRecord() {
	g := s.game()
	record, ok := g.KeptRecordOf("world:prayer")
	s.True(ok)
	s.Equal("world:prayer-kept", record)
	_, err := g.Give(&status.GiveInput{ID: record, With: map[string]any{status.LinkHole: "l1", status.GiverHole: "kathy"}})
	s.NoError(err)
}

func (s *WorldSuite) TestAGroupIsFoundBeforeItsEntryIsAskedFor() {
	g := s.game()
	s.True(g.Has(status.GroupPrefix+"music"), "a saved group record loads in a later verb, before its status is given")
	s.True(g.Has("world:song"))
}

func (s *WorldSuite) TestARefusedEntryIsRefusedInWords() {
	words, refused, err := s.game().RefusesGiving([]status.Data{{ID: "world:song"}}, "world:song")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already holding Song", words)
}

func (s *WorldSuite) TestAWorldIDMustCarryThePrefix() {
	_, err := status.NewGame(&status.GameInput{World: map[string]json.RawMessage{"feasted": json.RawMessage(worldFeasted)}})
	s.Require().Error(err)
	s.Contains(err.Error(), status.WorldPrefix)
}

func (s *WorldSuite) TestASiteIDMayNotCarryThePrefix() {
	_, err := status.RulebookGame().WithSite(map[string]json.RawMessage{"world:feasted": json.RawMessage(`{}`)})
	s.Require().Error(err)
	s.Contains(err.Error(), "only a world's list may use")
}

func (s *WorldSuite) TestARulebookNameMayNotCarryThePrefix() {
	_, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{{Name: "world:x"}}})
	s.Require().Error(err)
	s.Contains(err.Error(), "only a world's list may use")
}

// A held status whose entry has gone from the list fails closed, as a held
// status the game does not have does: the load is refused, wrapping
// ErrNotInGame.
func (s *WorldSuite) TestAHeldStatusGoneFromTheListFailsClosed() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	_, err = g.LoadHeld([]status.Data{{ID: "world:feasted"}})
	s.Require().Error(err)
	s.True(errors.Is(err, status.ErrNotInGame))
	s.Equal(`status: held status 0 ("world:feasted") does not load: status: a held status is not the game's: no status called "world:feasted" on the world's list`, err.Error())
}

// The launch check reads a site against the rulebook and the world: a site
// status that applies a world status is read against the list.
func (s *WorldSuite) TestTheLaunchCheckReadsTheSiteAgainstTheWorld() {
	site := map[string]json.RawMessage{"feast": json.RawMessage(
		`{"again":"replace","effects":[{"name":"eat","on":["taken"],"do":[{"kind":"apply","status":"world:feasted","to":"holder"}]}]}`)}
	without, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.NotEmpty(without.Check())
	with, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site, World: list()})
	s.Require().NoError(err)
	s.Empty(with.Check())
}

func (s *WorldSuite) TestCheckWorld() {
	s.Empty(status.CheckWorld(list(), "world:feasted"))
	s.Empty(status.CheckWorld(list(), "world:prayer"), "its kept record is checked beside it")
	s.NotEmpty(status.CheckWorld(list(), "world:broken"))
	s.NotEmpty(status.CheckWorld(list(), "world:none"))
	s.NotEmpty(status.CheckWorld(list(), "feasted"))
}
