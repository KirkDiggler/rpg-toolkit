// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What a status that ends is told as (rpg-project#1448, slice "a status ends by
// its own name"): the name its holder knows it by, once per holder.

// cursedLibrary is the status an author wrote: "Cursed", which ends at a rest.
func (s *GiveStatusTestSuite) cursedLibrary(ends string) json.RawMessage {
	out, err := status.Compile(&status.CompileInput{
		ID:     "cursed",
		Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"` + ends + `"}],"again":"refused"}`),
	})
	s.Require().NoError(err)
	return out.Library
}

// cursedBoth gives hero and bard the status, each under their own application,
// and returns both sheets.
func (s *GiveStatusTestSuite) cursedBoth(ends string) (hero, bard *character.Data) {
	fixtures := s.fixtures()
	library := s.cursedLibrary(ends)
	give := func(interaction *Input, member string) *Output {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: interaction, Member: member, Library: library, StatusID: "cursed",
			SourceID: "hall-1", Source: cookRef(), ApplicationID: "cursed:" + member,
		})
		s.Require().NoError(err)
		return out.Resolved
	}
	hero = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}), heroID), heroID)
	bard = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), bardID), bardID)
	s.Require().NotEmpty(hero.Conditions)
	s.Require().NotEmpty(bard.Conditions)
	return hero, bard
}

// A condition of the rules is told exactly as before: Rage by its catalogue
// name, once.
func (s *GiveStatusTestSuite) TestRageEndingAtARestIsToldAsItWas() {
	fixtures := s.fixtures()
	raging, err := ragingForTest(s.T(), heroID).ToJSON()
	s.Require().NoError(err)

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: fixtures.saver(14, raging)})
	s.Require().NoError(err)

	s.Require().Len(out.Ended, 1)
	s.Equal("Raging", out.Ended[0].Name)
	s.Equal(refs.Conditions.Raging().String(), out.Ended[0].Address.ConditionRef)
}

// coordinatorOf is the address of the coordinator entry the hero's sheet holds.
func (s *GiveStatusTestSuite) coordinatorOf(hero *character.Data) dnd5eEvents.ConditionAddress {
	var owner dnd5eEvents.ConditionAddress
	for _, raw := range hero.Conditions {
		var held struct {
			Role            string `json:"role"`
			MemberID        string `json:"member_id"`
			AddressSourceID string `json:"address_source_id"`
		}
		s.Require().NoError(json.Unmarshal(raw, &held))
		if held.Role == "coordinator" {
			owner = dnd5eEvents.ConditionAddress{
				MemberID: held.MemberID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: held.AddressSourceID,
			}
		}
	}
	s.Require().NotEmpty(owner.SourceID, "the hero holds the status's coordinator")

	return owner
}
