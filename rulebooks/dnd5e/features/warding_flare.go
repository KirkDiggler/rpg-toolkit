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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WardingFlare is the reaction before an attack against its owner is rolled. The
// owner holds its resource pool; this feature owns no second counter.
type WardingFlare struct {
	id, name, characterID string
}

// WardingFlareData persists the passive feature identity, not resource state.
type WardingFlareData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref identifies this feature.
func (w *WardingFlare) Ref() *core.Ref { return refs.Features.WardingFlare() }

// Name returns the authored display name.
func (w *WardingFlare) Name() string { return w.name }

// Description returns what activating this feature does, in the player's voice.
func (w *WardingFlare) Description() string {
	return "As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet."
}

// GetID returns the feature's identity.
func (w *WardingFlare) GetID() string { return w.id }

// GetType identifies a class feature.
func (w *WardingFlare) GetType() core.EntityType { return EntityTypeFeature }

// ActionType identifies its reaction cost, never an ordinary activation.
func (w *WardingFlare) ActionType() coreCombat.ActionType { return coreCombat.ActionReaction }

// CanActivate refuses standalone use: only an offered attack reaction can pay for Warding Flare.
func (w *WardingFlare) CanActivate(context.Context, core.Entity, FeatureInput) error {
	return fmt.Errorf("warding flare is offered only before an attack roll")
}

// Activate refuses standalone use without spending anything.
func (w *WardingFlare) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	return w.CanActivate(ctx, owner, input)
}

// Status projects the uses left in the status the owner holds
// ([status.Game.UsesOf]): the status's "uses" pool is the one count, spent
// by the courier and refilled by the status's own long-rest fill. The row
// keeps the key resources.WardingFlare, which the sheet joins on.
//
// Errors: a nil input or owner; an owner that cannot report its statuses,
// or does not hold Warding Flare; a held copy that does not read.
func (w *WardingFlare) Status(in *StatusInput) (*StatusOutput, error) {
	if in == nil || in.Owner == nil {
		return nil, fmt.Errorf("warding flare requires an owner")
	}
	holder, ok := in.Owner.(statusHolder)
	if !ok {
		return nil, fmt.Errorf("warding flare: owner does not expose its statuses")
	}
	left, most, holds, err := status.RulebookGame().UsesOf(holder.Statuses(), w.Ref().ID)
	if err != nil {
		return nil, fmt.Errorf("warding flare: %w", err)
	}
	if !holds {
		return nil, fmt.Errorf("owner does not hold Warding Flare")
	}
	return &StatusOutput{Status: &Status{Ref: *w.Ref(), Name: w.name, Resource: &ResourceStatus{Key: resources.WardingFlare, Name: w.name, Current: left, Maximum: most}}}, nil
}

// ToJSON persists feature identity; the held status owns its uses.
func (w *WardingFlare) ToJSON() (json.RawMessage, error) {
	return json.Marshal(WardingFlareData{Ref: w.Ref(), ID: w.id, Name: w.name, CharacterID: w.characterID})
}
func (w *WardingFlare) loadJSON(data json.RawMessage) error {
	var d WardingFlareData
	if err := json.Unmarshal(data, &d); err != nil {
		return err
	}
	if d.CharacterID == "" {
		return fmt.Errorf("warding flare requires its owner")
	}
	w.id, w.name, w.characterID = d.ID, d.Name, d.CharacterID
	return nil
}
