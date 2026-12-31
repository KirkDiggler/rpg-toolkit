// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// CunningAction is the rogue's level-2 feature (rpg-project#1987): Dash,
// Disengage or Hide as a bonus action. It describes its options
// ([CunningAction.Options]) and is used from one of them; its own Activate
// refuses. It spends no pool and counts no uses: the bonus action is its
// only limit.
//
// Its Hide is the Hide action's own giving ([combatabilities.HideGiving]):
// hidden only through Hide's check, the one definition every Hide shares
// (rpg-project#2027). It is never a copy of that check, nor a call to the
// old Hide's roll.
//
// Departures from the 2014 rule, named so a reader finds them:
//
//   - Dash banks the rogue's BASE speed, not her speed after modifiers (see
//     [dashAndDisengage]).
//   - A rogue with no speed is refused every option, Hide with them: the
//     Dash and Disengage pair refuses the whole feature, and Hide needs no
//     speed in the rules. No character has 0 speed today.
type CunningAction struct {
	id          string
	name        string
	characterID string
}

// CunningActionData is the JSON structure for persisting Cunning Action.
type CunningActionData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// The words of each option's description, in the player's voice.
const (
	cunningActionDashWords      = "Dash as a bonus action: you gain extra movement equal to your speed this turn."
	cunningActionDisengageWords = "Disengage as a bonus action, so your movement does not provoke opportunity attacks."
	// cunningActionHideWords say what follows a pass, never the check: the
	// check's words are the description's facts ([actions.EffectTest.Words]).
	cunningActionHideWords = "Hide as a bonus action: if your check succeeds, you are hidden."
)

// Ref returns the unique ref for the Cunning Action feature.
func (c *CunningAction) Ref() *core.Ref { return refs.Features.CunningAction() }

// Name returns the display name for the Cunning Action feature.
func (c *CunningAction) Name() string { return c.name }

// Description returns what this feature does, in the player's voice: its
// three options. Each option says its own in its description.
func (c *CunningAction) Description() string {
	return "Dash, Disengage or Hide as a bonus action."
}

// Status reports the feature's non-mutating status surface. Cunning Action
// owns no resource, so Resource is nil.
func (c *CunningAction) Status(*StatusInput) (*StatusOutput, error) {
	name := c.name
	if name == "" {
		name = "Cunning Action"
	}
	return &StatusOutput{Status: &Status{Ref: *refs.Features.CunningAction(), Name: name}}, nil
}

// GetID implements core.Entity.
func (c *CunningAction) GetID() string { return c.id }

// GetType implements core.Entity.
func (c *CunningAction) GetType() core.EntityType { return EntityTypeFeature }

// CanActivate implements core.Action[FeatureInput]. It refuses as Activate
// does: Cunning Action is used from one of its options.
func (c *CunningAction) CanActivate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return ErrUsedFromItsDescription
}

// Activate refuses with [ErrUsedFromItsDescription]: Cunning Action is used
// from one of its options ([CunningAction.Options]), whose cost the gate
// charges. Nothing is spent.
func (c *CunningAction) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return ErrUsedFromItsDescription
}

// Options describes Cunning Action's three options, "dash", "disengage" and
// "hide", each a bonus action and nothing more: Dash banks its owner's speed
// in movement, Disengage gives disengaging, and Hide gives hidden through
// Hide's check ([combatabilities.HideGiving]). The pair is built by
// [dashAndDisengage], which Step of the Wind shares; Hide is listed apart
// from it, as its doc asks.
//
// Errors: as [dashAndDisengage], "cunning action: dash needs its owner's
// speed, and <id> has none"; a Hide description that does not validate.
func (c *CunningAction) Options(owner core.Entity) ([]Option, error) {
	options, err := dashAndDisengage{
		ref:            refs.Features.CunningAction(),
		title:          "Cunning Action",
		dashWords:      cunningActionDashWords,
		disengageWords: cunningActionDisengageWords,
	}.options(owner)
	if err != nil {
		return nil, err
	}
	hide := hideAsABonusAction(refs.Features.CunningAction(), "Cunning Action: Hide")
	if err := hide.Definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "cunning action's hide description is invalid")
	}
	return append(options, hide), nil
}

// hideAsABonusAction is the Hide action taken as a bonus action, offered by
// the feature ref under name: one bonus slot, and the Hide action's own
// giving as its body ([combatabilities.HideGiving]).
func hideAsABonusAction(ref *core.Ref, name string) Option {
	effect := combatabilities.HideGiving()
	return Option{Key: optionHide, Name: name, Definition: &actions.Definition{
		Ref:         *ref,
		Name:        name,
		Description: cunningActionHideWords,
		Cost:        &dnd5eCombat.SpendProfile{Slots: map[combat.ActionType]int{combat.ActionBonus: 1}},
		Effect:      &effect,
	}}
}

// loadJSON loads Cunning Action from JSON.
func (c *CunningAction) loadJSON(data json.RawMessage) error {
	var saved CunningActionData
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("failed to unmarshal cunning action data: %w", err)
	}
	c.id = saved.ID
	c.name = saved.Name
	c.characterID = saved.CharacterID
	return nil
}

// ToJSON converts Cunning Action to JSON for persistence.
func (c *CunningAction) ToJSON() (json.RawMessage, error) {
	bytes, err := json.Marshal(CunningActionData{
		Ref:         refs.Features.CunningAction(),
		ID:          c.id,
		Name:        c.name,
		CharacterID: c.characterID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal cunning action data: %w", err)
	}
	return bytes, nil
}

// ActionType returns the action economy cost of each option: a bonus action.
func (c *CunningAction) ActionType() combat.ActionType { return combat.ActionBonus }

var _ DescribesOptions = (*CunningAction)(nil)
