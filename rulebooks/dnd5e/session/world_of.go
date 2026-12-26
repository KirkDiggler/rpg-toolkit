// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// WorldOfInput names the character whose world is asked for.
type WorldOfInput struct {
	// Character is the character to look up. Required.
	Character string
}

// WorldOfOutput is the world's list of statuses a character's sheet is read
// over, and the run it came from.
type WorldOfOutput struct {
	// Session is the run holding the character, as its seat names it; empty
	// when the character holds no seat or its run is gone.
	Session string

	// World is the id of that run's world ([SessionData.World]); empty with
	// no run, or for a run launched before worlds were saved.
	World string

	// Statuses is that world's list, by id, in the author's words, exactly
	// as the session hands it to the run's game on every verb. Never nil:
	// empty with no run, no world or no list.
	Statuses map[string]json.RawMessage
}

// WorldOf answers which world's statuses a character's sheet is read over,
// so a host reading the sheet outside a verb (a character list, a sheet, an
// equip, the in-run panel) reads it in the same game the run plays it in
// (rpg-project#1932), without repeating the session's own lookup.
//
// The lookup is the session's: the seat names the run ([Manager.Seat]), the
// run names its world ([SessionData.World]), and the world's list is asked
// of the host's [WorldStatusRepository] (or the interim [RunWorldStatuses])
// once, as a verb asks it. The list crosses as the author's words: no game
// crosses this seam (S2). The host joins it to the rulebook's in the root
// and sets it on the sheet, always, an empty list included:
//
//	out, err := mgr.WorldOf(ctx, &session.WorldOfInput{Character: id})
//	game, err := status.RulebookGame().WithWorld(out.Statuses)
//	sheet.ReadStatusesIn(game)
//
// With a game set, a held world status the list no longer has reads inert
// ("gone") instead of failing the read; with none set it fails closed.
//
// It only reads: no guard is taken and nothing is saved (S4), and every
// read is a get by key (S12). A character with no seat, or whose seat names
// a run that is gone, has no world: Session, World and Statuses are empty,
// with no error.
//
// Errors: [ErrNilInput] for a nil input, [ErrNoCharacter] for an empty
// character, [ErrBadRepository] for a repository that breaks its contract,
// and any other repository error wrapped.
func (m *Manager) WorldOf(ctx context.Context, in *WorldOfInput) (*WorldOfOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Character == "" {
		return nil, fmt.Errorf("world of: no character named: %w", ErrNoCharacter)
	}
	none := &WorldOfOutput{Statuses: map[string]json.RawMessage{}}
	held, err := m.seatOf(ctx, in.Character)
	if err != nil {
		return nil, fmt.Errorf("world of %q: %w", in.Character, err)
	}
	if held == "" {
		return none, nil
	}
	data, err := m.loadSessionData(ctx, held)
	if errors.Is(err, ErrNoSession) {
		return none, nil
	}
	if err != nil {
		return nil, fmt.Errorf("world of %q: %w", in.Character, err)
	}
	list, err := m.worldStatusesOf(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("world of %q: %w", in.Character, err)
	}
	out := &WorldOfOutput{Session: held, World: data.World, Statuses: map[string]json.RawMessage{}}
	for id, words := range list {
		out.Statuses[id] = words
	}
	return out, nil
}
