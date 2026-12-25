// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// status_given.go is A STATUS THAT IS GIVEN IS TOLD (rpg-project#1448): "something
// has to be told, there is no magic". Where the session gives a status and the
// sheet holds it, it hands the encounter what was given, once, and the
// encounter decides who is told ([encounter.Encounter.TellGiven]): one of the
// party with those who see them, anyone else in the run's record only. The
// session reads what the resolution answered and decides nothing about who.

// startsOverDetail is the detail of a second giving that started the count
// over; a first giving carries none.
const startsOverDetail = "starts over"

// keptGivingToTell uses the receiver's answer alone. Its address is the
// benefit as held after the give, whether fresh or restarted. The delivery
// effects are not a telling: they can include the keeper's coordinator or
// omit a retained receiver altogether.
func keptGivingToTell(name string, g encounter.GrantedStatus, answer resolution.GiveStatusReceiverOutcome) (*encounter.ActivationResult, error) {
	result, err := givingResult(name, g, answer.StartedOver)
	if err != nil {
		return nil, err
	}
	a := answer.Address
	if a.MemberID == "" || a.ConditionRef == "" || a.SourceID == "" {
		return nil, fmt.Errorf("status %q for %q: the rules did not supply the kept receiver's address", g.Grant.ID, g.Member)
	}
	if a.MemberID != string(g.Member) {
		return nil, fmt.Errorf("status %q for %q: the kept receiver's address names %q", g.Grant.ID, g.Member, a.MemberID)
	}
	result.Address = &encounter.ConditionAddress{
		MemberID:     g.Member,
		ConditionKey: encounter.ConditionKey{ConditionRef: a.ConditionRef, SourceID: a.SourceID},
	}
	return result, nil
}

// addressedGivingToTell is a giving on the statuses path, ordinary or kept:
// the rules answer every given receiver with the address it holds the
// status at (the status's ref and its link), fresh or started over, and that
// address is what is told.
func addressedGivingToTell(name string, g encounter.GrantedStatus, answer resolution.GiveStatusReceiverOutcome) (*encounter.ActivationResult, error) {
	result, err := givingResult(name, g, answer.StartedOver)
	if err != nil {
		return nil, err
	}
	a := answer.Address
	if a.MemberID != string(g.Member) || a.ConditionRef == "" || a.SourceID == "" {
		return nil, fmt.Errorf("status %q for %q: the rules gave it but name no address of it on them to tell", g.Grant.ID, g.Member)
	}
	result.Address = &encounter.ConditionAddress{
		MemberID:     g.Member,
		ConditionKey: encounter.ConditionKey{ConditionRef: a.ConditionRef, SourceID: a.SourceID},
	}
	return result, nil
}

// ordinaryGivingToTell retains the existing telling: the delivered record
// at the application address, or the one already held when it starts over.
func ordinaryGivingToTell(
	name string, g encounter.GrantedStatus, application string, startedOver bool,
	effects []resolution.ImposedEffect, cast []resolution.Participant,
) (*encounter.ActivationResult, error) {
	result, err := givingResult(name, g, startedOver)
	if err != nil {
		return nil, err
	}
	if startedOver {
		address, err := heldAddress(cast, g.Member, application)
		if err != nil {
			return nil, fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, err)
		}
		result.Address = address
		return result, nil
	}
	for _, effect := range effects {
		if effect.Kind == resolution.ImposedCondition && effect.RecipientID == string(g.Member) && effect.Address.SourceID == application {
			result.Address = &encounter.ConditionAddress{
				MemberID:     g.Member,
				ConditionKey: encounter.ConditionKey{ConditionRef: effect.Address.ConditionRef, SourceID: effect.Address.SourceID},
			}
			return result, nil
		}
	}
	return nil, fmt.Errorf("status %q for %q: the rules gave it but say nothing landed on them to tell", g.Grant.ID, g.Member)
}

// givingTold is the giver and what it was given with that a giving on the
// statuses path tells beside the address it holds the status at: the
// delivery the rules report at that address names both
// ([resolution.ImposedEffect.GiverID], [resolution.ImposedEffect.Given]).
// With no delivery there (a giving started over in place), the giver is the
// giving's own source and nothing is said of what it was given with: Given
// is never invented.
func givingTold(source string, address encounter.ConditionAddress, effects []resolution.ImposedEffect) (giver, given string) {
	for _, effect := range effects {
		if effect.Kind == resolution.ImposedCondition && encounter.MemberID(effect.Address.MemberID) == address.MemberID &&
			effect.Address.ConditionRef == address.ConditionRef && effect.Address.SourceID == address.SourceID {
			return effect.GiverID, effect.Given
		}
	}
	return source, ""
}

// givingResult names a held status as authored, never by its internal ID.
func givingResult(name string, g encounter.GrantedStatus, startedOver bool) (*encounter.ActivationResult, error) {
	if name == "" {
		return nil, fmt.Errorf("status %q for %q has no name to tell, and its id is never told", g.Grant.ID, g.Member)
	}
	result := &encounter.ActivationResult{Kind: encounter.ResultConditionApplied, Name: name}
	if startedOver {
		result.Detail = startsOverDetail
	}
	return result, nil
}

// heldAddress reads an ordinary giving's address from the receiver's
// pre-giving cast: the entry whose source is the application itself.
func heldAddress(cast []resolution.Participant, member encounter.MemberID, application string) (*encounter.ConditionAddress, error) {
	var stored []json.RawMessage
	for _, p := range cast {
		switch {
		case p.Character != nil && p.Character.ID == string(member):
			stored = p.Character.Conditions
		case p.Monster != nil && p.Monster.ID == string(member):
			stored = p.Monster.Conditions
		}
	}
	held, err := conditions.HeldAddresses(string(member), stored)
	if err != nil {
		return nil, err
	}
	for _, address := range held {
		if address.SourceID == application {
			return &encounter.ConditionAddress{
				MemberID:     member,
				ConditionKey: encounter.ConditionKey{ConditionRef: address.ConditionRef, SourceID: address.SourceID},
			}, nil
		}
	}
	return nil, errors.New("it started over, but the holder's sheet carries no entry of it to tell")
}

// tellGivenRecord tells the giving's receivers, at their own addresses and
// in the encounter's audience, once the sheets are saved.
func tellGivenRecord(given []encounter.ActivationResult) func(*encounter.Encounter, concentration) error {
	return func(enc *encounter.Encounter, told concentration) error {
		if _, err := enc.TellGiven(&encounter.TellGivenInput{Given: given}); err != nil {
			return err
		}
		// What the giving broke (a status it ends by name, kept up by
		// concentration) is told after the giving, as a boundary tells it.
		return tellConcentrations(enc, told)
	}
}
