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

// worldDrunk is a world entry with an ending, so a gone status's marks can
// be seen kept.
const worldDrunk = `{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`

// drunkSaved is world:drunk given from a game whose list has it, saved
// with a turn spent and a mark.
func (s *WorldSuite) drunkSaved() status.Data {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: map[string]json.RawMessage{"world:drunk": json.RawMessage(worldDrunk)}})
	s.Require().NoError(err)
	out, err := g.Give(&status.GiveInput{ID: "world:drunk", With: map[string]any{status.GiverHole: "bob"}})
	s.Require().NoError(err)
	data, err := status.ToData(out.Status)
	s.Require().NoError(err)
	data.Link = "l1"
	data.Marks = []string{"kept rest"}
	return data
}

// A held world status whose entry is gone from the list loads inert:
// missing is simply missing, and one creature's stale status never refuses
// the verbs that load her.
func (s *WorldSuite) TestAHeldStatusGoneFromTheListLoadsInert() {
	saved := s.drunkSaved()
	saved.Have = map[string]int{"uses": 2} // what an entry's pool had left, kept whatever it was
	empty := status.RulebookGame()
	held, err := empty.LoadHeld([]status.Data{{ID: "dodging"}, saved})
	s.Require().NoError(err, "the holder loads")
	s.Equal([]string{"world:drunk"}, status.Gone(held))
	s.False(status.IsGone(held[0]))
	s.True(status.IsGone(held[1]))
	s.Equal("world:drunk", held[1].Title, "titled by its id")
	s.Empty(held[1].Effects, "it answers nothing and hears nothing")
	s.Empty(held[1].Ends)

	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err, "a reader over her statuses works")
	s.NotNil(read)
	rows := status.View(held)
	s.Require().Len(rows, 2)
	s.True(rows[1].Gone)
	s.Equal(status.GoneDetail, rows[1].Detail)
	s.Empty(rows[1].Does)
	s.False(rows[0].Gone)

	again, err := status.ToData(held[1])
	s.Require().NoError(err)
	s.Equal(saved, again, "saved unchanged")

	_, err = empty.Give(&status.GiveInput{ID: "world:drunk"})
	s.True(errors.Is(err, status.ErrNotInGame), "never refreshed or stacked upon while gone")
}

func (s *WorldSuite) TestTheEntryReturningRevivesIt() {
	saved := s.drunkSaved()
	inert, err := status.RulebookGame().LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	resaved, err := status.ToData(inert[0])
	s.Require().NoError(err)

	back, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: map[string]json.RawMessage{"world:drunk": json.RawMessage(worldDrunk)}})
	s.Require().NoError(err)
	held, err := back.LoadHeld([]status.Data{resaved})
	s.Require().NoError(err)
	s.False(status.IsGone(held[0]))
	s.Equal("Drunk", held[0].Title)
	s.NotEmpty(held[0].Effects)
	s.Equal("l1", held[0].Link)
	s.True(held[0].Marks["kept rest"], "its marks as they were")
}

// Only a world id is let through: a site's or the rulebook's id the game
// does not have is refused as before.
func (s *WorldSuite) TestAnUnknownSiteOrRulebookIDIsStillRefused() {
	_, err := status.RulebookGame().LoadHeld([]status.Data{{ID: "marched-to-the-cells"}})
	s.Require().Error(err)
	s.False(errors.Is(err, status.ErrNotInGame))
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
