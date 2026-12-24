// Package features provides D&D 5e class features implementation
package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// RecklessAttack represents the Barbarian's Reckless Attack feature: a free
// action that gives its user the rulebook's reckless_attack status (advantage
// on its melee attacks that are not opportunity attacks, and advantage on
// attacks against it, until its next turn starts). It is used from its
// description ([RecklessAttack.Definition]), not from its own code.
type RecklessAttack struct {
	id          string
	name        string
	characterID string
}

// RecklessAttackData is the JSON structure for persisting Reckless Attack state
type RecklessAttackData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref returns the unique ref for the Reckless Attack feature.
func (r *RecklessAttack) Ref() *core.Ref { return refs.Features.RecklessAttack() }

// Status reports the feature's non-mutating status surface, without
// serializing ToJSON. Reckless Attack owns no resource, so Resource is nil.
func (r *RecklessAttack) Status(*StatusInput) (*StatusOutput, error) {
	name := r.name
	if name == "" {
		name = "Reckless Attack"
	}
	return &StatusOutput{Status: &Status{
		Ref:  *refs.Features.RecklessAttack(),
		Name: name,
	}}, nil
}

// Name returns the display name for the Reckless Attack feature.
func (r *RecklessAttack) Name() string { return r.name }

// Description returns what activating this feature does, in the player's voice.
func (r *RecklessAttack) Description() string {
	return "Your melee attacks other than opportunity attacks have advantage until your next turn, and attacks against you have advantage."
}

// GetID implements core.Entity
func (r *RecklessAttack) GetID() string {
	return r.id
}

// GetType implements core.Entity
func (r *RecklessAttack) GetType() core.EntityType {
	return EntityTypeFeature
}

// recklessAttackStatus is the id of the rulebook status Reckless Attack gives
// its user (status.Rulebook's reckless_attack). It has no hole to fill.
const recklessAttackStatus = "reckless_attack"

// CanActivate implements core.Action[FeatureInput]. Reckless Attack costs
// nothing, so the only refusal is a barbarian already attacking recklessly
// (holding the reckless_attack status). That refusal is also the reason the
// row reads unavailable on Afford. An owner whose statuses cannot be read is
// refused.
func (r *RecklessAttack) CanActivate(_ context.Context, owner core.Entity, _ FeatureInput) error {
	return refuseWhileHolding(&refuseWhileHoldingInput{
		Owner: owner, ID: recklessAttackStatus, Reason: "already attacking recklessly",
	})
}

// Definition describes Reckless Attack as data: a free action that gives its
// user the reckless_attack status. This is the one way to use it: the resolver
// gives the status, and [RecklessAttack.Activate] refuses. A barbarian already
// attacking recklessly is refused as [RecklessAttack.CanActivate] refuses her.
func (r *RecklessAttack) Definition(owner core.Entity) (*actions.Definition, error) {
	if err := r.CanActivate(context.Background(), owner, FeatureInput{}); err != nil {
		return nil, err
	}
	name := r.name
	if name == "" {
		name = "Reckless Attack"
	}
	definition := &actions.Definition{
		Ref:         *refs.Features.RecklessAttack(),
		Name:        name,
		Description: r.Description(),
		Effect: &actions.EffectProfile{
			To: actions.EffectSelf, Status: &actions.StatusGiving{ID: recklessAttackStatus},
		},
	}
	if err := definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "reckless attack description is invalid")
	}
	return definition, nil
}

// Activate implements core.Action[FeatureInput] by refusing: Reckless Attack
// is used from its description. Build the action with
// [RecklessAttack.Definition]; the resolver gives the status. Nothing here
// gives or publishes.
func (r *RecklessAttack) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return rpgerr.Wrapf(ErrUsedFromItsDescription, "reckless attack")
}

// loadJSON loads Reckless Attack state from JSON
func (r *RecklessAttack) loadJSON(data json.RawMessage) error {
	var raData RecklessAttackData
	if err := json.Unmarshal(data, &raData); err != nil {
		return fmt.Errorf("failed to unmarshal reckless attack data: %w", err)
	}

	r.id = raData.ID
	r.name = raData.Name
	r.characterID = raData.CharacterID

	return nil
}

// ToJSON converts Reckless Attack to JSON for persistence
func (r *RecklessAttack) ToJSON() (json.RawMessage, error) {
	data := RecklessAttackData{
		Ref:         refs.Features.RecklessAttack(),
		ID:          r.id,
		Name:        r.name,
		CharacterID: r.characterID,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal reckless attack data: %w", err)
	}

	return bytes, nil
}

// ActionType returns the action economy cost to activate reckless attack (free action)
func (r *RecklessAttack) ActionType() combat.ActionType {
	return combat.ActionFree
}
