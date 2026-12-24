// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ConcentrationKindsSuite is the bench's concentration_test.go, as far as
// the statuses go: a spell gives its statuses and concentrating under one
// link, and when concentrating ends it ends that link on everyone.
// Carrying the gives and ends out is the courier's (the plan's task 5).
type ConcentrationKindsSuite struct {
	suite.Suite
	game *status.Game
}

func TestConcentrationKindsSuite(t *testing.T) { suite.Run(t, new(ConcentrationKindsSuite)) }

func (s *ConcentrationKindsSuite) SetupTest() {
	s.game = siteGame(s.T(), benchSpells)
}

func (s *ConcentrationKindsSuite) TestBlessAndHex() {
	cast := func(spell, link string) []status.Apply {
		dos, _ := status.Held{given(s.T(), s.game, spell, map[string]any{"link": link})}.Fire(event(status.Cast, nil))
		return status.Of[status.Apply](dos)
	}
	s.Equal([]status.Apply{
		{Status: "blessed", To: "targets", Link: "bless#1"},
		{Status: "concentrating", To: "holder", Link: "bless#1", With: map[string]any{"link": "bless#1"}},
	}, cast("bless", "bless#1"))
	s.Equal([]status.Apply{
		{Status: "hexed", To: "targets", Link: "hex#1"},
		{Status: "concentrating", To: "holder", Link: "hex#1", With: map[string]any{"link": "hex#1"}},
	}, cast("hex", "hex#1"))

	fighter := status.Held{given(s.T(), s.game, "blessed", nil)}
	s.Equal([]string{"1d4"}, bonusDice(asked(fighter, event(status.Attack, nil))), "the fighter attacks")
	ogre := status.Held{given(s.T(), s.game, "hexed", nil)}
	s.Equal(status.ModeDisadvantage, rollMode(asked(ogre, event(status.Check, nil))))
}

func (s *ConcentrationKindsSuite) TestLosingIt() {
	concentrating := given(s.T(), s.game, "concentrating", map[string]any{"link": "bless#1"})
	concentrating.Link = "bless#1"
	cleric := status.Held{concentrating}

	dos, cleric, gone := cleric.Hear(event(status.Damaged, facts{status.FacetSave: status.Passed}))
	s.Empty(dos, "hit, and holds on")
	s.Empty(gone)
	dos, cleric, gone = cleric.Hear(event(status.Damaged, facts{status.FacetSave: status.Failed}))
	s.Empty(cleric, "hit, and loses it")
	s.Equal([]effects.Gone{{Status: "concentrating", Link: "bless#1", Why: effects.ByRule}}, gone)
	s.Equal([]status.End{{Link: "bless#1", To: "everyone"}}, status.Of[status.End](dos), "its last word")

	// What the courier does with that end, on the fighter.
	blessed := given(s.T(), s.game, "blessed", nil)
	blessed.Link = "bless#1"
	_, fighter := status.Held{blessed}.End(func(held status.Status) bool { return held.Link == "bless#1" })
	s.Empty(fighter)
}
