// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// cursedRester gives the same authored rest-ending status the short rest pins.
func (s *GiveStatusTestSuite) cursedRester() *character.Data {
	fixtures := s.fixtures()
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(14)}),
		Member:      heroID, Library: s.cursedLibrary("rest"), StatusID: "cursed",
		SourceID: "hall-1", Source: cookRef(), ApplicationID: "cursed:hero",
	})
	s.Require().NoError(err)
	data := fixtures.sheet(out.Resolved, heroID)
	s.Require().Contains(s.heldRestStatusNames(data), "Cursed")
	return data
}

func (s *GiveStatusTestSuite) heldRestStatusNames(data *character.Data) []string {
	s.T().Helper()
	var names []string
	for _, raw := range data.Conditions {
		var held conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(raw, &held))
		if held.Bindings != nil {
			names = append(names, held.Bindings.Name)
		}
	}
	return names
}

func restEndingNames(ended []encounter.ActivationResult) []string {
	var names []string
	for _, entry := range ended {
		names = append(names, entry.Name)
	}
	return names
}

func (s *GiveStatusTestSuite) logRestEndings(label string, ended []encounter.ActivationResult) {
	s.T().Helper()
	raw, err := json.Marshal(ended)
	s.Require().NoError(err)
	s.T().Logf("%s: %s", label, raw)
}
