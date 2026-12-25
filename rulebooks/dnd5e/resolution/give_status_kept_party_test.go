// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const companionID = "kept-companion"

func (s *GiveStatusTestSuite) keptParty() *Input {
	fixtures := s.fixtures()
	companion := fixtures.saver(14)
	companion.ID, companion.PlayerID, companion.Name = companionID, "player-3", "Companion"
	in := s.interaction(fixtures, Participant{Character: fixtures.bard(1)}, Participant{Character: fixtures.saver(14)},
		Participant{Character: companion}, Participant{Monster: monsters.NewWolf(wolfID).ToData()})
	setup := in.Capabilities
	setup.Announcer = quietAnnouncer{}
	world, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)}},
		Members: []encounter.MemberInput{
			{ID: bardID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1}},
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: companionID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 1}},
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings:      []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: setup,
	})
	s.Require().NoError(err)
	in.World = world.ToData()
	return in
}

// giveToPartyMember saves the sheets the give handed back, so the next give
// is admitted against the entire cast as it stands after this one.
func (s *GiveStatusTestSuite) giveToPartyMember(in *Input, compiled *status.CompileOutput, receiver string) *Output {
	request := partyGiveInput(in, compiled, compiled.DefinitionID+":"+receiver)
	request.Member = receiver
	out, err := GiveStatus(s.ctx, request)
	s.Require().NoError(err)
	s.Require().False(out.AlreadyHeld)
	saveParty(in, out.Resolved.DirtyCharacters)
	return out.Resolved
}

func saveParty(in *Input, dirty []*character.Data) {
	for i, participant := range in.Participants {
		for _, data := range dirty {
			if data.ID == participant.ID() {
				in.Participants[i].Character = data
			}
		}
	}
}

func partyGiveInput(in *Input, compiled *status.CompileOutput, id string, members ...string) *GiveStatusInput {
	return &GiveStatusInput{
		Interaction: in, Members: members, ApplicationID: id,
		Library: compiled.Library, StatusID: compiled.DefinitionID,
		SourceID: bardID, Source: StatusSourceRef(compiled.DefinitionID),
		WhenGiven: compiled.WhenGiven, Again: compiled.Again,
	}
}

func (s *GiveStatusTestSuite) giveToParty(in *Input, compiled *status.CompileOutput, id string, members ...string) *GiveStatusOutput {
	out, err := GiveStatus(s.ctx, partyGiveInput(in, compiled, id, members...))
	s.Require().NoError(err)
	saveParty(in, out.Resolved.DirtyCharacters)
	return out
}

func (s *GiveStatusTestSuite) partySheet(in *Input, id string) *character.Data {
	for _, participant := range in.Participants {
		if participant.ID() == id {
			return participant.Character
		}
	}
	s.Require().FailNow("missing party sheet", id)
	return nil
}

type keptGiving struct {
	ID   string
	Role conditions.LinkedRole
}

func (s *GiveStatusTestSuite) heldGivings(sheet *character.Data) []keptGiving {
	var out []keptGiving
	for _, raw := range sheet.Conditions {
		var record conditions.LinkedConditionData
		s.Require().NoError(json.Unmarshal(raw, &record))
		s.Equal(sheet.ID, record.MemberID)
		out = append(out, keptGiving{record.ApplicationID, record.Role})
	}
	return out
}

func (s *GiveStatusTestSuite) keeperTakesDamage(in *Input) *Output {
	strike := *in
	// The claw has no on-hit save. Its attack hits; the following d20 is
	// reserved for the Wisdom concentration save if there is one.
	strike.Machine = NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: bardID, Definition: claw("1d4"),
		Roller: &sequenceRoller{singles: []int{hitsAnyone, failsEverySave}, pair: []int{2}},
	})
	out, err := Resolve(s.ctx, &strike)
	s.Require().NoError(err)
	s.Require().Less(s.fixtures().sheet(out, bardID).HitPoints, s.partySheet(in, bardID).HitPoints)
	return out
}

