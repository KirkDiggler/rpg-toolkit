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
// `areas:` are the encounter's (where each is, whether it stands) and the
// courier's (what it holds and what that does); the session carries each
// change to both, the courier first. A place's own `until` is armed on the
// encounter as a member's count is, and the world's rounds reach the places
// through the announcer ([announcerSeam.hear]). No rule is here: when a
// place hurts who stands in it is its status's own words.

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
// Errors: a place the field does not have ([ErrInvalidWorld]); a status the
// game cannot read ([ErrUnknownContent], the rules' words); the courier's
// refusal; a landing refusal.
func (m *Manager) givePlace(ctx context.Context, scope *writeScope, id string) error {
	place, ok := scope.enc.Place(id)
	if !ok {
		return fmt.Errorf("open place %q: no such place in this site: %w", id, ErrInvalidWorld)
	}
	in, err := m.placeInteraction(ctx, scope, id)
	if err != nil {
		return fmt.Errorf("open place %q: %w", id, err)
	}
	// A STATUS THE RULES CANNOT GIVE AT ALL (its world entry broken or gone
	// since launch) is refused as content, in the rules' own words, as a
	// line's giving is ([shapeOfGiving]), before the courier is asked.
	if _, err := in.Game.ForPlaces(place.Holds); err != nil {
		return fmt.Errorf("open place %q: %w: status %q: %w", id, ErrUnknownContent, place.Holds, err)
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
	// THE PLACE'S OWN COUNT is the encounter's, as a member's is: it ticks
	// with the world's rounds, in a fight and out, and its lapse names the
	// place ([announcerSeam.hear] closes it).
	if place.UntilRounds > 0 {
		if err := scope.enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
			Place: id, Status: place.Holds, Application: placeLink(id), Count: status.CountRounds, Rounds: place.UntilRounds,
		}); err != nil {
			return fmt.Errorf("open place %q: %w", id, translate(err))
		}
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

// closePlace takes an authored place down for why: every status it holds
// is ended through the courier ([resolution.ClosePlace]), landed, and then
// the encounter closes it, telling who stood in it. why is
// [resolution.PlaceClosedByRow] for a row's or a state's `close_area`
// (told "closed") or [resolution.PlaceCountRanOut] for the place's own
// count (told "expired"). What the place gave its occupants ends as its own
// words say. A place not standing is an answer, not an error.
//
// Errors: the courier's refusal; a landing or an encounter refusal.
func (m *Manager) closePlace(ctx context.Context, scope *writeScope, id string, why resolution.PlaceClosure) error {
	for _, held := range slices.Clone(scope.data.Places[id]) {
		in, err := m.placeInteraction(ctx, scope, id)
		if err != nil {
			return fmt.Errorf("close place %q: %w", id, err)
		}
		out, err := resolution.ClosePlace(ctx, &resolution.ClosePlaceInput{
			Interaction: in, Address: status.AddressOf(id, held), Why: why,
		})
		if err != nil {
			return fmt.Errorf("close place %q: %w", id, translateResolution(err))
		}
		m.logReachDropped("close place", out.Resolved.ReachDropped)
		if _, err := m.land(ctx, scope, out.Resolved, &landing{Live: scope.enc}); err != nil {
			return fmt.Errorf("close place %q: %w", id, err)
		}
	}
	reason := string(resolution.ReasonClosed)
	if why == resolution.PlaceCountRanOut {
		reason = string(status.ReasonExpired)
	}
	return endPlace(scope, id, reason)
}

// endPlace closes an authored place's standing on the encounter, told with
// reason, and stops its count ([placeLink] is the count's application). A place not standing is an answer.
func endPlace(scope *writeScope, id, reason string) error {
	if err := scope.enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{Application: placeLink(id)}); err != nil {
		return translate(err)
	}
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
			err = m.closePlace(ctx, scope, change.Place, resolution.PlaceClosedByRow)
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
