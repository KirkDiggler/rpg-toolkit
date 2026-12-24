// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ConcentrationDurationSuite is a cast's one count: concentrating on the
// caster counts the caster's turn ends after the casting turn's
// (turn_ends), and as it expires, breaks or is replaced it ends every
// status under the cast's link, the targets' included.
type ConcentrationDurationSuite struct{ suite.Suite }

func TestConcentrationDurationSuite(t *testing.T) {
	suite.Run(t, new(ConcentrationDurationSuite))
}

// give is id from the rulebook, given under link with with and the giver.
func (s *ConcentrationDurationSuite) give(id, link string, with map[string]any) status.Status {
	all := map[string]any{status.GiverHole: "cleric-1"}
	for k, v := range with {
		all[k] = v
	}
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: id, With: all})
	s.Require().NoError(err, id)
	st := out.Status
	st.Link = link
	return st
}

// cast is the caster holding concentrating on a bless under link, lasting
// turnEnds, and three targets each holding blessed under the same link.
func (s *ConcentrationDurationSuite) cast(link string, turnEnds int) (status.Held, []status.Held) {
	_, caster, _, err := status.Held{}.Take(s.give(status.ConcentratingID, link,
		map[string]any{status.LinkHole: link, status.AbilityHole: "con", status.NumberTurnEnds: turnEnds, status.NumberEndsWithFight: 1}))
	s.Require().NoError(err)
	targets := make([]status.Held, 3)
	for i := range targets {
		_, targets[i], _, err = status.Held{}.Take(s.give("blessed", link, nil))
		s.Require().NoError(err)
	}
	return caster, targets
}

// lets is what an ending concentrating says: end every status under its
// link, on everyone.
func lets(link string) status.Do {
	return status.End{Link: link, To: "everyone"}
}

// endLink is the courier carrying End{Link} to each target: every status
// under link leaves, ended.
func endLink(targets []status.Held, link string) ([]status.Held, []effects.Gone) {
	var all []effects.Gone
	out := make([]status.Held, len(targets))
	for i, held := range targets {
		_, after, gone := held.Leave(func(st status.Status) bool { return st.Link == link }, effects.Ended)
		out[i] = after
		all = append(all, gone...)
	}
	return out, all
}

func (s *ConcentrationDurationSuite) TestBlessLapsesAfterTenOfTheCastersTurnEnds() {
	caster, targets := s.cast("bless#1", 10)
	_, caster, gone := caster.Hear(event(status.TurnEnd, nil))
	s.Empty(gone, "the casting turn's end is not counted")
	for i := 1; i < 10; i++ {
		_, caster, gone = caster.Hear(event(status.TurnEnd, nil))
		s.Empty(gone, "turn end %d", i)
		_, caster, gone = caster.Hear(event(status.OtherTurnEnd, facts{status.FacetWhose: "goblin-1"}))
		s.Empty(gone, "another's turn end counts nothing")
	}
	dos, caster, gone := caster.Hear(event(status.TurnEnd, nil))
	s.Empty(caster)
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: status.ReasonExpired}}, gone)
	filled, err := status.Fill(dos, nil)
	s.Require().NoError(err)
	s.Contains(filled, lets("bless#1"))

	targets, gone = endLink(targets, "bless#1")
	s.Len(gone, 3)
	for i, g := range gone {
		s.Equal(effects.Gone{Status: "blessed", Link: "bless#1", Why: effects.Ended}, g, "target %d", i)
		s.Empty(targets[i])
	}
}

func (s *ConcentrationDurationSuite) TestBreakingConcentrationEarlierEndsThem() {
	caster, targets := s.cast("bless#1", 10)
	_, caster, _ = caster.Hear(event(status.TurnEnd, nil))
	_, caster, _ = caster.Hear(event(status.TurnEnd, nil))
	dos, caster, gone := caster.Hear(event(status.SaveResult, facts{status.FacetFor: status.ForConcentration, status.FacetSave: status.Failed}))
	s.Empty(caster)
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: status.ReasonDamaged}}, gone)
	s.Contains(dos, lets("bless#1"))
	_, gone = endLink(targets, "bless#1")
	s.Len(gone, 3)
}

// A spell's concentration ends with the fight, as the old maintenance
// ended the spell, and its link takes every target's status.
func (s *ConcentrationDurationSuite) TestBlessEndsForAllThreeTargetsWhenTheFightEnds() {
	caster, targets := s.cast("bless#1", 10)
	_, caster, _ = caster.Hear(event(status.TurnEnd, nil))
	dos, caster, gone := caster.Hear(event(status.FightEnd, nil))
	s.Empty(caster)
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: status.ReasonFightEnded}}, gone)
	filled, err := status.Fill(dos, nil)
	s.Require().NoError(err)
	s.Contains(filled, lets("bless#1"))

	targets, gone = endLink(targets, "bless#1")
	s.Len(gone, 3)
	for i, g := range gone {
		s.Equal(effects.Gone{Status: "blessed", Link: "bless#1", Why: effects.Ended}, g, "target %d", i)
		s.Empty(targets[i])
	}
}

func (s *ConcentrationDurationSuite) TestASecondConcentrationReplacesTheFirst() {
	caster, targets := s.cast("bless#1", 10)
	dos, caster, gone, err := caster.Take(s.give(status.ConcentratingID, "faerie#2",
		map[string]any{status.LinkHole: "faerie#2", status.AbilityHole: "con", status.NumberTurnEnds: 10, status.NumberEndsWithFight: 1}))
	s.Require().NoError(err)
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: effects.Replaced}}, gone)
	s.Contains(dos, lets("bless#1"), "the first ends its link as it is replaced")
	s.Require().Len(caster, 1)
	s.Equal("faerie#2", caster[0].Link)
	_, gone = endLink(targets, "bless#1")
	s.Len(gone, 3)
}

// The given-only turn ends are refused when missing, naming the number.
func (s *ConcentrationDurationSuite) TestConcentratingWithoutTurnEndsIsRefused() {
	_, err := status.RulebookGame().Give(&status.GiveInput{ID: status.ConcentratingID,
		With: map[string]any{status.LinkHole: "bless#1", status.AbilityHole: "con", status.NumberEndsWithFight: 1}})
	s.ErrorContains(err, `"turn_ends"`)
}
