// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status kept up by its giver is kept ON its giver (rpg-project#1699, on the
// rules half rpg-project#1696): the giver's sheet holds the giving's own record
// and every ending the author wrote, the receiver's holds what the status
// changes. The bard gives, the hero receives.

// keptWords is a blessing its giver keeps up: it ends when its giver rests, takes
// damage or is dropped to zero.
const keptWords = `{"name":"Kept blessing","kept_by":"giver","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_on":"rest"},{"ends_on":"damaged"},{"ends_on":"dropped to zero"}],"again":"ignored"}`

// keptStatus compiles it the low-level way a site cannot: this module's tests
// pass the flag that releases the held-back words.
func (s *GiveStatusTestSuite) keptStatus(words string) *status.CompileOutput {
	compiled, err := status.Compile(&status.CompileInput{ID: "kept-blessing", Status: json.RawMessage(words), AllowUnreleased: true})
	s.Require().NoError(err)
	s.Require().True(compiled.KeptByGiver, "the rules say it is kept by its giver")

	return compiled
}

// giveFrom gives a compiled status to receiver on behalf of giver, as the
// session does with the status's own answer to a second giving.
func (s *GiveStatusTestSuite) giveFrom(
	fixtures *ContestDamageTestSuite, compiled *status.CompileOutput, giver, receiver string, sheets ...Participant,
) (*GiveStatusOutput, error) {
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, sheets...), Member: receiver,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: giver, Source: cookRef(), ApplicationID: compiled.DefinitionID + ":" + receiver,
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	})
	if err == nil {
		s.Empty(out.Resolved.StatusRoundCountChanges, "no legacy fixture publishes a count change")
	}
	return out, err
}

// held is what one stored record says of itself: whose it is, its role, and
// the kinds of its parts, in order.
type heldRecord struct {
	Member string
	Role   conditions.LinkedRole
	Kinds  []string
}

// recordsOn reads every stored record on a sheet.
func (s *GiveStatusTestSuite) recordsOn(data *character.Data) []heldRecord {
	records := make([]heldRecord, 0, len(data.Conditions))
	for _, stored := range data.Conditions {
		var linked conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(stored, &linked))
		record := heldRecord{Member: linked.MemberID, Role: linked.Role}
		for _, part := range linked.Bindings.Parts {
			record.Kinds = append(record.Kinds, string(part.Kind))
		}
		records = append(records, record)
	}

	return records
}

// keeperOn is whoever a loaded sheet's one held record says keeps its giving.
func (s *GiveStatusTestSuite) keeperOn(data *character.Data) string {
	loaded, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	held := loaded.GetConditions()
	s.Require().Len(held, 1)
	described, err := conditions.DescribeCondition(&conditions.DescribeConditionInput{Condition: held[0]})
	s.Require().NoError(err)

	return described.Display.Keeper
}

// sheetOr is a member's sheet an interaction handed back, or the one it was given.
func (s *GiveStatusTestSuite) sheetOr(fixtures *ContestDamageTestSuite, out *Output, id string, given *character.Data) *character.Data {
	for _, data := range out.DirtyCharacters {
		if data.ID == id {
			return data
		}
	}

	return given
}

// keptByTheBard is the hero holding the bard's kept blessing, with both sheets
// as the giving handed them back.
func (s *GiveStatusTestSuite) keptByTheBard(fixtures *ContestDamageTestSuite) (hero, bard *character.Data) {
	out, err := s.giveFrom(fixtures, s.keptStatus(keptWords), bardID, heroID,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)

	return fixtures.sheet(out.Resolved, heroID), fixtures.sheet(out.Resolved, bardID)
}

