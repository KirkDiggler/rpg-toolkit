// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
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

func (s *GiveStatusTestSuite) partyHeals(again status.Again) *status.CompileOutput {
	words := strings.Replace(keptWords, `"again":"refused"`, `"when_given":[{"heal":2},"fade_out",{"words":"Take heart."},"fade_in"],"again":"`+string(again)+`"`, 1)
	return s.keptStatus(words)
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
