// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build placewords

// A PLACE'S STATUS GIVEN TO A CREATURE (rpg-project#1932, B4). A row, a state
// or a thing gives only what the site declares, and a site can declare a
// place's status only in the words the root holds back until this check
// lands (`obscures`, `occupants`). Until the root releases them, the declared
// smoke below is refused as held back, and these run under
// `-tags placewords` against a root that has released them; the tag goes when
// the session pins that root.

package session_test

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"

// smokeDeclared is a site status that takes sight away: a place's.
const smokeDeclared = "statuses:\n  smoke:\n    name: Smoke\n    obscures: heavy\n"

// Catches a row allowed to give a creature a place's status.
func (s *CheckPlacesSuite) TestARowGivingACreatureAPlacesStatusIsRefused() {
	raw := s.placesSite(guardSite, "",
		"statuses:\n", smokeDeclared,
		"apply_status: { status: marched-to-the-cells, to: speaker }",
		"apply_status: { status: smoke, to: speaker }")
	s.Equal([]session.StatusRefusal{smokeGiven("statuses.smoke")}, s.check(raw))
}

// Catches a state allowed to give a creature a place's status.
func (s *CheckPlacesSuite) TestAStateGivingACreatureAPlacesStatusIsRefused() {
	raw := s.placesSite(guardSite, "",
		"statuses:\n", smokeDeclared,
		"- apply_status: { status: a-dose, to: the_one_named }",
		"- apply_status: { status: smoke, to: the_one_named }")
	s.Equal([]session.StatusRefusal{smokeGiven("statuses.smoke")}, s.check(raw))
}

// Catches a thing allowed to give its user a place's status.
func (s *CheckPlacesSuite) TestAThingGivingAPlacesStatusIsRefused() {
	raw := s.placesSite("a-thing-gives-a-status-walk.yaml", "",
		"statuses:\n", smokeDeclared,
		"- give: { status: bulls-strength, until: { rounds: 2 } }",
		"- give: { status: smoke, until: { rounds: 2 } }")
	s.Equal([]session.StatusRefusal{smokeGiven("items.quick-tonic")}, s.check(raw))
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
			"a creature is never given one: hold it in a place under `places:`"}
}
