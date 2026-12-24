// Package features provides D&D 5e class features implementation
package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// StepOfTheWind represents the monk's Step of the Wind feature.
// It implements core.Action[FeatureInput] for activation.
// When activated, consumes 1 Ki point and allows the monk to take the Disengage or Dash action as a bonus action.
type StepOfTheWind struct {
	id          string
	name        string
	characterID string // Character this feature belongs to
}

// StepOfTheWindData is the JSON structure for persisting Step of the Wind state
type StepOfTheWindData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref returns the unique ref for the Step of the Wind feature.
func (s *StepOfTheWind) Ref() *core.Ref { return refs.Features.StepOfTheWind() }

// Status reports the monk's character-owned Ki pool through the non-mutating
// status surface, without serializing ToJSON. Step of the Wind shares the Ki
// pool with every other monk Ki feature; the key reported is the single shared
// resources.Ki.
func (s *StepOfTheWind) Status(in *StatusInput) (*StatusOutput, error) {
	return reportKiStatus(in, refs.Features.StepOfTheWind(), s.name, "Step of the Wind")
}

// Name returns the display name for the Step of the Wind feature.
func (s *StepOfTheWind) Name() string { return s.name }

// Description returns what activating this feature does, in the player's voice.
func (s *StepOfTheWind) Description() string {
	return "Spend 1 ki point to Disengage as a bonus action, so your movement does not provoke opportunity attacks."
}

// GetID implements core.Entity
func (s *StepOfTheWind) GetID() string {
	return s.id
}

// GetType implements core.Entity
func (s *StepOfTheWind) GetType() core.EntityType {
	return EntityTypeFeature
}

// CanActivate implements core.Action[FeatureInput]
func (s *StepOfTheWind) CanActivate(_ context.Context, owner core.Entity, _ FeatureInput) error {
	// Cast owner to ResourceAccessor to check Ki
	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}

	// Check if Ki is available
	if !accessor.IsResourceAvailable(resources.Ki) {
		return rpgerr.New(rpgerr.CodeResourceExhausted, "no ki points remaining")
	}

	return nil
}

// Activate is [StepOfTheWind.ActivateGiving] with the giving dropped.
func (s *StepOfTheWind) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	_, err := s.ActivateGiving(ctx, owner, input)
	return err
}

// ActivateGiving spends 1 ki and takes the chosen action (Disengage when
// none is named, or Dash). Disengage returns the disengaging status giving
// ([StepOfTheWind.StatusGiven]) for whoever holds statuses to give; Dash
// returns none. It publishes no condition; with a bus it publishes the
// StepOfTheWindActivatedEvent telemetry either way.
func (s *StepOfTheWind) ActivateGiving(ctx context.Context, owner core.Entity, input FeatureInput) (*actions.EffectProfile, error) {
	// Check if we can activate
	if err := s.CanActivate(ctx, owner, input); err != nil {
		return nil, err
	}

	// Cast owner to ResourceAccessor to consume Ki
	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}

	// Consume 1 Ki point
	if err := accessor.UseResource(resources.Ki, 1); err != nil {
		return nil, rpgerr.Wrapf(err, "failed to use ki for step of the wind")
	}

	// Determine which action to take (defaults to "disengage" if not specified)
	action := input.Action
	if action == "" {
		action = "disengage"
	}

	// Validate action choice
	if action != "disengage" && action != "dash" {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "invalid action: %s (must be 'disengage' or 'dash')", action)
	}

	if input.Bus != nil {
		topic := dnd5eEvents.StepOfTheWindActivatedTopic.On(input.Bus)
		err := topic.Publish(ctx, dnd5eEvents.StepOfTheWindActivatedEvent{
			CharacterID: owner.GetID(),
			Action:      action,
			Source:      refs.Features.StepOfTheWind().ID,
		})
		if err != nil {
			return nil, rpgerr.Wrapf(err, "failed to publish step of the wind event")
		}
	}

	if action == "disengage" {
		return given(s), nil
	}
	return nil, nil //nolint:nilnil // a Dash landed nothing: no giving is the answer
}

// loadJSON loads Step of the Wind state from JSON
func (s *StepOfTheWind) loadJSON(data json.RawMessage) error {
	var stepData StepOfTheWindData
	if err := json.Unmarshal(data, &stepData); err != nil {
		return fmt.Errorf("failed to unmarshal step of the wind data: %w", err)
	}

	s.id = stepData.ID
	s.name = stepData.Name
	s.characterID = stepData.CharacterID

	return nil
}

// ToJSON converts Step of the Wind to JSON for persistence
func (s *StepOfTheWind) ToJSON() (json.RawMessage, error) {
	data := StepOfTheWindData{
		Ref:         refs.Features.StepOfTheWind(),
		ID:          s.id,
		Name:        s.name,
		CharacterID: s.characterID,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal step of the wind data: %w", err)
	}

	return bytes, nil
}

// ActionType returns the action economy cost to activate step of the wind (bonus action)
func (s *StepOfTheWind) ActionType() combat.ActionType {
	return combat.ActionBonus
}
