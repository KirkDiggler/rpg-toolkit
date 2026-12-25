// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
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
