// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// passed is out's passed-over offers as holder, status, audience and why.
func passed(out *Output) [][4]string {
	var got [][4]string
	for _, p := range out.Passed {
		got = append(got, [4]string{p.Holder, p.Status, p.Ask.Audience, string(p.Why)})
	}
	return got
}

// TestAResistedFortitudeSaveIsPassedOverNotRefused: the ally, on 5 hit
// points with undead fortitude and a Resistance die, drops to nothing
// under the hero's dagger, and nobody chooses for the ally. Its fortitude
// save is asked inside the dropped-to-zero hearing, which cannot pause:
// the strike is not refused, the die is passed over and told, and the save
// fails on its own 2.
func (s *DamageCourierTestSuite) TestAResistedFortitudeSaveIsPassedOverNotRefused() {
	in := s.strike()
	in.Chooser = nil
	s.roll(15, 3, 2)
	out, err := s.run(NewStrike(in), s.member(heroID),
		s.sturdy(allyID, 5, status.Data{ID: "undead_fortitude"}, status.Data{ID: "resistance"}), s.member(courierClericID))
	s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
	s.Nil(out.Posed)
	s.Empty(s.roller.faces)
	s.Equal([][4]string{{allyID, "resistance", allyID, string(PassedCannotPause)}}, passed(out))
	s.Equal(0, hitPointsOf(out, allyID), "the save failed without the die")
}
