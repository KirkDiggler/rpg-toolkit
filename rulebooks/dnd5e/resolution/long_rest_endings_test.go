// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

func (s *GiveStatusTestSuite) TestLongRestReportsOneNamedStatusEnding() {
	out, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: s.cursedRester()})
	s.Require().NoError(err)

	ended := out.Ended
	s.Require().Len(ended, 1, "long rest must report the one authored ending")
	end := ended[0]
	s.Equal(encounter.ResultConditionRemoved, end.Kind)
	s.Require().NotNil(end.Address)
	s.Equal(encounter.MemberID(heroID), end.Address.MemberID)
	s.Equal(refs.Conditions.LinkedEffects().String(), end.Address.ConditionRef)
	s.NotEmpty(end.Address.SourceID)
	s.Equal("Cursed", end.Name)
	s.Equal("rested", end.Reason)
	s.logRestEndings("Ended", ended)
}

func (s *GiveStatusTestSuite) TestLongRestDoesNotReportAStatusItRetains() {
	fixtures := s.fixtures()
	given, err := s.give(s.interaction(fixtures, Participant{Character: s.cursedRester()}), heroID, "well-fed:hero")
	s.Require().NoError(err)
	before := fixtures.sheet(given.Resolved, heroID)
	s.Require().Contains(s.heldRestStatusNames(before), wellFedName)

	out, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: before})
	s.Require().NoError(err)
	s.Require().Contains(s.heldRestStatusNames(out.Character), wellFedName)

	names := restEndingNames(out.Ended)
	s.Require().Contains(names, "Cursed", "the ending reader must report the status that did end")
	s.NotContains(names, wellFedName)
}

func (s *GiveStatusTestSuite) TestLongRestReportsAConcentrationRemovalOnlyInItsBreak() {
	data := s.cursedRester()
	baned := dnd5eEvents.ConditionAddress{
		MemberID: heroID, ConditionRef: refs.Conditions.Baned().String(), SourceID: heroID,
	}
	data.Conditions = append(data.Conditions,
		baneOwnerJSON(s.T(), heroID, 10, baned), baneConditionJSON(s.T(), heroID, heroID))

	out, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: data})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	hold := out.ConcentrationBreaks[0]
	s.Equal(refs.Spells.Bane().String(), hold.Spell.Ref)
	s.Equal("rest", hold.Reason)
	s.Require().Len(hold.Removed, 1)
	s.Require().Equal(&encounter.ConditionAddress{
		MemberID:     encounter.MemberID(heroID),
		ConditionKey: encounter.ConditionKey{ConditionRef: baned.ConditionRef, SourceID: baned.SourceID},
	}, hold.Removed[0].Address)

	ended := out.Ended
	s.Require().Len(ended, 1, "report the unrelated ending, not the hold or the effect it removed")
	s.Equal("Cursed", ended[0].Name)
}

func (s *GiveStatusTestSuite) TestLongRestReportsTheSameNameAndReasonAsShortRest() {
	data := s.cursedRester()
	short, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: data})
	s.Require().NoError(err)
	s.Require().Len(short.Ended, 1)
	long, err := LongRest(s.ctx, &LongRestInput{Game: rulebookGame(), Character: data})
	s.Require().NoError(err)

	ended := long.Ended
	s.Require().Len(ended, 1, "long rest must report the same authored ending as short rest")
	s.Equal(short.Ended[0].Name, ended[0].Name)
	s.Equal(short.Ended[0].Reason, ended[0].Reason)
	s.logRestEndings("ShortRest.Ended", short.Ended)
	s.logRestEndings("LongRest.Ended", ended)
}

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
