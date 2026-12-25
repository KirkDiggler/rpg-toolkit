// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// places_authored.go: an author's places (rpg-project#1932, B3). A site's
// `places:` are the encounter's (where each is, whether it stands) and the
// courier's (what it holds and what that does); the session carries each
// change to both, the courier first, and keeps the one thing the host
// counts: a place's own `until` ([SessionData.PlaceUntil]) and the world
// rounds the places have heard ([SessionData.WorldRoundHeard]). No rule is
// here: when a place hurts who stands in it is its status's own words.

// placeLink is the link an authored place holds its status under.
func placeLink(place string) string { return "place:" + place }

// placesField is field with each place's status ref filled from what it
// holds ([encounter.PlaceInput].Ref, required at Setup): the rules name every
// status by one ref ([status.RefOf]).
func placesField(field encounter.FieldInput) encounter.FieldInput {
	if len(field.Places) == 0 {
		return field
	}
	field.Places = slices.Clone(field.Places)
	for i := range field.Places {
		field.Places[i].Ref = status.RefOf(field.Places[i].Holds).String()
	}
	return field
}

// placeInteraction is the courier's call over the run as it stands, with
// place handed in among the places even while it holds nothing yet, so a
// giving can reach it ([resolution.Input].Places).
func (m *Manager) placeInteraction(ctx context.Context, scope *writeScope, place string) (*resolution.Input, error) {
	roster, err := scope.enc.Members()
	if err != nil {
		return nil, translate(err)
	}
	cast, passed, err := announcerSeam{m: m, scope: scope}.boundaryCastPassing(ctx, roster)
	if err != nil {
		return nil, err
	}
	in, err := m.gameInput(ctx, scope, resolutionAsk{Live: scope.enc, Participants: cast})
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(in.Places, func(p resolution.Place) bool { return p.ID == place }) {
		in.Places = append(in.Places, resolution.Place{ID: place})
	}
	in.NotHandedIn = reachOf(holdersOf(nil, cast, in.Places), passed)
	return in, nil
}

// openPlace stands an authored place up: its status is given to it
// ([Manager.givePlace]), and then the encounter opens it, telling who stands
// in it ([encounter.Encounter.OpenPlace]). A place already standing is an
// answer, not an error: nothing changes.
//
// Errors: [Manager.givePlace]'s; an encounter refusal.
func (m *Manager) openPlace(ctx context.Context, scope *writeScope, id string) error {
	if scope.enc.PlaceStands(id) {
		return nil
	}
	if err := m.givePlace(ctx, scope, id); err != nil {
		return err
	}
	if _, err := scope.enc.OpenPlace(&encounter.OpenPlaceInput{Place: id}); err != nil {
		return fmt.Errorf("open place %q: %w", id, translate(err))
	}
	if err := scope.enc.RefreshPerception(); err != nil {
		return fmt.Errorf("open place %q: %w", id, translate(err))
	}
	return nil
}

// givePlace gives an authored place its status through the courier
// ([resolution.GiveStatus]: the place its own giver and origin,
// [status.OriginOfPlace], under [placeLink]) and lands it. A place with a
// count of its own starts it at the world's round now. A launch place, which
// stands from Setup, is given its status this way alone; a second giving is
// answered quietly by the courier.
//
// Errors: a place the field does not have ([ErrInvalidWorld]); the courier's
// refusal; a landing refusal.
func (m *Manager) givePlace(ctx context.Context, scope *writeScope, id string) error {
	place, ok := scope.enc.Place(id)
	if !ok {
		return fmt.Errorf("open place %q: no such place in this site: %w", id, ErrInvalidWorld)
	}
	if !placesListen(scope.data) {
		scope.data.WorldRoundHeard = scope.enc.WorldRound()
	}
	in, err := m.placeInteraction(ctx, scope, id)
	if err != nil {
		return fmt.Errorf("open place %q: %w", id, err)
	}
	out, err := resolution.GiveStatus(ctx, &resolution.GiveStatusInput{
		Interaction:   in,
		Game:          in.Game,
		Member:        id,
		StatusID:      place.Holds,
		SourceID:      id,
		From:          status.OriginOfPlace(id),
		ApplicationID: placeLink(id),
	})
	if err != nil {
		return fmt.Errorf("open place %q: %w", id, translateResolution(err))
	}
	m.logReachDropped("open place", out.Resolved.ReachDropped)
	if _, err := m.land(ctx, scope, out.Resolved, &landing{Live: scope.enc}); err != nil {
		return fmt.Errorf("open place %q: %w", id, err)
	}
	if place.UntilRounds > 0 {
		if scope.data.PlaceUntil == nil {
			scope.data.PlaceUntil = map[string]int{}
		}
		scope.data.PlaceUntil[id] = scope.enc.WorldRound() + place.UntilRounds
	}
	scope.touched = true
	return nil
}

// giveLaunchPlaces gives every place that stands from launch its status, in
// the field's order ([Manager.givePlace]).
func (m *Manager) giveLaunchPlaces(ctx context.Context, scope *writeScope, places []encounter.PlaceInput) error {
	for _, place := range places {
		if place.Opens != encounter.PlaceOpensAtLaunch {
			continue
		}
		if err := m.givePlace(ctx, scope, place.ID); err != nil {
			return err
		}
	}
	return nil
}

