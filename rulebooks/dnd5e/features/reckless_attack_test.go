package features_test

import (
	"context"
	"encoding/json"
	"testing"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/suite"
)

type RecklessAttackTestSuite struct {
	suite.Suite
	ctx       context.Context
	bus       events.EventBus
	character *mockResourceAccessor
	feature   features.Feature
}

func TestRecklessAttackTestSuite(t *testing.T) {
	suite.Run(t, new(RecklessAttackTestSuite))
}

func (s *RecklessAttackTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()

	s.character = &mockResourceAccessor{
		id: "test-barbarian",
	}

	// Create the Reckless Attack feature via factory
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.RecklessAttack().String(),
		Config:      json.RawMessage(`{}`),
		CharacterID: s.character.GetID(),
	})
	s.Require().NoError(err)
	s.feature = output.Feature
}

func (s *RecklessAttackTestSuite) TestCanActivate_Always() {
	// Reckless Attack has no cost — always activatable
	err := s.feature.CanActivate(s.ctx, s.character, features.FeatureInput{})
	s.Require().NoError(err)
}

func (s *RecklessAttackTestSuite) TestRecklessAttackRefusedWhileAlreadyReckless() {
	s.character.statuses = []status.Data{{ID: "reckless_attack"}}

	err := s.feature.CanActivate(s.ctx, s.character, features.FeatureInput{})
	s.Require().Error(err)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
	s.Contains(err.Error(), "already attacking recklessly")

	published := 0
	_, subErr := dnd5eEvents.ConditionAppliedTopic.On(s.bus).Subscribe(s.ctx,
		func(context.Context, dnd5eEvents.ConditionAppliedEvent) error { published++; return nil })
	s.Require().NoError(subErr)
	gives, useErr := s.feature.(features.GivingFeature).ActivateGiving(s.ctx, s.character, features.FeatureInput{Bus: s.bus})
	s.Require().Error(useErr)
	s.Nil(gives, "a refused Reckless Attack gives nothing")
	s.Zero(published)
}

// The use gives its user reckless_attack, as the value it returns; it
// publishes no condition. The advantage it grants is the status's (status
// MartialFeaturesSuite TestReckless*).
func (s *RecklessAttackTestSuite) TestActivate_PublishesConditionAppliedEvent() {
	published := 0
	_, err := dnd5eEvents.ConditionAppliedTopic.On(s.bus).Subscribe(s.ctx,
		func(context.Context, dnd5eEvents.ConditionAppliedEvent) error { published++; return nil })
	s.Require().NoError(err)

	gives, err := s.feature.(features.GivingFeature).ActivateGiving(s.ctx, s.character, features.FeatureInput{
		Bus: s.bus,
	})
	s.Require().NoError(err)

	s.Require().NotNil(gives)
	s.Equal(actions.EffectSelf, gives.To)
	s.Nil(gives.Condition, "it gives no condition")
	s.Require().NotNil(gives.Status)
	s.Equal("reckless_attack", gives.Status.ID)
	s.Zero(published, "no condition is published")
}

func (s *RecklessAttackTestSuite) TestActivate_FailsWithoutBus() {
	err := s.feature.Activate(s.ctx, s.character, features.FeatureInput{})
	s.Require().Error(err, "Should fail without event bus")
}

func (s *RecklessAttackTestSuite) TestToJSON() {
	jsonData, err := s.feature.ToJSON()
	s.Require().NoError(err)
	s.Assert().NotEmpty(jsonData)

	var data map[string]interface{}
	err = json.Unmarshal(jsonData, &data)
	s.Require().NoError(err)
	s.Assert().Contains(data, "ref")
	s.Assert().Contains(data, "character_id")
	s.Assert().Equal(s.character.GetID(), data["character_id"])
}

func (s *RecklessAttackTestSuite) TestLoadJSON() {
	originalJSON, err := s.feature.ToJSON()
	s.Require().NoError(err)

	loaded, err := features.LoadJSON(originalJSON)
	s.Require().NoError(err)
	s.Assert().NotNil(loaded)
	s.Assert().Equal(s.feature.GetID(), loaded.GetID())
}

func (s *RecklessAttackTestSuite) TestRoundTrip() {
	jsonData, err := s.feature.ToJSON()
	s.Require().NoError(err)

	loaded, err := features.LoadJSON(jsonData)
	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Assert().Equal(s.feature.GetID(), loaded.GetID())
}

func (s *RecklessAttackTestSuite) TestCreateFromRef() {
	config := json.RawMessage(`{}`)

	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.RecklessAttack().String(),
		Config:      config,
		CharacterID: "test-char",
	})

	s.Require().NoError(err)
	s.Require().NotNil(output)
	s.Require().NotNil(output.Feature)
	s.Assert().Equal(refs.Features.RecklessAttack().ID, output.Feature.GetID())
}

func (s *RecklessAttackTestSuite) TestActionType_IsFree() {
	s.Assert().Equal(coreCombat.ActionFree, s.feature.ActionType())
}
