// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
	if a.Holder != string(g.Member) || a.Status == "" || a.Link == "" {
		return nil, fmt.Errorf("status %q for %q: the rules gave it but name no address of it on them to tell", g.Grant.ID, g.Member)
	}
	result.Address = encounterAddressOf(a)
	return result, nil
}

// encounterAddressOf is the encounter's address of a status the rules
// address ([status.Address]): the holder as the member, the status's ref
// text as the condition ref, and the link as the source id.
func encounterAddressOf(a status.Address) *encounter.ConditionAddress {
	return &encounter.ConditionAddress{
		MemberID:     encounter.MemberID(a.Holder),
		ConditionKey: encounter.ConditionKey{ConditionRef: status.RefOf(a.Status).String(), SourceID: a.Link},
	}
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
		if effect.Kind == resolution.ImposedCondition && *encounterAddressOf(effect.Address) == address {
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
