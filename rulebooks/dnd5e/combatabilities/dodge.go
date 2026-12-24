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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// Dodge represents the Dodge combat ability.
// When activated, it consumes 1 action, publishes a DodgeActivatedEvent and
// gives its user the registry's Dodging: attackers have disadvantage on attack
// rolls against the dodging character, and it has advantage on DEX saving
// throws, until the start of its next turn or a rest.
type Dodge struct {
	*BaseCombatAbility
}

// DodgeData is the JSON structure for persisting Dodge ability state
type DodgeData struct {
	Ref *core.Ref `json:"ref"`
	ID  string    `json:"id"`
}

// NewDodge creates a new Dodge combat ability that uses a standard action.
// This is the default Dodge action available to all characters.
func NewDodge(id string) *Dodge {
	return &Dodge{
		BaseCombatAbility: NewBaseCombatAbility(BaseCombatAbilityConfig{
			ID:          id,
			Name:        "Dodge",
			Description: "Attackers have disadvantage against you until your next turn.",
			ActionType:  coreCombat.ActionStandard,
			Ref:         refs.CombatAbilities.Dodge(),
		}),
	}
}

// NewBonusDodge creates a Dodge ability that uses a bonus action.
// This is used by features like Monk's Patient Defense.
func NewBonusDodge(id string) *Dodge {
	return &Dodge{
		BaseCombatAbility: NewBaseCombatAbility(BaseCombatAbilityConfig{
			ID:          id,
			Name:        "Dodge",
			Description: "Attackers have disadvantage against you until your next turn.",
			ActionType:  coreCombat.ActionBonus,
			Ref:         refs.CombatAbilities.Dodge(),
		}),
	}
}

// CanActivate checks if the Dodge ability can be activated.
// Requires an available action and an event bus.
func (d *Dodge) CanActivate(ctx context.Context, owner core.Entity, input CombatAbilityInput) error {
	// Check base requirements (action economy)
	if err := d.BaseCombatAbility.CanActivate(ctx, owner, input); err != nil {
		return err
	}

	// Dodge requires event bus to publish the activation event
	if input.Bus == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "event bus required for Dodge")
	}

	return nil
}

// Activate is [Dodge.ActivateGiving] with the giving dropped.
func (d *Dodge) Activate(ctx context.Context, owner core.Entity, input CombatAbilityInput) error {
	_, err := d.ActivateGiving(ctx, owner, input)
	return err
}

// ActivateGiving consumes 1 action, publishes a DodgeActivatedEvent (a
// narration signal), and returns the dodging status giving ([Dodge.StatusGiven])
// for whoever holds statuses to give. It publishes no condition. Errors: no
// bus, or the action already spent.
func (d *Dodge) ActivateGiving(ctx context.Context, owner core.Entity, input CombatAbilityInput) (*actions.EffectProfile, error) {
	// Validate event bus before consuming action
	if input.Bus == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "event bus required for Dodge")
	}

	// Consume the action via base implementation
	if err := d.BaseCombatAbility.Activate(ctx, owner, input); err != nil {
		return nil, err
	}

	// Publish the dodge activated event (narration signal).
	if err := dnd5eEvents.DodgeActivatedTopic.On(input.Bus).Publish(ctx, dnd5eEvents.DodgeActivatedEvent{
		CharacterID: owner.GetID(),
	}); err != nil {
		return nil, fmt.Errorf("failed to publish dodge activated event: %w", err)
	}

	return given(d), nil
}

// DodgingIdentity is the input the Dodge ability made the Dodging condition
// with, for the member who dodges and the id of the Dodge ability used: a
// record kept by itself on that member, at the member's own address source
// (the member is the source of its own dodging, so a member holds one
// Dodging at one address), under the ability's id as its application (the
// use that gave it), with the Dodge ability used by that member as its
// origin. The ability gives the dodging status now and makes no condition;
// this stays for the condition's legacy givers and fixtures outside the
// root module.
func DodgingIdentity(memberID, abilityID string) *conditions.CreateFromRefInput {
	config, err := json.Marshal(conditions.LinkedConditionConfig{
		Role: conditions.LinkedSelfKept, AddressSourceID: memberID, ApplicationID: abilityID,
	})
	if err != nil {
		panic(err) // a fixed struct of strings always marshals
	}
	return &conditions.CreateFromRefInput{
		Ref: refs.Conditions.Dodging().String(), MemberID: memberID, Config: config,
		Origin: &dnd5eEvents.ConditionOrigin{Ref: *refs.CombatAbilities.Dodge(), EntityID: memberID},
	}
}

// ToJSON converts the Dodge ability to JSON for persistence
func (d *Dodge) ToJSON() (json.RawMessage, error) {
	data := DodgeData{
		Ref: d.Ref(),
		ID:  d.GetID(),
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal dodge ability data: %w", err)
	}

	return bytes, nil
}

// loadJSON deserializes a Dodge ability from JSON
func (d *Dodge) loadJSON(data json.RawMessage) error {
	var dodgeData DodgeData
	if err := json.Unmarshal(data, &dodgeData); err != nil {
		return fmt.Errorf("failed to unmarshal dodge ability data: %w", err)
	}

	d.BaseCombatAbility = NewBaseCombatAbility(BaseCombatAbilityConfig{
		ID:          dodgeData.ID,
		Name:        "Dodge",
		Description: "Attackers have disadvantage against you until your next turn.",
		ActionType:  coreCombat.ActionStandard,
		Ref:         refs.CombatAbilities.Dodge(),
	})

	return nil
}
