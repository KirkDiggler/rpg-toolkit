// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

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
// Resistance die: the storm's save asked of the hero is offered that die.
func (s *StrikeCourierTestSuite) resistedStorm() []Participant {
	cast := s.stormed()
	cast[0] = s.member(heroID, status.Data{ID: "resistance"})
	return cast
}

// TestAResistedStormSaveIsAskedNotRefused: the hero, holding a Resistance
// die, hits the ally, who takes Wrath of the Storm; the storm asks the hero
// a Dexterity save and the hero's Resistance offers its die on it. A legal
// attack is never refused because two statuses meet: when the hero is
// asked from outside (the ally seated and taking on a resume, or unseated
// and answered at once) the call pauses on the hero's die, as the legacy
// retaliation's save did (TestARetaliationsSaveOfferResumesTheRetaliation),
// and the resume carries the save on to the storm's damage.
func (s *StrikeCourierTestSuite) TestAResistedStormSaveIsAskedNotRefused() {
	s.T().Skip("refused today: the storm's save is a status's save asked inside the hearing where the storm was taken " +
		"([courier.throwTest] seals it), so the hero's Resistance offer there is ErrStepNotHere " +
		"(\"hero's resistance offers resistance to hero inside a hearing that cannot pause\"); " +
		"un-skip once that save can pause (option A, held for the team lead's ruling)")
	asked := func(out *Output, err error) {
		s.Require().NoError(err, "a legal attack is not refused")
		s.Require().NotNil(out.Posed, "the call pauses on the hero's die")
		s.Equal(heroID, out.Posed.Ask.Audience)
		s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
		s.roll(1, 4, 6, 3)
		m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
		s.Require().NoError(err)
		out, err = s.run(m, s.resistedStorm()...)
		s.Require().NoError(err)
		s.Require().Nil(out.Posed)
		s.NotEmpty(stormTypes(s.outcomeOf(out)), "the resume carries the save on to the storm's damage")
	}
	s.Run("the ally seated, taking on a resume", func() {
		in := s.strike()
		in.Chooser = nil
		s.roll(15, 5, 4, 6, 3)
		out, err := s.run(NewStrike(in), s.resistedStorm()...)
		s.Require().NoError(err)
		s.Require().NotNil(out.Posed, "the strike paused at the storm")
		s.roll(5)
		m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(stormLightning), Roller: s.roller})
		s.Require().NoError(err)
		asked(s.run(m, s.resistedStorm()...))
	})
	s.Run("the ally unseated, answered at once", func() {
		in := s.strike()
		in.Chooser = answersOnly{audience: allyID, option: stormLightning}
		s.roll(15, 5)
		asked(s.run(NewStrike(in), s.resistedStorm()...))
	})
}
