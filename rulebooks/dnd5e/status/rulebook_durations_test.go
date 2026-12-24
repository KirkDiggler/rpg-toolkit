// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DurationsSuite is each maintained spell's status counting the duration
// its old maintenance declared: given, it starts a count of that many
// rounds; the count lapsing ends it expired; and the caster's
// concentrating under the same link goes with it.
type DurationsSuite struct{ suite.Suite }

func TestDurationsSuite(t *testing.T) { suite.Run(t, new(DurationsSuite)) }

// spellDuration is one maintained spell's status, what its giving carries
// beside the giver and the link, and the rounds its old maintenance gave.
type spellDuration struct {
	with   map[string]any
	rounds int
}

var maintainedSpells = map[string]spellDuration{
	"blessed":         {nil, 10},
	"baned":           {nil, 10},
	"faerie_fire":     {nil, 10},
	"divine_favor":    {nil, 10},
	"shield_of_faith": {nil, 100},
	"guided":          {nil, 10},
	"resistance":      {nil, 10},
	"sanctuary":       {map[string]any{status.NumberCasterSaveDC: 13}, 10},
	"true_strike":     {map[string]any{"target": "goblin-1"}, 1},
}

func (s *DurationsSuite) give(id string, with map[string]any) status.Status {
	all := map[string]any{status.GiverHole: "cleric-1", status.LinkHole: "cast#1"}
	for k, v := range with {
		all[k] = v
	}
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: id, With: all})
	s.Require().NoError(err, id)
	st := out.Status
	st.Link = "cast#1"
	return st
}

func (s *DurationsSuite) TestEachMaintainedSpellCountsItsDurationAndExpires() {
	for id, spell := range maintainedSpells {
		st := s.give(id, spell.with)

		dos, held, _, err := status.Held{}.Take(st)
		s.Require().NoError(err, id)
		s.Contains(dos, status.Do(status.Count{Name: status.CountDuration, Rounds: spell.rounds}), id+": the count starts when taken")

		_, held, gone := held.Hear(event(status.Lapsed, facts{status.FacetCount: "turns", status.FacetHalved: status.No}))
		s.Len(held, 1, id+": another count lapsing leaves it")
		s.Empty(gone, id)

		_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: status.CountDuration, status.FacetHalved: status.No}))
		s.Empty(held, id)
		s.Equal([]effects.Gone{{Status: id, Link: "cast#1", Why: status.ReasonExpired}}, gone, id+": expired")
	}
}

// The caster's concentrating under the cast's link ends once the spell's
// status has lapsed: it hears its link empty.
func (s *DurationsSuite) TestConcentratingGoesWithTheLapsedSpell() {
	for id, spell := range maintainedSpells {
		focus := s.give(status.ConcentratingID, map[string]any{status.AbilityHole: "con"})
		_, caster, _, err := status.Held{}.Take(focus)
		s.Require().NoError(err)
		_, target, _, err := status.Held{}.Take(s.give(id, spell.with))
		s.Require().NoError(err)

		_, target, gone := target.Hear(event(status.Lapsed, facts{status.FacetCount: status.CountDuration, status.FacetHalved: status.No}))
		s.Empty(target, id)
		s.Require().Len(gone, 1, id)

		_, caster, gone = caster.Hear(event(status.LinkEnded, facts{status.FacetLink: "cast#1", status.FacetLeft: "0"}))
		s.Empty(caster, id+": concentrating goes with it")
		s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "cast#1", Why: status.ReasonMembersEmpty}}, gone, id)
	}
}

// Statuses with no old maintenance count nothing.
func (s *DurationsSuite) TestOtherStatusesCountNothing() {
	for _, st := range status.Rulebook() {
		if _, maintained := maintainedSpells[st.Name]; maintained {
			continue
		}
		for _, effect := range st.Effects {
			s.NotEqual(status.CountDuration, effect.Name, st.Name)
		}
	}
}
