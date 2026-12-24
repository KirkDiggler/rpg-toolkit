// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HostSuite is the rulebook's readers for a host: Find, FreeReactions,
// StatusNames, LoadHeld and ReadSheet, over the rulebook and a small site.
type HostSuite struct {
	suite.Suite
	game *status.Game
}

func TestHostSuite(t *testing.T) { suite.Run(t, new(HostSuite)) }

// hostSite is the site's statuses the tests hold, written as Go values.
var hostSite = map[string]status.Status{
	"held": {Title: "Held", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "pinned", On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove}}}}}},
	"bound": {Title: "Bound", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "tied", On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}}}}}},
	"glowing": {Title: "Glowing", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "glow", On: []effects.Subject{status.Appearance}, Do: []status.Do{status.Show{Drawn: "glow"}}}}},
	"warmed-up": {Title: "Warmed up", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "quick", On: []effects.Subject{status.Initiative}, Do: []status.Do{status.Bonus{Amount: 1}}}}},
	"feasted": {Title: "Feasted", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "full", On: []effects.Subject{status.MaxHitPoints}, Do: []status.Do{status.Bonus{Amount: 2}}}}},
	"picky": {Title: "Picky", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "strong start", On: []effects.Subject{status.Initiative},
			When: []effects.When{{status.FacetAbility: {status.Str}}}, Do: []status.Do{status.Bonus{Amount: 1}}}}},
}

func (s *HostSuite) SetupTest() {
	site := map[string]json.RawMessage{}
	for id, st := range hostSite {
		text, err := status.Encode(st)
		s.Require().NoError(err, id)
		site[id] = text
	}
	g, err := status.RulebookGame().WithSite(site)
	s.Require().NoError(err)
	s.Require().Empty(g.Check())
	s.game = g
}

// holding is what a creature holding saved has, loaded.
func (s *HostSuite) holding(saved ...status.Data) status.Held {
	held, err := s.game.LoadHeld(saved)
	s.Require().NoError(err)
	return held
}

func (s *HostSuite) TestFindReturnsTheFirstWithThatID() {
	saved := []status.Data{{ID: "prone"}, {ID: "blessed", Link: "cast#1"}, {ID: "blessed", Link: "cast#2"}}
	found, ok := status.Find(saved, "blessed")
	s.True(ok)
	s.Equal(status.Data{ID: "blessed", Link: "cast#1"}, found, "the first, with its link")
}

func (s *HostSuite) TestFindMissesAnAbsentID() {
	found, ok := status.Find([]status.Data{{ID: "prone"}}, status.ConcentratingID)
	s.False(ok)
	s.Equal(status.Data{}, found)
	_, ok = status.Find(nil, "prone")
	s.False(ok)
}

func (s *HostSuite) TestFreeReactionsIsTheOpportunityAttack() {
	s.Equal([]status.Data{{ID: "opportunity_attack"}}, status.FreeReactions())
	held := s.holding(status.FreeReactions()...)
	s.Equal([]string{"opportunity_attack"}, heldNames(held), "it loads from the rulebook with nothing given")
}

func (s *HostSuite) TestStatusNamesAreTheRulebooksTitles() {
	names := status.StatusNames()
	s.Equal("Prone", names["prone"])
	s.Equal("Concentrating", names[status.ConcentratingID])
	s.Len(names, len(status.Rulebook()))
}

func (s *HostSuite) TestLoadHeldNamesTheBadID() {
	_, err := s.game.LoadHeld([]status.Data{{ID: "prone"}, {ID: "nonesuch"}})
	s.ErrorContains(err, `held status 1 ("nonesuch") does not load`)
	_, err = s.game.LoadHeld([]status.Data{{ID: "commanded", With: map[string]any{"giver": "c1"}}})
	s.ErrorContains(err, `"commanded"`, "a giving the status cannot take is named too")
}

func (s *HostSuite) TestReadSheetCannotMoveNamesItsStatuses() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "held"}, status.Data{ID: "bound"}))
	s.Require().NoError(err)
	s.Equal(map[effects.Value][]string{
		status.CanMove: {"held", "bound"},
		status.CanAct:  {"bound"},
	}, read.Cannot, "notice and speak are not taken, so not named")
	empty, err := status.ReadSheet(nil)
	s.Require().NoError(err)
	s.Empty(empty.Cannot)
	s.Nil(empty.Compelled)
}

func (s *HostSuite) TestReadSheetSeenAndCompelled() {
	read, err := status.ReadSheet(s.holding(
		status.Data{ID: "glowing"},
		status.Data{ID: "commanded", With: map[string]any{"giver": "c1", "word": "flee", status.NumberTurnEnds: 1}},
	))
	s.Require().NoError(err)
	s.Equal(status.Seen{Drawn: []status.SeenDrawn{{Visual: "glow", Statuses: []string{"glowing"}}}}, read.Seen)
	s.Require().NotNil(read.Compelled)
	s.Equal(status.Compelled{Word: "flee", By: "c1"}, *read.Compelled)
	s.Equal("commanded", read.CompelledBy)
}

func (s *HostSuite) TestReadSheetInitiativeIsPerStatus() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "warmed-up"}, status.Data{ID: "prone"}))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "warmed-up", Title: "Warmed up", Amount: 1}}, read.Initiative)
	s.Empty(read.MaxHitPoints)
}

func (s *HostSuite) TestReadSheetMaxHitPoints() {
	read, err := status.ReadSheet(s.holding(status.Data{ID: "feasted"}))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "feasted", Title: "Feasted", Amount: 2}}, read.MaxHitPoints)
	s.Empty(read.Initiative)
}

func (s *HostSuite) TestReadSheetRefusesADependsAnswer() {
	_, err := status.ReadSheet(s.holding(status.Data{ID: "warmed-up"}, status.Data{ID: "picky"}))
	s.EqualError(err, `status: "picky" cannot be read on the sheet: its "strong start" on initiative depends: ability is missing`)
}
