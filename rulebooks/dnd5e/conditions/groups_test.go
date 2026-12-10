// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// A keeper keeps one giving of a named group (rpg-project#1711): a new giving of
// the group by the same keeper replaces the older one; another keeper's, another
// group's and a concentration's do not. Concentration is the group named
// concentration, and its sentences are what they were.

type groupsSuite struct{ suite.Suite }

func TestGroupsSuite(t *testing.T) { suite.Run(t, new(groupsSuite)) }

var (
	hold      = dndfx.PartDeclaration{Key: "hold", Kind: dndfx.KindConcentration, OnTerminal: fx.EndApplication}
	emptyPart = dndfx.PartDeclaration{Key: "empty", Kind: dndfx.KindUntilEmpty, OnTerminal: fx.EndApplication}
)

func inGroup(group string) dndfx.PartDeclaration {
	return dndfx.PartDeclaration{Key: "group", Kind: dndfx.KindOneAtATime, Params: json.RawMessage(`{"group":"` + group + `"}`), OnTerminal: fx.EndApplication}
}

// prepare is a giving by a keeper to a receiver with the given maintenance.
func (s *groupsSuite) prepare(id, keeper, receiver string, existing []conditions.ParticipantConditions, parts ...dndfx.PartDeclaration) (*conditions.PreparedApplication, error) {
	spec := conditions.ApplicationSpec{Name: "Given " + id, CoordinatorParts: append(parts, emptyPart),
		Recipients: []conditions.RecipientSpec{{MemberID: receiver, Ref: refs.Conditions.LinkedEffects().String(), Name: "Received", AddressSourceID: keeper, Lifetime: conditions.LifetimeShared,
			Parts: []dndfx.PartDeclaration{{Key: "dice", Kind: dndfx.KindRollModifier, Params: json.RawMessage(`{"dice":"1d4","group":"bless","rolls":["attack"]}`), OnTerminal: fx.EndPart}}}}}
	return conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: id, CoordinatorID: keeper, Spec: spec,
		Origin: dndevents.ConditionOrigin{Ref: *refs.Spells.Bless(), EntityID: keeper}, Existing: existing})
}

// everyone is the participants a giving is prepared against; held is what each
// already holds, by member.
func everyone(held map[string][]dndevents.ConditionBehavior) []conditions.ParticipantConditions {
	var out []conditions.ParticipantConditions
	for _, id := range []string{"kathy", "bob", "alice"} {
		out = append(out, conditions.ParticipantConditions{MemberID: id, Conditions: held[id]})
	}
	return out
}

// given prepares a giving that stands: its coordinator record, held by its keeper.
func (s *groupsSuite) given(id, keeper, receiver string, parts ...dndfx.PartDeclaration) dndevents.ConditionBehavior {
	prepared, err := s.prepare(id, keeper, receiver, everyone(nil), parts...)
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	return owner.Condition
}

// 1. THE SAME KEEPER'S OLDER GIVING OF THE GROUP IS THE REPLACEMENT; another
// keeper's, another group's, and a concentration's name none.
func (s *groupsSuite) TestAGivingReplacesTheSameKeepersOlderOfItsGroupAndNoOther() {
	old := s.given("song-1", "kathy", "alice", inGroup("song"))
	standing := everyone(map[string][]dndevents.ConditionBehavior{"kathy": {old}})

	next, err := s.prepare("song-2", "kathy", "bob", standing, inGroup("song"))
	s.Require().NoError(err)
	replaced, yes := next.Replacement()
	s.Require().True(yes, "a second of the group by the same keeper replaces the first")
	s.Equal("kathy", replaced.MemberID)
	s.Equal("song-1", replaced.SourceID)

	for name, tc := range map[string]struct {
		keeper string
		parts  []dndfx.PartDeclaration
	}{
		"another keeper":  {"bob", []dndfx.PartDeclaration{inGroup("song")}},
		"another group":   {"kathy", []dndfx.PartDeclaration{inGroup("dance")}},
		"a concentration": {"kathy", []dndfx.PartDeclaration{hold}},
		"no group at all": {"kathy", []dndfx.PartDeclaration{{Key: "rest", Kind: dndfx.KindEndOn, Params: json.RawMessage(`{"beat":"rest","reason":"rested"}`), OnTerminal: fx.EndApplication}}},
	} {
		s.Run(name, func() {
			other, err := s.prepare("other", tc.keeper, "bob", standing, tc.parts...)
			s.Require().NoError(err)
			_, replaces := other.Replacement()
			s.False(replaces)
		})
	}
}

