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
func encounterAddressOf(a status.Address) *encounter.StatusAddress {
	return &encounter.StatusAddress{
		MemberID:  encounter.MemberID(a.Holder),
		StatusKey: encounter.StatusKey{StatusRef: status.RefOf(a.Status).String(), Link: a.Link},
	}
}

// givingTold is the giver and what it was given with that a giving on the
// statuses path tells beside the address it holds the status at: the
// delivery the rules report at that address names both
// ([resolution.ImposedEffect.GiverID], [resolution.ImposedEffect.Given]).
// With no delivery there (a giving started over in place), the giver is the
// giving's own source and nothing is said of what it was given with: Given
// is never invented.
func givingTold(source string, address encounter.StatusAddress, effects []resolution.ImposedEffect) (giver, given string) {
	for _, effect := range effects {
		if effect.Kind == resolution.ImposedStatusGiven && *encounterAddressOf(effect.Address) == address {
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
	result := &encounter.ActivationResult{Kind: encounter.ResultStatusGiven, Name: name}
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

// tellGivings tells each status a held status's step gave during a call,
// that no door's own outcome told ([resolution.Output.Given],
// [resolution.BoundaryOutcome.Given], the rests' Given): a status that gives
// another as it ends (frenzied's exhaustion as its rage ends), a place that
// gives its occupant one at a turn start. Each is told as any giving is, at
// the address the rules name it at, with its giver and what it was given
// with, and the encounter decides who is told ([encounter.Encounter.TellGiven]).
// The session reads what the rules gave and decides nothing about who.
//
// A giving at the top of a deepening status changed nothing
// ([generic.Deepened.Unchanged]) and is not told, as a door's is not; a
// quiet status's giving is in no list resolution hands back ([quiet]). A run the
// call closed is told nothing more, as its endings are not ([tellEnded]).
// What a giving came from (its typed From) is not told yet: the record's
// result carries no origin until rpg-project#2057.
//
// Errors: a giving the rules report with no name or an address on someone
// else (a malformed answer, told as [ErrInvalidWorld]); the encounter's
// refusal.
func tellGivings(enc *encounter.Encounter, given []resolution.ImposedEffect) error {
	told := make([]encounter.ActivationResult, 0, len(given))
	for _, g := range given {
		if g.Kind != resolution.ImposedStatusGiven || (g.Deepened != nil && g.Deepened.Unchanged()) {
			continue
		}
		if g.Description == "" || g.RecipientID == "" || g.Address.Holder != g.RecipientID {
			return fmt.Errorf("%w: a status given to %q has no name or no address on them to tell", ErrInvalidWorld, g.RecipientID)
		}
		told = append(told, encounter.ActivationResult{
			Kind: encounter.ResultStatusGiven, Address: encounterAddressOf(g.Address),
			Name: g.Description, Detail: g.Detail, Giver: g.GiverID, Given: g.Given,
			Origin: resultOriginOf(g.From, g.FromLink), Deepened: resultDeepenedOf(g.Deepened),
		})
	}
	if len(told) == 0 {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return err
	}
	if !status.Open {
		return nil
	}
	_, err = enc.TellGiven(&encounter.TellGivenInput{Given: told})
	return err
}

// restTold is what a rest's sheets did that is told once its resters stand
// on the board: every status a step gave, then every step a sheet refused.
type restTold struct {
	given   []resolution.ImposedEffect
	refused []resolution.RefusedStep
}

// add keeps one rester's givings and refusals.
func (r *restTold) add(given []resolution.ImposedEffect, refused []resolution.RefusedStep) {
	r.given = append(r.given, given...)
	r.refused = append(r.refused, refused...)
}

// tellGiven tells what the rest gave ([tellGivings]). The Rest door calls
// it before the rest is recorded, so a status given at the rest is told
// before the record ends it (a song paid, or its count run out).
//
// Errors: [tellGivings]'.
func (r *restTold) tellGiven(scope *writeScope) error {
	return tellGivings(scope.enc, r.given)
}

// tellRefused tells what the rest refused ([tellRefused]), asking the
// verb's game which refusals no player is told of.
//
// Errors: [tellRefused]'s; the verb's game's ([writeScope.game]).
func (r *restTold) tellRefused(scope *writeScope) error {
	if len(r.refused) == 0 {
		return nil
	}
	game, err := scope.game()
	if err != nil {
		return err
	}
	return tellRefused(scope.enc, game, r.refused)
}

// tell tells what the rest gave and then what it refused, one after the
// other: the doors whose record comes before their telling (Launch's and
// Join's first rests, a departure).
//
// Errors: either teller's.
func (r *restTold) tell(scope *writeScope) error {
	if err := r.tellGiven(scope); err != nil {
		return err
	}
	return r.tellRefused(scope)
}
