// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sightSeesThrough is a status no author's words can say: its holder sees
// through every veil for 60 feet. It is joined to the verb's game in the
// rules' own shape ([status.Game.WithShapes]): there are no site statuses
// (rpg-project#1932) and the world's list takes author's words alone, so no
// host can hold it yet, and the session's sight seam is asked of it here.
const (
	sightSeesThrough      = "fog-sight"
	sightSeesThroughShape = `{"again":"replace","effects":[{"name":"see","on":["sight"],"do":[{"kind":"sees_through","veil":"any","feet":60}]}]}`
)

// TestAnObserverWhoSeesThroughSeesAcrossTheCloudsPlace: alice holds a
// status that sees through every veil for 60 feet; the session's Veils
// answer for Fog Cloud's place veils sight and lets her see 60 feet
// through it, while bob, holding nothing of the kind, sees nothing through
// it. The control: before she holds it, nobody does.
func (s *StatusesGameSuite) TestAnObserverWhoSeesThroughSeesAcrossTheCloudsPlace() {
	party := s.kitchen(nil)
	party.Monsters = nil
	launchScene(s.T(), s.mgr, party)

	veils := func() encounter.PlaceVeil {
		scope, err := s.mgr.openForChange(s.ctx, "veils", "sess")
		s.Require().NoError(err)
		scope.data.Places = map[string][]status.Data{"cloud": {{ID: status.FogCloudID}}}
		game, err := scope.game()
		s.Require().NoError(err)
		shaped, err := game.WithShapes(map[string]json.RawMessage{sightSeesThrough: json.RawMessage(sightSeesThroughShape)})
		s.Require().NoError(err)
		scope.standing.facts.game = shaped
		out, err := sheetSeam(scope.standing).Veils([]encounter.MemberID{"alice", "bob"}, []string{"cloud"})
		s.Require().NoError(err)
		return out["cloud"]
	}

	control := veils()
	s.Require().True(control.Veiled, "the cloud veils sight")
	s.Require().Empty(control.Feet, "control: without it nobody sees through")

	s.chars.byID["alice"].Statuses = append(s.chars.byID["alice"].Statuses, status.Data{ID: sightSeesThrough})
	answer := veils()
	s.True(answer.Veiled)
	s.Equal(map[encounter.MemberID]int{"alice": 60}, answer.Feet, "she sees 60 feet through it; bob does not")
}
