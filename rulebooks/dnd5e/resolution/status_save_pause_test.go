// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// answersOnly is a chooser that takes every offer put to audience, naming
// option, and answers no one else: the unseated answer at once, the seated
// are asked from outside.
type answersOnly struct{ audience, option string }

// Choose takes ask when it is put to a.audience.
func (a answersOnly) Choose(_ context.Context, ask Ask) (Answer, bool) {
	if ask.Audience != a.audience {
		return Answer{}, false
	}
	return Take(a.option), true
}

// resistedStorm is the stormed cast with the hero, the attacker, holding a
// Resistance die, and what else held: the storm's save asked of the hero
// is offered that die.
func (s *StrikeCourierTestSuite) resistedStorm(held ...status.Data) []Participant {
	cast := s.stormed()
	cast[0] = s.member(heroID, append([]status.Data{{ID: "resistance"}}, held...)...)
	return cast
}

// stormResisted is the hero's dagger hitting the ally, the ally taking
// lightning on a resume, and the hero's storm save rolling face: the call
// pauses on the hero's Resistance die. It returns that pause's output.
func (s *StrikeCourierTestSuite) stormResisted(face int, held ...status.Data) *Output {
	in := s.strike()
	in.Chooser = nil
	s.roll(15)
	out, err := s.run(NewStrike(in), s.resistedStorm(held...)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the strike paused at the storm")
	s.roll(face)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(stormLightning), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, s.resistedStorm(held...)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the call pauses on the hero's die")
	return out
}

// TestAResistedStormSaveIsAskedNotRefused: the hero, holding a Resistance
// die, hits the ally, who takes Wrath of the Storm; the storm asks the hero
// a Dexterity save and the hero's Resistance offers its die on it. A legal
// attack is never refused because two statuses meet: when the hero is
// asked from outside (the ally seated and taking on a resume, or unseated
// and answered at once) the call pauses on the hero's die, showing the
// save's roll, as the legacy retaliation's save did
// (TestARetaliationsSaveOfferResumesTheRetaliation), and the resume
// carries the save on to the storm's damage.
func (s *StrikeCourierTestSuite) TestAResistedStormSaveIsAskedNotRefused() {
	asked := func(out *Output, err error) {
		s.Require().NoError(err, "a legal attack is not refused")
		s.Require().NotNil(out.Posed, "the call pauses on the hero's die")
		s.Equal(heroID, out.Posed.Ask.Audience)
		s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
		s.Equal(5, out.Posed.Ask.Roll, "the ask shows the save's die, not the attack's")
		s.Require().NotNil(out.Posed.Ask.Calculation)
		s.Equal(out.Posed.Ask.Total, out.Posed.Ask.Calculation.Total)
		s.roll(1, 4, 6, 3)
		m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
		s.Require().NoError(err)
		out, err = s.run(m, s.resistedStorm()...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed)
		s.Empty(s.roller.faces)
		s.NotEmpty(stormTypes(s.outcomeOf(out)), "the resume carries the save on to the storm's damage")
	}
	s.Run("the ally seated, taking on a resume", func() {
		out := s.stormResisted(5)
		asked(out, nil)
	})
	s.Run("the ally unseated, answered at once", func() {
		in := s.strike()
		in.Chooser = answersOnly{audience: allyID, option: stormLightning}
		s.roll(15, 5)
		asked(s.run(NewStrike(in), s.resistedStorm()...))
	})
}

// TestAResistedStormIsToldOnceAcrossTheResume: the call that pauses on the
// hero's die tells the ally's taking of the storm and no save; the resume
// tells the hero's die when taken, the storm's save once, and the storm's
// damage with no taking of the storm before it. The hero's save rolls 9
// (11 against DC 13): Resistance's 3 makes it (14) for half the 10; a no
// leaves it failed for the whole 10.
func (s *StrikeCourierTestSuite) TestAResistedStormIsToldOnceAcrossTheResume() {
	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
		total  int
		made   bool
		amount int
	}{
		{"taken, made for half", Take(""), []int{3, 4, 6, 3}, 14, true, 5},
		{"declined, failed", Decline(), []int{4, 6, 3}, 11, false, 10},
	} {
		s.Run(tc.name, func() {
			paused := s.stormResisted(9)
			s.Equal(11, paused.Posed.Ask.Total)
			s.Require().Len(stormActs(paused), 1, "the pause tells the storm's taking")
			s.Equal(taken(allyID, "wrath_of_the_storm", "Wrath of the Storm", stormLightning, "Lightning", heroID), stormActs(paused)[0])
			s.Empty(paused.Saved, "no save settled before the pause")

			s.roll(tc.faces...)
			m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: tc.answer, Roller: s.roller})
			s.Require().NoError(err)
			out, err := s.run(m, s.resistedStorm()...)
			s.Require().NoError(err)
			s.Require().Nil(out.Posed)
			s.Empty(s.roller.faces)

			acts := stormActs(out)
			if tc.answer.Taken() {
				s.Require().Len(acts, 2, "the hero's die, then the storm's damage")
				s.Require().NotNil(acts[0].Taken)
				s.Equal(heroID, acts[0].Taken.By)
				s.Equal("resistance", acts[0].Status)
				acts = acts[1:]
			}
			s.Require().Len(acts, 1, "the storm's damage, and no taking of the storm again")
			s.Nil(acts[0].Taken)
			s.Require().NotNil(acts[0].Damage)
			row := *acts[0].Damage
			row.Calculation = nil
			s.Equal(stormRow("lightning", tc.amount), row)

			s.Require().Len(out.Saved, 1, "the storm's save is told once, by the call it settled in")
			saved := out.Saved[0].Save
			s.Equal(encounter.MemberID(heroID), saved.Saver)
			s.Equal(9, saved.Roll)
			s.Equal(tc.total, saved.Total)
			s.Equal(tc.made, saved.Succeeded)
		})
	}
}