// 2. CONCENTRATION IS UNCHANGED: it replaces a concentration, and not a giving
// of another group; and a giving of another group does not replace it.
func (s *groupsSuite) TestConcentrationStillReplacesConcentrationOnly() {
	prayer := s.given("prayer-1", "kathy", "alice", hold)
	song := s.given("song-1", "kathy", "alice", inGroup("song"))
	standing := everyone(map[string][]dndevents.ConditionBehavior{"kathy": {prayer, song}})

	next, err := s.prepare("prayer-2", "kathy", "bob", standing, hold)
	s.Require().NoError(err)
	replaced, yes := next.Replacement()
	s.Require().True(yes, "a concentration replaces the keeper's concentration")
	s.Equal("prayer-1", replaced.SourceID, "and not the song she also keeps")

	onlyPrayer := everyone(map[string][]dndevents.ConditionBehavior{"kathy": {prayer}})
	songNext, err := s.prepare("song-2", "kathy", "bob", onlyPrayer, inGroup("song"))
	s.Require().NoError(err)
	_, replaces := songNext.Replacement()
	s.False(replaces, "a song does not replace a concentration")
}

// 3. TWO OF ONE GROUP ALREADY STANDING ARE REFUSED, by the sentence naming the group;
// for concentration, today's.
func (s *groupsSuite) TestTwoStandingOfOneGroupAreRefusedByTheGroupsSentence() {
	for _, tc := range []struct {
		name, group, says string
		part              dndfx.PartDeclaration
	}{
		{"concentration", "concentration", "maintainer has competing concentration claims", hold},
		{"song", "song", "maintainer has competing song claims", inGroup("song")},
	} {
		s.Run(tc.name, func() {
			one, two := s.given(tc.name+"-1", "kathy", "alice", tc.part), s.given(tc.name+"-2", "kathy", "bob", tc.part)
			standing := everyone(map[string][]dndevents.ConditionBehavior{"kathy": {one, two}})

			_, err := s.prepare(tc.name+"-3", "kathy", "alice", standing, tc.part)
			s.Require().Error(err)
			s.Equal(tc.says, err.Error())
		})
	}
}

// 3b. A LOAD REFUSES TWO OF ONE GROUP ON ONE KEEPER, and takes two keepers' and two groups'.
func (s *groupsSuite) TestALoadRefusesTwoOfOneGroupOnOneKeeper() {
	load := func(held map[string][]dndevents.ConditionBehavior) error {
		binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{Participants: everyone(held), Bus: events.NewEventBus()})
		if err == nil {
			s.Require().NoError(binding.Close(context.Background()))
		}
		return err
	}
	for _, tc := range []struct {
		name, says string
		part       dndfx.PartDeclaration
	}{
		{"concentration", `holder "kathy" has multiple concentration claims`, hold},
		{"song", `holder "kathy" has multiple song claims`, inGroup("song")},
	} {
		s.Run(tc.name, func() {
			one, two := s.given(tc.name+"-1", "kathy", "alice", tc.part), s.given(tc.name+"-2", "kathy", "bob", tc.part)
			s.Require().NoError(load(map[string][]dndevents.ConditionBehavior{"kathy": {one}}), "one stands")

			err := load(map[string][]dndevents.ConditionBehavior{"kathy": {s.given(tc.name+"-1", "kathy", "alice", tc.part), two}})
			s.Require().Error(err)
			s.Equal(tc.says, err.Error())
		})
	}
	song, dance := s.given("song-1", "kathy", "alice", inGroup("song")), s.given("dance-1", "kathy", "bob", inGroup("dance"))
	s.Require().NoError(load(map[string][]dndevents.ConditionBehavior{"kathy": {song, dance}}), "two groups stand")
	s.Require().NoError(load(map[string][]dndevents.ConditionBehavior{
		"kathy": {s.given("song-3", "kathy", "alice", inGroup("song"))}, "bob": {s.given("song-4", "bob", "alice", inGroup("song"))}}), "two keepers stand")
}

