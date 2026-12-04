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
		Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"` + ends + `"}],"again":"ignored"}`),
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

func (s *GiveStatusTestSuite) TestALapseSaysWhichStatusEndedOnWhom() {
	fixtures, hero, bard := s.heldByHeroAndBard("run", &status.Until{Rounds: 2})
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions, "the hero holds the status before the boundary")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "cursed:" + heroID}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1, "one status ending on one holder is told once")
	s.Equal(encounter.ResultConditionRemoved, ended[0].Kind)
	s.Equal("Cursed", ended[0].Name)
	s.Equal("rounds_passed", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	s.Equal(refs.Conditions.LinkedEffects().String(), ended[0].Address.ConditionRef)
	s.Equal(0, s.said(out).Announced, "a lapse is not a crossing")
	s.Empty(fixtures.sheet(out, heroID).Conditions, "the status is gone from the sheet handed back")
}

func (s *GiveStatusTestSuite) TestAFightEndingSaysWhichStatusEndedOnWhom() {
	fixtures, hero, bard := s.heldByHeroAndBard("fight ends", nil)
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions, "the hero holds the status before the boundary")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.CombatEnded, Subject: heroID, Round: 1}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1, "one status ending on one holder is told once")
	s.Equal("Cursed", ended[0].Name)
	s.Equal("fight_ended", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	s.Equal(1, s.said(out).Announced)
	s.Empty(fixtures.sheet(out, heroID).Conditions, "the status is gone from the sheet handed back")
}

func (s *GiveStatusTestSuite) TestAFightStartingSaysWhichStatusEndedOnWhom() {
	fixtures, hero, bard := s.heldByHeroAndBard("fight starts", nil)
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions, "the hero holds the status before the boundary")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: combatStarted, Subject: heroID, Round: 1}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1, "one status ending on one holder is told once")
	s.Equal("Cursed", ended[0].Name)
	s.Equal("fight_started", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	s.Equal(1, s.said(out).Announced)
	s.Empty(fixtures.sheet(out, heroID).Conditions, "the status is gone from the sheet handed back")
}

func (s *GiveStatusTestSuite) TestAHoldersNextTurnSaysWhichStatusEndedOnWhom() {
	fixtures, hero, bard := s.heldByHeroAndBard("next turn", nil)
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions, "the hero holds the status before the boundary")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: heroID, Round: 2}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1, "one status ending on one holder is told once")
	s.Equal("Cursed", ended[0].Name)
	s.Equal("next_turn", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	s.Equal(1, s.said(out).Announced)
	s.Empty(fixtures.sheet(out, heroID).Conditions, "the status is gone from the sheet handed back")
}

// A relocation is a boundary of this door too: the status ending on it is said.
func (s *GiveStatusTestSuite) TestARelocationSaysWhichStatusEndedOnWhom() {
	fixtures, hero, bard := s.heldByHeroAndBard("relocated", nil)
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions, "the hero holds the status before the boundary")

	out := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: relocated, Subject: heroID}}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 1)
	s.Equal("Cursed", ended[0].Name)
	s.Equal("relocated", ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
}

func (s *GiveStatusTestSuite) TestTwoMembersHoldingTheStatusAreEachNamedOnceForTheirOwn() {
	fixtures, hero, bard := s.heldByHeroAndBard("fight starts", nil)
	s.Require().NotEmpty(fixtures.sheet(hero, heroID).Conditions)
	s.Require().NotEmpty(fixtures.sheet(bard, bardID).Conditions)

	out := s.boundary(s.bothInteraction(fixtures, hero, bard), &BoundaryInput{Crossed: []encounter.Boundary{
		{Kind: combatStarted, Subject: heroID, Round: 1},
		{Kind: combatStarted, Subject: bardID, Round: 1},
	}})

	ended := s.said(out).Ended
	s.Require().Len(ended, 2, "one telling per holder")
	s.Equal("Cursed", ended[0].Name)
	s.Equal(encounter.MemberID(heroID), ended[0].Address.MemberID)
	s.Equal("Cursed", ended[1].Name)
	s.Equal(encounter.MemberID(bardID), ended[1].Address.MemberID)
	s.Empty(fixtures.sheet(out, heroID).Conditions)
	s.Empty(fixtures.sheet(out, bardID).Conditions)
}

// A boundary that ends nothing an author declared says nothing: the bard's
// status ends when a fight ends, and only the bard's turn starts.
func (s *GiveStatusTestSuite) TestABoundaryThatEndsNothingAuthoredSaysNothing() {
	fixtures, hero, bard := s.heldByHeroAndBard("fight ends", nil)
	ending := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.CombatEnded, Subject: heroID, Round: 1}}})
	s.Require().Len(s.said(ending).Ended, 1, "positive, from the same reader: a fight's end is said")

	quiet := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.TurnStarted, Subject: bardID, Round: 2}}})

	s.Empty(s.said(quiet).Ended)
	s.Equal(1, s.said(quiet).Announced, "the boundary did run")
}

// A condition of the rules that lasts a turn by its own rule ends at the same
// boundary and is not told: the hero's dodging ends as their turn starts, the
// authored status beside it is the one said.
func (s *GiveStatusTestSuite) TestATurnScopedRulesConditionEndingAtTheSameBoundaryIsNotSaid() {
	dodging, err := conditions.NewDodgingCondition(heroID).ToJSON()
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

// A timer whose status already ended fires harmlessly: nothing is said and
// nothing fails.
func (s *GiveStatusTestSuite) TestALapseForAnApplicationNobodyHoldsSaysNothing() {
	fixtures, hero, bard := s.heldByHeroAndBard("run", &status.Until{Rounds: 2})
	held := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "cursed:" + heroID}}})
	s.Require().Len(s.said(held).Ended, 1, "positive, from the same reader: a held application's lapse is said")

	nobody := s.boundary(s.bothInteraction(fixtures, hero, bard),
		&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "cursed:nobody"}}})

	s.Empty(s.said(nobody).Ended)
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
