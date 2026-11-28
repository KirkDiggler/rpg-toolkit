// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// marchActs is a status's whole when_given: the screen fades, words are shown,
// rounds pass, the holder is set down elsewhere and the screen returns.
func marchActs() []status.WhenGivenAct {
	return []status.WhenGivenAct{
		{Kind: status.WhenGivenFadeOut},
		{Kind: status.WhenGivenWords, Text: "You march through the night."},
		{Kind: status.WhenGivenRounds, Amount: 5},
		{Kind: status.WhenGivenRelocate, Text: "region-cells"},
		{Kind: status.WhenGivenFadeIn},
	}
}

// giveHoldingNothing gives a status that holds nothing: no library, no id.
func (s *GiveStatusTestSuite) giveHoldingNothing(interaction *Input, member string, acts []status.WhenGivenAct) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: interaction, Member: member, HoldsNothing: true, Name: "The march",
		SourceID: "cook", Source: cookRef(), ApplicationID: "march:" + member,
		WhenGiven: acts,
	})
}

// A STATUS THAT HOLDS SOMETHING AND MARCHES: the resolver heals what heals and
// hands the other five back, every act in the author's place. Catches: handed
// back acts dropped from the list, reordered, or reported as done.
func (s *GiveStatusTestSuite) TestAGivingDoesTheHealAndHandsBackTheRestInOrder() {
	compiled := s.compileStatus("feasted", feastedWords)
	fixtures := s.fixtures()
	acts := []status.WhenGivenAct{
		{Kind: status.WhenGivenFadeOut},
		{Kind: status.WhenGivenWords, Text: "Rest."},
		{Kind: status.WhenGivenRounds, Amount: 5},
		{Kind: status.WhenGivenRelocate, Text: "region-cells"},
		{Kind: status.WhenGivenHeal, Amount: 2},
		{Kind: status.WhenGivenFadeIn},
	}
	hero := fixtures.saver(10)
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: hero}, Participant{Character: fixtures.bard(1)}),
		Member:      heroID, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: "feasted:" + heroID, WhenGiven: acts,
	})
	s.Require().NoError(err)
	s.False(out.AlreadyHeld)
	s.NotEmpty(out.Effects, "the condition is on the sheet as before")
	s.NotEmpty(fixtures.sheet(out.Resolved, heroID).Conditions)

	s.Equal([]WhenGivenDone{
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "Rest.", ForCaller: true},
		{Kind: status.WhenGivenRounds, Amount: 5, ForCaller: true},
		{Kind: status.WhenGivenRelocate, Text: "region-cells", ForCaller: true},
		{Kind: status.WhenGivenHeal, Amount: 2, Applied: 2, HitPointsBefore: 10, HitPointsAfter: 12},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}, out.WhenGiven)
}

// GIVEN AGAIN, NOTHING: already held, no entries, no second heal.
func (s *GiveStatusTestSuite) TestGivingAMarchingStatusAgainIsAlreadyHeld() {
	compiled := s.compileStatus("feasted", feastedWords)
	fixtures := s.fixtures()
	acts := append(marchActs(), status.WhenGivenAct{Kind: status.WhenGivenHeal, Amount: 2})
	first, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(8)}, Participant{Character: fixtures.bard(1)}),
		Member:      heroID, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: "feasted:" + heroID, WhenGiven: acts,
	})
	s.Require().NoError(err)
	held := fixtures.sheet(first.Resolved, heroID)
	hp := held.HitPoints

	again, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: held}, Participant{Character: fixtures.bard(1)}),
		Member:      heroID, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: "feasted:" + heroID, WhenGiven: acts,
	})
	s.Require().NoError(err)
	s.True(again.AlreadyHeld)
	s.Empty(again.WhenGiven)
	s.Equal(hp, held.HitPoints, "no second heal")
}

// A STATUS THAT HOLDS NOTHING gives, puts nothing on the sheet, and hands all
// five acts back in order. Catches: a condition delivered anyway, or the acts
// lost with nothing to hang them on.
func (s *GiveStatusTestSuite) TestAStatusThatHoldsNothingHandsItsActsBack() {
	fixtures := s.fixtures()
	hero := fixtures.saver(10)
	before := len(hero.Conditions)
	out, err := s.giveHoldingNothing(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), heroID, marchActs())
	s.Require().NoError(err)
	s.False(out.AlreadyHeld)
	s.Empty(out.Effects)
	s.Len(hero.Conditions, before, "the member's stored conditions are unchanged")
	for _, dirty := range out.Resolved.DirtyCharacters {
		s.NotEqual(heroID, dirty.ID, "nothing changed on the sheet")
	}
	s.Equal([]WhenGivenDone{
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "You march through the night.", ForCaller: true},
		{Kind: status.WhenGivenRounds, Amount: 5, ForCaller: true},
		{Kind: status.WhenGivenRelocate, Text: "region-cells", ForCaller: true},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}, out.WhenGiven)
}

