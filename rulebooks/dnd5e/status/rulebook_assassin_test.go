// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AssassinSuite holds the Assassin's level-3 status (rpg-project#2065):
// Assassinate, read off the target's surprised and yet_to_act
// (rpg-project#2066, #2069). Bonus Proficiencies is not a status: the row
// grants the two kits.
type AssassinSuite struct{ suite.Suite }

func TestAssassinSuite(t *testing.T) { suite.Run(t, new(AssassinSuite)) }

// Catches Assassinate still a mark, or its words saying it is not in play:
// it has a title, its rule's words, two effects and no ending; it is given
// with nothing.
func (s *AssassinSuite) TestAssassinateIsInPlay() {
	st := rulebookFamily(s.T(), []string{refs.Statuses.Assassinate().ID})[0]
	s.Require().NoError(st.Check())
	s.Equal("Assassinate", st.Title)
	s.False(strings.HasPrefix(st.Detail, status.NotInPlayWords), "%q", st.Detail)
	for _, words := range []string{"has not taken a turn", "surprised", "critical hit"} {
		s.Contains(st.Detail, words)
	}
	s.Equal(effects.Ignore, st.Again)
	s.Len(st.Effects, 2)
	s.Empty(st.Ends, "it lasts as long as its holder holds it")

	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{st}})
	s.Require().NoError(err)
	_, err = g.Give(&status.GiveInput{ID: st.Name})
	s.NoError(err)
}

// Catches the wrong fact read, the wrong answer, or an answer fired when
// the fact is not known (rpg-project#2066, #2069): the Assassin's attack on
// a creature that has not taken a turn in the fight is advantaged; on a
// surprised creature any hit is a critical (from a natural 1: a natural 1
// always misses, so every hit); on a creature that has acted and is not
// surprised, neither; with either fact left out it depends.
func (s *AssassinSuite) TestAssassinateAdvantagesAFirstStrikeAndCritsTheSurprised() {
	held := martialTake(s.T(), refs.Statuses.Assassinate().ID, nil)
	on := func(surprised, yetToAct effects.Value) facts {
		return facts{status.FacetTargetSurprised: surprised, status.FacetTargetYetToAct: yetToAct}
	}

	both := asked(held, event(status.Attack, on(status.Yes, status.Yes)))
	s.Equal([]status.Mode{{Toward: status.ModeAdvantage, Label: "Target has not acted"}}, status.Of[status.Mode](both))
	s.Equal(1, status.CritFrom(both), "any hit on a surprised creature is a critical")

	firstStrike := asked(held, event(status.Attack, on(status.No, status.Yes)))
	s.Len(status.Of[status.Mode](firstStrike), 1, "not yet acted: advantage")
	s.Equal(20, status.CritFrom(firstStrike), "not surprised: a 20 alone")

	s.Empty(asked(held, event(status.Attack, on(status.No, status.No))), "a creature that has acted and is not surprised")

	unsaid := held.Ask(event(status.Attack, facts{}))
	s.Require().Len(unsaid, 2)
	for _, a := range unsaid {
		s.Equal(effects.Depends, a.State, "with the facts left out it depends")
	}
	s.Empty(asked(held, event(status.Attacked, on(status.Yes, status.Yes))), "only its holder's own attack")
}

// Bonus Proficiencies is the row's two tool proficiencies, not a status: the
// rulebook holds no "assassin_bonus_proficiencies".
func (s *AssassinSuite) TestBonusProficienciesIsNotAStatus() {
	for _, st := range status.Rulebook() {
		s.NotEqual("assassin_bonus_proficiencies", st.Name)
	}
}
