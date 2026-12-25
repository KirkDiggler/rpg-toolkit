// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What a boundary says it ended (rpg-project#1448, slice "a status that ends at
// a boundary says so"): the statuses an author declared, by their own name,
// once per holder, with the reason they ended.

// heldStatus is the status an author wrote: "Cursed", ending on the beat named
// (and, when given, after the rounds named), compiled by the status compiler.
func (s *GiveStatusTestSuite) heldStatus(ends string, until *status.Until) json.RawMessage {
	out, err := status.Compile(&status.CompileInput{
		ID:     "cursed",
		Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"` + ends + `"}],"again":"refused"}`),
		Until:  until,
	})
	s.Require().NoError(err)
	return out.Library
}

// heldByHeroAndBard gives the hero (who also carries `carried`, conditions of
// the rules) and the bard the status, each under their own application "cursed:<id>",
// and returns what each giving handed back.
func (s *GiveStatusTestSuite) heldByHeroAndBard(
	ends string, until *status.Until, carried ...json.RawMessage,
) (fixtures *ContestDamageTestSuite, hero, bard *Output) {
	fixtures = s.fixtures()
	library := s.heldStatus(ends, until)
	give := func(interaction *Input, member string) *Output {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: interaction, Member: member, Library: library, StatusID: "cursed",
			SourceID: "hall-1", Source: cookRef(), ApplicationID: "cursed:" + member,
		})
		s.Require().NoError(err)
		return out.Resolved
	}
	hero = give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14, carried...)}, Participant{Character: fixtures.bard(1)}), heroID)
	bard = give(s.interaction(fixtures,
		Participant{Character: fixtures.sheet(hero, heroID)}, Participant{Character: fixtures.bard(1)}), bardID)

	return fixtures, hero, bard
}

// bothInteraction is the interaction both members are in, from what each giving handed back.
func (s *GiveStatusTestSuite) bothInteraction(fixtures *ContestDamageTestSuite, hero, bard *Output) *Input {
	return s.interaction(fixtures,
		Participant{Character: fixtures.sheet(hero, heroID)}, Participant{Character: fixtures.sheet(bard, bardID)})
}

// said is what the boundary door handed back about what ended.
func (s *GiveStatusTestSuite) said(out *Output) BoundaryOutcome {
	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok, "a boundary hands back a BoundaryOutcome, got %T", out.Outcome)

	return boundary
}

// A condition of the rules that lasts a turn by its own rule ends at the same
// boundary and is not told: the hero's dodging ends as their turn starts, the
// authored status beside it is the one said.
func (s *GiveStatusTestSuite) TestATurnScopedRulesConditionEndingAtTheSameBoundaryIsNotSaid() {
	dodging, err := newDodging(heroID).ToJSON()
	s.Require().NoError(err)
	fixtures, hero, bard := s.heldByHeroAndBard("next turn", nil, dodging)
	s.Require().Len(fixtures.sheet(hero, heroID).Conditions, 3, "the hero holds dodging, and the status as its two entries")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 2}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1, "positive, from the same reader: the authored status is said")
	s.Equal("Cursed", ended[0].Name)
	for _, told := range ended {
		s.NotEqual(refs.Conditions.Dodging().String(), told.Address.ConditionRef, "dodging is not said")
	}
	s.Empty(fixtures.sheet(out, heroID).Conditions, "dodging did end at this boundary, and nothing remains")
}

// A linked entry whose name cannot be read is never told as the machinery.
func (s *GiveStatusTestSuite) TestAStatusEndingThatHasNoReadableNameIsRefusedNotNamedAsTheMachinery() {
	address := dnd5eEvents.ConditionAddress{
		MemberID: heroID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "cursed:hero",
	}
	removal := dnd5eEvents.ConditionRemovedEvent{
		MemberID: address.MemberID, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "fight_ended",
	}
	reads := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{
		address: {name: "Cursed", application: "cursed:hero", role: conditions.LinkedRecipient},
	}}
	told, err := reads.statusesEnded([]dnd5eEvents.ConditionRemovedEvent{removal})
	s.Require().NoError(err)
	s.Require().Len(told, 1, "positive, from the same reader: a status whose name is read is told")

	unread := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{}}
	_, err = unread.statusesEnded([]dnd5eEvents.ConditionRemovedEvent{removal})

	s.Require().Error(err)
	s.Contains(err.Error(), "has no name that can be read, and the machinery's name is never told")
}
