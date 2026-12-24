// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// LifecycleSuite is the bench's lifecycle_test.go: four statuses that once
// used a pool only to remember, written with endings and once_per.
type LifecycleSuite struct {
	suite.Suite
	game *status.Game
}

func TestLifecycleSuite(t *testing.T) { suite.Run(t, new(LifecycleSuite)) }

func (s *LifecycleSuite) SetupTest() {
	s.game = siteGame(s.T(), benchLifecycle)
}

// hold is the status called id, given with a link to fill its hole.
func (s *LifecycleSuite) hold(id string) status.Held {
	return status.Held{given(s.T(), s.game, id, map[string]any{"link": "bless#1"})}
}

func (s *LifecycleSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
}

// Sneak attack's once per turn survives a save and a load.
func (s *LifecycleSuite) TestSneakAttackSavedAndLoaded() {
	rogue := s.hold("sneak attack")
	hit := func() []string {
		dos, after := rogue.Fire(event(status.Damage, facts{status.FacetFinesse: status.Yes}))
		rogue = after
		return bonusDice(dos)
	}
	s.Equal([]string{"1d6"}, hit(), "first hit")
	s.Equal([]string{}, hit(), "second hit")

	saved, err := status.ToData(rogue[0])
	s.Require().NoError(err)
	data, err := json.Marshal(saved)
	s.Require().NoError(err)
	s.JSONEq(`{"id":"sneak attack","with":{"link":"bless#1"},"marks":["once sneak attack"]}`, string(data))

	loaded, err := s.game.Load(&status.LoadInput{Saved: saved})
	s.Require().NoError(err)
	rogue = status.Held{loaded.Status}
	s.Equal([]string{}, hit(), "loaded, a third hit")
	_, rogue = rogue.Fire(event(status.TurnStart, nil))
	s.Equal([]string{"1d6"}, hit(), "next turn")
}

// Rage ends at a turn end unless the holder attacked or was hit since.
func (s *LifecycleSuite) TestRage() {
	barbarian := s.hold("rage")
	turn := func(during ...string) {
		for _, subject := range during {
			_, barbarian = barbarian.Fire(event(effectsSubject(subject), nil))
		}
		_, barbarian = barbarian.Fire(event(status.TurnEnd, nil))
	}
	turn("attack")
	s.Equal([]string{"rage"}, heldNames(barbarian), "a turn with an attack")
	turn("damaged")
	s.Equal([]string{"rage"}, heldNames(barbarian), "a turn where it was only hit")
	turn()
	s.Empty(barbarian, "a turn of nothing")
}

// Dodging ends at the holder's next turn start.
func (s *LifecycleSuite) TestDodging() {
	dodger := s.hold("dodging")
	dos, dodger := dodger.Fire(event(status.Attacked, nil))
	s.Equal(status.ModeDisadvantage, rollMode(dos))
	s.Equal([]string{"dodging"}, heldNames(dodger), "attacked")
	_, dodger = dodger.Fire(event(status.TurnStart, nil))
	s.Empty(dodger, "its turn starts")
}

// Concentration ends on a failed save, and its last word ends its link
// on everyone.
func (s *LifecycleSuite) TestConcentrating() {
	cleric := s.hold("concentrating")
	_, cleric = cleric.Fire(event(status.SaveResult, facts{status.FacetFor: "concentration", status.FacetSave: status.Passed}))
	s.Equal([]string{"concentrating"}, heldNames(cleric), "save passed")
	dos, cleric := cleric.Fire(event(status.SaveResult, facts{status.FacetFor: "concentration", status.FacetSave: status.Failed}))
	s.Empty(cleric, "save failed")
	s.Equal([]status.End{{Link: "bless#1", To: "everyone"}}, status.Of[status.End](dos), "its last word")
}
