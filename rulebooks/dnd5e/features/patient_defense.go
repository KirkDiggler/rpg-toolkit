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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// PatientDefense represents the monk's Patient Defense feature.
// It implements core.Action[FeatureInput] for activation.
// Used, it spends 1 Ki point and the bonus action and gives its user the
// dodging status ([PatientDefense.ActivateGiving]).
type PatientDefense struct {
	id          string
	name        string
	characterID string // Character this feature belongs to
}

// PatientDefenseData is the JSON structure for persisting Patient Defense state
type PatientDefenseData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref returns the unique ref for the Patient Defense feature.
func (p *PatientDefense) Ref() *core.Ref { return refs.Features.PatientDefense() }

// Status reports the monk's character-owned Ki pool through the non-mutating
// status surface, without serializing ToJSON. Patient Defense shares the Ki
// pool with every other monk Ki feature; the key reported is the single shared
// resources.Ki.
func (p *PatientDefense) Status(in *StatusInput) (*StatusOutput, error) {
	return reportKiStatus(in, refs.Features.PatientDefense(), p.name, "Patient Defense")
}

// Name returns the display name for the Patient Defense feature.
func (p *PatientDefense) Name() string { return p.name }

// Description returns the player-facing text for Patient Defense.
func (p *PatientDefense) Description() string {
	return "Spend 1 ki point to Dodge as a bonus action: until your next turn, attacks against you have disadvantage and you have advantage on Dexterity saving throws."
}

// GetID implements core.Entity
func (p *PatientDefense) GetID() string {
	return p.id
}

// GetType implements core.Entity
func (p *PatientDefense) GetType() core.EntityType {
	return EntityTypeFeature
}

// CanActivate implements core.Action[FeatureInput]
func (p *PatientDefense) CanActivate(_ context.Context, owner core.Entity, _ FeatureInput) error {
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

// Activate is [PatientDefense.ActivateGiving] with the giving dropped.
func (p *PatientDefense) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	_, err := p.ActivateGiving(ctx, owner, input)
	return err
}

// ActivateGiving spends 1 Ki point and returns the dodging status giving
// ([PatientDefense.StatusGiven]) for whoever holds statuses to give. It
// publishes nothing and gives the status to no one itself. A monk with no Ki,
// or an owner that cannot spend resources, is refused.
func (p *PatientDefense) ActivateGiving(ctx context.Context, owner core.Entity, input FeatureInput) (*actions.EffectProfile, error) {
	if err := p.CanActivate(ctx, owner, input); err != nil {
		return nil, err
	}

	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}
	if err := accessor.UseResource(resources.Ki, 1); err != nil {
		return nil, rpgerr.Wrapf(err, "failed to use ki for patient defense")
	}

	return given(p), nil
}

// loadJSON loads Patient Defense state from JSON
func (p *PatientDefense) loadJSON(data json.RawMessage) error {
	var patientDefenseData PatientDefenseData
	if err := json.Unmarshal(data, &patientDefenseData); err != nil {
		return fmt.Errorf("failed to unmarshal patient defense data: %w", err)
	}

	p.id = patientDefenseData.ID
	p.name = patientDefenseData.Name
	p.characterID = patientDefenseData.CharacterID

	return nil
}

// ToJSON converts Patient Defense to JSON for persistence
func (p *PatientDefense) ToJSON() (json.RawMessage, error) {
	data := PatientDefenseData{
		Ref:         refs.Features.PatientDefense(),
		ID:          p.id,
		Name:        p.name,
		CharacterID: p.characterID,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal patient defense data: %w", err)
	}

	return bytes, nil
}

// ActionType returns the action economy cost to activate patient defense (bonus action)
func (p *PatientDefense) ActionType() combat.ActionType {
	return combat.ActionBonus
}
