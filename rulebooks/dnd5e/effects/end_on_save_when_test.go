// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// end_on_save learns three optional settings (rpg-project#1712), each defaulting
// to what it does today: when it asks (its holder's turn end, or its holder being
// damaged), how hard (a number, or 10 or half the damage, the higher), and which
// answer ends it (a success, or a failure).

// askedByTheSave is a follow-up the part asks for a hit or a turn end: the cause
// is the part's own (a feature, with its origin), never concentration.
func askedByTheSave(ability abilities.Ability, dc int) dndevents.FollowUp {
	return dndevents.FollowUp{SaverID: "maintainer", Ability: ability, DC: dc,
		Cause: dndevents.SaveCause{Trigger: dndevents.SaveTriggerFeature, EffectRef: saveOrigin()}}
}

// hitFor runs a part with the parameters and publishes the hit on its bus.
func (s *partsSuite) hitFor(params string, hit *dndevents.DamageTakenEvent) *dndevents.DamageTakenEvent {
	_, bus := s.saveRunning(params)
	s.Require().NoError(dndevents.DamageTakenTopic.On(bus).Publish(context.Background(), hit))
	return hit
}

// 1. EACH COMBINATION asks the one whole question.
func (s *partsSuite) TestAnEndOnSavePartAsksOnAHitWithTheHitBasedDifficultyAndEndsOnAFailure() {
	want := askedByTheSave(abilities.CHA, 13)
	want.OnFailure = dndevents.Consequence{Owner: partOwner(), Reason: "save_failed"}

	hit := s.hitFor(`{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`, &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 27})

	s.Equal([]dndevents.FollowUp{want}, hit.FollowUps)
}

func (s *partsSuite) TestTheHitBasedDifficultyIsTenOrHalfTheDamageTheHigher() {
	small := s.hitFor(`{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`, &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 8})
	s.Require().Len(small.FollowUps, 1)
	s.Equal(10, small.FollowUps[0].DC, "8 damage: the floor of 10")

	large := s.hitFor(`{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`, &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 30})
	s.Require().Len(large.FollowUps, 1)
	s.Equal(15, large.FollowUps[0].DC, "30 damage: half of it")
}

func (s *partsSuite) TestAnEndOnSavePartAsksOnAHitWithANumberAndEndsOnASuccess() {
	want := askedByTheSave(abilities.WIS, 12)
	want.OnSuccess = dndevents.Consequence{Owner: partOwner(), Reason: "saved"}

	hit := s.hitFor(`{"ability":"wis","dc":12,"on":"damaged","ends_on":"success"}`, &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 27})

	s.Equal([]dndevents.FollowUp{want}, hit.FollowUps)
}

func (s *partsSuite) TestAnEndOnSavePartAsksAtATurnEndAndEndsOnAFailure() {
	_, bus := s.saveRunning(`{"ability":"wis","dc":13,"ends_on":"failure"}`)
	want := askedByTheSave(abilities.WIS, 13)
	want.OnFailure = dndevents.Consequence{Owner: partOwner(), Reason: "save_failed"}

	event := s.turnEndChecks(bus, "maintainer")

	s.Equal([]dndevents.FollowUp{want}, event.FollowUps)
}

// WITH NO NEW SETTING it is exactly today's question (this passes before the change).
func (s *partsSuite) TestAnEndOnSavePartWithNoNewSettingAsksExactlyWhatItAlwaysDid() {
	_, bus := s.saveRunning(saveCon13)

	event := s.turnEndChecks(bus, "maintainer")

	s.Equal([]dndevents.FollowUp{s.askedOnce()}, event.FollowUps)
}

// 2. ON A HIT it asks about its own holder's hits that landed and did not drop it.
func (s *partsSuite) TestAHitBasedEndOnSavePartAsksOnlyAboutItsHoldersLandedHits() {
	const params = `{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`
	_, bus := s.saveRunning(params)
	ctx := context.Background()
	landed := &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 27}
	s.Require().NoError(dndevents.DamageTakenTopic.On(bus).Publish(ctx, landed))
	s.Require().Len(landed.FollowUps, 1, "a hit that landed asks")

	for name, hit := range map[string]*dndevents.DamageTakenEvent{
		"no damage":      {MemberID: "maintainer", Amount: 0},
		"drops to zero":  {MemberID: "maintainer", Amount: 5, DroppedToZero: true},
		"another member": {MemberID: "someone-else", Amount: 27},
	} {
		s.Run(name, func() {
			s.Require().NoError(dndevents.DamageTakenTopic.On(bus).Publish(ctx, hit))
			s.Equal(0, len(hit.FollowUps), "the holder's landed hit asked; this one asks none")
		})
	}
	// The same reader, for a part that does ask at a turn's end, answers one.
	_, turnBus := s.saveRunning(saveCon13)
	s.Require().Len(s.turnEndChecks(turnBus, "maintainer").FollowUps, 1, "a turn-end part asks at its holder's turn end")

	turn := s.turnEndChecks(bus, "maintainer")
	s.Equal(0, len(turn.FollowUps), "a hit-based part does not ask at a turn's end")
}

// 3. THE REFUSALS, each by its sentence.
func (s *partsSuite) TestEndOnSaveRefusesWhatItDoesNotKnow() {
	_, err := dndfx.BindPart(partInput("save", endOnSave, `{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`))
	s.Require().NoError(err, "the hit-based combination binds")
	for params, says := range map[string]string{
		`{"ability":"con","dc":13,"on":"sometimes"}`:                  `end_on_save does not know the moment "sometimes"`,
		`{"ability":"con","dc":13,"ends_on":"maybe"}`:                 `end_on_save does not know the answer "maybe"`,
		`{"ability":"con","dc_from":"damage"}`:                        `end_on_save asks for half the damage only when its holder takes damage`,
		`{"ability":"con","dc_from":"damage","on":"turn_end"}`:        `end_on_save asks for half the damage only when its holder takes damage`,
		`{"ability":"con","dc_from":"luck","on":"damaged"}`:           `end_on_save does not know the difficulty rule "luck"`,
		`{"ability":"con","dc":13,"dc_from":"damage","on":"damaged"}`: `end_on_save takes a difficulty or half the damage, not both`,
	} {
		_, err := dndfx.BindPart(partInput("save", endOnSave, params))
		s.Require().Error(err, params)
		s.Equal(says, err.Error(), params)
	}
}
