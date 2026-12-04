// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A second giving of a status that says `again: starts over` is a giving
// (rpg-project#1448, #1564): what the status does when given is done again, by
// the code a first giving uses, and nothing new is put on the member.

// restoredWords is a status that heals 5 when given and says a second giving
// starts over.
const restoredWords = `{"name":"Restored","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":[{"heal":5}],"maintenance":[{"ends_on":"run"}],"again":"starts over"}`

// restoredIgnoredWords is the same status, ignoring a second giving.
const restoredIgnoredWords = `{"name":"Restored","changes":[{"advantage":"checks","when":{"ability":"charisma"}}],` +
	`"when_given":[{"heal":5}],"maintenance":[{"ends_on":"run"}],"again":"ignored"}`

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

// bitten is the hero after the wolf's bite, through the strike door with
// decided dice: the sheet the door handed back.
func (s *GiveStatusTestSuite) bitten(fixtures *ContestDamageTestSuite, hero *character.Data) *character.Data {
	wolf := monsters.NewWolf(wolfID).ToData()
	interaction := s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}, Participant{Monster: wolf})
	interaction.Machine = NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: wolf.Actions[0],
		Roller: &sequenceRoller{singles: []int{18, 18}, pair: []int{3, 4}},
	})
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)

	return fixtures.sheet(out, heroID)
}

// TEST 1. A second giving of a status that heals and starts over heals again,
// says it started over, and puts nothing new on the member.
func (s *GiveStatusTestSuite) TestAStartsOverGivingHealsAgainAndPutsNothingNewOnTheMember() {
	compiled := s.compileStatus("restored", restoredWords)
	fixtures := s.fixtures()
	first, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.saver(9)}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().NoError(err)
	s.Require().NotEmpty(first.Effects, "the first giving put the status on the member")
	given := fixtures.sheet(first.Resolved, heroID)
	s.Require().Equal(14, given.HitPoints, "the first giving healed 9 to 14")
	s.Require().NotEmpty(given.Conditions, "the status is on the sheet")
	held := len(given.Conditions)

	hurt := s.bitten(fixtures, given)
	s.Require().Less(hurt.HitPoints, 14, "the strike door hurt the hero")
	before := hurt.HitPoints

	again, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: hurt}, Participant{Character: fixtures.bard(1)}), compiled, heroID)
	s.Require().NoError(err)

	s.True(again.AlreadyHeld)
	s.True(again.StartedOver)
	s.Equal([]WhenGivenDone{{
		Kind: status.WhenGivenHeal, Amount: 5, Applied: 5, HitPointsBefore: before, HitPointsAfter: before + 5,
	}}, again.WhenGiven)
	healed := fixtures.sheet(again.Resolved, heroID)
	s.Equal(before+5, healed.HitPoints, "the heal was applied again")
	s.Len(healed.Conditions, held, "the member still holds what the first giving put on them")
	s.Empty(again.Effects, "nothing new was put on the member")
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

// TEST 3. A second giving of a status that ignores it answers AlreadyHeld
// alone: nothing is listed and no one is healed.
func (s *GiveStatusTestSuite) TestAnIgnoredSecondGivingAnswersAlreadyHeldAndDoesNothing() {
	fixtures := s.fixtures()

	// The same reader says started over, for a status that starts over.
	startsOver := s.compileStatus("restored", restoredWords)
	proved, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.saver(5)}, Participant{Character: fixtures.bard(1)}), startsOver, heroID)
	s.Require().NoError(err)
	proof, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.sheet(proved.Resolved, heroID)}, Participant{Character: fixtures.bard(1)}), startsOver, heroID)
	s.Require().NoError(err)
	s.Require().True(proof.StartedOver, "the reader says true when a status starts over")
	s.Require().NotEmpty(proof.WhenGiven, "and lists what it did again")

	ignores := s.compileStatus("restored", restoredIgnoredWords)
	first, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: fixtures.saver(8)}, Participant{Character: fixtures.bard(1)}), ignores, heroID)
	s.Require().NoError(err)
	given := dirty(first.Resolved, heroID)
	s.Require().NotNil(given, "the first giving handed back the member's changed sheet")
	s.Require().Equal(13, given.HitPoints, "the first giving healed 8 to 13")
	hurt := s.bitten(fixtures, given)

	again, err := s.giveAs(s.interaction(fixtures,
		Participant{Character: hurt}, Participant{Character: fixtures.bard(1)}), ignores, heroID)
	s.Require().NoError(err)

	s.True(again.AlreadyHeld)
	s.False(again.StartedOver)
	s.Empty(again.WhenGiven)
	// The door heals nobody: it hands back no changed sheet for the member, read
	// by the same reader that returned one after the first giving.
	s.Nil(dirty(again.Resolved, heroID), "an ignored second giving hands back no changed sheet")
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
