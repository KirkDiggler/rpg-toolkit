// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombatType "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// An effect that puts a named status on its user (rpg-project#1131, slice 7b).
// Rage is the first and the measure: the barbarian rages here from a hand-built
// description, and her own sheet's description (barbarian_rage_test.go) tells
// the same story, since her feature's own code is retired (slice 7d).

// ragingBindings are the bindings Rage's own code writes (features/rage.go).
func ragingBindings() json.RawMessage {
	raw, err := json.Marshal(conditions.RagingBindings{DamageBonus: conditions.RagingDamageBonus{BarbarianLevel: true}})
	if err != nil {
		panic(err)
	}

	return raw
}

// rageDescription is Rage as a description: a bonus action and a charge, and a
// status on its user.
func rageDescription(ref core.Ref, parameters json.RawMessage) *combatActions.Definition {
	return &combatActions.Definition{
		Ref:  *refs.Features.Rage(),
		Name: "Rage",
		Cost: &combat.SpendProfile{
			Slots: map[coreCombatType.ActionType]int{coreCombatType.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.RageCharges: 1},
		},
		Effect: &combatActions.EffectProfile{
			To:        combatActions.EffectSelf,
			Condition: &combatActions.ConditionApplication{Ref: ref, Parameters: parameters},
		},
	}
}

func (s *ActivationTestSuite) rageAtTheDoorDescription() *combatActions.Definition {
	return rageDescription(*refs.Conditions.Raging(), ragingBindings())
}

// appliedOn records every condition-applied fact a bus carries: who it landed
// on, what said it did, and which condition.
type appliedFact struct {
	Target string
	Source dnd5eEvents.ConditionSource
	Ref    string
}

func (s *ActivationTestSuite) appliedOn(bus events.EventBus) *[]appliedFact {
	var seen []appliedFact
	_, err := dnd5eEvents.ConditionAppliedTopic.On(bus).Subscribe(s.ctx,
		func(_ context.Context, event dnd5eEvents.ConditionAppliedEvent) error {
			seen = append(seen, appliedFact{
				Target: event.Target.GetID(), Source: event.Source, Ref: event.Condition.Ref().String(),
			})
			return nil
		})
	s.Require().NoError(err)

	return &seen
}

// TEST 6. A status rolls nothing, so it needs no roller; a heal still does.
func (s *ActivationTestSuite) TestAStatusNeedsNoRollerAndAHealStillDoes() {
	_, err := NewAction(&ActionInput{Definition: *s.rageAtTheDoorDescription(), AttackerID: heroID})
	s.Require().NoError(err, "no roller was given")

	heal := s.secondWindDescription(s.fighterAt(1, 4, 12))
	_, err = NewAction(&ActionInput{Definition: *heal, AttackerID: activationFighterID})
	s.Require().ErrorIs(err, ErrBadAction)
	s.Contains(err.Error(), "healing requires a roller")
}

// TEST 7. It lands on its user and names nobody else.
func (s *ActivationTestSuite) TestAStatusOnItsUserNamesNobodyElse() {
	definition := s.rageAtTheDoorDescription()

	_, err := NewAction(&ActionInput{Definition: *definition, AttackerID: heroID, TargetID: wolfID})
	s.Require().ErrorIs(err, ErrBadAction)
	_, err = NewAction(&ActionInput{Definition: *definition, AttackerID: heroID, TargetIDs: []string{heroID, wolfID}})
	s.Require().ErrorIs(err, ErrBadAction)
	_, err = NewAction(&ActionInput{Definition: *definition})
	s.Require().ErrorIs(err, ErrBadAction, "nobody uses it")

	for _, in := range []*ActionInput{
		{Definition: *definition, AttackerID: heroID, TargetID: heroID},
		{Definition: *definition, AttackerID: heroID, TargetIDs: []string{heroID}},
	} {
		_, err := NewAction(in)
		s.Require().NoError(err, "the actor named as the one target is accepted")
	}
}
