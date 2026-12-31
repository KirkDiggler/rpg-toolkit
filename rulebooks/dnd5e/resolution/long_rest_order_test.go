// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// restOrderSite are site statuses for the long rest's order
// (rpg-project#2048): the rest first ends what a rest ends, then recovers.
//
//	drained  lowers its holder's hit point maximum by 5 until its holder
//	         finishes a long rest: a wight's Life Drain's shape
const restOrderSite = `{
  "drained": {"again": "replace", "ends": [{"on": ["long_rest_finished"], "why": "rested"}],
    "effects": [{"on": ["max_hit_points"], "do": [{"kind": "bonus", "amount": 5, "subtract": true}]}]}
}`

// LongRestOrderTestSuite drives the long rest's order through the real
// LongRest door: what the rest ends, and what those endings cause, comes
// before what the rest gives back.
type LongRestOrderTestSuite struct {
	suite.Suite

	ctx    context.Context
	scenes *CourierTestSuite
}

func TestLongRestOrderSuite(t *testing.T) {
	suite.Run(t, new(LongRestOrderTestSuite))
}

func (s *LongRestOrderTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.scenes = &CourierTestSuite{}
	s.scenes.SetT(s.T())
	s.scenes.SetupTest()
	s.scenes.game = s.scenes.gameOf(restOrderSite)
}

// rest is the hero's long rest, holding held, at hitPoints.
func (s *LongRestOrderTestSuite) rest(hitPoints int, held ...status.Data) *LongRestOutput {
	hero := s.scenes.member(heroID, held...)
	hero.Character.HitPoints = hitPoints
	out, err := LongRest(s.ctx, &LongRestInput{Character: hero.Character, Game: s.scenes.game})
	s.Require().NoError(err)
	return out
}

// Door: LongRest. A maximum lowered until the rest is finished is whole
// before the rest fills hit points to it: the hero wakes at her full 14,
// not at the lowered 9 with the maximum back at 14.
func (s *LongRestOrderTestSuite) TestAMaximumLoweredUntilTheRestIsWholeBeforeHitPointsFill() {
	out := s.rest(1, status.Data{ID: "drained", Link: "d-1"})

	s.Empty(out.Character.Statuses, "the rest ends drained")
	s.Equal(out.Character.MaxHitPoints, out.Character.HitPoints, "hit points fill to the whole maximum")
	s.Equal(14, out.Character.HitPoints)
}

// frenzying is a barbarian's Frenzy as held: raging and frenzied under one
// link, the rage bonus 2.
func frenzying() []status.Data {
	return []status.Data{
		{ID: "raging", Link: frenzyLink, With: map[string]any{"damage_bonus": 2}},
		{ID: "frenzied", Link: frenzyLink, With: map[string]any{"damage_bonus": 2, "link": frenzyLink}},
	}
}

// exhausted is exhaustion held at level.
func exhausted(level int) status.Data {
	return status.Data{ID: "exhaustion", Link: "ex-1", Have: map[string]int{status.ExhaustionLevel: level}}
}

// exhaustionOf is the level of exhaustion held in statuses, 0 when none.
func exhaustionOf(statuses []status.Data) int {
	for _, st := range statuses {
		if st.ID == "exhaustion" {
			return st.Have[status.ExhaustionLevel]
		}
	}
	return 0
}

// Door: LongRest. A frenzied barbarian's long rest, at none, 1, 2, 5 and
// 6 levels of exhaustion before it. The rest passing ends her rage; the
// frenzy ends with it and gives a level; finishing the rest takes one:
// she wakes where she lay down (the rules' rows, rpg-project#2048). At 6,
// the most there is, the frenzy deepens it no further, and finishing
// the rest still takes one: 6 → 5.
func (s *LongRestOrderTestSuite) TestAFrenziedLongRestEndsTheRageBeforeItTakesALevel() {
	for _, row := range []struct{ before, after int }{{0, 0}, {1, 1}, {2, 2}, {5, 5}, {6, 5}} {
		held := frenzying()
		if row.before > 0 {
			held = append(held, exhausted(row.before))
		}
		out := s.rest(1, held...)

		s.Equal(row.after, exhaustionOf(out.Character.Statuses), "%d before", row.before)
		for _, st := range out.Character.Statuses {
			s.NotContains([]string{"raging", "frenzied"}, st.ID, "%d before: the rest ends the frenzy", row.before)
		}
	}
}

// Door: LongRest. A plain long rest takes one level of exhaustion: 1 → 0,
// 2 → 1, 6 → 5. The drain is on finishing the rest (long_rest_finished,
// rpg-project#2048), so a resolution that never hears the finish drains
// nothing; this row is what goes red then.
func (s *LongRestOrderTestSuite) TestAPlainLongRestTakesOneLevel() {
	for _, row := range []struct{ before, after int }{{1, 0}, {2, 1}, {6, 5}} {
		out := s.rest(1, exhausted(row.before))

		s.Equal(row.after, exhaustionOf(out.Character.Statuses), "%d before", row.before)
	}
}

// Door: ShortRest. A short rest is one moment, unchanged: a status it
// ends that gives exhaustion deepens it, and nothing takes a level back.
func (s *LongRestOrderTestSuite) TestAShortRestTakesNoLevel() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(boundarySite, `"dispel":`, toldSite+`"dispel":`, 1))
	hero := s.scenes.member(heroID, status.Data{ID: "wearyrest", Link: "r-1"}, exhausted(1))
	out, err := ShortRest(s.ctx, &ShortRestInput{Character: hero.Character, Game: s.scenes.game})
	s.Require().NoError(err)

	s.Equal(2, exhaustionOf(out.Character.Statuses), "1, then the ending's level, and no level back")
}
