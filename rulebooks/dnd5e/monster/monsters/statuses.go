// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"fmt"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rulebookGame is one game over the rulebook's statuses alone, built the
// first time a catalog monster is made and shared after: a [status.Game] is
// never changed once built, and the rulebook is Go values compiled into this
// binary, so a fix to it reaches the next process. Building one costs about
// half a millisecond (43 statuses encoded), which a skeleton would otherwise
// pay once per trait.
//
// TODO(statuses-are-data C0): status.RulebookGame(), or its cache, when it lands.
var rulebookGame = sync.OnceValues(func() (*status.Game, error) {
	return status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
})

// mustGive is the rulebook status id given with with, as a monster saves it.
// It gives the status from the rulebook's statuses alone, so a catalog entry
// with a wrong giving — a hole left empty, an id the rulebook does not have —
// panics when the monster is made, as the old Must*JSON trait helpers did.
// The catalog is code, so a refusal here is a bug in this package, never in
// a caller.
func mustGive(id string, with map[string]any) status.Data {
	game, err := rulebookGame()
	if err != nil {
		panic(fmt.Sprintf("monsters: build the rulebook's statuses: %v", err))
	}
	given, err := game.Give(&status.GiveInput{ID: id, With: with})
	if err != nil {
		panic(fmt.Sprintf("monsters: give status %q: %v", id, err))
	}
	data, err := status.ToData(given.Status)
	if err != nil {
		panic(fmt.Sprintf("monsters: save status %q: %v", id, err))
	}
	return data
}

// immunity is the immunity status to damage of type t.
func immunity(t damage.Type) status.Data {
	return mustGive(refs.MonsterTraits.Immunity().ID, map[string]any{"type": string(t)})
}

// vulnerability is the vulnerability status to damage of type t.
func vulnerability(t damage.Type) status.Data {
	return mustGive(refs.MonsterTraits.Vulnerability().ID, map[string]any{"type": string(t)})
}

// nimbleEscape is the nimble escape status.
func nimbleEscape() status.Data { return mustGive(refs.MonsterTraits.NimbleEscape().ID, nil) }
