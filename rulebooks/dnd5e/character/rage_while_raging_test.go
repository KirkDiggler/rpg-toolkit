// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// RageWhileRagingSuite uses Rage from its description on a loaded barbarian,
// the path session's Activate drives, and reads availability the way Afford
// does.
type RageWhileRagingSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestRageWhileRagingSuite(t *testing.T) { suite.Run(t, new(RageWhileRagingSuite)) }

func (s *RageWhileRagingSuite) SetupTest() { s.ctx = context.Background() }

// barbarian is a level-3 barbarian with two of three Rage charges, in combat
// with two bonus actions so the second activation is refused by Rage alone.
func (s *RageWhileRagingSuite) barbarian() *Character {
	data := fullSheet(&s.Suite)
	data.Conditions = nil
	data.ActionEconomy.BonusActionsRemaining = 2
	s.bus = events.NewEventBus()
	char, err := LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)
	return char
}

func (s *RageWhileRagingSuite) ragingCount(char *Character) int {
	count := 0
	for _, held := range char.Statuses() {
		if held.ID == "raging" {
			count++
		}
	}
	return count
}

func (s *RageWhileRagingSuite) rageAvailability(char *Character) AvailableAbility {
	for _, ability := range char.buildAvailableAbilities() {
		if ability.Ref.ID == refs.Features.Rage().ID {
			return ability
		}
	}
	s.FailNow("rage is not among the barbarian's abilities")
	return AvailableAbility{}
}

func (s *RageWhileRagingSuite) TestActivatingRageWhileRagingIsRefused() {
	char := s.barbarian()

	s.Require().NoError(useRageFromItsDescription(s.ctx, s.T(), char, s.bus))
	s.Require().Equal(1, s.ragingCount(char))
	charges := char.GetResource(resources.RageCharges).Current()
	bonus := char.GetActionEconomy().BonusActionsRemaining

	second := useRageFromItsDescription(s.ctx, s.T(), char, s.bus)

	s.Require().Error(second)
	s.Contains(second.Error(), "already raging")
	s.Equal(1, s.ragingCount(char), "one raging status on the sheet")
	s.Equal(charges, char.GetResource(resources.RageCharges).Current(), "no charge spent")
	s.Equal(bonus, char.GetActionEconomy().BonusActionsRemaining, "no bonus action spent")
}

func (s *RageWhileRagingSuite) TestNativeFirstTurnIsSavedThroughTheSharedCreator() {
	char := s.barbarian()
	before := char.GetResource(resources.RageCharges).Current()
	// Nothing in this module gives a raging condition any more; one arrives
	// the way a giver outside it still sends one, with its charge paid, and
	// the claim is what the sheet keeps of it.
	s.Require().NoError(char.UseResource(resources.RageCharges, 1))
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(s.bus).Publish(s.ctx, dndevents.ConditionAppliedEvent{
		Target: char, Source: dndevents.ConditionSourceFeature, Condition: composedCharacterRage(&s.Suite, char.GetID()),
	}))
	s.Equal(before-1, char.GetResource(resources.RageCharges).Current())
	data, err := char.ToData()
	s.Require().NoError(err)
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	s.False(loaded.IsDirty())
	bus := events.NewEventBus()
	s.Require().NoError(Attach(s.ctx, loaded, bus))
	s.Require().NoError(dndevents.TurnEndTopic.On(bus).Publish(s.ctx, dndevents.TurnEndEvent{SubjectID: loaded.GetID(), Round: 4}))
	s.True(loaded.IsDirty(), "the first nonterminal state transition must reach native persistence")
	stored, err := loaded.ToData()
	s.Require().NoError(err)
	again, err := Load(s.ctx, stored)
	s.Require().NoError(err)
	s.Equal(before-1, again.GetResource(resources.RageCharges).Current(), "reload never refills the class pool")
	found := false
	for _, condition := range again.GetConditions() {
		if condition.Ref().String() != refs.Conditions.Raging().String() {
			continue
		}
		raw, err := condition.ToJSON()
		s.Require().NoError(err)
		var saved conditions.ComposedData
		s.Require().NoError(json.Unmarshal(raw, &saved))
		s.Equal("raging", saved.Runtime.State)
		s.Equal(float64(1), saved.Runtime.Bag["turns_active"])
		s.Equal(again.GetID(), saved.Origin.EntityID)
		found = true
	}
	s.True(found)
}

func (s *RageWhileRagingSuite) TestRageReadsUnavailableWhileRaging() {
	char := s.barbarian()
	s.True(s.rageAvailability(char).CanUse, "a barbarian not raging may rage")

	s.Require().NoError(useRageFromItsDescription(s.ctx, s.T(), char, s.bus))

	rage := s.rageAvailability(char)
	s.False(rage.CanUse, "Rage is not offered while raging")
	s.Contains(rage.Reason, "already raging")
	s.Greater(char.GetResource(resources.RageCharges).Current(), 0, "unavailable for the rage, not for charges")
}

func (s *RageWhileRagingSuite) TestRecklessAttackTwiceLeavesOneCondition() {
	char := s.barbarian()
	reckless, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref: refs.Features.RecklessAttack().String(), Config: json.RawMessage(`{}`), CharacterID: char.GetID(),
	})
	s.Require().NoError(err)
	char.features = append(char.features, reckless.Feature)

	first, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.RecklessAttack()})
	s.Require().NoError(err)
	s.Require().True(first.Success, first.Error)
	// The courier holds what the activation says it gives.
	char.SetStatuses(append(char.Statuses(), giveStatus(s.T(), first.Gives.Status)))

	second, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.RecklessAttack()})
	s.Require().NoError(err)
	s.False(second.Success)
	s.Contains(second.Error, "already attacking recklessly")

	s.Nil(second.Gives, "a refused activation gives nothing")
	count := 0
	for _, held := range char.Statuses() {
		if held.ID == "reckless_attack" {
			count++
		}
	}
	s.Equal(1, count)
	s.Empty(char.GetConditions(), "no condition is held")
}
