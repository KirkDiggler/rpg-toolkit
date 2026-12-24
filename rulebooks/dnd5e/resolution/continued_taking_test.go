// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

// stormDamage is the storm's damage act among out's acts; it fails the
// test when there is not exactly one.
func (s *StrikeCourierTestSuite) stormDamage(out *Output) StatusAct {
	var found []StatusAct
	for _, act := range out.Acts {
		if act.Damage != nil && act.Status == "wrath_of_the_storm" {
			found = append(found, act)
		}
	}
	s.Require().Len(found, 1)
	return found[0]
}

// TestAStormLandingAtAResumeNamesTheTakingItContinues: the ally took the
// storm in the call that paused on the hero's die, and that call told the
// taking; the storm's damage lands at the resume and names that taking
// (who holds the storm, which status, and the taking as told), so the
// damage is told as a result of it, not a new use. In both seatings: the
// ally taking on a resume of its own, and answered at once.
func (s *StrikeCourierTestSuite) TestAStormLandingAtAResumeNamesTheTakingItContinues() {
	want := &ContinuedTaking{Holder: allyID, Status: "wrath_of_the_storm",
		Taken: *taken(allyID, "wrath_of_the_storm", "Wrath of the Storm", stormLightning, "Lightning", heroID).Taken}
	resumed := func(paused *Output) {
		s.Require().NotNil(paused.Posed, "the call pauses on the hero's die")
		s.Require().Len(stormActs(paused), 1, "the pause told the storm's taking")
		s.roll(4, 6, 3)
		m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: s.roller})
		s.Require().NoError(err)
		out, err := s.run(m, s.resistedStorm()...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed)
		s.Equal(want, s.stormDamage(out).Continues)
	}
	s.Run("the ally seated, taking on a resume", func() {
		resumed(s.stormResisted(9))
	})
	s.Run("the ally unseated, answered at once", func() {
		in := s.strike()
		in.Chooser = answersOnly{audience: allyID, option: stormLightning}
		s.roll(15, 9)
		out, err := s.run(NewStrike(in), s.resistedStorm()...)
		s.Require().NoError(err)
		resumed(out)
	})
}

// TestAStormLandingInTheCallItWasTakenContinuesNothing: taken and landed
// in one call, the storm's damage follows its taking there and names no
// earlier one: answered at once, or taken on the resume of a pause at the
// storm itself (the taking is the resume's).
func (s *StrikeCourierTestSuite) TestAStormLandingInTheCallItWasTakenContinuesNothing() {
	s.Run("answered at once", func() {
		wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
		s.roll(15, 5, 4, 6, 3)
		_, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID))
		s.Nil(s.stormDamage(out).Continues)
	})
	s.Run("taken on the resume of the storm's own pause", func() {
		paused := s.stormPause()
		s.roll(5, 4, 6, 3)
		m, err := Resume(&ResumeInput{Pause: paused, Answer: Take(stormLightning), Roller: s.roller})
		s.Require().NoError(err)
		out, err := s.run(m, s.stormed()...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed)
		s.Nil(s.stormDamage(out).Continues)
	})
}
