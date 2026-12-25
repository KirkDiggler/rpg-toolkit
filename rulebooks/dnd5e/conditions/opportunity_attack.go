// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// OpportunityAttackConditionData is the JSON shape used for serialization.
//
// In Wave 2.11d the condition is NOT persisted on character.Data.Conditions
// (it is universal for melee combatants and applied programmatically by the
// orchestrator at character/monster rehydration). The JSON shape exists so the
// loader composes cleanly with the existing pattern and so future per-character
// variants (Sentinel, Polearm Master) can persist their state through the same
// loader switch.
type OpportunityAttackConditionData struct {
	Ref      *core.Ref `json:"ref"`
	MemberID string    `json:"member_id"`
}

// OpportunityAttackCondition is the opportunity attack a combatant holds
// as a condition. It fires nothing: its trigger waited on a readiness map no
// caller installs any more, and the opportunity attack that fires is the
// status ([status.FreeReactions]). It stays loadable and displayable while
// session still gives it.
type OpportunityAttackCondition struct {
	MemberID string

	bus events.EventBus
}

// Ensure OpportunityAttackCondition implements dnd5eEvents.ConditionBehavior
var _ dnd5eEvents.ConditionBehavior = (*OpportunityAttackCondition)(nil)

// Ref returns the canonical ref this condition names itself by — the same ref
// its ToJSON embeds and its loader routes on.
func (o *OpportunityAttackCondition) Ref() *core.Ref { return refs.Conditions.OpportunityAttack() }

// NewOpportunityAttackCondition creates a new OA condition for the given character.
// The condition is universal for melee combatants and applied programmatically
// at encounter setup; it does not require player choice or persistence in
// character.Data.Conditions.
func NewOpportunityAttackCondition(characterID string) *OpportunityAttackCondition {
	return &OpportunityAttackCondition{
		MemberID: characterID,
	}
}

// IsApplied returns true if this condition is currently applied (subscribed).
func (o *OpportunityAttackCondition) IsApplied() bool {
	return o.bus != nil
}

// Apply marks the condition applied on bus; it subscribes to nothing.
// Errors: already applied.
func (o *OpportunityAttackCondition) Apply(_ context.Context, bus events.EventBus) error {
	if o.IsApplied() {
		return rpgerr.New(rpgerr.CodeAlreadyExists, "opportunity attack condition already applied")
	}
	o.bus = bus
	return nil
}

// Remove marks the condition no longer applied. It never fails.
func (o *OpportunityAttackCondition) Remove(_ context.Context, _ events.EventBus) error {
	o.bus = nil
	return nil
}

// ToJSON converts the condition to its JSON representation.
func (o *OpportunityAttackCondition) ToJSON() (json.RawMessage, error) {
	data := OpportunityAttackConditionData{
		Ref:      refs.Conditions.OpportunityAttack(),
		MemberID: o.MemberID,
	}
	return json.Marshal(data)
}

// loadJSON loads OA condition state from JSON.
func (o *OpportunityAttackCondition) loadJSON(data json.RawMessage) error {
	var oaData OpportunityAttackConditionData
	if err := json.Unmarshal(data, &oaData); err != nil {
		return rpgerr.Wrap(err, "failed to unmarshal opportunity attack data")
	}
	o.MemberID = oaData.MemberID
	return nil
}

// opportunityAttackDescriptor is the one entry for [OpportunityAttackCondition]; see [descriptors].
var opportunityAttackDescriptor = descriptor{
	ref:           refs.Conditions.OpportunityAttack(),
	display:       Display{Name: "Opportunity Attack", Detail: "Use your reaction to make one melee attack against a creature that leaves your reach."},
	load:          loaderOf[OpportunityAttackCondition](),
	ownAction:     notBearing,
	againstHolder: notBearing,
}
