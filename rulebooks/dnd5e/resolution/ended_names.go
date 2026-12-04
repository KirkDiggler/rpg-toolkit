// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// heldLinked is what a holder's own linked entry knows about the status it
// carries: the name its author gave it, the application it belongs to, and
// whether this is the member's own binding or the coordinator's.
type heldLinked struct {
	name        string
	application string
	role        conditions.LinkedRole
}

// endedNames is what an entry read, BEFORE anything ended, of the linked
// conditions its cast carries. A removal event carries no name, so the name a
// holder knows a status by is read from the holder's own entry while it is
// still there.
//
// A nil *endedNames is valid and reads nothing: every condition is then named
// by the catalogue, exactly as before.
type endedNames struct {
	linked map[dnd5eEvents.ConditionAddress]heldLinked
}

// readEndedNames reads every linked entry on every sheet of the cast.
func readEndedNames(cast *Participants) (*endedNames, error) {
	names := &endedNames{linked: map[dnd5eEvents.ConditionAddress]heldLinked{}}
	if cast == nil {
		return names, nil
	}
	for _, id := range cast.IDs() {
		var held []dnd5eEvents.ConditionBehavior
		if sheet, ok := cast.Character(id); ok {
			held = sheet.GetConditions()
		} else if monster, ok := cast.Monster(id); ok {
			held = monster.GetConditions()
		}
		for _, condition := range held {
			if condition == nil || *condition.Ref() != *refs.Conditions.LinkedEffects() {
				continue
			}
			raw, err := condition.ToJSON()
			if err != nil {
				// A coordinator already ending cannot be saved; its name was
				// read when the entry began. It is named as the catalogue
				// names it rather than refusing the telling.
				continue
			}
			var data conditions.LinkedConditionData
			if err := json.Unmarshal(raw, &data); err != nil || data.Bindings == nil {
				return nil, fmt.Errorf("resolution: read the name of a status held by %q: unreadable linked entry", id)
			}
			address := dnd5eEvents.ConditionAddress{
				MemberID: data.MemberID, ConditionRef: data.Ref.String(), SourceID: data.AddressSourceID,
			}
			names.linked[address] = heldLinked{
				name: data.Bindings.Name, application: data.ApplicationID, role: data.Role,
			}
		}
	}

	return names, nil
}

// identity is THE one function that names an ended condition for telling: a
// linked condition by the name in its own entry (the status's name), every
// other condition by the catalogue, exactly as [activationConditionIdentity]
// does. It returns the canonical ref and the name.
func (n *endedNames) identity(address dnd5eEvents.ConditionAddress) (string, string, error) {
	parsed, err := core.ParseString(address.ConditionRef)
	if err != nil {
		return "", "", fmt.Errorf("condition address %q: %w", address.ConditionRef, err)
	}
	ref, name, err := activationConditionIdentity(parsed)
	if err != nil {
		return "", "", err
	}
	if own, ok := n.statusName(address); ok {
		name = own
	}

	return ref, name, nil
}

// statusName is the name in the holder's own linked entry at this address, and
// whether there is one.
func (n *endedNames) statusName(address dnd5eEvents.ConditionAddress) (string, bool) {
	if n == nil {
		return "", false
	}
	held, ok := n.linked[address]
	if !ok || held.name == "" {
		return "", false
	}

	return held.name, true
}

// describe is the name the record prints for the condition at an address: the
// status's own name for a linked entry this read knows, the catalogue's
// display name for every other condition, refusing a ref the registry does
// not know.
func (n *endedNames) describe(address dnd5eEvents.ConditionAddress) (string, error) {
	if own, ok := n.statusName(address); ok {
		return own, nil
	}

	return conditionName(address)
}

// once is the addresses that are to be told, in order: one status ending on
// one holder is one telling. Of a holder's removals under one application the
// member's own binding is told; the coordinator's is told only when the holder
// has no binding of its own for that application. A condition that is not a
// linked entry this read knows is told as it is.
func (n *endedNames) once(addresses []dnd5eEvents.ConditionAddress) []dnd5eEvents.ConditionAddress {
	if n == nil {
		return addresses
	}
	type holding struct{ member, application string }
	hasOwn := map[holding]bool{}
	for _, address := range addresses {
		if held, ok := n.linked[address]; ok && held.role == conditions.LinkedRecipient {
			hasOwn[holding{address.MemberID, held.application}] = true
		}
	}
	toldCoordinator := map[holding]bool{}
	var told []dnd5eEvents.ConditionAddress
	for _, address := range addresses {
		held, ok := n.linked[address]
		if !ok {
			told = append(told, address)
			continue
		}
		key := holding{address.MemberID, held.application}
		switch {
		case held.role == conditions.LinkedRecipient:
			told = append(told, address)
		case hasOwn[key] || toldCoordinator[key]:
		default:
			toldCoordinator[key] = true
			told = append(told, address)
		}
	}

	return told
}
