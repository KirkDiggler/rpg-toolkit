// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// A held status asks its holder to save at the end of each of the holder's
// turns, and says what a success does (rpg-project#1694): the end_on_save part.

// endOnSave is the kind's name on the wire; a test pins it here.
const endOnSave fx.KindName = "end_on_save"

const saveCon13 = `{"ability":"con","dc":13}`

// saveOrigin is the ref partInput gives as the origin of the part.
func saveOrigin() *core.Ref { return &core.Ref{Module: "example", Type: "features", ID: "protection"} }

// saveRunning is one running end_on_save part and its bus.
func (s *partsSuite) saveRunning(params string) (*fx.Assembly, events.EventBus) {
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(partInput("save", endOnSave, params))},
		Lifecycle: fx.AssemblyLifecycle{End: func(context.Context, events.EventBus, fx.AssemblyEnd) error { return nil }}})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	return assembly, bus
}

func (s *partsSuite) turnEndChecks(bus events.EventBus, who string) *dndevents.TurnEndChecksEvent {
	event := &dndevents.TurnEndChecksEvent{SubjectID: who, Round: 1}
	s.Require().NoError(dndevents.TurnEndChecksTopic.On(bus).Publish(context.Background(), event))
	return event
}

func (s *partsSuite) askedOnce() dndevents.FollowUp {
	return dndevents.FollowUp{SaverID: "maintainer", Ability: abilities.CON, DC: 13,
		Cause:     dndevents.SaveCause{Trigger: dndevents.SaveTriggerFeature, EffectRef: saveOrigin()},
		OnSuccess: dndevents.Consequence{Owner: partOwner(), Reason: "saved"}}
}

// On its holder's turn end it asks exactly once: the saver, the ability, the
// difficulty, and what a success does; a failure does nothing (OnFailure is
// the zero Consequence, asserted by the whole struct).
func (s *partsSuite) TestAnEndOnSavePartAsksOnceAtItsHoldersTurnEnd() {
	_, bus := s.saveRunning(saveCon13)

	event := s.turnEndChecks(bus, "maintainer")

	s.Equal([]dndevents.FollowUp{s.askedOnce()}, event.FollowUps)
}

// Another member's turn end makes it ask nothing: the holder's first, in the
// same test, shows it asks; the other's then adds none.
func (s *partsSuite) TestAnEndOnSavePartDoesNotAskAtAnotherMembersTurnEnd() {
	_, bus := s.saveRunning(saveCon13)
	holders := s.turnEndChecks(bus, "maintainer")
	s.Require().Len(holders.FollowUps, 1, "it asked at its holder's turn end")

	other := s.turnEndChecks(bus, "someone-else")

	s.Equal(0, len(other.FollowUps), "the holder's asked one; another member's turn end asks none")
}

// Restored from a save, it asks again.
func (s *partsSuite) TestAnEndOnSavePartAsksAgainAfterASaveAndALoad() {
	input := partInput("save", endOnSave, saveCon13)
	definition := fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(input)},
		Lifecycle: fx.AssemblyLifecycle{End: func(context.Context, events.EventBus, fx.AssemblyEnd) error { return nil }}}
	ctx := context.Background()
	assembly, err := fx.Assemble(definition)
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(ctx, bus))
	s.Equal([]dndevents.FollowUp{s.askedOnce()}, s.turnEndChecks(bus, "maintainer").FollowUps, "it asks before the save")
	snapshot := assembly.Snapshot()
	s.Require().NoError(assembly.Remove(ctx, bus))

	restored, err := fx.RestoreAssembly(fx.RestoreAssemblyInput{Definition: definition, Snapshot: &snapshot})
	s.Require().NoError(err)
	bus = events.NewEventBus()
	s.Require().NoError(restored.Apply(ctx, bus))

	s.Equal([]dndevents.FollowUp{s.askedOnce()}, s.turnEndChecks(bus, "maintainer").FollowUps)
}

func (s *partsSuite) TestAnEndOnSavePartIsRefusedByItsSentence() {
	_, err := dndfx.BindPart(partInput("save", endOnSave, saveCon13))
	s.Require().NoError(err, "the same part with an ability and a difficulty binds")
	for params, says := range map[string]string{
		`{"ability":"luck","dc":13}`: `end_on_save does not know the ability "luck"`,
		`{"dc":13}`:                  `end_on_save does not know the ability ""`,
		`{"ability":"con","dc":0}`:   `end_on_save requires a difficulty from 1 to 30`,
		`{"ability":"con","dc":31}`:  `end_on_save requires a difficulty from 1 to 30`,
		`{"ability":"con"}`:          `end_on_save requires a difficulty from 1 to 30`,
	} {
		_, err := dndfx.BindPart(partInput("save", endOnSave, params))
		s.Require().Error(err, params)
		s.Equal(says, err.Error(), params)
	}
	for _, edge := range []string{`{"ability":"con","dc":1}`, `{"ability":"con","dc":30}`} {
		_, err := dndfx.BindPart(partInput("save", endOnSave, edge))
		s.Require().NoError(err, edge)
	}
	// The library words the unknown-member refusal differently from run to run:
	// only what it says about the member is pinned.
	_, err = dndfx.BindPart(partInput("save", endOnSave, `{"ability":"con","dc":13,"x":1}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `unknown object member name "x"`)
	// Like concentration, it binds only on its giving's own coordinator.
	foreign := partInput("save", endOnSave, saveCon13)
	foreign.Owner.MemberID = "someone-else"
	_, err = dndfx.BindPart(foreign)
	s.Require().Error(err)
	s.Equal("end_on_save must bind its own coordinator", err.Error())
}
