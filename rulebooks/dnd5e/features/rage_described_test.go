// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RageDescribedSuite pins the description a barbarian's Rage compiles to and
// that Rage is used from it: a bonus action and a rage charge (none at
// barbarian 20) for the raging status on its user, the feature's own Activate
// refusing, and a refusal of the description for who she is and what she holds,
// never for want of a charge (the gate refuses that payment).
type RageDescribedSuite struct {
	suite.Suite
	ctx  context.Context
	bus  events.EventBus
	rage *Rage
}

func TestRageDescribedSuite(t *testing.T) { suite.Run(t, new(RageDescribedSuite)) }

func (s *RageDescribedSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.rage = newRageForTest("rage-feature")
}

func (s *RageDescribedSuite) TestABarbariansDescription() {
	definition, err := s.rage.Definition(newStubEntityWithRage("barbarian-1", 1))

	s.Require().NoError(err)
	s.Require().NotNil(definition)
	s.Equal(*refs.Features.Rage(), definition.Ref)
	s.Equal("Rage", definition.Name)
	s.Equal(s.rage.Description(), definition.Description)

	s.Require().NotNil(definition.Cost)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Equal(map[coreResources.ResourceKey]int{resources.RageCharges: 1}, definition.Cost.Pools)

	s.Nil(definition.Attack)
	s.Nil(definition.Cast)
	s.Nil(definition.Sequence)
	s.Require().NotNil(definition.Effect)
	s.Equal(actions.EffectSelf, definition.Effect.To)
	s.Nil(definition.Effect.Healing, "rage heals nobody")
	s.Nil(definition.Effect.Condition, "Rage gives no condition")
	s.Require().NotNil(definition.Effect.Status)
	s.Equal("raging", definition.Effect.Status.ID)
	s.Equal(map[string]any{"damage_bonus": 2}, definition.Effect.Status.With,
		"her bonus from the barbarian table at her level")
	s.Require().NoError(definition.Validate())
}

func (s *RageDescribedSuite) TestAtLevel20TheCostHasNoPool() {
	definition, err := s.rage.Definition(newStubEntityWithRage("barbarian-1", 20))

	s.Require().NoError(err)
	s.Require().NotNil(definition.Cost)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Empty(definition.Cost.Pools, "a level 20 barbarian's rages are unlimited: no charge is named")
	s.Require().NoError(definition.Validate())
}

func (s *RageDescribedSuite) TestARageAlreadyRagingIsRefusedWithTheSentenceCanActivateGives() {
	for _, level := range []int{3, 20} {
		owner := newStubEntityWithRage("barbarian-1", level)
		owner.statuses = []status.Data{{ID: "raging", With: map[string]any{"damage_bonus": 2}}}

		definition, err := s.rage.Definition(owner)
		canActivate := s.rage.CanActivate(s.ctx, owner, FeatureInput{})

		s.Require().Error(err, "level %d", level)
		s.Nil(definition)
		s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err), "level %d", level)
		s.Contains(err.Error(), "already raging")
		s.Equal(canActivate.Error(), err.Error(), "the description and the row refuse in the same words")
	}
}

func (s *RageDescribedSuite) TestAnOwnerWhoseConditionsCannotBeReadIsRefused() {
	owner := &resourceOnlyOwner{StubEntity: newStubEntityWithRage("barbarian-1", 3)}

	definition, err := s.rage.Definition(owner)

	s.Require().Error(err, "unknown is not 'not raging'")
	s.Nil(definition)
}

func (s *RageDescribedSuite) TestAnOwnerWithNoBarbarianLevelIsRefusedWithTheSentenceCanActivateGives() {
	for name, levels := range map[string]map[classes.Class]int{
		"no barbarian levels": {classes.Fighter: 3},
		"no levels at all":    nil,
	} {
		owner := newStubEntityWithRage("barbarian-1", 3)
		owner.levels = levels

		definition, err := s.rage.Definition(owner)

		s.Require().Error(err, name)
		s.Nil(definition, name)
		s.Equal(s.rage.CanActivate(s.ctx, owner, FeatureInput{}).Error(), err.Error(), name)
	}
}

func (s *RageDescribedSuite) TestNoChargeLeftStillGetsADescriptionAndTheGateRefusesThePayment() {
	owner := newStubEntityWithRage("barbarian-1", 3)
	owner.resources[resources.RageCharges] = 0

	definition, err := s.rage.Definition(owner)

	s.Require().NoError(err, "a want of a charge is the gate's to refuse, not the description's")
	s.Require().NotNil(definition)
	ledger := &descriptionLedger{owner: owner, bonus: 1}
	payErr := combat.Pay(ledger, definition.Cost)
	s.Require().Error(payErr)
	s.Equal(1, ledger.bonus, "nothing was spent: not the bonus action either")
	s.Equal(0, owner.resources[resources.RageCharges])
	s.Error(s.rage.CanActivate(s.ctx, owner, FeatureInput{}), "the row still reads unavailable")
	s.Contains(s.rage.CanActivate(s.ctx, owner, FeatureInput{}).Error(), "no rage uses remaining")
}

func (s *RageDescribedSuite) TestUsedFromItsDescriptionCostsACharge() {
	owner := newStubEntityWithRage("barbarian-1", 3)
	published := 0
	_, err := dnd5eEvents.ConditionAppliedTopic.On(s.bus).Subscribe(s.ctx,
		func(context.Context, dnd5eEvents.ConditionAppliedEvent) error { published++; return nil })
	s.Require().NoError(err)

	given, err := useRageFromItsDescription(s.ctx, s.T(), s.rage, owner, s.bus)

	s.Require().NoError(err)
	s.Equal(2, owner.resources[resources.RageCharges], "3 charges to 2")
	s.Equal("raging", given.ID)
	s.Equal(map[string]any{"damage_bonus": 2}, given.With,
		"the bonus is the table's at her level; no class level is saved")
	s.Zero(published, "Rage gives no condition")
}

func (s *RageDescribedSuite) TestAtLevel20SheRagesAndNoChargeExistsOrIsSpent() {
	owner := &StubEntity{id: "barbarian-1", levels: map[classes.Class]int{classes.Barbarian: 20}}

	given, err := useRageFromItsDescription(s.ctx, s.T(), s.rage, owner, s.bus)

	s.Require().NoError(err)
	s.Equal("raging", given.ID)
	s.Nil(owner.resources, "no pool was ever needed")
}

func (s *RageDescribedSuite) TestTheFeaturesOwnCodeRefusesAndTouchesNothing() {
	owner := newStubEntityWithRage("barbarian-1", 3)
	published := 0
	_, err := dnd5eEvents.ConditionAppliedTopic.On(s.bus).Subscribe(s.ctx,
		func(context.Context, dnd5eEvents.ConditionAppliedEvent) error { published++; return nil })
	s.Require().NoError(err)

	err = s.rage.Activate(s.ctx, owner, FeatureInput{Bus: s.bus})

	s.Require().Error(err)
	s.True(errors.Is(err, ErrUsedFromItsDescription), "got %v", err)
	s.Equal(3, owner.resources[resources.RageCharges], "the refusal spends nothing")
	s.Zero(published, "the refusal applies no status")
}