// IT IS GIVEN EVERY TIME: nothing is held, so nothing is ever already held.
// Catches: recording the application id and answering AlreadyHeld the second time.
func (s *GiveStatusTestSuite) TestAStatusThatHoldsNothingIsGivenEveryTime() {
	fixtures := s.fixtures()
	hero := fixtures.saver(10)
	for i := 0; i < 2; i++ {
		out, err := s.giveHoldingNothing(s.interaction(fixtures,
			Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), heroID, marchActs())
		s.Require().NoError(err)
		s.False(out.AlreadyHeld, "give %d", i+1)
		s.Len(out.WhenGiven, 5, "give %d", i+1)
	}
}

// HOLDS NOTHING, AND HEALS: healed by 2 every giving; refused whole to anyone
// ordinary healing refuses, as a held status is.
func (s *GiveStatusTestSuite) TestAStatusThatHoldsNothingHealsEachTimeAndIsRefusedToTheDead() {
	fixtures := s.fixtures()
	heal := []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}
	hero := fixtures.saver(10)
	first, err := s.giveHoldingNothing(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), heroID, heal)
	s.Require().NoError(err)
	s.Equal([]WhenGivenDone{{Kind: status.WhenGivenHeal, Amount: 2, Applied: 2, HitPointsBefore: 10, HitPointsAfter: 12}}, first.WhenGiven)

	saved := fixtures.sheet(first.Resolved, heroID)
	second, err := s.giveHoldingNothing(s.interaction(fixtures,
		Participant{Character: saved}, Participant{Character: fixtures.bard(1)}), heroID, heal)
	s.Require().NoError(err)
	s.False(second.AlreadyHeld)
	s.Equal([]WhenGivenDone{{Kind: status.WhenGivenHeal, Amount: 2, Applied: 2, HitPointsBefore: 12, HitPointsAfter: 14}}, second.WhenGiven)

	dead := fixtures.saver(0)
	dead.DeathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
	out, err := s.giveHoldingNothing(s.interaction(fixtures,
		Participant{Character: dead}, Participant{Character: fixtures.bard(1)}), heroID, heal)
	s.Require().ErrorIs(err, ErrBadAction)
	s.Nil(out)
	s.Empty(dead.Conditions)
}

// THE REFUSALS, each before anything is given, with its sentence.
func (s *GiveStatusTestSuite) TestTheWhenGivenRefusalsComeBeforeAnythingIsGiven() {
	compiled := s.compileStatus("fed", fedWords)
	fixtures := s.fixtures()
	march := marchActs()
	build := func(in GiveStatusInput) (*GiveStatusOutput, error) {
		in.Interaction = s.interaction(fixtures, Participant{Character: fixtures.saver(10)}, Participant{Character: fixtures.bard(1)})
		in.Member, in.SourceID, in.Source = heroID, "cook", cookRef()
		in.ApplicationID = "x:" + heroID

		return GiveStatus(s.ctx, &in)
	}
	holding := func(acts ...status.WhenGivenAct) GiveStatusInput {
		return GiveStatusInput{HoldsNothing: true, Name: "The march", WhenGiven: acts}
	}
	held := func(acts ...status.WhenGivenAct) GiveStatusInput {
		return GiveStatusInput{Library: compiled.Library, StatusID: compiled.DefinitionID, WhenGiven: acts}
	}
	withLibrary := holding(march...)
	withLibrary.Library = json.RawMessage(compiled.Library)
	withID := holding(march...)
	withID.StatusID = "fed"
	emptyLibrary := GiveStatusInput{StatusID: "fed", WhenGiven: march}

	for _, tc := range []struct {
		name string
		in   GiveStatusInput
		is   error
		said string
	}{
		{"rounds of zero", held(status.WhenGivenAct{Kind: status.WhenGivenRounds}), ErrBadAction, "when_given[0]: amount 0 is outside 1 to 1000"},
		{"rounds over 1000", held(status.WhenGivenAct{Kind: status.WhenGivenRounds, Amount: 1001}), ErrBadAction, "when_given[0]: amount 1001 is outside 1 to 1000"},
		{"words with no text", held(status.WhenGivenAct{Kind: status.WhenGivenWords}), ErrBadAction, "when_given[0]"},
		{"relocate with no place", held(march[0], status.WhenGivenAct{Kind: status.WhenGivenRelocate, Text: "  "}), ErrBadAction, "when_given[1]"},
		{"an unknown kind", held(status.WhenGivenAct{Kind: "teleport", Amount: 2}), ErrBadAction, `"teleport" is not something done when given`},
		{"holds nothing with a library", withLibrary, ErrBadAction, "a status that holds nothing has no library"},
		{"holds nothing with a status id", withID, ErrBadAction, "a status that holds nothing has no library"},
		{"holds nothing and does nothing", holding(), ErrBadAction, "a status that holds nothing and does nothing when given is nothing"},
		{"holds something with an empty library", emptyLibrary, ErrBadStatusLibrary, ""},
	} {
		s.Run(tc.name, func() {
			out, err := build(tc.in)
			s.Require().ErrorIs(err, tc.is)
			s.Contains(err.Error(), tc.said)
			s.Nil(out)
		})
	}
}

