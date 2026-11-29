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

// A RELOCATION ENDS A HOLD FOR ITS HOLDER ONLY, through resolution's own
// boundary entry: the hero set down somewhere else loses the hold for its
// authored reason, and the bard, who was not moved, keeps theirs.
func (s *GiveStatusTestSuite) TestARelocationEndsAHoldForItsHolderOnly() {
	s.Require().Contains(relocatedLibrary, `"beat":"relocated"`, "precondition: the hold ends on a relocation")
	hero, bard := s.relocateTheHero(relocatedLibrary)
	s.Empty(hero.Conditions, "the hero was relocated, so their hold ended")
	s.NotEmpty(bard.Conditions, "the bard was not relocated")
}

// A HOLD THAT DOES NOT END ON A RELOCATION IS KEPT.
func (s *GiveStatusTestSuite) TestARelocationKeepsAHoldThatEndsOnAFightStarting() {
	s.Require().Contains(heldLibrary, `"beat":"combat_start"`, "precondition: the hold ends on a fight starting")
	hero, _ := s.relocateTheHero(heldLibrary)
	s.NotEmpty(hero.Conditions, "a relocation does not end a hold that ends on a fight starting")
}
