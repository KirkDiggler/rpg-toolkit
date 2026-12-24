package features_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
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

	described, ok := s.feature.(features.Described)
	s.Require().True(ok)
	definition, err := described.Definition(s.character)
	s.Require().Error(err, "the description refuses as the row does")
	s.Nil(definition)
	s.Equal(rpgerr.CodeConflictingState, rpgerr.GetCode(err))
}

// TestRecklessAttackGivesItsStatus: a free action whose description gives its
// user the rulebook's reckless_attack status, which the rulebook game takes.
func (s *RecklessAttackTestSuite) TestRecklessAttackGivesItsStatus() {
	described, ok := s.feature.(features.Described)
	s.Require().True(ok, "Reckless Attack is used from its description")

	definition, err := described.Definition(s.character)

	s.Require().NoError(err)
	s.Equal(*refs.Features.RecklessAttack(), definition.Ref)
	s.Nil(definition.Cost, "it costs nothing")
	s.Require().NotNil(definition.Effect)
	s.Equal(actions.EffectSelf, definition.Effect.To)
	s.Equal(&actions.StatusGiving{ID: "reckless_attack"}, definition.Effect.Status)
	s.Require().NoError(definition.Validate())
	id, onUser := definition.RulebookStatusOnUser()
	s.True(onUser)
	s.Equal("reckless_attack", id)

	given, err := giveRulebookStatus(s.T(), definition.Effect.Status)
	s.Require().NoError(err)
	s.Equal(status.Data{ID: "reckless_attack"}, given)
}

// TestTheFeaturesOwnCodeRefuses: Reckless Attack is used from its
// description; its Activate gives nothing.
func (s *RecklessAttackTestSuite) TestTheFeaturesOwnCodeRefuses() {
	err := s.feature.Activate(s.ctx, s.character, features.FeatureInput{Bus: s.bus})
	s.Require().Error(err)
	s.True(errors.Is(err, features.ErrUsedFromItsDescription), "got %v", err)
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
