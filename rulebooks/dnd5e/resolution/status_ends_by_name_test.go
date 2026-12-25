// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What a status that ends is told as (rpg-project#1448, slice "a status ends by
// its own name"): the name its holder knows it by, once per holder.

// cursedLibrary is the status an author wrote: "Cursed", which ends at a rest.
func (s *GiveStatusTestSuite) cursedLibrary(ends string) json.RawMessage {
	out, err := status.Compile(&status.CompileInput{
		ID:     "cursed",
		Status: json.RawMessage(`{"name":"Cursed","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"` + ends + `"}],"again":"refused"}`),
	})
	s.Require().NoError(err)
	return out.Library
}

// cursedBoth gives hero and bard the status, each under their own application,
// and returns both sheets.
func (s *GiveStatusTestSuite) cursedBoth(ends string) (hero, bard *character.Data) {
	fixtures := s.fixtures()
	library := s.cursedLibrary(ends)
	give := func(interaction *Input, member string) *Output {
		out, err := GiveStatus(s.ctx, &GiveStatusInput{
			Interaction: interaction, Member: member, Library: library, StatusID: "cursed",
			SourceID: "hall-1", Source: cookRef(), ApplicationID: "cursed:" + member,
		})
		s.Require().NoError(err)
		return out.Resolved
	}
	hero = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}), heroID), heroID)
	bard = fixtures.sheet(give(s.interaction(fixtures,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)}), bardID), bardID)
	s.Require().NotEmpty(hero.Conditions)
	s.Require().NotEmpty(bard.Conditions)
	return hero, bard
}

func (s *GiveStatusTestSuite) TestAStatusEndingAtARestIsToldOnceByItsOwnName() {
	hero, _ := s.cursedBoth("rest")

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: hero})
	s.Require().NoError(err)

	s.Require().Len(out.Ended, 1, "one status ending on one holder is told once")
	s.Equal(encounter.ResultConditionRemoved, out.Ended[0].Kind)
	s.Equal("Cursed", out.Ended[0].Name)
	s.Equal("rested", out.Ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), out.Ended[0].Address.MemberID)
}

func (s *GiveStatusTestSuite) TestAStatusEndingWithTheRunIsToldOnceByItsOwnNameOnDeparture() {
	hero, _ := s.cursedBoth("run")

	out, err := Depart(s.ctx, &DepartInput{Game: rulebookGame(), Character: hero})
	s.Require().NoError(err)

	s.Require().Len(out.Ended, 1, "one status ending on one holder is told once")
	s.Equal("Cursed", out.Ended[0].Name)
	s.Equal("run_ended", out.Ended[0].Reason)
	s.Equal(encounter.MemberID(heroID), out.Ended[0].Address.MemberID)
}

func (s *GiveStatusTestSuite) TestTwoMembersHoldingTheStatusAreEachToldOnceForTheirOwn() {
	hero, bard := s.cursedBoth("rest")

	heroRests, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: hero, Others: []Participant{{Character: bard}}})
	s.Require().NoError(err)
	bardRests, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: bard, Others: []Participant{{Character: hero}}})
	s.Require().NoError(err)

	s.Require().Len(heroRests.Ended, 1)
	s.Equal("Cursed", heroRests.Ended[0].Name)
	s.Equal(encounter.MemberID(heroID), heroRests.Ended[0].Address.MemberID)
	s.Require().Len(bardRests.Ended, 1)
	s.Equal("Cursed", bardRests.Ended[0].Name)
	s.Equal(encounter.MemberID(bardID), bardRests.Ended[0].Address.MemberID)
}

// A condition of the rules is told exactly as before: Rage by its catalogue
// name, once.
func (s *GiveStatusTestSuite) TestRageEndingAtARestIsToldAsItWas() {
	fixtures := s.fixtures()
	raging, err := ragingForTest(s.T(), heroID).ToJSON()
	s.Require().NoError(err)

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: rulebookGame(), Character: fixtures.saver(14, raging)})
	s.Require().NoError(err)

	s.Require().Len(out.Ended, 1)
	s.Equal("Raging", out.Ended[0].Name)
	s.Equal(refs.Conditions.Raging().String(), out.Ended[0].Address.ConditionRef)
}

// coordinatorOf is the address of the coordinator entry the hero's sheet holds.
func (s *GiveStatusTestSuite) coordinatorOf(hero *character.Data) dnd5eEvents.ConditionAddress {
	var owner dnd5eEvents.ConditionAddress
	for _, raw := range hero.Conditions {
		var held struct {
			Role            string `json:"role"`
			MemberID        string `json:"member_id"`
			AddressSourceID string `json:"address_source_id"`
		}
		s.Require().NoError(json.Unmarshal(raw, &held))
		if held.Role == "coordinator" {
			owner = dnd5eEvents.ConditionAddress{
				MemberID: held.MemberID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: held.AddressSourceID,
			}
		}
	}
	s.Require().NotEmpty(owner.SourceID, "the hero holds the status's coordinator")

	return owner
}

// A contest that takes a held status off its holder names the status.
func (s *GiveStatusTestSuite) TestAContestRemovalOfAStatusNamesTheStatus() {
	hero, _ := s.cursedBoth("rest")
	owner := s.coordinatorOf(hero)

	fixtures := s.fixtures()
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), Roller: facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: owner, Reason: "broken"},
	})
	out, err := fixtures.resolve(hero, machine, nil, nil)
	s.Require().NoError(err)

	imposed := fixtures.outcome(out).Imposed
	s.Require().Len(imposed, 1, "one removal told")
	for _, effect := range imposed {
		s.Equal(ImposedConditionRemoved, effect.Kind)
		s.Equal("Cursed ended (broken)", effect.Description)
	}
}

// A linked entry whose name cannot be read is never named by the catalogue: the
// telling is refused with a sentence, and nothing is told as "Linked effects".
// The removal here names a status's coordinator that the holder does not hold,
// so no entry can give its name.
func (s *GiveStatusTestSuite) TestAStatusWhoseNameCannotBeReadIsNeverToldAsTheMachinery() {
	hero, _ := s.cursedBoth("rest")
	fixtures := s.fixtures()
	removing := func(owner dnd5eEvents.ConditionAddress) Machine {
		return NewContest(&ContestInput{
			Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(),
			Roller:  facedRoller{d20: straightRoll, other: psychicFace},
			Removal: &ConditionRemoval{Owner: owner, Reason: "broken"},
		})
	}

	// The positive, from the same door: a status the holder does hold is told.
	told, err := fixtures.resolve(hero, removing(s.coordinatorOf(hero)), nil, nil)
	s.Require().NoError(err)
	s.Require().NotNil(told, "a held status's removal hands an output back")
	s.Require().Len(fixtures.outcome(told).Imposed, 1)

	// Then the refused one: a coordinator the holder does not hold has no name.
	unheld := dnd5eEvents.ConditionAddress{
		MemberID: heroID, ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "cursed:nobody",
	}
	out, err := fixtures.resolve(hero, removing(unheld), nil, nil)

	s.Require().Error(err, "a status with no readable name is not told")
	s.Contains(err.Error(), "has no name that can be read")
	s.Nil(out)
}
