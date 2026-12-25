// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// publishedCondition is a condition as the bus carries one to the
// activation collector, which stays while any root feature still publishes
// a condition applied: a ref, the address it sits at, and the free text it
// writes about itself. It does nothing on a bus; nothing here applies it.
type publishedCondition struct {
	// ref is the condition's stored ref.
	ref *core.Ref
	// address is where the condition sits.
	address dnd5eEvents.ConditionAddress
	// detail is the instance's own word, empty for none.
	detail string
}

var _ dnd5eEvents.ConditionBehavior = (*publishedCondition)(nil)

// Ref is the condition's stored ref.
func (c *publishedCondition) Ref() *core.Ref { return c.ref }

// IsApplied is always true: a published condition has landed.
func (c *publishedCondition) IsApplied() bool { return true }

// Apply subscribes nothing.
func (c *publishedCondition) Apply(context.Context, events.EventBus) error { return nil }

// Remove unsubscribes nothing.
func (c *publishedCondition) Remove(context.Context, events.EventBus) error { return nil }

// ToJSON is the ref alone, the shape a stored blob routes on.
func (c *publishedCondition) ToJSON() (json.RawMessage, error) {
	return json.Marshal(struct {
		Ref string `json:"ref"`
	}{c.ref.String()})
}

// ConditionAddress is where the condition sits.
func (c *publishedCondition) ConditionAddress() dnd5eEvents.ConditionAddress { return c.address }

// InstanceDetail is the instance's own word.
func (c *publishedCondition) InstanceDetail() string { return c.detail }

// newDodging is Dodging on member as the Dodge ability gives it: sourced
// by member itself.
func newDodging(member string) dnd5eEvents.ConditionBehavior {
	return &publishedCondition{
		ref: refs.Conditions.Dodging(),
		address: dnd5eEvents.ConditionAddress{
			MemberID: member, ConditionRef: refs.Conditions.Dodging().String(), SourceID: member,
		},
	}
}

// legacyBlob is a stored condition blob naming ref, which the statuses
// path refuses ([ErrLegacyHeld]) by the ref it routes on.
func legacyBlob(ref *core.Ref) json.RawMessage {
	return json.RawMessage(`{"ref":"` + ref.String() + `"}`)
}
