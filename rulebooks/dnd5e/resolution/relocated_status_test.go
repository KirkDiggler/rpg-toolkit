// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// relocatedLibrary is the Keep's hold written to end when its holder is
// relocated (rpg-project#989).
var relocatedLibrary = strings.NewReplacer(
	`"beat":"run_end","reason":"run_ended"`, `"beat":"relocated","reason":"relocated"`,
	`"well-fed":{"name":"Well fed"`, `"held":{"name":"Held"`,
).Replace(wellFedLibrary)

// relocateTheHero gives the library's hold to the hero and the bard, resolves a
// `relocated` boundary about the hero, and returns both sheets afterwards.
func (s *GiveStatusTestSuite) relocateTheHero(library string) (hero, bard *character.Data) {
	fixtures := s.fixtures()
	give := func(interaction *Input, member, application string) *Output {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: interaction, Member: member,
			Library: json.RawMessage(library), StatusID: "held",
			SourceID: "hall-1", Source: cookRef(), ApplicationID: application,
		})
		s.Require().NoError(err)
		return out.Resolved
	}
	hero = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}), heroID, "held:hero"), heroID)
	bard = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), bardID, "held:bard"), bardID)
	s.Require().NotEmpty(hero.Conditions)
	s.Require().NotEmpty(bard.Conditions)

	interaction := s.interaction(fixtures, Participant{Character: hero}, Participant{Character: bard})
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{{Kind: relocated, Subject: heroID}}})
	s.Require().NoError(err)
	interaction.Machine = machine
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)
	hero = sheetAfter(out, heroID, hero)
	bard = sheetAfter(out, bardID, bard)
	return hero, bard
}

// sheetAfter is a member's sheet after the resolve: the dirty copy when the
// resolve changed it, the one it was given when it did not.
func sheetAfter(out *Output, id string, given *character.Data) *character.Data {
	for _, dirty := range out.DirtyCharacters {
		if dirty.ID == id {
			return dirty
		}
	}
	return given
}
