// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// WrathOfTheStorm is the reaction after the owner's qualifying hit. The
// owner holds its resource pool; this feature owns no second counter.
type WrathOfTheStorm struct {
	id, name, characterID string
}

// WrathOfTheStormData persists the passive feature identity, not resource state.
type WrathOfTheStormData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref identifies this feature.
func (w *WrathOfTheStorm) Ref() *core.Ref { return refs.Features.WrathOfTheStorm() }

// Name returns the authored display name.
func (w *WrathOfTheStorm) Name() string { return w.name }

// Description returns what activating this feature does, in the player's voice.
func (w *WrathOfTheStorm) Description() string {
	return "As a reaction when a creature you can see within 5 feet hits you, spend a use to deal 2d8 lightning or thunder damage to it. It makes a Dexterity saving throw and takes half damage on a success."
}

// GetID returns the feature's identity.
func (w *WrathOfTheStorm) GetID() string { return w.id }

// GetType identifies a class feature.
func (w *WrathOfTheStorm) GetType() core.EntityType { return EntityTypeFeature }

// ActionType identifies its reaction cost, never an ordinary activation.
func (w *WrathOfTheStorm) ActionType() coreCombat.ActionType { return coreCombat.ActionReaction }

// CanActivate refuses standalone use: only an offered hit reaction can pay for Wrath.
func (w *WrathOfTheStorm) CanActivate(context.Context, core.Entity, FeatureInput) error {
	return fmt.Errorf("wrath of the storm is offered only after a hit")
}

// Activate refuses standalone use without spending anything.
func (w *WrathOfTheStorm) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	return w.CanActivate(ctx, owner, input)
}

// Status reports the owner's wrath_of_the_storm pool, read by key
// (resources.WrathOfTheStorm) through the reader it is handed: the pool the
// cleric's domain row brings the sheet, the one count, which the courier
// spends when an offer's cost names it and a long rest fills. The feature
// and the status it gives hold no count of their own.
//
// Errors: a nil input or owner; an owner that does not carry the pool;
// counts out of bounds.
func (w *WrathOfTheStorm) Status(in *StatusInput) (*StatusOutput, error) {
	if in == nil || in.Owner == nil {
		return nil, fmt.Errorf("wrath of the storm requires an owner")
	}
	left, most, ok := in.Owner.ResourceStatus(resources.WrathOfTheStorm)
	if !ok {
		return nil, fmt.Errorf("owner does not carry Wrath of the Storm")
	}
	if err := validateResourceBounds("wrath of the storm", left, most); err != nil {
		return nil, err
	}
	return &StatusOutput{Status: &Status{Ref: *w.Ref(), Name: w.name, Resource: &ResourceStatus{Key: resources.WrathOfTheStorm, Name: w.name, Current: left, Maximum: most}}}, nil
}

// ToJSON persists feature identity; the owner's sheet holds its uses.
func (w *WrathOfTheStorm) ToJSON() (json.RawMessage, error) {
	return json.Marshal(WrathOfTheStormData{Ref: w.Ref(), ID: w.id, Name: w.name, CharacterID: w.characterID})
}
func (w *WrathOfTheStorm) loadJSON(data json.RawMessage) error {
	var d WrathOfTheStormData
	if err := json.Unmarshal(data, &d); err != nil {
		return err
	}
	if d.CharacterID == "" {
		return fmt.Errorf("wrath of the storm requires its owner")
	}
	w.id, w.name, w.characterID = d.ID, d.Name, d.CharacterID
	return nil
}
