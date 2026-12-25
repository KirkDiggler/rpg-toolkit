// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A second giving of a status that says `again: starts over` is a giving
// (rpg-project#1448, #1564): what the status does when given is done again, by
// the code a first giving uses, and nothing new is put on the member.

// restoredWords is a status that heals 5 when given and says a second giving
// starts over.
const restoredWords = `{"name":"Restored","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":[{"heal":5}],"maintenance":[{"ends_on":"run"}],"again":"starts over"}`

// marchWords is a status whose when-given is all for the caller.
const marchWords = `{"name":"The march","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":["fade_out",{"words":"You march through the night."},{"rounds":5},"fade_in"],` +
	`"maintenance":[{"ends_on":"run"}],"again":"starts over"}`

// giveAs gives a compiled status as the session does, carrying the status's
// own answer to a second giving.
func (s *GiveStatusTestSuite) giveAs(interaction *Input, compiled *status.CompileOutput, member string) (*GiveStatusOutput, error) {
	return GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: interaction, Member: member,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + member,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
}

// TEST 2. A second giving that starts over lists the caller's acts again,
// marked for the caller, in the author's order.
func (s *GiveStatusTestSuite) TestAStartsOverGivingListsTheCallersActsAgainInOrder() {
	compiled := s.compileStatus("march", marchWords)
	fixtures := s.fixtures()
	hero := fixtures.saver(10)
	first, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().NoError(err)
	s.Require().Len(first.WhenGiven, 4, "the first giving listed the four acts")
	given := fixtures.sheet(first.Resolved, heroID)
	s.Require().NotEmpty(given.Conditions)

	again, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: given}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().NoError(err)

	s.True(again.AlreadyHeld)
	s.True(again.StartedOver)
	s.Equal([]WhenGivenDone{
		{Kind: status.WhenGivenFadeOut, ForCaller: true},
		{Kind: status.WhenGivenWords, Text: "You march through the night.", ForCaller: true},
		{Kind: status.WhenGivenRounds, Amount: 5, ForCaller: true},
		{Kind: status.WhenGivenFadeIn, ForCaller: true},
	}, again.WhenGiven)
}

// TEST 4. A second giving, of a status that heals and starts over, to a member
// ordinary healing refuses is refused whole with the first giving's sentence.
func (s *GiveStatusTestSuite) TestAStartsOverGivingToAMemberHealingRefusesIsRefusedWhole() {
	compiled := s.compileStatus("restored", restoredWords)
	fixtures := s.fixtures()
	wolf := fixtures.wolfData()
	wolf.HitPoints = 1
	first, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Monster: wolf}), compiled, wolfID)
	s.Require().NoError(err)
	s.Require().NotNil(first, "a living monster is given the status")
	wounded := s.monsterSheet(first.Resolved, wolfID)
	downed := s.struck(fixtures, wounded)
	s.Require().Equal(0, downed.HitPoints, "the strike door downed the monster")

	// The sentence a first giving gets: the same status, not yet held.
	refusedFirst, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(14)}, Participant{Monster: downed}),
		Member:      wolfID, Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: "cook", Source: cookRef(), ApplicationID: "another:" + wolfID,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
	s.Require().ErrorIs(err, ErrBadAction)
	s.Require().Nil(refusedFirst)
	firstSentence := err.Error()
	s.Require().Contains(firstSentence, "target cannot receive healing")

	out, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Monster: downed}), compiled, wolfID)

	s.Require().ErrorIs(err, ErrBadAction)
	s.Equal(firstSentence, err.Error(), "the sentence a first giving gets")
	s.Nil(out, "nothing was done: no output, no sheet to save")
}

// struck is the monster after the hero's blow, through the strike door with
// decided dice: the sheet the door handed back.
func (s *GiveStatusTestSuite) struck(fixtures *ContestDamageTestSuite, target *monster.Data) *monster.Data {
	interaction := s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}, Participant{Monster: target})
	interaction.Machine = NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(),
		Roller: &sequenceRoller{singles: []int{18, 18}, pair: []int{6, 6}},
	})
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)

	return s.monsterSheet(out, wolfID)
}
