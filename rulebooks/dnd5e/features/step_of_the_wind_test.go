package features_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/stretchr/testify/suite"
)

type StepOfTheWindTestSuite struct {
	suite.Suite
	ctx      context.Context
	bus      events.EventBus
	accessor *mockResourceAccessor
	feature  features.Feature
}

func TestStepOfTheWindTestSuite(t *testing.T) {
	suite.Run(t, new(StepOfTheWindTestSuite))
}

func (s *StepOfTheWindTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()

	// Create a mock character with Ki resource
	s.accessor = &mockResourceAccessor{
		id: "test-monk",
	}

	// Add Ki resource (3 Ki points for level 3 monk)
	kiResource := combat.NewRecoverableResource(combat.RecoverableResourceConfig{
		ID:          string(resources.Ki),
		Maximum:     3,
		CharacterID: s.accessor.id,
		ResetType:   coreResources.ResetShortRest,
	})
	s.accessor.AddResource(resources.Ki, kiResource)

	// Create the Step of the Wind feature via factory
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.StepOfTheWind().String(),
		Config:      json.RawMessage(`{}`),
		CharacterID: s.accessor.id,
	})
	s.Require().NoError(err)
	s.feature = output.Feature
}

func (s *StepOfTheWindTestSuite) TestCanActivate_WithKi() {
	// Arrange - accessor has Ki

	// Act
	err := s.feature.CanActivate(s.ctx, s.accessor, features.FeatureInput{})

	// Assert
	s.Require().NoError(err)
}

func (s *StepOfTheWindTestSuite) TestCanActivate_WithoutKi() {
	// Arrange - consume all Ki
	ki := s.accessor.GetResource(resources.Ki)
	err := ki.Use(3)
	s.Require().NoError(err)

	// Act
	err = s.feature.CanActivate(s.ctx, s.accessor, features.FeatureInput{})

	// Assert
	s.Require().Error(err)
	var rpgErr *rpgerr.Error
	s.True(errors.As(err, &rpgErr))
	s.Assert().Equal(rpgerr.CodeResourceExhausted, rpgErr.Code)
}

// options asks the feature for its options, with the test monk as owner.
func (s *StepOfTheWindTestSuite) options() []features.Option {
	describes, ok := s.feature.(features.DescribesOptions)
	s.Require().True(ok, "Step of the Wind describes its options")
	options, err := describes.Options(s.accessor)
	s.Require().NoError(err)
	return options
}

func (s *StepOfTheWindTestSuite) TestStepOfTheWindDescribesDisengageForOneKiAndABonusAction() {
	options := s.options()
	s.Require().NotEmpty(options)
	disengage := options[0]

	s.Equal("disengage", disengage.Key)
	s.Equal("Step of the Wind: Disengage", disengage.Name)
	s.Require().NotNil(disengage.Definition)
	s.Require().NoError(disengage.Definition.Validate())
	s.Equal(*refs.Features.StepOfTheWind(), disengage.Definition.Ref)
	s.Equal(disengage.Name, disengage.Definition.Name)
	s.Require().NotNil(disengage.Definition.Cost)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, disengage.Definition.Cost.Slots)
	s.Equal(map[coreResources.ResourceKey]int{resources.Ki: 1}, disengage.Definition.Cost.Pools)
	s.Empty(disengage.Definition.Cost.Capacity)
	s.Empty(disengage.Definition.Cost.GrantSlots)
	s.Require().NotNil(disengage.Definition.Effect)
	s.Equal(actions.EffectSelf, disengage.Definition.Effect.To)
	s.Require().NotNil(disengage.Definition.Effect.Status)
	s.Equal("disengaging", disengage.Definition.Effect.Status.ID)
}

// TestStepOfTheWindOffersNoDashYet pins the treatment in rpg-project#1983:
// Dash arrives with the price that can bank movement (rpg-project#1985).
func (s *StepOfTheWindTestSuite) TestStepOfTheWindOffersNoDashYet() {
	keys := make([]string, 0)
	for _, option := range s.options() {
		keys = append(keys, option.Key)
	}
	s.Equal([]string{"disengage"}, keys)
}

func (s *StepOfTheWindTestSuite) TestStepOfTheWindActivateRefusesAsDescribed() {
	err := s.feature.Activate(s.ctx, s.accessor, features.FeatureInput{Bus: s.bus})

	s.Require().ErrorIs(err, features.ErrUsedFromItsDescription)
	s.Equal(3, s.accessor.GetResource(resources.Ki).Current(), "no ki is spent")
}

func (s *StepOfTheWindTestSuite) TestStepOfTheWindIsNoLongerAGivingFeature() {
	_, giving := s.feature.(features.GivingFeature)
	s.False(giving, "its giving is in its option's description")
	_, described := s.feature.(features.Described)
	s.False(described, "it has options, not one description")
}

func (s *StepOfTheWindTestSuite) TestStepOfTheWindNeedsATurn() {
	err := features.RefuseOffATurn(*refs.Features.StepOfTheWind())

	s.Require().Error(err)
	s.Equal("only in a fight", err.Error())
	s.True(features.NeedsATurn(*refs.Features.StepOfTheWind()))
}

func (s *StepOfTheWindTestSuite) TestToJSON() {
	// Act
	jsonData, err := s.feature.ToJSON()

	// Assert - just verify it's valid JSON
	s.Require().NoError(err)
	s.Assert().NotEmpty(jsonData)

	// Verify it can be parsed back
	var data map[string]interface{}
	err = json.Unmarshal(jsonData, &data)
	s.Require().NoError(err)
	s.Assert().Contains(data, "ref")
	s.Assert().Contains(data, "character_id")
	s.Assert().Equal(s.accessor.GetID(), data["character_id"])
}

func (s *StepOfTheWindTestSuite) TestLoadJSON() {
	// Arrange
	originalJSON, err := s.feature.ToJSON()
	s.Require().NoError(err)

	// Act - use the loader to load it back
	loaded, err := features.LoadJSON(originalJSON)

	// Assert
	s.Require().NoError(err)
	s.Assert().NotNil(loaded)
	s.Assert().Equal(s.feature.GetID(), loaded.GetID())
}

func (s *StepOfTheWindTestSuite) TestRoundTrip() {
	// Arrange - serialize
	jsonData, err := s.feature.ToJSON()
	s.Require().NoError(err)

	// Act - deserialize via LoadJSON
	loaded, err := features.LoadJSON(jsonData)

	// Assert
	s.Require().NoError(err)
	s.Require().NotNil(loaded)
	s.Assert().Equal(s.feature.GetID(), loaded.GetID())
}

func (s *StepOfTheWindTestSuite) TestCreateFromRef() {
	// Arrange
	config := json.RawMessage(`{}`)

	// Act
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.StepOfTheWind().String(),
		Config:      config,
		CharacterID: "test-char",
	})

	// Assert
	s.Require().NoError(err)
	s.Require().NotNil(output)
	s.Require().NotNil(output.Feature)
	s.Assert().Equal(refs.Features.StepOfTheWind().ID, output.Feature.GetID())
}