// THE HEAL OF A STATUS THAT HOLDS NOTHING IS NAMED BY WHAT THE CALLER HANDS IN:
// the healing the sheet receives names the author's words as its source and in
// its roll component, never the application id. Read from the published
// HealingReceivedEvent (no existing test reads the source's name). Catches: the
// application id standing in for the name.
func (s *GiveStatusTestSuite) TestTheHealOfAStatusThatHoldsNothingIsNamedByItsName() {
	fixtures := s.fixtures()
	interaction := s.interaction(fixtures, Participant{Character: fixtures.saver(10)}, Participant{Character: fixtures.bard(1)})
	machine, err := newGiveStatus(&GiveStatusInput{
		Interaction: interaction, Member: heroID, HoldsNothing: true, Name: "A dose",
		SourceID: "cook", Source: cookRef(), ApplicationID: "dose:" + heroID,
		WhenGiven: []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}},
	})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	var heard []dnd5eEvents.HealingReceivedEvent
	_, err = dnd5eEvents.HealingReceivedTopic.On(bus).Subscribe(s.ctx, func(_ context.Context, e dnd5eEvents.HealingReceivedEvent) error {
		heard = append(heard, e)
		return nil
	})
	s.Require().NoError(err)
	interaction.Machine = machine
	_, err = resolveOn(s.ctx, interaction, newSurface(bus))
	s.Require().NoError(err)

	s.Require().Len(heard, 1)
	s.Equal("A dose", heard[0].SourceName)
	s.Require().NotNil(heard[0].Calculation)
	s.Require().NotEmpty(heard[0].Calculation.Components)
	s.Equal("A dose", heard[0].Calculation.Components[0].Source.Name)
}

// A STATUS THAT HOLDS NOTHING NEEDS ITS NAME, and a blank one is none.
func (s *GiveStatusTestSuite) TestAStatusThatHoldsNothingNeedsItsName() {
	fixtures := s.fixtures()
	for _, name := range []string{"", "  "} {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(10)}, Participant{Character: fixtures.bard(1)}),
			Member:      heroID, HoldsNothing: true, Name: name,
			SourceID: "cook", Source: cookRef(), ApplicationID: "march:" + heroID, WhenGiven: marchActs(),
		})
		s.Require().ErrorIs(err, ErrBadAction)
		s.Contains(err.Error(), "a status that holds nothing needs its name")
		s.Nil(out)
	}
}

// A REFUSED ACT OF A STATUS THAT HOLDS NOTHING NAMES THE STATUS BY ITS SOURCE'S
// ID, never `status ""`.
func (s *GiveStatusTestSuite) TestARefusalOfAStatusThatHoldsNothingNamesItBySourceID() {
	fixtures := s.fixtures()
	acts := []status.WhenGivenAct{{Kind: status.WhenGivenFadeOut}, {Kind: status.WhenGivenRounds}}
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(10)}, Participant{Character: fixtures.bard(1)}),
		Member:      heroID, HoldsNothing: true, Name: "The march",
		SourceID: "cook", Source: core.Ref{Module: "site", Type: "statuses", ID: "marched-to-the-cells"},
		ApplicationID: "march:" + heroID, WhenGiven: acts,
	})
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), `status "marched-to-the-cells" when_given[1]: amount 0 is outside 1 to 1000`)
	s.Nil(out)
}