// wolfBites is the sheet of target after the wolf bit it, through the strike
// door with decided dice, the other sheet as it stood.
func (s *GiveStatusTestSuite) wolfBites(fixtures *ContestDamageTestSuite, target string, hero, bard *character.Data) *Output {
	wolf := monsters.NewWolf(wolfID).ToData()
	interaction := s.interaction(fixtures, Participant{Character: hero}, Participant{Character: bard}, Participant{Monster: wolf})
	interaction.Machine = NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: target, Definition: wolf.Actions[0],
		Roller: &sequenceRoller{singles: []int{18, 18, 15}, pair: []int{3, 4, 15, 15}},
	})
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)

	return out
}

// TEST 1. The giver's sheet holds the giving's record with the author's
// endings; the receiver's holds what it changes and says who keeps it.
func (s *GiveStatusTestSuite) TestAKeptStatusIsKeptOnItsGiverAndHeldByItsReceiver() {
	hero, bard := s.keptByTheBard(s.fixtures())

	s.Equal([]heldRecord{{Member: bardID, Role: conditions.LinkedCoordinator, Kinds: []string{"end_on", "end_on", "end_on", "until_empty"}}}, s.recordsOn(bard),
		"the giver holds the giving's own record, with the endings")
	s.Equal([]heldRecord{{Member: heroID, Role: conditions.LinkedRecipient, Kinds: []string{"advantage"}}}, s.recordsOn(hero),
		"the receiver holds what the status changes")
	s.Equal(bardID, s.keeperOn(hero), "the receiver's record says who keeps it up")
}

// TEST 2. The giver is hurt: the status is gone from both sheets.
func (s *GiveStatusTestSuite) TestTheGiverBeingHurtEndsItForTheReceiverToo() {
	fixtures := s.fixtures()
	hero, bard := s.keptByTheBard(fixtures)
	s.Require().Len(s.recordsOn(hero), 1, "the receiver holds it before")
	s.Require().Len(s.recordsOn(bard), 1, "the giver holds it before")

	out := s.wolfBites(fixtures, bardID, hero, bard)
	hurt := s.sheetOr(fixtures, out, bardID, bard)
	s.Require().Less(hurt.HitPoints, bard.HitPoints, "the wolf hurt the giver")
	s.Empty(s.recordsOn(hurt), "the giver's record ended")
	s.Empty(s.recordsOn(s.sheetOr(fixtures, out, heroID, hero)), "and the receiver's with it")
}

// TEST 3. The receiver is hurt: both still hold exactly what they held.
func (s *GiveStatusTestSuite) TestTheReceiverBeingHurtEndsNothing() {
	fixtures := s.fixtures()
	hero, bard := s.keptByTheBard(fixtures)
	heroHeld, bardHeld := s.recordsOn(hero), s.recordsOn(bard)
	s.Require().Len(heroHeld, 1)
	s.Require().Len(bardHeld, 1)

	out := s.wolfBites(fixtures, heroID, hero, bard)
	hurt := s.sheetOr(fixtures, out, heroID, hero)
	s.Require().Less(hurt.HitPoints, hero.HitPoints, "the wolf hurt the receiver")
	s.Equal(heroHeld, s.recordsOn(hurt), "the receiver still holds the exact record")
	s.Equal(bardHeld, s.recordsOn(s.sheetOr(fixtures, out, bardID, bard)), "the giver still holds the exact record")
}

// TEST 4. The receiver alone leaving ends the giver's record.
func (s *GiveStatusTestSuite) TestTheReceiverLeavingEndsTheGiversRecord() {
	fixtures := s.fixtures()
	hero, bard := s.keptByTheBard(fixtures)
	s.Require().Len(s.recordsOn(bard), 1, "the giver holds it before")

	out, err := Depart(s.ctx, &DepartInput{Character: hero, Others: []Participant{{Character: bard}}})
	s.Require().NoError(err)
	var after *character.Data
	for _, dirty := range out.DirtyCharacters {
		if dirty.ID == bardID {
			after = dirty
		}
	}
	s.Require().NotNil(after, "the departure changed the giver's sheet")
	s.Empty(s.recordsOn(after), "the giver's record ended with its last receiver")
}

