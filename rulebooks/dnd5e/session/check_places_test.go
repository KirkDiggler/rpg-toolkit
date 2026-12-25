// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// CheckPlacesSuite is the content check over a site's places (rpg-project#1932,
// B4): what a place holds must be a status the game has and a place's
// status, and a place's status is never given to a creature. Each refusal is
// at its path.
type CheckPlacesSuite struct {
	suite.Suite
}

func TestCheckPlacesSuite(t *testing.T) { suite.Run(t, new(CheckPlacesSuite)) }

// placesSite is the guard-marches site with places written at its root,
// beside its rows and states, after each edit in pairs (old, new).
func (s *CheckPlacesSuite) placesSite(file, places string, pairs ...string) []byte {
	s.T().Helper()
	raw, err := os.ReadFile("testdata/" + file)
	s.Require().NoError(err)
	if places != "" {
		raw = replaceOnce(s.T(), raw, "\nroom:\n", "\nplaces:\n"+places+"\nroom:\n")
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		raw = replaceOnce(s.T(), raw, pairs[i], pairs[i+1])
	}
	return raw
}

// check is the content check of raw, which must compile.
func (s *CheckPlacesSuite) check(raw []byte) []session.StatusRefusal {
	s.T().Helper()
	compiled, err := dungeonspec.Load(raw)
	s.Require().NoError(err, "the site compiles: what a place holds is the host's to judge")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: &compiled})
	s.Require().NoError(err)
	return checked.Refusals
}

const guardSite = "a-guard-marches-you-walk.yaml"

// Catches a check that refuses the rulebook's own place status.
func (s *CheckPlacesSuite) TestARulebookFogHeldByAPlacePasses() {
	raw := s.placesSite(guardSite, "  - { id: smoke, name: Smoke, region: hall, holds: fog_cloud, opens: launch }\n")
	s.Empty(s.check(raw))
}

// Catches a place allowed to hold a status the game does not have.
func (s *CheckPlacesSuite) TestAPlaceHoldingAStatusTheGameLacksIsRefused() {
	raw := s.placesSite(guardSite,
		"  - { id: smoke, region: hall, holds: fog_cloud, opens: launch }\n"+
			"  - { id: pit, region: hall, holds: burning, opens: launch }\n")
	s.Equal([]session.StatusRefusal{{
		StatusID: "burning", Path: "places[1].holds",
		Message: `place "pit" holds "burning", and there is no status named "burning" in the rulebook or the world list`,
	}}, s.check(raw))
}

// Catches a place allowed to hold what a creature is under.
func (s *CheckPlacesSuite) TestAPlaceHoldingACreaturesStatusIsRefused() {
	raw := s.placesSite(guardSite, "  - { id: cells, region: hall, holds: marched-to-the-cells, opens: launch }\n")
	s.Equal([]session.StatusRefusal{{
		StatusID: "marched-to-the-cells", Path: "places[0].holds",
		Message: `place "cells" holds "marched-to-the-cells", a status a creature is under; a place holds only ` +
			`a status that takes sight away or acts on who stands in it (occupants, obscures)`,
	}}, s.check(raw))
}
