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
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// StepOfTheWind represents the monk's Step of the Wind feature: a bonus action
// and 1 ki point to Disengage, giving its user the rulebook's disengaging
// status. It is used from its description ([StepOfTheWind.Definition]), not
// from its own code.
//
// Its Dash half is not described: the old Dash branch only published a
// telemetry event (StepOfTheWindActivatedEvent) and gave no movement, so no
// rule is lost; Dash arrives with a description of its own.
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

// disengagingStatus is the id of the rulebook status Disengage gives its user
// (status.Rulebook's disengaging). It has no hole to fill.
const disengagingStatus = "disengaging"

// Definition describes Step of the Wind as data: a bonus action and 1 ki
// point, to give its user the disengaging status. This is the one way to use
// it: the resolver pays the cost at the gate and gives the status, and
// [StepOfTheWind.Activate] refuses. An empty ki pool is not refused here; the
// gate refuses that payment.
func (s *StepOfTheWind) Definition(_ core.Entity) (*actions.Definition, error) {
	name := s.name
	if name == "" {
		name = "Step of the Wind"
	}
	definition := &actions.Definition{
		Ref:         *refs.Features.StepOfTheWind(),
		Name:        name,
		Description: s.Description(),
		Cost: &dnd5eCombat.SpendProfile{
			Slots: map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
		},
		Effect: &actions.EffectProfile{
			To: actions.EffectSelf, Status: &actions.StatusGiving{ID: disengagingStatus},
		},
	}
	if err := definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "step of the wind description is invalid")
	}
	return definition, nil
}

// Activate implements core.Action[FeatureInput] by refusing: Step of the Wind
// is used from its description. Build the action with
// [StepOfTheWind.Definition]; the resolver pays its cost and gives the status.
// Nothing here spends, gives or publishes.
func (s *StepOfTheWind) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return rpgerr.Wrapf(ErrUsedFromItsDescription, "step of the wind")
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
