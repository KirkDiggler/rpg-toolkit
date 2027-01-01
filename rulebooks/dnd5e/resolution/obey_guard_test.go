// Copyright (C) 2027 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Door: Obey, over the rulebook's closed act set ([status.CompelActs]). Every
// act the rulebook says a Word without a Direction may be has an arm here:
// given to a creature by the bard, it is obeyed and imposes something.
// Catches: a new rulebook act with no arm, which would refuse every
// creature compelled by it at its turn.
func (s *ObeyTestSuite) TestEveryActTheRulebookNamesHasAnArm() {
	acts := status.CompelActs()
	s.Require().NotEmpty(acts, "the rulebook names its acts")
	for _, act := range acts {
		s.Run(act, func() {
			fixtures := s.fixtures()
			out, err := Obey(s.ctx, &ObeyInput{
				Interaction: s.interaction(fixtures,
					Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
				Member: heroID, Compulsion: status.Compelled{Word: act, By: bardID}, Source: commandedRef(),
			})
			s.Require().NoError(err, "the rulebook's act %q has no arm here", act)
			s.NotEmpty(out.Effects, "and it imposes something")
		})
	}
}

// Door: Obey, over every compulsion the rulebook's one rule accepts in a
// small space that covers each field's words, holes, the empty value and a
// word outside its set. Each shape [status.Compelled.Check] accepts is
// either obeyed (no hole in it) or stood, told why as a hole (one in it);
// none panics, none fails the verb, and none is refused for any other
// reason. Catches: Obey
// adding a rule the rulebook does not hold, a hole walked as a value, or a
// shape that reaches no arm.
func (s *ObeyTestSuite) TestEveryShapeTheRuleAcceptsIsObeyedOrRefusedAsAHole() {
	words := []string{"", status.CompelGrovel, "approach", "flee", "turned", "dance", "$word"}
	bys := []string{"", bardID, "$giver"}
	directions := []effects.Value{"", status.CompelToward, status.CompelAway, "sideways", "$direction"}
	paces := []effects.Value{"", status.PaceWalk, status.PaceDash, "crawl", "$pace"}
	cornereds := []effects.Value{"", status.CorneredDodge, status.CorneredStand, "weep", "$cornered"}
	accepted := 0
	for _, word := range words {
		for _, by := range bys {
			for _, direction := range directions {
				for _, pace := range paces {
					for _, cornered := range cornereds {
						c := status.Compelled{Word: word, By: by, Direction: direction, Pace: pace, Cornered: cornered}
						if c.Check() != nil {
							continue
						}
						accepted++
						s.obeyedOrHole(c)
					}
				}
			}
		}
	}
	s.Positive(accepted, "the space holds shapes the rule accepts")
}

// obeyedOrHole asserts Obey obeys c when it holds no hole and stands it,
// told why in words naming the hole, when it does.
func (s *ObeyTestSuite) obeyedOrHole(c status.Compelled) {
	holed := false
	for _, v := range []string{c.Word, c.By, string(c.Direction), string(c.Pace), string(c.Cornered)} {
		holed = holed || strings.HasPrefix(v, "$")
	}
	fixtures := s.fixtures()
	var out *ObeyOutput
	var err error
	s.Require().NotPanics(func() {
		out, err = Obey(s.ctx, &ObeyInput{
			Interaction: s.interaction(fixtures,
				Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
			Member: heroID, Compulsion: c, Source: commandedRef(),
		})
	}, "%+v", c)
	s.Require().NoError(err, "%+v", c)
	if holed {
		s.Require().NotNil(out.Refused, "%+v", c)
		s.Contains(out.Refused.Diagnostic, "is still the hole", "%+v", c)
		s.Empty(out.Effects, "%+v", c)
		return
	}
	s.Nil(out.Refused, "%+v", c)
	s.NotEmpty(out.Effects, "%+v", c)
}
