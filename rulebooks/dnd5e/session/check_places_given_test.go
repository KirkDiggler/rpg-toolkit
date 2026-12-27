// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// A PLACE'S STATUS GIVEN TO A CREATURE (rpg-project#1932, B4). A site lists
// smoke, a status that takes sight away (`obscures`): a place's. A row, a
// state, a table game or a thing that gives it to a creature is refused
// where it is given; a place that holds it, given by nobody, passes.

package session_test

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// smokeDeclared is a site status that takes sight away: a place's.
const smokeDeclared = "statuses:\n  smoke:\n    name: Smoke\n    obscures: heavy\n    maintenance: [ { ends_on: doused } ]\n"

// Catches a row allowed to give a creature a place's status.
func (s *CheckPlacesSuite) TestARowGivingACreatureAPlacesStatusIsRefused() {
	raw := s.placesSite(guardSite, "",
		"statuses:\n", smokeDeclared,
		"apply_status: { status: marched-to-the-cells, to: speaker, place: region-cells }",
		"apply_status: { status: smoke, to: speaker }")
	s.Equal([]session.StatusRefusal{smokeGiven("room.room.monsterBindings.guard.options[0].success[0].apply_status.status")}, s.check(raw))
}

// Catches a state allowed to give a creature a place's status.
func (s *CheckPlacesSuite) TestAStateGivingACreatureAPlacesStatusIsRefused() {
	raw := s.placesSite(guardSite, "",
		"statuses:\n", smokeDeclared,
		"- apply_status: { status: a-dose, to: the_one_named }",
		"- apply_status: { status: smoke, to: the_one_named }")
	s.Equal([]session.StatusRefusal{smokeGiven("behaviorDefinitions.jailer-policy.outcomes.dosing[0].apply_status.status")}, s.check(raw))
}

// Catches a thing allowed to give its user a place's status.
func (s *CheckPlacesSuite) TestAThingGivingAPlacesStatusIsRefused() {
	raw := s.placesSite("a-thing-gives-a-status-walk.yaml", "",
		"statuses:\n", smokeDeclared,
		"- give: { status: bulls-strength, until: { rounds: 2 } }",
		"- give: { status: smoke, until: { rounds: 2 } }")
	s.Equal([]session.StatusRefusal{smokeGiven("customItems.quick-tonic.lets[0].give.status")}, s.check(raw))
}

// Catches a table game allowed to give a creature a place's status.
func (s *CheckPlacesSuite) TestAGameGivingACreatureAPlacesStatusIsRefused() {
	pairs := writtenContestPairs(smokeDeclared)
	pairs[3] = strings.ReplaceAll(pairs[3], "status: tipsy", "status: smoke")
	s.Require().Contains(pairs[3], "status: smoke", "the written game gives smoke")
	checked, err := session.CheckContent(&session.CheckContentInput{Dungeon: compiledSite(s.T(), pairs), World: worldWordsOf(compiledSite(s.T(), pairs))})
	s.Require().NoError(err)
	s.Equal([]session.StatusRefusal{smokeGiven("games.ladys-favor.on[0].give.status")}, checked.Refusals)
}

// Catches a check that refuses a place holding a site's own place status.
func (s *CheckPlacesSuite) TestASitesSmokeHeldByAPlaceAndGivenByNobodyPasses() {
	raw := s.placesSite(guardSite, "  - { id: chapel-smoke, name: Smoke, region: hall, holds: smoke, opens: launch }\n",
		"statuses:\n", smokeDeclared)
	s.Empty(s.check(raw))
}

// smokeGiven is the refusal of smoke given to a creature at path.
func smokeGiven(path string) session.StatusRefusal {
	return session.StatusRefusal{StatusID: "smoke", Path: path,
		Message: `"smoke" is a place's status (it takes sight away or acts on who stands in it); ` +
			"a creature is never given one: hold it in a place under `areas:`"}
}