// TestAResistedStormSaveStopsAskingPastTheDC: the hero holds Resistance
// and lucky, two dice offered on a save. Resumed, Resistance's die joins
// the storm's save: a 3 makes it (14 against 13), so lucky is not asked
// and the call finishes; a 1 leaves it short (12), so lucky is asked next,
// and its resume finishes the save and the storm.
func (s *StrikeCourierTestSuite) TestAResistedStormSaveStopsAskingPastTheDC() {
	s.game = s.gameOf(luckySite)
	lucky := status.Data{ID: "lucky"}
	s.Run("the first die makes it", func() {
		paused := s.stormResisted(9, lucky)
		s.Equal(*status.RefOf("resistance"), paused.Posed.Ask.Offer.Ref)
		s.roll(3, 4, 6, 3)
		m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(""), Roller: s.roller})
		s.Require().NoError(err)
		out, err := s.run(m, s.resistedStorm(lucky)...)
		s.Require().NoError(err)
		s.Nil(out.Posed, "past the DC: lucky is not asked")
		s.Empty(s.roller.faces)
		s.Require().Len(out.Saved, 1)
		s.True(out.Saved[0].Save.Succeeded)
	})
	s.Run("the first die leaves it short", func() {
		paused := s.stormResisted(9, lucky)
		s.roll(1)
		m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(""), Roller: s.roller})
		s.Require().NoError(err)
		out, err := s.run(m, s.resistedStorm(lucky)...)
		s.Require().NoError(err)
		s.Require().NotNil(out.Posed, "still short: lucky is asked")
		s.Equal(*status.RefOf("lucky"), out.Posed.Ask.Offer.Ref)
		s.Equal(12, out.Posed.Ask.Total)

		s.roll(2, 4, 6, 3)
		m, err = Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
		s.Require().NoError(err)
		out, err = s.run(m, s.resistedStorm(lucky)...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed, "the second resume finishes the save and the storm")
		s.Empty(s.roller.faces)
		s.Require().Len(out.Saved, 1)
		s.Equal(14, out.Saved[0].Save.Total, "9, 2, Resistance's 1 and lucky's 2")
		s.True(out.Saved[0].Save.Succeeded)
		s.Equal([]damage.Type{damage.Lightning}, stormTypes(s.outcomeOf(out)))
	})
}

// TestAResistedWardSaveIsAskedAndTheAttackProceeds: the hero, holding a
// Resistance die, attacks the ally under the cleric's Sanctuary, and
// nobody chooses for the hero. The ward's Wisdom save is a status's save
// on the attacked hearing: it pauses on the hero's die, showing the save's
// 9 (10 against DC 13); taken, the die's 4 makes it (14) and the attack
// goes ahead in the resume, the ward's save told once.
func (s *DamageCourierTestSuite) TestAResistedWardSaveIsAskedAndTheAttackProceeds() {
	ward := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	cast := func() []Participant {
		return []Participant{s.member(heroID, status.Data{ID: "resistance"}), s.member(allyID, ward), s.member(courierClericID)}
	}
	in := s.strike()
	in.Chooser = nil
	s.roll(9)
	out, err := s.run(NewStrike(in), cast()...)
	s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
	s.Require().NotNil(out.Posed, "the ward's save pauses on the hero's die")
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
	s.Equal(9, out.Posed.Ask.Roll)
	s.Equal(10, out.Posed.Ask.Total)
	s.Empty(out.Saved)

	s.roll(4, 15, 3)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(s.roller.faces)
	o := s.outcomeOf(out)
	s.Nil(o.Warded, "the save is made: the attack goes ahead")
	s.Equal(15, o.Roll)
	s.Require().Len(out.Saved, 1, "the ward's save is told once")
	s.Equal(14, out.Saved[0].Save.Total)
}
