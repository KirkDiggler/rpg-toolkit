// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SavesSuite is the bench's saves_test.go, as far as the statuses go: an
// effect asks for a save, the result comes back as an event, and another
// effect of the same status goes on from it. Rolling is the courier's (the
// plan's task 5); the suite fires the results itself.
type SavesSuite struct {
	suite.Suite
	game *status.Game
}

func TestSavesSuite(t *testing.T) { suite.Run(t, new(SavesSuite)) }

func (s *SavesSuite) SetupTest() {
	s.game = siteGame(s.T(), benchSaves)
}

// result is the save result for for, passed or failed.
func result(what effects.Value, save effects.Value) effects.Event {
	return event(status.SaveResult, facts{status.FacetFor: what, status.FacetSave: save})
}

func (s *SavesSuite) TestWolfsBite() {
	wolf := status.Held{given(s.T(), s.game, "wolf's bite", nil)}
	s.Equal([]status.AskSave{{To: "target", Ability: status.Str, DC: 11, For: "bite"}},
		status.Of[status.AskSave](asked(wolf, event(status.Damage, nil))))
	s.Equal([]status.Do{status.Apply{Status: "prone", To: "saver"}}, asked(wolf, result("bite", status.Failed)), "the squire fails")
	s.Empty(asked(wolf, result("bite", status.Passed)), "the knight passes")
}

func (s *SavesSuite) TestBurningHands() {
	wizard := status.Held{given(s.T(), s.game, "burning hands", map[string]any{"full": 6, "half": 3})}
	s.Equal([]status.AskSave{{To: "targets", Ability: status.Dex, DC: 13, For: "burning hands"}},
		status.Of[status.AskSave](asked(wizard, event(status.Cast, nil))))
	s.Equal([]status.Do{status.DealDamage{Amount: 6, Type: status.Fire, To: "saver"}}, asked(wizard, result("burning hands", status.Failed)))
	s.Equal([]status.Do{status.DealDamage{Amount: 3, Type: status.Fire, To: "saver"}}, asked(wizard, result("burning hands", status.Passed)))

	barbarian := status.Held{given(s.T(), s.game, "danger sense", nil)}
	s.Equal(status.ModeAdvantage, rollMode(asked(barbarian, event(status.Save, facts{status.FacetAbility: status.Dex}))))
	ghoul := status.Held{given(s.T(), s.game, "paralyzed", nil)}
	s.Equal([]status.AutoFail{{}}, status.Of[status.AutoFail](asked(ghoul, event(status.Save, facts{status.FacetAbility: status.Dex}))))
}

func (s *SavesSuite) TestConcentration() {
	concentrating := given(s.T(), s.game, "concentrating", map[string]any{"link": "bless#1"})
	concentrating.Link = "bless#1"
	cleric := status.Held{concentrating}

	s.Equal([]status.Do{status.AskSave{To: "holder", Ability: status.Con, DC: 10, For: "concentration"}},
		asked(cleric, event(status.Damaged, nil)), "the cleric is hit")
	_, cleric, gone := cleric.Hear(result("concentration", status.Passed))
	s.Empty(gone, "passed")
	dos, cleric, gone := cleric.Hear(result("concentration", status.Failed))
	s.Equal([]effects.Gone{{Status: "concentrating", Link: "bless#1", Why: effects.ByRule}}, gone, "failed")
	s.Equal([]status.Do{status.End{Link: "bless#1", To: "everyone"}}, dos)
	s.Empty(cleric)
}
