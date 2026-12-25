// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE ONE PLACE A SHEET IS LOADED FOR PLAY. Every character and monster
// this package builds from data is built here, and given the call's game
// to read its statuses in ([character.Character.ReadStatusesIn],
// [monster.Monster.ReadStatusesIn]) before anything asks it: whether it
// can act, its slots and capacity ([combat.CanPay], the abilities it may
// use, the Dodge's spend), its maximum hit points. A world status
// (asleep, say) only the call's game can read; a sheet left without it
// reads the rulebook's alone and fails closed on a world status
// ([status.ErrNotInGame]). With no game (the legacy path) nothing is set.
// TestEverySheetIsLoadedThroughTheOneLoader keeps a new load site from
// going around it.

// loadCharacterIn is [character.Load] of data, reading its statuses in
// game.
//
// Errors: character.Load's.
func loadCharacterIn(ctx context.Context, data *character.Data, game *status.Game) (*character.Character, error) {
	ch, err := character.Load(ctx, data)
	if err != nil {
		return nil, err
	}
	readCharacterIn(ch, game)
	return ch, nil
}

// loadCharacterLenientIn is [character.LoadFromDataWithRoller] of data onto
// bus (what will not load is dropped, not refused), reading its statuses
// in game.
//
// Errors: character.LoadFromDataWithRoller's.
func loadCharacterLenientIn(
	ctx context.Context, data *character.Data, bus events.EventBus, roller dice.Roller, game *status.Game,
) (*character.Character, error) {
	ch, err := character.LoadFromDataWithRoller(ctx, data, bus, roller)
	if err != nil {
		return nil, err
	}
	readCharacterIn(ch, game)
	return ch, nil
}

// loadMonsterIn is [monster.Load] of data, reading its statuses in game.
// What a monster does is its statuses: no trait behavior is prepared, and
// any legacy trait blob it carries rides through untouched.
//
// Errors: monster.Load's.
func loadMonsterIn(ctx context.Context, data *monster.Data, game *status.Game) (*monster.Monster, error) {
	m, err := monster.Load(ctx, data)
	if err != nil {
		return nil, err
	}
	if game != nil {
		m.ReadStatusesIn(game)
	}
	return m, nil
}

// readCharacterIn gives ch game to read its statuses in; no game, nothing.
func readCharacterIn(ch *character.Character, game *status.Game) {
	if game != nil {
		ch.ReadStatusesIn(game)
	}
}
