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

// TestAResistedFortitudeSaveOnAStrikePausesAndResumes: the ally, on 5 hit
// points with undead fortitude and a Resistance die, drops to nothing
// under the hero's dagger (6), and nobody chooses for the ally. Its
// fortitude save (DC 11) rolls 3 (7) inside the dropped-to-zero hearing:
// the strike pauses on the die with the blow pending, nothing of it
// landed and nothing passed over. Taken, the die's 4 makes the save and
// the ally is left at 1; declined, it drops to 0.
func (s *DamageCourierTestSuite) TestAResistedFortitudeSaveOnAStrikePausesAndResumes() {
	cast := func() []Participant {
		return []Participant{s.member(heroID),
			s.sturdy(allyID, 5, status.Data{ID: "undead_fortitude"}, status.Data{ID: "resistance"}), s.member(courierClericID)}
	}
	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
		hp     int
		damage int
	}{
		{"taken, left at 1", Take(""), []int{4}, 1, 4},
		{"declined, dropped", Decline(), nil, 0, 6},
	} {
		s.Run(tc.name, func() {
			in := s.strike()
			in.Chooser = nil
			s.roll(15, 3, 3)
			paused, err := s.run(NewStrike(in), cast()...)
			s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
			s.Require().NotNil(paused.Posed, "the strike pauses on the ally's die")
			s.Equal(allyID, paused.Posed.Ask.Audience)
			s.Equal(*status.RefOf("resistance"), paused.Posed.Ask.Offer.Ref)
			s.Equal(7, paused.Posed.Ask.Total)
			s.Empty(s.roller.faces)
			s.Empty(passed(paused))
			s.Contains([]int{-1, 5}, hitPointsOf(paused, allyID), "nothing of the blow has landed")

			s.roll(tc.faces...)
			m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: tc.answer, Roller: s.roller})
			s.Require().NoError(err)
			out, err := s.run(m, afterThePause(cast(), paused)...)
			s.Require().NoError(err)
			s.Require().Nil(out.Posed)
			s.Empty(s.roller.faces)
			s.Equal(tc.hp, hitPointsOf(out, allyID))
			strike, ok := out.Outcome.(StrikeOutcome)
			s.Require().True(ok, "a strike's outcome: %T", out.Outcome)
			s.Equal(tc.damage, strike.Damage, "the outcome tells what landed at the resume")
		})
	}
}