// closePlace takes an authored place down: every status it holds is ended
// through the courier ([resolution.ClosePlace], [resolution.ReasonClosed]),
// landed, and then the encounter closes it, telling who stood in it. What
// the place gave its occupants ends as its own words say. A place not
// standing is an answer, not an error.
//
// Errors: the courier's refusal; a landing or an encounter refusal.
func (m *Manager) closePlace(ctx context.Context, scope *writeScope, id string) error {
	for _, held := range slices.Clone(scope.data.Places[id]) {
		in, err := m.placeInteraction(ctx, scope, id)
		if err != nil {
			return fmt.Errorf("close place %q: %w", id, err)
		}
		out, err := resolution.ClosePlace(ctx, &resolution.ClosePlaceInput{
			Interaction: in, Address: status.AddressOf(id, held),
		})
		if err != nil {
			return fmt.Errorf("close place %q: %w", id, translateResolution(err))
		}
		m.logReachDropped("close place", out.Resolved.ReachDropped)
		if _, err := m.land(ctx, scope, out.Resolved, &landing{Live: scope.enc}); err != nil {
			return fmt.Errorf("close place %q: %w", id, err)
		}
	}
	return endPlace(scope, id, string(resolution.ReasonClosed))
}

// endPlace closes an authored place's standing on the encounter, told with
// reason, and forgets its count. A place not standing is an answer.
func endPlace(scope *writeScope, id, reason string) error {
	delete(scope.data.PlaceUntil, id)
	closed, err := scope.enc.ClosePlace(&encounter.ClosePlaceInput{Place: id, Reason: reason})
	if err != nil {
		return translate(err)
	}
	if !closed {
		return nil
	}
	if err := scope.enc.RefreshPerception(); err != nil {
		return translate(err)
	}
	scope.touched = true
	return nil
}

// landPlaceChanges carries out each place a row or a state opened or
// closed, in order.
func (m *Manager) landPlaceChanges(ctx context.Context, scope *writeScope, changes []encounter.PlaceChange) error {
	for _, change := range changes {
		var err error
		if change.Open {
			err = m.openPlace(ctx, scope, change.Place)
		} else {
			err = m.closePlace(ctx, scope, change.Place)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// landDuePlaces carries out every place a creature's machine state opened
// or closed in this verb ([encounter.Encounter.TakeDuePlaces]), in the
// order they came due. What is due lives on the live encounter only, so it
// is taken before the save.
func (m *Manager) landDuePlaces(ctx context.Context, scope *writeScope) error {
	due := scope.enc.TakeDuePlaces()
	changes := make([]encounter.PlaceChange, len(due))
	for i, d := range due {
		changes[i] = d.Change
	}
	return m.landPlaceChanges(ctx, scope, changes)
}

// passWorldRounds passes every world round the encounter's clock reached
// since the places last heard ([SessionData.WorldRoundHeard]) to them, one
// boundary per round ([resolution.BoundaryInput].WorldRound): first a place
// whose count ran out by that round is closed, then the round is heard at
// every place still holding something, by whoever stands in it outside a
// fight. The lapses of the round were already heard when the clock raised
// them ([announcerSeam.Announce]), so a once-a-round marker that ran out lets
// the round in. While no place listens ([placesListen]) nothing is asked and
// nothing written.
//
// Errors: a closing's, or the boundary's refusal or landing.
func (m *Manager) passWorldRounds(ctx context.Context, scope *writeScope) error {
	now := scope.enc.WorldRound()
	for scope.data.WorldRoundHeard < now {
		if !placesListen(scope.data) {
			return nil
		}
		round := scope.data.WorldRoundHeard + 1
		for _, id := range sortedKeys(scope.data.PlaceUntil) {
			if scope.data.PlaceUntil[id] <= round {
				if err := m.closePlace(ctx, scope, id); err != nil {
					return err
				}
			}
		}
		if len(scope.data.Places) > 0 {
			if err := m.hearWorldRound(ctx, scope); err != nil {
				return fmt.Errorf("world round %d: %w", round, err)
			}
		}
		scope.data.WorldRoundHeard = round
		scope.touched = true
	}
	return nil
}

// placesListen is whether any place hears the world's rounds: one holds
// something, or a count runs. While none does the rounds are not followed
// and nothing is written; a place that starts listening hears from the
// round it began ([Manager.givePlace]).
func placesListen(data *SessionData) bool {
	return len(data.Places) > 0 || len(data.PlaceUntil) > 0
}

// hearWorldRound is one world round heard at the places: a boundary that
// crosses nothing and lapses nothing ([resolution.NewBoundary]), with the
// fight's members named so the courier passes them over. It cannot pause:
// an offer met there is passed over.
func (m *Manager) hearWorldRound(ctx context.Context, scope *writeScope) error {
	roster, err := scope.enc.Members()
	if err != nil {
		return translate(err)
	}
	combatTurns, err := combatTurnsOf(scope.enc, roster)
	if err != nil {
		return err
	}
	machine, err := resolution.NewBoundary(&resolution.BoundaryInput{
		WorldRound: true, CombatTurns: combatTurns,
		Roller:  &diceSeam{roller: m.dice},
		Chooser: m.statusChooser(scope),
	})
	if err != nil {
		return err
	}
	seam := announcerSeam{m: m, scope: scope}
	cast, passed, err := seam.boundaryCastPassing(ctx, roster)
	if err != nil {
		return err
	}
	out, err := m.resolve(ctx, scope, resolutionAsk{
		Live: scope.enc, Participants: cast, Machine: machine,
		NotHandedIn: reachOf(holdersOf(nil, cast, placesOf(scope.data)), passed),
	})
	if err != nil {
		return translateResolution(err)
	}
	m.logReachDropped("world round", out.ReachDropped)
	_, err = m.land(ctx, scope, out, boundaryLanding(scope, scope.enc, nil, out))
	return err
}