// 3c. A DELIVERY IS REFUSED while another of the group stands.
func (s *groupsSuite) TestADeliveryIsRefusedWhileAnotherOfTheGroupStands() {
	newSheet := func(id string) *character.Character {
		sheet, err := character.Load(context.Background(), &character.Data{ID: id, PlayerID: "player-" + id, Name: id, Level: 1, ProficiencyBonus: 2,
			ClassID: classes.Fighter, RaceID: races.Human, HitPoints: 12, MaxHitPoints: 12,
			AbilityScores: shared.AbilityScores{abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8}})
		s.Require().NoError(err)
		return sheet
	}
	for _, tc := range []struct {
		name, says string
		part       dndfx.PartDeclaration
	}{
		{"concentration", "maintainer still holds another concentration application", hold},
		{"song", "maintainer still holds another song application", inGroup("song")},
	} {
		s.Run(tc.name, func() {
			kathy, bob, alice := newSheet("kathy"), newSheet("bob"), newSheet("alice")
			ctx, bus := context.Background(), events.NewEventBus()
			binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{Bus: bus, Participants: []conditions.ParticipantConditions{
				{MemberID: "kathy"}, {MemberID: "bob"}, {MemberID: "alice"}}})
			s.Require().NoError(err)
			for _, sheet := range []*character.Character{kathy, bob, alice} {
				s.Require().NoError(character.Attach(ctx, sheet, bus))
			}
			first := s.given(tc.name+"-1", "kathy", "alice", tc.part)
			second := s.given(tc.name+"-2", "kathy", "bob", tc.part)
			s.Require().NoError(dndevents.ConditionAppliedTopic.On(bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: kathy, Condition: first}), "the first is delivered")

			err = dndevents.ConditionAppliedTopic.On(bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: kathy, Condition: second})
			s.Require().Error(err)
			s.ErrorContains(err, tc.says)
			_ = binding
		})
	}
}

// 4. A DEFINITION CLAIMS AT MOST ONE GROUP.
func (s *groupsSuite) TestADefinitionClaimsAtMostOneGroup() {
	compile := func(parts, maintenance string) error {
		_, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: json.RawMessage(
			`{"parts":{` + parts + `,"empty":{"kind":"until_empty"}},"definitions":{"kept":{"name":"Kept","coordinator":"user","maintenance":[` + maintenance + `,{"key":"empty","part":"empty"}]}}}`)})
		return err
	}
	const (
		song  = `"song":{"kind":"one_at_a_time","params":{"group":"song"}}`
		dance = `"dance":{"kind":"one_at_a_time","params":{"group":"dance"}}`
		hold  = `"hold":{"kind":"concentration"}`
	)
	s.Require().NoError(compile(song, `{"key":"song","part":"song"}`), "one group compiles")
	s.Require().NoError(compile(hold, `{"key":"hold","part":"hold"}`), "concentration compiles")

	err := compile(song+","+dance, `{"key":"song","part":"song"},{"key":"dance","part":"dance"}`)
	s.Require().Error(err)
	s.Equal(`definitions["kept"].maintenance: a giving claims at most one group: "song" and "dance"`, err.Error())

	err = compile(song+","+hold, `{"key":"song","part":"song"},{"key":"hold","part":"hold"}`)
	s.Require().Error(err)
	s.Equal(`definitions["kept"].maintenance: a giving claims at most one group: "song" and "concentration"`, err.Error())
}
