// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// Disengage represents the Disengage combat ability.
// When activated, it consumes 1 action and publishes a DisengageActivatedEvent.
// The Disengaging condition (to be implemented) will:
// - Prevent the character's movement from provoking opportunity attacks
// The effect lasts for the rest of the character's turn.
type Disengage struct {
	*BaseCombatAbility
}

// DisengageData is the JSON structure for persisting Disengage ability state
type DisengageData struct {
	Ref *core.Ref `json:"ref"`
	ID  string    `json:"id"`
}

// NewDisengage creates a new Disengage combat ability that uses a standard action.
// This is the default Disengage action available to all characters.
func NewDisengage(id string) *Disengage {
	return &Disengage{
		BaseCombatAbility: NewBaseCombatAbility(BaseCombatAbilityConfig{
			ID:          id,
			Name:        "Disengage",
			Description: "Your movement doesn't provoke opportunity attacks this turn.",
			ActionType:  coreCombat.ActionStandard,
			Ref:         refs.CombatAbilities.Disengage(),
		}),
	}
}

// NewBonusDisengage creates a Disengage ability that uses a bonus action.
// This is used by features like Rogue's Cunning Action or Monk's Step of the Wind.
func NewBonusDisengage(id string) *Disengage {
	return &Disengage{
		BaseCombatAbility: NewBaseCombatAbility(BaseCombatAbilityConfig{
			ID:          id,
			Name:        "Disengage",
			Description: "Your movement doesn't provoke opportunity attacks this turn.",
			ActionType:  coreCombat.ActionBonus,
			Ref:         refs.CombatAbilities.Disengage(),
		}),
	}
}

// CanActivate checks if the Disengage ability can be activated.
// Requires an available action and an event bus.
func (d *Disengage) CanActivate(ctx context.Context, owner core.Entity, input CombatAbilityInput) error {
	// Check base requirements (action economy)
	if err := d.BaseCombatAbility.CanActivate(ctx, owner, input); err != nil {
		return err
	}

	// Disengage requires event bus to publish the activation event
	if input.Bus == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "event bus required for Disengage")
	}

	return nil
}

// Activate is [Disengage.ActivateGiving] with the giving dropped.
func (d *Disengage) Activate(ctx context.Context, owner core.Entity, input CombatAbilityInput) error {
	_, err := d.ActivateGiving(ctx, owner, input)
	return err
}

// ActivateGiving consumes 1 action (or bonus action for NewBonusDisengage),
// publishes a DisengageActivatedEvent for game-server telemetry, and returns
// the disengaging status giving ([Disengage.StatusGiven]) for whoever holds
// statuses to give. It publishes no condition: the status is what keeps the
// owner's next move from provoking, and it ends on the owner's turn end.
func (d *Disengage) ActivateGiving(ctx context.Context, owner core.Entity, input CombatAbilityInput) (*actions.EffectProfile, error) {
	// Validate event bus before consuming action
	if input.Bus == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "event bus required for Disengage")
	}

	// Consume the action via base implementation
	if err := d.BaseCombatAbility.Activate(ctx, owner, input); err != nil {
		return nil, err
	}

	if err := dnd5eEvents.DisengageActivatedTopic.On(input.Bus).Publish(ctx, dnd5eEvents.DisengageActivatedEvent{
		CharacterID: owner.GetID(),
	}); err != nil {
		return nil, fmt.Errorf("failed to publish disengage activated event: %w", err)
	}

	return given(d), nil
}

// ToJSON converts the Disengage ability to JSON for persistence
func (d *Disengage) ToJSON() (json.RawMessage, error) {
	data := DisengageData{
		Ref: d.Ref(),
		ID:  d.GetID(),
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal disengage ability data: %w", err)
	}

	return bytes, nil
}

// loadJSON deserializes a Disengage ability from JSON
func (d *Disengage) loadJSON(data json.RawMessage) error {
	var disengageData DisengageData
	if err := json.Unmarshal(data, &disengageData); err != nil {
		return fmt.Errorf("failed to unmarshal disengage ability data: %w", err)
	}

	d.BaseCombatAbility = NewBaseCombatAbility(BaseCombatAbilityConfig{
		ID:          disengageData.ID,
		Name:        "Disengage",
		Description: "Your movement doesn't provoke opportunity attacks this turn.",
		ActionType:  coreCombat.ActionStandard,
		Ref:         refs.CombatAbilities.Disengage(),
	})

	return nil
}
