// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"maps"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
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
	}, Member: heroID, Compulsion: status.Compelled{Word: status.CompelGrovel, By: courierClericID}, Source: *refs.Statuses.Commanded()})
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

// TestEveryCompulsionARulebookStatusHoldsIsObeyed: each rulebook status
// that compels its holder with no word hole (turned; commanded's word is
// Command's menu, held by TestEveryWordOnCommandsMenuIsAWordThisPackageObeys)
// is given, read off its holder's sheet and obeyed from its data, its cause
// its own ref. Catches: a held turned whose turn is refused, which would
// stop its holder's turn in play.
func (s *ObeyTestSuite) TestEveryCompulsionARulebookStatusHoldsIsObeyed() {
	var ids []string
	for _, st := range status.Rulebook() {
		for _, e := range st.Effects {
			for _, do := range e.Do {
				if c, ok := do.(status.Compelled); ok && !strings.HasPrefix(c.Word, "$") {
					ids = append(ids, st.Name)
				}
			}
		}
	}
	s.Require().Contains(ids, "turned", "the rulebook's turned compels its holder")
	for _, id := range ids {
		s.Run(id, func() {
			moved := s.obeyed(s.heldCompulsion(rulebookGame(), id, nil), *status.RefOf(id))
			s.Equal(status.RefOf(id).String(), moved.Ref.String())
			s.Equal(combatActions.MoveAway, moved.Move.Policy, "it runs from its giver")
			s.Equal(bardID, moved.Move.AnchorID)
		})
	}
}
