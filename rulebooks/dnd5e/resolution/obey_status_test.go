// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAGrovelEndsAStatusThatEndsWhenProneIsGivenByTheOneRoad: the hero
// keeps Bowed up by concentration, and Bowed ends when prone is given.
// Commanded to grovel, she is given prone as a status, so Bowed hears it
// and ends: told once as her hold's break (given_prone) with its removal,
// and gone from her sheet. Prone is what the word imposed.
func (s *GiveStatusStatusesTestSuite) TestAGrovelEndsAStatusThatEndsWhenProneIsGivenByTheOneRoad() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	maps.Copy(site, s.compiled("bowed", `{"name":"Bowed","maintenance":[{"concentration":"constitution"},{"ends_when_given":"prone"}],"again":"refused"}`))
	game, err := shapesGame(site, nil)
	s.Require().NoError(err)
	s.scenes.game = game
	bowed, err := s.give(GiveStatusInput{Member: heroID, SourceID: heroID, StatusID: "bowed", ApplicationID: "b-1"}, s.party(nil)...)
	s.Require().NoError(err)
	s.Contains(links(statusesOf(bowed.Resolved, heroID)), "bowed")

	out, err := Obey(s.ctx, &ObeyInput{Interaction: &Input{
		World: s.scenes.world(), Participants: s.party(bowed.Resolved), Game: s.scenes.game,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	}, Member: heroID, CasterID: courierClericID, Word: wordGrovel, Source: *refs.Statuses.Commanded()})
	s.Require().NoError(err)

	held := links(statusesOf(out.Resolved, heroID))
	s.Contains(held, "prone", "she is prone, as a status")
	s.NotContains(held, "bowed", "Bowed ended when prone was given")
	s.Require().Len(out.Effects, 1)
	s.Equal(ImposedStatusGiven, out.Effects[0].Kind)
	s.Equal(status.RefOf("prone").String(), out.Effects[0].Ref.String())
	s.Require().Len(out.Resolved.ConcentrationBreaks, 1, "her hold's break is told once")
	brk := out.Resolved.ConcentrationBreaks[0]
	s.Equal(heroID, string(brk.Caster))
	s.Equal("Bowed", brk.Spell.Name)
	s.Equal("given_prone", brk.Reason)
	s.Equal("Prone was given to its holder", brk.Description)
	s.Require().Len(brk.Removed, 1, "Bowed's own row is kept (rpg-project#2071)")
	s.Equal("Bowed", brk.Removed[0].Name)
	s.False(endedHas(out.Resolved, heroID, status.RefOf("bowed").String()), "told under the break, not again on Ended")
}
