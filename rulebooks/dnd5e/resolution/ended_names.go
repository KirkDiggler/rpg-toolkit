// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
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
// A nil *endedNames is valid and reads nothing: a condition that is not a
// linked entry is then named by the catalogue, exactly as before, and a linked
// entry is refused with an error (it has no name to read), never named by the
// catalogue.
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
			linked, ok := condition.(*conditions.LinkedCondition)
			if !ok {
				return nil, fmt.Errorf("resolution: a linked entry held by %q is not a linked condition", id)
			}
			// The application and the role are read straight off the linked
			// condition (LinkedApplicationInfo), which answers whatever phase
			// its lifetime is in. The name is in the serialised bindings, which
			// a coordinator that is ending cannot give: it is then taken from a
			// sibling entry of the same application, and left empty when none
			// is readable.
			info := linked.LinkedApplicationInfo()
			held := heldLinked{application: info.ID, role: info.Role}
			if raw, err := condition.ToJSON(); err == nil {
				var data conditions.LinkedConditionData
				if json.Unmarshal(raw, &data) == nil && data.Bindings != nil {
					held.name = data.Bindings.Name
				}
			}
			address := linked.ConditionAddress()
			names.linked[address] = held
		}
	}
	// A name one entry could not give is the same status's name on its sibling.
	byApplication := map[string]string{}
	for _, held := range names.linked {
		if held.name != "" {
			byApplication[held.application] = held.name
		}
	}
	for address, held := range names.linked {
		if held.name == "" {
			held.name = byApplication[held.application]
			names.linked[address] = held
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
	if *parsed == *refs.Conditions.LinkedEffects() {
		own, err := n.statusName(address)
		if err != nil {
			return "", "", err
		}
		name = own
	}

	return ref, name, nil
}

// statusName is the name in the holder's own linked entry at this address. A
// linked condition is never named by the catalogue ("Linked effects" names the
// machinery, not the status): an entry whose name cannot be read is an error.
func (n *endedNames) statusName(address dnd5eEvents.ConditionAddress) (string, error) {
	if n != nil {
		if held, ok := n.linked[address]; ok && held.name != "" {
			return held.name, nil
		}
	}

	return "", fmt.Errorf("resolution: the status ending on %q (%s) has no name that can be read, and the machinery's name is never told",
		address.MemberID, address.SourceID)
}

// followUpIdentity names a save's asker the same way an ending is named.
// The question carries the content ref, not the linked condition's machinery
// ref. The holder's entry supplies the name, using the names captured by the interaction
// before removal if that entry has already ended.
func followUpIdentity(
	cast *Participants, owner dnd5eEvents.ConditionAddress, source *core.Ref,
) (encounter.SpellIdentity, error) {
	linked := owner.ConditionRef == refs.Conditions.LinkedEffects().String()
	var names *endedNames
	if linked {
		if endedHere(cast, owner) {
			names = cast.heard.names
		} else {
			var err error
			names, err = readEndedNames(cast)
			if err != nil {
				return encounter.SpellIdentity{}, err
			}
		}
	}
	ref, name, err := names.identity(owner)
	if err != nil {
		return encounter.SpellIdentity{}, err
	}
	if source != nil {
		ref = source.String()
	} else if linked {
		ref = ""
	}

	return encounter.SpellIdentity{Ref: ref, Name: name}, nil
}

// endedHere is whether the linked status at address has already ended inside
// this interaction: its removal was recorded from the interaction's bus. A status
// that was never held, or that merely cannot be named, is not "ended here":
// asking for its name stays an error ([endedNames.statusName]). A cast with no
// removal subscription has no removals recorded.
//
// An answer that names an ending for a status that has already ended changes
// nothing and refuses nothing: the first ending is recorded and told once,
// with the reason it had.
func endedHere(cast *Participants, address dnd5eEvents.ConditionAddress) bool {
	if cast == nil || cast.heard == nil || address.ConditionRef != refs.Conditions.LinkedEffects().String() {
		return false
	}
	for _, fact := range cast.heard.removals {
		if fact.Address() == address {
			return true
		}
	}

	return false
}

// describe is the name the record prints for the condition at an address: the
// status's own name for a linked entry, the catalogue's display name for every
// other condition, refusing a ref the registry does not know.
func (n *endedNames) describe(address dnd5eEvents.ConditionAddress) (string, error) {
	if address.ConditionRef == refs.Conditions.LinkedEffects().String() {
		return n.statusName(address)
	}

	return conditionName(address)
}

// endingKey is what one ending is, for telling it once: a removed condition's
// address (member, ref, source), except for a linked entry, which is its
// holder's holding of one application, because an owner's removal strips the
// member's own binding under another address and both are one status ending.
type endingKey struct {
	member, ref, source, application string
}

// endingOf is the key of the ending at an address.
func (n *endedNames) endingOf(address dnd5eEvents.ConditionAddress) endingKey {
	if n != nil {
		if held, ok := n.linked[address]; ok {
			return endingKey{member: address.MemberID, application: held.application}
		}
	}

	return endingKey{member: address.MemberID, ref: address.ConditionRef, source: address.SourceID}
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

// statusesEnded selects authored statuses from the recorded removals, told as the
// activation-result beat every removal in the stack uses: a removal of a linked
// entry, once per holder ([endedNames.once]), by the status's own name
// ([endedNames.identity]) and the reason it ended for. A removal of any other
// condition is not told here.
//
// A linked entry whose name cannot be read is an error with
// [endedNames.statusName]'s sentence, never the machinery's name.
func (n *endedNames) statusesEnded(
	facts []dnd5eEvents.ConditionRemovedEvent,
) ([]encounter.ActivationResult, error) {
	var heard []dnd5eEvents.ConditionRemovedEvent
	var addresses []dnd5eEvents.ConditionAddress
	for _, fact := range facts {
		if fact.ConditionRef != refs.Conditions.LinkedEffects().String() {
			continue
		}
		heard = append(heard, fact)
		addresses = append(addresses, fact.Address())
	}
	told := map[dnd5eEvents.ConditionAddress]bool{}
	for _, address := range n.once(addresses) {
		told[address] = true
	}

	var results []encounter.ActivationResult
	for _, fact := range heard {
		address := fact.Address()
		if !told[address] {
			continue
		}
		ref, name, err := n.identity(address)
		if err != nil {
			return nil, fmt.Errorf("resolution: a boundary ended %s on %q: %w", address.ConditionRef, address.MemberID, err)
		}
		results = append(results, encounter.ActivationResult{
			Kind: encounter.ResultConditionRemoved,
			Address: &encounter.ConditionAddress{
				MemberID:     encounter.MemberID(address.MemberID),
				ConditionKey: encounter.ConditionKey{ConditionRef: ref, SourceID: address.SourceID},
			},
			Name: name, Reason: fact.Reason,
		})
	}

	return results, nil
}
