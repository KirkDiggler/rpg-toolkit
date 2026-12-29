// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAFirstDieThatPassesTheCheckAsksNothingMore: the hero holds Guidance
// and Bardic Inspiration; the check misses on the roll and pauses at
// Guidance. Taken, Guidance's die (a 2) makes it pass, so Bardic
// Inspiration is not asked and not spent, and the check tells its result,
// as the legacy check's door did. Where Guidance's die still leaves it
// short, the second die is asked.
func (s *CheckCourierTestSuite) TestAFirstDieThatPassesTheCheckAsksNothingMore() {
	plain := s.perception(8, 2, status.Data{ID: "marked"}).Result.Total
	held := func() []status.Data {
		return []status.Data{{ID: "guided"}, {ID: "inspired", With: map[string]any{"die": "1d6"}}}
	}
	for _, tc := range []struct {
		name   string
		dc     int
		passes bool
	}{
		{"the first die passes it", plain + 2, true},
		{"the first die leaves it short", plain + 3, false},
	} {
		s.Run(tc.name, func() {
			paused, err := s.check(route(skills.Perception, tc.dc), &d20Script{d20s: []int{8}, other: 2}, nil, held()...)
			s.Require().NoError(err)
			s.Require().NotNil(paused.Posed, "the roll misses, and the first offer is asked")
			s.Equal(*status.RefOf("guided"), paused.Posed.Ask.Offer.Ref)

			out, err := ResumeCheck(s.h.ctx, &CheckResumeInput{
				Pause: *paused.Posed, Answer: Take(""), Roller: &d20Script{other: 2}, Game: s.h.game,
				Character: s.h.member(heroID, held()...).Character,
			})
			s.Require().NoError(err)
			if !tc.passes {
				s.Require().NotNil(out.Posed, "still short: the second die is asked")
				s.Equal(*status.RefOf("inspired"), out.Posed.Ask.Offer.Ref)
				return
			}
			s.Require().Nil(out.Posed, "passing: nothing more is asked")
			s.Require().NotNil(out.Result, "the check tells its result")
			s.True(out.Result.Success)
			s.Equal(tc.dc, out.Result.Total)
			s.Require().NotNil(out.DirtyCharacter)
			s.Equal([]status.Data{{ID: "inspired", With: map[string]any{"die": "1d6"}, Have: map[string]int{"die": 1}}}, out.DirtyCharacter.Statuses,
				"Guidance is spent; Bardic Inspiration is kept, never asked")
		})
	}
}

// TestAChooserIsNotAskedPastTheDC: a chooser that takes every offer takes
// Guidance, which makes the check pass; it is not asked about Bardic
// Inspiration, which is kept unspent.
func (s *CheckCourierTestSuite) TestAChooserIsNotAskedPastTheDC() {
	plain := s.perception(8, 2, status.Data{ID: "marked"}).Result.Total
	out, err := s.check(route(skills.Perception, plain+2), &d20Script{d20s: []int{8}, other: 2}, takeEveryOffer{},
		status.Data{ID: "guided"}, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	s.True(out.Result.Success)
	s.Equal(plain+2, out.Result.Total, "only Guidance's die joined")
	s.NotContains(refsOf(out.Calculation), status.RefOf("inspired").String())
}
