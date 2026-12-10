// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// The part says what it has left by its own state, and it is not a duration.
func (s *partsSuite) TestAnAfterGivenPartInspectsItsCountAndIsNotADuration() {
	p := s.afterGivenRunning(coffeeIn4)
	declaration := partInput("after-given", endAfterGiven, coffeeIn4).Declaration
	waiting, err := dndfx.InspectPart(&dndfx.InspectPartInput{Declaration: declaration, Snapshot: p.part()})
	s.Require().NoError(err)
	s.Equal(&dndfx.PartInfo{AfterGiven: &dndfx.AfterGivenInfo{}}, waiting, "waiting: it has no count yet")

	s.give(p.bus, "maintainer", siteStatus("coffee"))
	counting, err := dndfx.InspectPart(&dndfx.InspectPartInput{Declaration: declaration, Snapshot: p.part()})
	s.Require().NoError(err)
	s.Equal(&dndfx.PartInfo{AfterGiven: &dndfx.AfterGivenInfo{Counting: true, Remaining: 4}}, counting)
}
