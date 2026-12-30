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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// StepOfTheWind represents the monk's Step of the Wind feature. It describes
// its options ([StepOfTheWind.Options]) and is used from one of them; its own
// Activate refuses.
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

// Description returns what this feature does, in the player's voice: its two
// options. Each option says its own in its description ([StepOfTheWind.Options]).
func (s *StepOfTheWind) Description() string {
	return "Spend 1 ki point as a bonus action to Dash or to Disengage."
}

// The words of each option's description, in the player's voice.
const (
	stepOfTheWindDashWords      = "Spend 1 ki point to Dash as a bonus action: you gain extra movement equal to your speed this turn."
	stepOfTheWindDisengageWords = "Spend 1 ki point to Disengage as a bonus action, so your movement does not provoke opportunity attacks."
)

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

// Activate refuses with [ErrUsedFromItsDescription]: Step of the Wind is used
// from one of its options ([StepOfTheWind.Options]), whose cost the gate
// charges and whose status the holder gives. Nothing is spent.
func (s *StepOfTheWind) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return ErrUsedFromItsDescription
}

// Options describes Step of the Wind's two options, "dash" then
// "disengage", each a bonus action and 1 ki: Dash banks its owner's speed in
// movement and Disengage gives disengaging. The pair is built by
// [dashAndDisengage], which Cunning Action shares; its godoc names how Dash
// reads speed and what an owner with no speed is answered.
//
// Left out of the 2014 rule, named so a reader finds them:
//
//   - Dash banks the owner's BASE speed (GetSpeed, the race's), not its
//     speed after modifiers: a monk 2 banks 30 where Unarmored Movement (not
//     built) would give 40.
//   - Step of the Wind doubles its user's jump distance for the turn. Not
//     built: there is no jump.
//
// Errors: as [dashAndDisengage], "step of the wind: dash needs its owner's
// speed, and <id> has none".
func (s *StepOfTheWind) Options(owner core.Entity) ([]Option, error) {
	return dashAndDisengage{
		ref:            refs.Features.StepOfTheWind(),
		title:          "Step of the Wind",
		pools:          map[coreResources.ResourceKey]int{resources.Ki: 1},
		dashWords:      stepOfTheWindDashWords,
		disengageWords: stepOfTheWindDisengageWords,
	}.options(owner)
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
