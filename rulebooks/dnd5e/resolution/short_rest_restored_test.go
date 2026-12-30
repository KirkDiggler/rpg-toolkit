// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 short_rest_test.go. The legacy Bless hold (a
// linked_effects owner with two blessed children) is the rester concentrating
// on Bane (link bane-1), with baned under that link on the rester and the
// ally; the hold's turn count is gone, since a status concentration carries
// none (an hour-plus hold and a one-minute hold are the same record).
// The spell's lasting (spell_lasting under bane-1), which every cast of a
// concentration spell gives its caster, is what a rest ends; its ending
// ends the hold through the link.

// baneLasting is the rester's lasting for the Bane cast under bane-1, its
// ten rounds the host's count.
func baneLasting() status.Data {
	return status.Data{ID: status.SpellLastingID, Link: "bane-1",
		With: map[string]any{"link": "bane-1", status.NumberRounds: 10}}
}

// baneHold is the rester concentrating on Bane, holding baned on bane-1, and
// the ally holding baned on bane-1.
func (s *ShortRestTestSuite) baneHold() (rester, ally *character.Data) {
	baned := status.Data{ID: "baned", Link: "bane-1", With: map[string]any{status.GiverHole: shortResterID}}
	rester = s.rester()
	rester.Statuses = append(heldBaneConcentration(), baneLasting(), baned)
	for i := range rester.Statuses {
		if rester.Statuses[i].ID != "baned" {
			// The hold remembers whom its Bane reached (rpg-project#1932).
			rester.Statuses[i].Marks = append(rester.Statuses[i].Marks, status.ReachPrefix+"member:"+restAllyID)
		}
	}
	ally = s.rester()
	ally.ID, ally.Name = restAllyID, "Rest Ally"
	ally.Statuses = []status.Data{baned}
	return rester, ally
}

func (s *ShortRestTestSuite) TestAOneMinuteHoldEndsAndIsNamed() {
	rester, ally := s.baneHold()

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(),
		Character: rester, Others: []Participant{{Character: ally}},
	})
	s.Require().NoError(err)

	s.Require().Len(out.ConcentrationBreaks, 1, "one hold, one break")
	held := out.ConcentrationBreaks[0]
	s.Equal(encounter.MemberID(shortResterID), held.Caster)
	s.Equal(refs.Spells.Bane().String(), held.Spell.Ref)
	s.Equal(string(status.ReasonRested), held.Reason, "the rulebook ends a hold on any rest: rested")
	removedFrom := make([]encounter.MemberID, 0, len(held.Removed))
	for _, removed := range held.Removed {
		s.Require().NotNil(removed.Address)
		s.Equal(status.RefOf("baned").String(), removed.Address.StatusRef)
		removedFrom = append(removedFrom, removed.Address.MemberID)
	}
	s.ElementsMatch([]encounter.MemberID{shortResterID, restAllyID}, removedFrom)

	s.Empty(out.Character.Statuses, "the hold and the rester's own baned are gone")
	s.Empty(out.Ended, "the hold and its effects are the break's to report")

	s.Require().Len(out.DirtyCharacters, 1)
	s.Equal(restAllyID, out.DirtyCharacters[0].ID)
	s.Empty(out.DirtyCharacters[0].Statuses)
	s.Equal(0, out.DirtyCharacters[0].Resources[resources.SecondWind].Current,
		"the ally did not rest: its short-rest pool stays spent")
}

func (s *ShortRestTestSuite) TestAHoldReachingAMemberNotPassedInRefuses() {
	rester, _ := s.baneHold()
	before, err := json.Marshal(rester)
	s.Require().NoError(err)

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: rester})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn)
	s.Require().NotErrorIs(err, ErrBadParticipant, "every sheet handed in loaded")
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{restAllyID}, missing.Missing)
	s.Equal([]string{shortResterID}, missing.Givers)
	s.Equal("bane-1", missing.Link)
	s.Require().Nil(out)

	after, err := json.Marshal(rester)
	s.Require().NoError(err)
	s.Require().JSONEq(string(before), string(after), "the caller's record must not move")
}

func (s *ShortRestTestSuite) TestAHoldStripsItsEffectFromAMonster() {
	const goblinID = "rest-goblin"
	goblin := monsters.NewGoblin(goblinID).ToData()
	goblin.Statuses = []status.Data{{ID: "baned", Link: "bane-1", With: map[string]any{status.GiverHole: shortResterID}}}
	rester := s.rester()
	rester.Statuses = append(heldBaneConcentration(), baneLasting())

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(),
		Character: rester, Others: []Participant{{Monster: goblin}},
	})
	s.Require().NoError(err)

	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal(refs.Spells.Bane().String(), out.ConcentrationBreaks[0].Spell.Ref)
	s.Empty(out.DirtyCharacters)
	s.Require().Len(out.DirtyMonsters, 1)
	s.Equal(goblinID, out.DirtyMonsters[0].ID)
	s.Empty(out.DirtyMonsters[0].Statuses, "Baned came off the goblin")
}
