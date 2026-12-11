// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// Concentration takes one optional setting, the ability of the saving throw it
// asks for (rpg-project#1710). Absent, it is Constitution, as it always was.

// concentrationRunning is one running concentration part, declared with the
// given parameters, and its bus.
func (s *partsSuite) concentrationRunning(params string) events.EventBus {
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(partInput("hold", dndfx.KindConcentration, params))},
		Lifecycle: fx.AssemblyLifecycle{End: func(context.Context, events.EventBus, fx.AssemblyEnd) error { return nil }}})
	s.Require().NoError(err)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	return bus
}

// askedForConcentration is the one question a hit of 27 makes the part ask:
// the holder, the ability, 10 or half the damage (13), the concentration cause
// with the part's origin, and the owner a failure removes.
func askedForConcentration(ability abilities.Ability) dndevents.FollowUp {
	return dndevents.FollowUp{SaverID: "maintainer", Ability: ability, DC: 13,
		Cause:     dndevents.SaveCause{Trigger: dndevents.SaveTriggerConcentration, EffectRef: saveOrigin()},
		OnFailure: dndevents.Consequence{Owner: partOwner(), Reason: "damage"}}
}

func (s *partsSuite) damagedForTwentySeven(bus events.EventBus) *dndevents.DamageTakenEvent {
	fact := &dndevents.DamageTakenEvent{MemberID: "maintainer", Amount: 27}
	s.Require().NoError(dndevents.DamageTakenTopic.On(bus).Publish(context.Background(), fact))
	return fact
}

// WITH NO SETTING it asks for a Constitution saving throw, today's question.
func (s *partsSuite) TestConcentrationWithNoAbilityAsksForConstitution() {
	for name, params := range map[string]string{"no parameters": ``, "empty parameters": `{}`} {
		s.Run(name, func() {
			fact := s.damagedForTwentySeven(s.concentrationRunning(params))

			s.Equal([]dndevents.FollowUp{askedForConcentration(abilities.CON)}, fact.FollowUps)
		})
	}
}

// WITH AN ABILITY it asks for that saving throw, with everything else the same.
func (s *partsSuite) TestConcentrationWithAnAbilityAsksForThatSave() {
	fact := s.damagedForTwentySeven(s.concentrationRunning(`{"ability":"wis"}`))

	s.Equal([]dndevents.FollowUp{askedForConcentration(abilities.WIS)}, fact.FollowUps)
}

// THE REFUSALS, by their sentences.
func (s *partsSuite) TestConcentrationRefusesWhatItDoesNotKnow() {
	_, err := dndfx.BindPart(partInput("hold", dndfx.KindConcentration, `{"ability":"con"}`))
	s.Require().NoError(err, "a known ability binds")

	_, err = dndfx.BindPart(partInput("hold", dndfx.KindConcentration, `{"ability":"luck"}`))
	s.Require().Error(err)
	s.Equal(`concentration does not know the ability "luck"`, err.Error())

	_, err = dndfx.BindPart(partInput("hold", dndfx.KindConcentration, `{"dc":13}`))
	s.Require().Error(err)
	s.ErrorContains(err, `unknown object member name "dc"`)
}
