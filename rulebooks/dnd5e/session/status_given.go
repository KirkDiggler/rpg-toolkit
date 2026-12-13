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

// givingToTell is the condition-applied result for one giving the rules
// carried out. It is asked only of a status that holds something: one that
// holds nothing puts nothing on the sheet, so there is no condition to name
// and no ending to follow (its when_given words are what it shows).
//
// THE NAME is the status's own, as its author wrote it ([status.Compile]); the
// machinery's name is never told, and a giving with no name fails with a
// sentence instead of telling an id.
//
// THE ADDRESS is what the receiver holds: for a first giving the effect the
// rules say landed on that receiver; for a second that starts over, the entry
// already carried on their sheet. For a giver-kept status the bare application
// source identifies the giver's coordinator, not the receiver's benefit.
func givingToTell(
	name string, g encounter.GrantedStatus, application string, keptByGiver, startedOver bool,
	effects []resolution.ImposedEffect, cast []resolution.Participant,
) (*encounter.ActivationResult, error) {
	if name == "" {
		return nil, fmt.Errorf("status %q for %q has no name to tell, and its id is never told", g.Grant.ID, g.Member)
	}
	result := encounter.ActivationResult{Kind: encounter.ResultConditionApplied, Name: name}
	if startedOver {
		address, err := heldAddress(cast, g.Member, application, keptByGiver)
		if err != nil {
			return nil, fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, err)
		}
		result.Address = address
		result.Detail = startsOverDetail
		return &result, nil
	}
	for _, effect := range effects {
		atApplication := effect.Address.SourceID == application
		if effect.Kind == resolution.ImposedCondition && effect.RecipientID == string(g.Member) &&
			atApplication != keptByGiver {
			result.Address = &encounter.ConditionAddress{
				MemberID:     g.Member,
				ConditionKey: encounter.ConditionKey{ConditionRef: effect.Address.ConditionRef, SourceID: effect.Address.SourceID},
			}
			return &result, nil
		}
	}
	return nil, fmt.Errorf("status %q for %q: the rules gave it but say nothing landed on them to tell", g.Grant.ID, g.Member)
}

// heldAddress reads the receiver's address from the pre-giving cast. The
// resolver keeps the same address on restart, omitting the renewed record
// from Effects. Use the rules' role and application link, not its JSON spelling.
func heldAddress(cast []resolution.Participant, member encounter.MemberID, application string, keptByGiver bool) (*encounter.ConditionAddress, error) {
	var stored []json.RawMessage
	for _, p := range cast {
		switch {
		case p.Character != nil && p.Character.ID == string(member):
			stored = p.Character.Conditions
		case p.Monster != nil && p.Monster.ID == string(member):
			stored = p.Monster.Conditions
		}
	}
	if keptByGiver {
		return heldRecipientAddress(stored, member, application)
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

func heldRecipientAddress(stored []json.RawMessage, member encounter.MemberID, application string) (*encounter.ConditionAddress, error) {
	for _, blob := range stored {
		held, err := conditions.LoadJSON(blob)
		if err != nil {
			return nil, err
		}
		if linked, ok := held.(*conditions.LinkedCondition); ok {
			info := linked.LinkedApplicationInfo()
			if info.ID == application && info.Role == conditions.LinkedRecipient {
				a := linked.ConditionAddress()
				return &encounter.ConditionAddress{MemberID: member,
					ConditionKey: encounter.ConditionKey{ConditionRef: a.ConditionRef, SourceID: a.SourceID}}, nil
			}
		}
	}
	return nil, errors.New("it started over, but the holder's sheet carries no recipient entry of it to tell")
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