// TEST 5. A giver with no sheet cannot keep it: refused whole.
func (s *GiveStatusTestSuite) TestAKeptStatusFromAGiverWithNoSheetIsRefused() {
	fixtures := s.fixtures()
	given, err := s.give(s.interaction(fixtures,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}), heroID, "well-fed:hero")
	s.Require().NoError(err)
	hero := fixtures.sheet(given.Resolved, heroID)
	before := s.recordsOn(hero)
	s.Require().NotEmpty(before, "the hero holds a status before the refused one")

	_, err = s.giveFrom(fixtures, s.keptStatus(keptWords), "the-hall", heroID,
		Participant{Character: hero}, Participant{Character: fixtures.bard(1)})
	s.Require().ErrorIs(err, ErrBadAction)
	s.EqualError(err, `resolution: invalid action definition: status "kept-blessing" is kept up by its giver "the-hall", who has no sheet to keep it on`)
	s.Equal(before, s.recordsOn(hero), "nothing was given: the receiver holds exactly what it held")
}

// TEST 6. A giver giving a kept status to itself keeps and holds it.
func (s *GiveStatusTestSuite) TestAGiverGivingItToItselfKeepsAndHoldsIt() {
	fixtures := s.fixtures()
	out, err := s.giveFrom(fixtures, s.keptStatus(keptWords), bardID, bardID,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)

	s.ElementsMatch([]heldRecord{
		{Member: bardID, Role: conditions.LinkedCoordinator, Kinds: []string{"end_on", "end_on", "end_on", "until_empty"}},
		{Member: bardID, Role: conditions.LinkedRecipient, Kinds: []string{"advantage"}},
	}, s.recordsOn(fixtures.sheet(out.Resolved, bardID)), "one member holds both records")
}

// TEST 7. A status that is not kept, given with another member as its source,
// is exactly today's: the receiver holds both records.
func (s *GiveStatusTestSuite) TestAStatusThatIsNotKeptIsHeldWhollyByItsReceiver() {
	fixtures := s.fixtures()
	out, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)}),
		Member:      heroID, Library: json.RawMessage(wellFedLibrary), StatusID: "well-fed",
		SourceID: bardID, Source: cookRef(), ApplicationID: "well-fed:hero",
	})
	s.Require().NoError(err)

	hero := s.recordsOn(fixtures.sheet(out.Resolved, heroID))
	s.Require().Len(hero, 2, "the receiver holds the coordinator's record and its own")
	s.Equal(heroID, hero[0].Member)
	s.Equal(heroID, hero[1].Member)
	for _, dirty := range out.Resolved.DirtyCharacters {
		s.NotEqual(bardID, dirty.ID, "the source holds nothing of it")
	}
}

// TEST 8. A second giving of the same kept application is answered as `again`
// says: ignored, and nothing changes.
func (s *GiveStatusTestSuite) TestAKeptStatusGivenAgainIsAnsweredAsTheStatusSays() {
	fixtures := s.fixtures()
	compiled := s.keptStatus(keptWords)
	first, err := s.giveFrom(fixtures, compiled, bardID, heroID,
		Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)
	s.Require().False(first.AlreadyHeld)
	s.Require().NotEmpty(first.Effects, "the first giving put the status on")
	hero, bard := fixtures.sheet(first.Resolved, heroID), fixtures.sheet(first.Resolved, bardID)
	heroHeld, bardHeld := s.recordsOn(hero), s.recordsOn(bard)

	again, err := s.giveFrom(fixtures, compiled, bardID, heroID, Participant{Character: hero}, Participant{Character: bard})
	s.Require().NoError(err)
	s.True(again.AlreadyHeld)
	s.False(again.StartedOver)
	s.Empty(again.Effects, "a second giving puts nothing on")
	s.Equal(heroHeld, s.recordsOn(s.sheetOr(fixtures, again.Resolved, heroID, hero)))
	s.Equal(bardHeld, s.recordsOn(s.sheetOr(fixtures, again.Resolved, bardID, bard)))
}
