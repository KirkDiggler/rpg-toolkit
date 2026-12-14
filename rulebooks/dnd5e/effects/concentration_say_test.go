// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

// The part says the save it asks for (rpg-project#1710), and no longer says the
// one keeping it up "lets go".
func (s *sayPartSuite) TestConcentrationSaysTheSaveItAsksFor() {
	s.Equal(SayPartOutput{Ends: "when the one keeping it up takes damage and fails a Constitution saving throw, or drops to zero hit points"},
		s.sayFresh(partOf("p", KindConcentration, ``)))
	s.Equal(SayPartOutput{Ends: "when the one keeping it up takes damage and fails a Wisdom saving throw, or drops to zero hit points"},
		s.sayFresh(partOf("p", KindConcentration, `{"ability":"wis"}`)))
}