func (s *GiveStatusTestSuite) keptRemovals(results []encounter.ActivationResult, name, reason string, want ...encounter.MemberID) {
	var members []encounter.MemberID
	for _, result := range results {
		s.Require().NotNil(result.Address)
		s.Equal(encounter.ResultConditionRemoved, result.Kind)
		s.Equal(name, result.Name)
		s.Equal(reason, result.Reason)
		members = append(members, result.Address.MemberID)
	}
	s.ElementsMatch(want, members)
}

func (s *GiveStatusTestSuite) keptBreak(out *Output, compiled *status.CompileOutput, name, reason string, receivers ...encounter.MemberID) encounter.ConcentrationBreak {
	s.Empty(out.Ended, "concentration endings are told on the break, not again in Ended")
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal(encounter.MemberID(bardID), broke.Caster)
	s.Equal(name, broke.Spell.Name)
	ref := StatusSourceRef(compiled.DefinitionID)
	s.Equal(ref.String(), broke.Spell.Ref)
	s.Equal(reason, broke.Reason)
	s.keptRemovals(broke.Removed, name, reason, receivers...)
	return broke
}

// Control: the first half of the find-out's sequential test. Separate
// application IDs still replace one another, not share a concentration.
func (s *GiveStatusTestSuite) TestKeptConcentrationRecastsOnTheSecondReceiverAndFailedSaveEndsIt() {
	in := s.keptParty()
	const name = "Kept prayer"
	compiled := s.keptStatus(concentratesOn(name, "wisdom"))
	s.giveToPartyMember(in, compiled, heroID)
	s.Require().Equal([]keptGiving{{compiled.DefinitionID + ":" + heroID, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
	second := s.giveToPartyMember(in, compiled, companionID)
	lastID := compiled.DefinitionID + ":" + companionID
	s.Empty(s.heldGivings(s.partySheet(in, heroID)), "the first receiver lost the status on the second give")
	s.Equal([]keptGiving{{lastID, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	s.Equal([]keptGiving{{lastID, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
	recast := s.keptBreak(second, compiled, name, conditions.ConcentrationEndedRecast, heroID)
	s.Nil(recast.Save, "recast rolls no save")
}

func (s *GiveStatusTestSuite) TestPartyConcentrationHasOneHoldAndEndsForBothReceivers() {
	in := s.keptParty()
	const name, id = "Kept prayer", "party-prayer"
	compiled := s.keptStatus(concentratesOn(name, "wisdom"))
	out := s.giveToParty(in, compiled, id, heroID, companionID)
	s.Empty(out.Resolved.ConcentrationBreaks)
	s.Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	for _, receiver := range []string{heroID, companionID} {
		s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, receiver)))
	}

	s.Run("failed Wisdom save", func() {
		out := s.keeperTakesDamage(in)
		broke := s.keptBreak(out, compiled, name, conditions.ConcentrationEndedDamage, heroID, companionID)
		s.Require().NotNil(broke.Save)
		s.Equal(encounter.MemberID(bardID), broke.Save.Saver)
		s.Equal(string(abilities.WIS), broke.Save.Ability)
		s.False(broke.Save.Succeeded)
		for _, holder := range []string{bardID, heroID, companionID} {
			s.Empty(s.heldGivings(s.fixtures().sheet(out, holder)))
		}
	})
	s.Run("new concentration", func() {
		newGive := s.giveToPartyMember(in, compiled, heroID)
		s.keptBreak(newGive, compiled, name, conditions.ConcentrationEndedRecast, heroID, companionID)
		s.Empty(s.heldGivings(s.partySheet(in, companionID)))
		s.Equal([]keptGiving{{compiled.DefinitionID + ":" + heroID, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
		s.Equal([]keptGiving{{compiled.DefinitionID + ":" + heroID, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	})
}

func (s *GiveStatusTestSuite) TestPartyKeptStatusEndsOncePerHolderOnDamage() {
	in := s.keptParty()
	const id = "party-blessing"
	s.giveToParty(in, s.keptStatus(keptWords), id, heroID, companionID)
	s.Require().Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	out := s.keeperTakesDamage(in)
	s.Empty(out.ConcentrationBreaks)
	s.keptRemovals(out.Ended, "Kept blessing", "damaged", heroID, companionID, bardID)
	for _, holder := range []string{bardID, heroID, companionID} {
		s.Empty(s.heldGivings(s.fixtures().sheet(out, holder)))
	}
}

func (s *GiveStatusTestSuite) departPartyMember(in *Input, member string) *DepartOutput {
	var others []Participant
	for _, p := range in.Participants {
		if p.ID() != member {
			others = append(others, p)
		}
	}
	out, err := Depart(s.ctx, &DepartInput{Game: rulebookGame(), Character: s.partySheet(in, member), Others: others})
	s.Require().NoError(err)
	in.Participants = others
	saveParty(in, out.DirtyCharacters)
	return out
}

func (s *GiveStatusTestSuite) TestPartyKeptStatusSurvivesDepartureUntilItsLastReceiverLeaves() {
	in := s.keptParty()
	const id = "party-blessing"
	s.giveToParty(in, s.keptStatus(keptWords), id, heroID, companionID)
	first := s.departPartyMember(in, heroID)
	s.Empty(s.heldGivings(first.Character))
	s.keptRemovals(first.Ended, "Kept blessing", DepartedReason, heroID)
	s.Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
	last := s.departPartyMember(in, companionID)
	s.Empty(s.heldGivings(last.Character))
	s.Empty(s.heldGivings(s.partySheet(in, bardID)))
}

func (s *GiveStatusTestSuite) TestPartyKeeperCanAlsoReceiveWithoutADuplicateEnding() {
	in := s.keptParty()
	const id = "party-self"
	s.giveToParty(in, s.keptStatus(keptWords), id, bardID, heroID)
	s.ElementsMatch([]keptGiving{{id, conditions.LinkedCoordinator}, {id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, bardID)))
	s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
	out := s.keeperTakesDamage(in)
	s.keptRemovals(out.Ended, "Kept blessing", "damaged", heroID, bardID)
}

func (s *GiveStatusTestSuite) TestPartyInputWithOneMemberKeepsTheOrdinaryGiving() {
	in := s.keptParty()
	compiled := s.compileStatus("restored", restoredWords)
	out := s.giveToParty(in, compiled, "one-member-list", heroID)
	s.Equal([]keptGiving{{"one-member-list", conditions.LinkedCoordinator}, {"one-member-list", conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
	s.Empty(s.heldGivings(s.partySheet(in, bardID)))
	s.Equal([]GiveStatusReceiverOutcome{{Member: heroID, WhenGiven: out.WhenGiven}}, withoutReceiverAddresses(out.Receivers))
}

func (s *GiveStatusTestSuite) TestPartyStatusNotKeptByGiverIsRefused() {
	in := s.keptParty()
	compiled := s.compileStatus("restored", restoredWords)
	out, err := GiveStatus(s.ctx, partyGiveInput(in, compiled, "party-restored", heroID, companionID))
	s.Require().ErrorIs(err, ErrBadAction)
	s.ErrorContains(err, "several receivers require a status kept by its giver")
	s.Nil(out)
}

func (s *GiveStatusTestSuite) partyHeals(again status.Again) *status.CompileOutput {
	words := strings.Replace(keptWords, `"again":"refused"`, `"when_given":[{"heal":2},"fade_out",{"words":"Take heart."},"fade_in"],"again":"`+string(again)+`"`, 1)
	return s.keptStatus(words)
}

func (s *GiveStatusTestSuite) TestPartyAgainAnswersAndActsPerReceiverInRequestOrder() {
	for _, mode := range []status.Again{status.AgainRefused, status.AgainStartsOver} {
		s.Run(string(mode), func() {
			in := s.keptParty()
			s.partySheet(in, heroID).HitPoints = 8
			s.partySheet(in, companionID).HitPoints = 13
			compiled := s.partyHeals(mode)
			const id = "party-heal"
			first := s.giveToParty(in, compiled, id, companionID, heroID)
			acts := func(before, after int) []WhenGivenDone {
				return []WhenGivenDone{
					{Kind: status.WhenGivenHeal, Amount: 2, Applied: after - before, HitPointsBefore: before, HitPointsAfter: after},
					{Kind: status.WhenGivenFadeOut, ForCaller: true},
					{Kind: status.WhenGivenWords, Text: "Take heart.", ForCaller: true},
					{Kind: status.WhenGivenFadeIn, ForCaller: true},
				}
			}
			s.Equal([]GiveStatusReceiverOutcome{
				{Member: companionID, WhenGiven: acts(13, 14)},
				{Member: heroID, WhenGiven: acts(8, 10)},
			}, withoutReceiverAddresses(first.Receivers))
			s.Equal(10, s.partySheet(in, heroID).HitPoints)
			s.Equal(14, s.partySheet(in, companionID).HitPoints)
			before := s.partySheet(in, bardID).Conditions
			again := s.giveToParty(in, compiled, id, heroID, companionID)
			s.Equal(before, s.partySheet(in, bardID).Conditions)
			s.Empty(again.Effects, "neither mode attaches anything on a repeat")
			want := []GiveStatusReceiverOutcome{{Member: heroID, AlreadyHeld: true}, {Member: companionID, AlreadyHeld: true}}
			if mode == status.AgainStartsOver {
				want[0].StartedOver, want[1].StartedOver = true, true
				want[0].WhenGiven = acts(10, 12)
				want[1].WhenGiven = acts(14, 14)
				s.Equal(12, s.partySheet(in, heroID).HitPoints)
			} else {
				s.Empty(again.Resolved.DirtyCharacters)
				s.Equal(10, s.partySheet(in, heroID).HitPoints)
			}
			s.Equal(want, withoutReceiverAddresses(again.Receivers))
		})
	}
}

// Prove that a refusal is not merely an error after an earlier receiver's
// delivery or an old application's recast. Observe the actual interaction bus.
func (s *GiveStatusTestSuite) requirePartyRefused(request *GiveStatusInput, want error, message string) {
	out, err := GiveStatus(s.ctx, request)
	s.Require().ErrorIs(err, want)
	s.Require().ErrorContains(err, message)
	s.Nil(out)

	machine, err := newGiveStatus(request)
	if err != nil {
		s.ErrorIs(err, want)
		return
	}
	bus := events.NewEventBus()
	_, err = dndevents.ConditionAppliedTopic.On(bus).Subscribe(s.ctx, func(context.Context, dndevents.ConditionAppliedEvent) error {
		s.Fail("refusal published an application")
		return nil
	})
	s.Require().NoError(err)
	_, err = dndevents.ConditionRemovedTopic.On(bus).Subscribe(s.ctx, func(context.Context, dndevents.ConditionRemovedEvent) error {
		s.Fail("refusal published a removal")
		return nil
	})
	s.Require().NoError(err)
	_, err = dndevents.HealingReceivedTopic.On(bus).Subscribe(s.ctx, func(context.Context, dndevents.HealingReceivedEvent) error {
		s.Fail("refusal published a heal")
		return nil
	})
	s.Require().NoError(err)
	in := *request.Interaction
	in.Machine = machine
	resolved, err := resolveOn(s.ctx, &in, newSurface(bus))
	s.ErrorIs(err, want)
	s.Nil(resolved)
}

func (s *GiveStatusTestSuite) TestPartyRefusesWholeForMissingKeeperOrIneligibleReceiver() {
	for _, tc := range []struct {
		name, source, receiver, message string
		want                            error
	}{
		{"missing keeper", "absent-keeper", companionID, "who has no sheet to keep it on", ErrBadAction},
		{"missing later receiver", bardID, "absent-receiver", `"absent-receiver" is not in the run`, ErrBadParticipant},
		{"later receiver cannot heal", bardID, wolfID, `to "` + wolfID + `"`, ErrBadAction},
		{"duplicate receiver", bardID, heroID, "duplicate receiver", ErrBadAction},
	} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			in.Participants[3].Monster.HitPoints = 0
			compiled := s.partyHeals(status.AgainStartsOver)
			request := partyGiveInput(in, compiled, "party-refused", heroID, tc.receiver)
			request.SourceID = tc.source
			s.requirePartyRefused(request, tc.want, tc.message)
		})
	}
}

func (s *GiveStatusTestSuite) TestPartyIgnoresSameIDWhileTheGivingStands() {
	compiled := s.partyHeals(status.AgainRefused)
	const id = "party-ignored"
	s.Run("newcomer stays out after a fresh group give", func() {
		in := s.keptParty()
		s.partySheet(in, heroID).HitPoints = 8
		first := s.giveToParty(in, compiled, id, heroID, companionID)
		s.Require().Len(first.Effects, 3, "the fresh giving landed the keeper and both receivers")
		s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
		s.Require().Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
		before := s.partySheet(in, heroID).Conditions
		s.ignoredParty(in, compiled, id, []string{bardID, heroID}, []bool{false, true})
		s.Equal(before, s.partySheet(in, heroID).Conditions)
		s.Equal(10, s.partySheet(in, heroID).HitPoints)
		s.Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
		s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
	})
	s.Run("returned receiver stays out", func() {
		in := s.keptParty()
		s.giveToParty(in, compiled, id, heroID, companionID)
		left := s.departPartyMember(in, companionID)
		in.Participants = append(in.Participants, Participant{Character: left.Character})
		s.ignoredParty(in, compiled, id, []string{companionID, heroID}, []bool{false, true})
		s.Empty(s.heldGivings(s.partySheet(in, companionID)))
	})
	s.Run("keeper of a single giving is not its receiver", func() {
		in := s.keptParty()
		s.giveToPartyMember(in, compiled, heroID)
		s.ignoredParty(in, compiled, compiled.DefinitionID+":"+heroID, []string{bardID, heroID}, []bool{false, true})
	})
	s.Run("none requested already held it", func() {
		in := s.keptParty()
		s.giveToParty(in, compiled, id, heroID, companionID)
		s.ignoredParty(in, compiled, id, []string{wolfID, bardID}, []bool{false, false})
	})
}

func (s *GiveStatusTestSuite) ignoredParty(in *Input, compiled *status.CompileOutput, id string, members []string, held []bool) {
	out, err := GiveStatus(s.ctx, partyGiveInput(in, compiled, id, members...))
	s.Require().NoError(err)
	s.Require().NotNil(out.Resolved, "the ignored single-member path also returns a Resolved answer")
	s.Empty(out.Resolved.DirtyCharacters)
	s.Empty(out.Resolved.DirtyMonsters)
	s.Empty(out.Resolved.Ended)
	s.Empty(out.Resolved.ConcentrationBreaks)
	s.Empty(out.Effects)
	s.Require().Len(out.Receivers, len(members))
	for i, answer := range out.Receivers {
		s.Equal(members[i], answer.Member)
		s.Equal(held[i], answer.AlreadyHeld)
		s.Equal(!held[i], answer.NotGivenGivingStands)
		s.False(answer.StartedOver)
		s.Empty(answer.WhenGiven)
	}
}

func (s *GiveStatusTestSuite) TestPartyStartsOverForTheNewSetWithoutTellingARetainedReceiverItEnded() {
	for _, concentration := range []bool{false, true} {
		name := "ordinary keeper"
		if concentration {
			name = "concentrating keeper"
		}
		s.Run(name, func() {
			in := s.keptParty()
			s.partySheet(in, heroID).HitPoints = 6
			s.partySheet(in, bardID).HitPoints = 3
			compiled := s.partyHeals(status.AgainStartsOver)
			if concentration {
				compiled = s.keptStatus(strings.Replace(concentratesOn("Kept blessing", "wisdom"), `"saves"`, `"attacks"`, 1))
				compiled.Again = status.AgainStartsOver
				compiled.WhenGiven = []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}
			}
			const id = "party-restart"
			first := s.giveToParty(in, compiled, id, heroID, companionID)
			s.Require().Len(first.Effects, 3)
			s.Require().Equal(8, s.partySheet(in, heroID).HitPoints)
			again := s.giveToParty(in, compiled, id, bardID, heroID)
			s.Empty(again.Resolved.ConcentrationBreaks, "restarting its own giving is not a recast break")
			s.keptRemovals(again.Resolved.Ended, "Kept blessing", "restarted", companionID)
			s.Empty(s.heldGivings(s.partySheet(in, companionID)))
			s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
			s.ElementsMatch([]keptGiving{{id, conditions.LinkedCoordinator}, {id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, bardID)))
			s.Equal(10, s.partySheet(in, heroID).HitPoints, "retained receiver healed once")
			s.Equal(5, s.partySheet(in, bardID).HitPoints, "newcomer healed once")
			s.Require().Len(again.Receivers, 2)
			s.Equal(bardID, again.Receivers[0].Member)
			s.False(again.Receivers[0].AlreadyHeld)
			s.False(again.Receivers[0].StartedOver)
			s.Equal(heroID, again.Receivers[1].Member)
			s.True(again.Receivers[1].AlreadyHeld)
			s.True(again.Receivers[1].StartedOver)
			for _, answer := range again.Receivers {
				s.Require().NotEmpty(answer.WhenGiven)
				s.Equal(status.WhenGivenHeal, answer.WhenGiven[0].Kind)
				s.Equal(2, answer.WhenGiven[0].Applied)
			}
			s.Require().Len(again.Effects, 1, "the retained receiver has only the starts-over answer, not a fresh give")
			s.Equal(bardID, again.Effects[0].RecipientID)
			s.NotEqual(id, again.Effects[0].Address.SourceID, "the reported application is the new benefit, not the coordinator")
			if concentration {
				s.keptBreak(s.keeperTakesDamage(in), compiled, "Kept blessing", conditions.ConcentrationEndedDamage, bardID, heroID)
			}
		})
	}
}

func (s *GiveStatusTestSuite) TestPartyStartsOverAfterSingleGiveOrDeparture() {
	for _, fromParty := range []bool{false, true} {
		name := "one receiver initially"
		if fromParty {
			name = "second receiver departed"
		}
		s.Run(name, func() {
			in := s.keptParty()
			compiled := s.partyHeals(status.AgainStartsOver)
			id := compiled.DefinitionID + ":" + heroID
			if fromParty {
				s.giveToParty(in, compiled, id, heroID, companionID)
				left := s.departPartyMember(in, companionID)
				in.Participants = append(in.Participants, Participant{Character: left.Character})
			} else {
				s.giveToPartyMember(in, compiled, heroID)
			}
			out := s.giveToParty(in, compiled, id, heroID, companionID)
			s.Empty(out.Resolved.Ended)
			s.Equal([]keptGiving{{id, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, companionID)))
			s.Equal([]GiveStatusReceiverOutcome{
				{Member: heroID, AlreadyHeld: true, StartedOver: true, WhenGiven: partyHealingActions(14, 14)},
				{Member: companionID, WhenGiven: partyHealingActions(14, 14)},
			}, withoutReceiverAddresses(out.Receivers))
			s.Require().Len(out.Effects, 1)
			s.Equal(ImposedCondition, out.Effects[0].Kind)
			s.Equal(companionID, out.Effects[0].RecipientID)
			for _, answer := range out.Receivers {
				s.False(answer.NotGivenGivingStands)
			}
		})
	}
}

func (s *GiveStatusTestSuite) TestPartyStartsOverWithSubsetOfExistingReceivers() {
	in := s.keptParty()
	compiled := s.partyHeals(status.AgainStartsOver)
	const id = "party-subset"
	s.giveToParty(in, compiled, id, bardID, heroID, companionID)
	out := s.giveToParty(in, compiled, id, heroID, companionID)
	// Losing its own benefit must be told even though the keeper still has a
	// coordinator at a different address on the same sheet.
	s.keptRemovals(out.Resolved.Ended, "Kept blessing", "restarted", bardID)
	s.Equal([]keptGiving{{id, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
	s.Empty(out.Effects)
	s.Equal([]GiveStatusReceiverOutcome{
		{Member: heroID, AlreadyHeld: true, StartedOver: true, WhenGiven: partyHealingActions(14, 14)},
		{Member: companionID, AlreadyHeld: true, StartedOver: true, WhenGiven: partyHealingActions(14, 14)},
	}, withoutReceiverAddresses(out.Receivers))
	for _, answer := range out.Receivers {
		s.False(answer.NotGivenGivingStands)
	}
}

// Coverage control: a genuinely new group recasts once and reports the
// coordinator and both recipient addresses, in request order.
func (s *GiveStatusTestSuite) TestFreshPartyGivingRecastsOneOlderConcentrationAndReportsEffects() {
	in := s.keptParty()
	compiled := s.keptStatus(concentratesOn("Kept prayer", "wisdom"))
	s.giveToPartyMember(in, compiled, heroID)
	const id = "party-fresh"
	out := s.giveToParty(in, compiled, id, companionID, heroID)
	s.keptBreak(out.Resolved, compiled, "Kept prayer", conditions.ConcentrationEndedRecast, heroID)
	s.Require().Len(out.Effects, 3)
	for i, member := range []string{bardID, companionID, heroID} {
		effect := out.Effects[i]
		s.Equal(ImposedCondition, effect.Kind)
		s.Equal("Kept prayer", effect.Description)
		s.Equal(member, effect.RecipientID)
		s.Equal(member, effect.Address.MemberID)
		wantSource := id
		if i > 0 {
			wantSource = `["recipient","party-fresh"]`
		}
		s.Equal(wantSource, effect.Address.SourceID)
	}
}

// Coverage controls for the existing validations and for preserving an old
// concentration when a different giving is refused.
func (s *GiveStatusTestSuite) TestInvalidPartyInputDoesNotRecastStandingConcentration() {
	type invalidRequest struct {
		name, message string
		change        func(*GiveStatusInput)
	}
	for _, tc := range []invalidRequest{
		{"both forms", "not both", func(req *GiveStatusInput) { req.Member = heroID }},
		{"blank", "empty receiver", func(req *GiveStatusInput) { req.Members[1] = " " }},
		{"holds nothing", "several receivers require a status kept by its giver", func(req *GiveStatusInput) {
			req.HoldsNothing, req.StatusID, req.Library, req.Name = true, "", nil, "Just a heal"
		}},
		{"unhealable", "target cannot receive healing", func(req *GiveStatusInput) { req.Members[1] = wolfID }},
	} {
		s.Run(tc.name, func() {
			in := s.keptParty()
			compiled := s.keptStatus(concentratesOn("Kept prayer", "wisdom"))
			oldID := compiled.DefinitionID + ":" + heroID
			s.giveToPartyMember(in, compiled, heroID)
			in.Participants[3].Monster.HitPoints = 0
			req := partyGiveInput(in, compiled, "not-admitted", heroID, companionID)
			req.WhenGiven = []status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}
			tc.change(req)
			s.requirePartyRefused(req, ErrBadAction, tc.message)
			s.Equal([]keptGiving{{oldID, conditions.LinkedCoordinator}}, s.heldGivings(s.partySheet(in, bardID)))
			s.Equal([]keptGiving{{oldID, conditions.LinkedRecipient}}, s.heldGivings(s.partySheet(in, heroID)))
		})
	}
}
